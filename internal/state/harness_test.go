package state

import (
	"bytes"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// The harness replays a scenario of docs/plan/scenarios.md section 4 as
// data: a list of steps, each a round fed to the store (or a reload, or a
// look at the clock) with what the published snapshot must show. Times are
// seconds on the scenario's own scale, t = 0 being its event, as in the
// tables; the fake clock stands at fixtureZero for t = 0.

const sec = time.Second

// defaultProbes and defaultHold are the defaults of scenarios.md 3.7.
func defaultProbes() model.ProbeSpec {
	return model.ProbeSpec{Interval: 3 * sec, Rise: 2, Fall: 2}
}

func node(site, name string) model.NodeSpec {
	return model.NodeSpec{
		Site: model.SiteName(site), Name: model.NodeName(name),
		Host: name + ".example", SempScheme: model.SchemeHTTPS, SempPort: 943,
	}
}

func route(name, vpn, site string, sel model.Selector) model.ListenerSpec {
	return model.ListenerSpec{
		Name: model.ListenerName(name),
		Routes: []model.RouteSpec{{
			Name: "r", VPN: model.VPNName(vpn), Target: model.Target{Site: site, Node: sel},
		}},
	}
}

// vpnRoutes lists one listener per slot of a VPN: <vpn> (the default slot),
// <vpn>.as, <vpn>.sa and <vpn>.ss.
func vpnRoutes(vpn string) []model.ListenerSpec {
	return []model.ListenerSpec{
		route(vpn, vpn, "active", model.SelectorActive),
		route(vpn+".as", vpn, "active", model.SelectorStandby),
		route(vpn+".sa", vpn, "standby", model.SelectorActive),
		route(vpn+".ss", vpn, "standby", model.SelectorStandby),
	}
}

// haSettings is the shape of 4.1: mode ha, site a with a1 (primary) and a2
// (backup); the routes main (active node) and mgmt (standby node).
func haSettings() Settings {
	return Settings{
		Mode:  model.ModeHA,
		Nodes: []model.NodeSpec{node("a", "a1"), node("a", "a2")},
		Listeners: []model.ListenerSpec{
			route("main", "", "active", model.SelectorActive),
			route("mgmt", "", "active", model.SelectorStandby),
		},
		Probes:     defaultProbes(),
		Resolution: model.ResolutionSpec{Hold: 15 * sec},
	}
}

// drSettings is a dr shape with the given nodes, the VPNs orders and audit,
// the four slots of each, and the named-site routes sitea and sitea.sb.
func drSettings(nodes ...model.NodeSpec) Settings {
	ls := append(vpnRoutes("orders"), vpnRoutes("audit")...)
	ls = append(ls, route("sitea", "", "a", model.SelectorActive), route("sitea.sb", "", "a", model.SelectorStandby))
	return Settings{
		Mode:       model.ModeDR,
		Nodes:      nodes,
		VPNs:       []model.VPNSpec{{Name: "orders"}, {Name: "audit"}},
		Listeners:  ls,
		Probes:     defaultProbes(),
		Resolution: model.ResolutionSpec{Hold: 15 * sec},
	}
}

// dr11Settings is the shape of 4.2: site a with a1, site b with b1.
func dr11Settings() Settings { return drSettings(node("a", "a1"), node("b", "b1")) }

// dr22Settings is the shape of 4.3: two HA pairs.
func dr22Settings() Settings {
	return drSettings(node("a", "a1"), node("a", "a2"), node("b", "b1"), node("b", "b2"))
}

// dr21Settings is the shape of 4.4: an HA pair at a, one node at b.
func dr21Settings() Settings {
	return drSettings(node("a", "a1"), node("a", "a2"), node("b", "b1"))
}

// nodeIn is the scripted input of one node, kept from round to round.
type nodeIn struct {
	p1     string // A, N, X, pending or a failure class
	vpn    string // the last explicit P2a part: statuses per VPN, or a result
	follow bool   // the P2a result follows a P1 that did not answer
}

type fixture struct {
	t     *testing.T
	clock *testkit.FakeClock
	rec   *testkit.Recorder
	logs  *bytes.Buffer
	store *Store
	set   Settings
	zero  time.Time
	num   uint64
	in    map[model.NodeName]*nodeIn
}

func newFixture(t *testing.T, set Settings) *fixture {
	t.Helper()
	f := &fixture{
		t:     t,
		clock: testkit.NewFakeClock(time.Time{}),
		rec:   testkit.NewRecorder(),
		logs:  &bytes.Buffer{},
		set:   set,
		in:    map[model.NodeName]*nodeIn{},
	}
	f.zero = f.clock.Now().Add(60 * sec)
	logger := slog.New(slog.NewTextHandler(f.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	store, err := New(Deps{
		Clock:    f.clock,
		Recorder: f.rec,
		Logger:   logger,
		Limiter:  model.NewLogLimiter(f.clock, 30*sec),
		Settings: set,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	f.store = store
	t.Cleanup(func() {
		if v := f.rec.Violations(); len(v) != 0 {
			t.Errorf("metric violations: %v", v)
		}
	})
	return f
}

// at returns the time of second t of the scenario.
func (f *fixture) at(t float64) time.Time {
	return f.zero.Add(time.Duration(t * float64(sec)))
}

// secs renders a time on the scenario's scale.
func (f *fixture) secs(t time.Time) string {
	return strconv.FormatFloat(t.Sub(f.zero).Seconds(), 'g', -1, 64)
}

// logTime renders second t of the scenario as the text handler of slog
// writes a time attribute: RFC 3339 with milliseconds.
func (f *fixture) logTime(t float64) string {
	return f.at(t).Format("2006-01-02T15:04:05.000Z07:00")
}

func (f *fixture) moveTo(t float64) {
	f.t.Helper()
	d := f.at(t).Sub(f.clock.Now())
	if d < 0 {
		f.t.Fatalf("the clock is past second %v", t)
	}
	f.clock.Advance(d)
}

func parseResult(word string) (model.ProbeResult, bool) {
	if word == "p" {
		word = "pending"
	}
	for _, r := range model.AllProbeResults() {
		if string(r) == word && r != model.ResultOK {
			return r, true
		}
	}
	return "", false
}

// p1Of builds the P1 outcome of a scripted word. The first node of a site is
// its Primary, the second its Backup.
func (f *fixture) p1Of(spec model.NodeSpec, word string) model.P1Outcome {
	if r, ok := parseResult(word); ok {
		return model.P1Outcome{Result: r}
	}
	role := model.RolePrimary
	for _, n := range f.set.Nodes {
		if n.Site == spec.Site {
			if n.Name != spec.Name {
				role = model.RoleBackup
			}
			break
		}
	}
	p := model.P1Outcome{Result: model.ResultOK, Role: string(role), MateRouterName: "mate-of-" + string(spec.Name)}
	own, other := &p.PrimaryActivity, &p.BackupActivity
	if role == model.RoleBackup {
		own, other = other, own
	}
	// AP is an A answer that reports the Primary role whatever the node's
	// place in its site: two configured nodes that reach one broker (SC27).
	if word == "AP" {
		word, role = "A", model.RolePrimary
		p.Role = string(role)
		own, other = &p.PrimaryActivity, &p.BackupActivity
	}
	*other = string(model.ActivityShutdown)
	switch word {
	case "A":
		*own = string(model.ActivityLocalActive)
	case "N":
		*own = string(model.ActivityMateActive)
	case "X":
		p.Role = "Monitor"
	default:
		f.t.Fatalf("unknown P1 word %q", word)
	}
	return p
}

// p2aOf builds the P2a outcome of a scripted part, as the prober does: a
// result word, "empty" (a complete reply that lists nothing: every VPN is
// absent), or one status per configured VPN, separated by commas ("-" is
// absent, "?" malformed, "~" has no entry: the request did not ask about it).
func (f *fixture) p2aOf(part string) model.P2aOutcome {
	if r, ok := parseResult(part); ok {
		return model.P2aOutcome{Result: r}
	}
	out := model.P2aOutcome{Result: model.ResultOK}
	if part == "empty" {
		part = strings.TrimSuffix(strings.Repeat("-,", len(f.set.VPNs)), ",")
	}
	words := strings.Split(part, ",")
	if len(words) < len(f.set.VPNs) {
		f.t.Fatalf("VPN part %q: want %d statuses", part, len(f.set.VPNs))
	}
	for i, w := range words {
		if i >= len(f.set.VPNs) {
			// An entry of a VPN that is not configured, "<name>:<status>".
			name, status, _ := strings.Cut(w, ":")
			out.Entries = append(out.Entries, model.VPNEntry{VPN: model.VPNName(name), Kind: model.ReadingText, LocalStatus: status})
			continue
		}
		e := model.VPNEntry{VPN: f.set.VPNs[i].Name, Kind: model.ReadingText, LocalStatus: w}
		switch w {
		case "~":
			continue
		case "-":
			e.Kind, e.LocalStatus = model.ReadingAbsent, ""
		case "?":
			e.Kind, e.LocalStatus = model.ReadingMalformed, ""
			out.Malformed++
		}
		out.Entries = append(out.Entries, e)
	}
	return out
}

// round builds the round result of second t from the scripted tokens
// "<node>=<P1>[/<P2a>]"; a node that is not named repeats its last input.
func (f *fixture) round(t float64, tokens string) model.RoundResult {
	f.t.Helper()
	for _, tok := range strings.Fields(tokens) {
		name, val, ok := strings.Cut(tok, "=")
		if !ok {
			f.t.Fatalf("bad token %q", tok)
		}
		in := f.in[model.NodeName(name)]
		if in == nil {
			in = &nodeIn{}
			f.in[model.NodeName(name)] = in
		}
		p1, vpn, has := strings.Cut(val, "/")
		in.p1 = p1
		_, failed := parseResult(p1)
		in.follow = failed && !has
		if has {
			in.vpn = vpn
		}
	}
	f.num++
	r := model.RoundResult{Number: f.num, Tick: f.at(t)}
	for _, spec := range f.set.Nodes {
		in := f.in[spec.Name]
		if in == nil {
			continue // no input yet: the round carries no result for the node
		}
		nr := model.NodeResult{Node: spec.ID(), Spec: spec, P1: f.p1Of(spec, in.p1)}
		if f.set.Mode == model.ModeDR {
			nr.HasP2a = true
			switch {
			case in.follow:
				nr.P2a = model.P2aOutcome{Result: nr.P1.Result}
			case in.vpn == "":
				f.t.Fatalf("node %s has no VPN part yet", spec.Name)
			default:
				nr.P2a = f.p2aOf(in.vpn)
			}
		}
		r.Nodes = append(r.Nodes, nr)
	}
	return r
}

// step is one step of a scenario.
type step struct {
	// at is the second of the step: the tick of a round, the commit of a
	// reload, or the time of a look at the clock.
	at float64
	// in holds the node tokens of a round; empty repeats the last round.
	in string
	// lag is the publication lag of the round (TM8).
	lag float64
	// watchdog makes the round a synthetic one (R28).
	watchdog bool
	// reload commits changed settings at `at` instead of applying a round.
	reload func(*Settings)
	// clock only moves the clock to `at`, for `decide`.
	clock bool
	// want lists "key=value" expectations on the published snapshot; decide
	// the same for the outcome a new connection gets at the clock time (R24).
	want   string
	decide string
	// logs lists lines the step must write, "LEVEL message[|substring...]";
	// nologs lines it must not write, "LEVEL[ message]".
	logs   []string
	nologs []string
}

// run plays the steps in order.
func (f *fixture) run(steps ...step) {
	f.t.Helper()
	for _, st := range steps {
		mark := f.logs.Len()
		label := fmt.Sprintf("t=%v", st.at)
		switch {
		case st.reload != nil:
			label += " reload"
			f.moveTo(st.at)
			st.reload(&f.set)
			if err := f.store.Reload(f.set); err != nil {
				f.t.Fatalf("%s: Reload: %v", label, err)
			}
		case st.clock:
			label += " clock"
			f.moveTo(st.at)
		default:
			f.moveTo(st.at + st.lag)
			r := f.round(st.at, st.in)
			if st.watchdog {
				r.Synthetic, r.Nodes = true, nil
			}
			if !f.store.Apply(r) {
				f.t.Fatalf("%s: the round was dropped", label)
			}
		}
		f.check(label, st.want, false)
		f.check(label, st.decide, true)
		out := f.logs.String()[mark:]
		for _, w := range st.logs {
			if !hasLog(out, w) {
				f.t.Errorf("%s: no log line %q in:\n%s", label, w, out)
			}
		}
		for _, w := range st.nologs {
			if hasLog(out, w) {
				f.t.Errorf("%s: unwanted log line %q in:\n%s", label, w, out)
			}
		}
	}
}

// steady feeds the rounds at -9, -6, -3 and 0, so that the nodes are
// confirmed, warm-up is over and the scenario's event falls just after a
// round (scenarios.md 3.7).
func (f *fixture) steady(tokens string) {
	f.t.Helper()
	f.run(step{at: -9, in: tokens}, step{at: -6}, step{at: -3}, step{at: 0})
	// The log of the scenario starts at its event.
	f.logs.Reset()
}

// hasLog reports whether out holds a line of the wanted level and message,
// "LEVEL[ message][|substring...]".
func hasLog(out, want string) bool {
	parts := strings.Split(want, "|")
	level, msg, _ := strings.Cut(parts[0], " ")
	needles := []string{"level=" + level + " "}
	if msg != "" {
		if strings.ContainsAny(msg, " =\"") {
			msg = strconv.Quote(msg)
		}
		needles = append(needles, "msg="+msg+" ")
	}
	needles = append(needles, parts[1:]...)
	for _, line := range strings.Split(out, "\n") {
		ok := true
		for _, n := range needles {
			if !strings.Contains(line+" ", n) {
				ok = false
				break
			}
		}
		if ok && line != "" {
			return true
		}
	}
	return false
}

// countLogs counts the lines of the whole run with the level and message.
func (f *fixture) countLogs(want string) int {
	n := 0
	for _, line := range strings.Split(f.logs.String(), "\n") {
		if hasLog(line, want) {
			n++
		}
	}
	return n
}

func siteKey(name model.SiteName) string { return strings.ToUpper(string(name)) }

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func (f *fixture) siteText(r model.SiteResult) string {
	switch r.Kind {
	case model.SiteResolved:
		return "Resolved(" + string(r.Node) + ")"
	case model.SiteHeld:
		s := "Held(" + string(r.Node) + "," + f.secs(r.Until)
		if r.Cause != model.ReasonSignalLost {
			s += "," + string(r.Cause)
		}
		return s + ")"
	case model.SiteUnresolved:
		return "Unresolved(" + string(r.Reason) + ")"
	}
	return "none"
}

func (f *fixture) outcomeText(o model.RouteOutcome) string {
	if !o.IsDial() {
		return "refuse(" + string(o.Reason) + ")"
	}
	s := "dial("
	if o.OnHold {
		s = "held("
	}
	s += string(o.Node.Name)
	if !o.Deadline.IsZero() {
		s += "," + f.secs(o.Deadline)
		if o.DeadlineCause() != model.ReasonSignalLost {
			s += "," + string(o.DeadlineCause())
		}
	}
	return s + ")"
}

func (f *fixture) episodeText(e model.Episode, held string) string {
	if !e.Open {
		return "-"
	}
	return f.secs(e.Opened) + "-" + f.secs(e.Deadline) + ":" + orDash(held)
}

func pairText(a, b model.SiteName) string {
	return orDash(siteKey(a)) + "/" + orDash(siteKey(b))
}

// facts renders the snapshot as the "key=value" facts a step can assert:
//
//	a1=ACTIVE*                  the verdict, * for a suspect
//	A=Held(a1,21)               the site result (the cause when not signal-lost)
//	A.sb=a2  A.prev=a1          the standby node and the previous target
//	A.ep=6-21:a1                the site episode: opened-deadline:held node
//	@orders=A/B                 the VPN result: active/standby site,
//	                            held(A/B,27) or refuse(reason)
//	@orders.val=Up~21/Standby   the values at the sites, ~end when kept
//	@orders.ep=12-27:A/B        the VPN episode
//	A.open=true @orders.open=.. whether the episode is open
//	A.seen=true @orders.seen=.. the mark of R30 point 2: seen settled (E64)
//	@orders.absent=false        the absent-VPN condition
//	main=dial(a1,21)            a route by its listener: dial or held (node,
//	                            deadline, cause when not signal-lost), refuse
//	warm=true                   warming up
//
// With decide, the routes are the outcomes a new connection gets now.
func (f *fixture) facts(decide bool) map[string]string {
	snap := f.store.Snapshot()
	m := map[string]string{"warm": strconv.FormatBool(snap.WarmingUp())}
	for _, n := range snap.Nodes() {
		v := string(n.Verdict)
		if n.Suspect {
			v += "*"
		}
		m[string(n.Spec.Name)] = v
	}
	for _, s := range snap.Sites() {
		k := siteKey(s.Name)
		m[k] = f.siteText(s.Result)
		m[k+".sb"] = orDash(string(s.Standby))
		m[k+".prev"] = orDash(string(s.Previous))
		m[k+".ep"] = f.episodeText(s.Episode.Episode, string(s.Episode.HeldNode))
		m[k+".open"] = strconv.FormatBool(s.Episode.Open)
	}
	for _, v := range snap.VPNs() {
		k := "@" + string(v.Name)
		switch {
		case v.Result.ConflictHeld:
			m[k] = "held(" + pairText(v.Result.ActiveSite, v.Result.StandbySite) + "," + f.secs(v.Result.Deadline) + ")"
		case v.Result.ActiveSite != "":
			m[k] = pairText(v.Result.ActiveSite, v.Result.StandbySite)
		default:
			m[k] = "refuse(" + string(v.Result.Reason) + ")"
		}
		var vals []string
		for _, val := range v.Values {
			s := string(val.Value)
			if val.Kept {
				s += "~" + f.secs(val.KeptUntil)
			}
			vals = append(vals, s)
		}
		m[k+".val"] = strings.Join(vals, "/")
		held := ""
		if v.Episode.HeldActive != "" {
			held = pairText(v.Episode.HeldActive, v.Episode.HeldStandby)
		}
		m[k+".ep"] = f.episodeText(v.Episode.Episode, held)
		m[k+".open"] = strconv.FormatBool(v.Episode.Open)
		m[k+".absent"] = strconv.FormatBool(v.Absent)
	}
	// The mark of R30 point 2 is the store's own state: it is not part of a
	// snapshot (E64).
	for _, s := range f.store.sites {
		m[siteKey(s.name)+".seen"] = strconv.FormatBool(s.settled)
	}
	for _, v := range f.store.vpns {
		m["@"+string(v.spec.Name)+".seen"] = strconv.FormatBool(v.settled)
	}
	now := f.clock.Now()
	for i, r := range snap.Routes() {
		o := r.Outcome
		if decide {
			o = snap.Decide(model.RouteIndex(i), r.ID, r.Selects, now)
		}
		m[string(r.ID.Listener)] = f.outcomeText(o)
	}
	return m
}

func (f *fixture) check(label, want string, decide bool) {
	f.t.Helper()
	if want == "" {
		return
	}
	got := f.facts(decide)
	for _, tok := range strings.Fields(want) {
		k, v, ok := strings.Cut(tok, "=")
		if !ok {
			f.t.Fatalf("%s: bad expectation %q", label, tok)
		}
		g, known := got[k]
		if !known {
			f.t.Errorf("%s: no fact %q", label, k)
			continue
		}
		if g != v {
			f.t.Errorf("%s: %s = %s, want %s", label, k, g, v)
		}
	}
}

// gauge returns a gauge value, failing the test when it was never set.
func (f *fixture) gauge(id model.GaugeID, labels ...string) float64 {
	f.t.Helper()
	v, ok := f.rec.Gauge(id, labels...)
	if !ok {
		f.t.Fatalf("gauge %v %v was never set", id, labels)
	}
	return v
}
