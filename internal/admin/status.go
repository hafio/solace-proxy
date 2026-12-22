package admin

import (
	"strings"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// statusSchema is the `schema` of /status (design 9).
const statusSchema = 1

// The types below are the JSON of /status (design 9). Field order is the
// order of the document. Every string that came from a broker passes through
// model.BrokerText again here (idempotent after the prober's pass), so no
// text of more than 256 bytes or with invalid UTF-8 can reach the document;
// the encoder escapes quotes, line feeds and "<" in every string. No type
// here has a field for a secret or a credential file path.
type statusDoc struct {
	Schema     int           `json:"schema"`
	Version    string        `json:"version"`
	Commit     string        `json:"commit"`
	Instance   string        `json:"instance"`
	Mode       string        `json:"mode"`
	Group      string        `json:"group"`
	Ready      bool          `json:"ready"`
	Readiness  readinessDoc  `json:"readiness"`
	ConfigHash string        `json:"config_hash"`
	Reload     reloadDoc     `json:"reload"`
	Round      roundDoc      `json:"round"`
	SempOutage outageDoc     `json:"semp_outage"`
	Nodes      []nodeDoc     `json:"nodes"`
	Sites      []siteDoc     `json:"sites"`
	VPNs       []vpnDoc      `json:"vpns"`
	Listeners  []listenerDoc `json:"listeners"`
}

type readinessDoc struct {
	ListenersBound bool `json:"listeners_bound"`
	WarmingUp      bool `json:"warming_up"`
	Draining       bool `json:"draining"`
}

type reloadDoc struct {
	Result     string `json:"result,omitempty"`
	At         string `json:"at,omitempty"`
	ConfigHash string `json:"config_hash,omitempty"`
}

type roundDoc struct {
	Number     uint64 `json:"number"`
	Tick       string `json:"tick,omitempty"`
	Synthetic  bool   `json:"synthetic"`
	Published  string `json:"published,omitempty"`
	ValidUntil string `json:"valid_until,omitempty"`
}

type outageDoc struct {
	InForce bool             `json:"in_force"`
	Classes []outageClassDoc `json:"classes"`
}

type outageClassDoc struct {
	Node  string `json:"node"`
	Class string `json:"class"`
}

// nodeDoc is one node. MateActive is null when the own-role virtual router
// reads neither Local Active nor Mate Active; it and MateRouterName are for
// display only (R17).
type nodeDoc struct {
	Site            string       `json:"site"`
	Name            string       `json:"name"`
	Host            string       `json:"host"`
	ProbeHost       string       `json:"probe_host,omitempty"`
	SempScheme      string       `json:"semp_scheme"`
	SempPort        int          `json:"semp_port"`
	Addresses       addressesDoc `json:"addresses"`
	Role            string       `json:"role"`
	PrimaryActivity string       `json:"primary_activity"`
	BackupActivity  string       `json:"backup_activity"`
	MateActive      *bool        `json:"mate_active"`
	MateRouterName  string       `json:"mate_router_name"`
	Sample          string       `json:"sample"`
	SampleDetail    string       `json:"sample_detail,omitempty"`
	Verdict         string       `json:"verdict"`
	Suspect         bool         `json:"suspect"`
	Requests        []requestDoc `json:"requests"`
	BackoffUntil    string       `json:"backoff_until,omitempty"`
	Readings        []readingDoc `json:"readings"`
}

type addressesDoc struct {
	Host      []string `json:"host"`
	ProbeHost []string `json:"probe_host"`
	LastGood  string   `json:"last_good,omitempty"`
	LastError string   `json:"last_error,omitempty"`
}

// requestDoc is the last request of one kind: its result class, duration and
// age (null when the request never ended).
type requestDoc struct {
	Probe      string `json:"probe"`
	Result     string `json:"result"`
	DurationMS int64  `json:"duration_ms"`
	AgeSeconds *int64 `json:"age_seconds"`
}

// readingDoc is the reading of one configured VPN at one node (dr mode).
type readingDoc struct {
	VPN               string `json:"vpn"`
	Kind              string `json:"kind"`
	LocalStatus       string `json:"local_status,omitempty"`
	DownReason        string `json:"down_reason,omitempty"`
	Enabled           string `json:"enabled,omitempty"`
	Operational       string `json:"operational,omitempty"`
	LocallyConfigured string `json:"locally_configured,omitempty"`
	Value             string `json:"value"`
	Current           bool   `json:"current"`
	AgeSeconds        *int64 `json:"age_seconds"`
	KeptUntil         string `json:"kept_until,omitempty"`
}

type siteDoc struct {
	Name         string          `json:"name"`
	Result       string          `json:"result"`
	State        string          `json:"state"`
	Reason       string          `json:"reason,omitempty"`
	ResolvedNode string          `json:"resolved_node,omitempty"`
	StandbyNode  string          `json:"standby_node,omitempty"`
	Hold         *holdDoc        `json:"hold,omitempty"`
	Episode      *siteEpisodeDoc `json:"conflict_episode,omitempty"`
}

type holdDoc struct {
	Cause       string `json:"cause"`
	Until       string `json:"until"`
	SecondsLeft int64  `json:"seconds_left"`
}

type siteEpisodeDoc struct {
	Opened      string `json:"opened"`
	Deadline    string `json:"deadline"`
	SecondsLeft int64  `json:"seconds_left"`
	HeldNode    string `json:"held_node,omitempty"`
}

type vpnDoc struct {
	Name       string         `json:"name"`
	PinnedSite string         `json:"pinned_site,omitempty"`
	Values     []vpnValueDoc  `json:"values"`
	Result     vpnResultDoc   `json:"result"`
	Episode    *vpnEpisodeDoc `json:"conflict_episode,omitempty"`
	Slots      []slotDoc      `json:"slots"`
	Absent     bool           `json:"absent"`
}

type vpnValueDoc struct {
	Site      string `json:"site"`
	Value     string `json:"value"`
	Node      string `json:"node,omitempty"`
	Kept      bool   `json:"kept"`
	KeptUntil string `json:"kept_until,omitempty"`
}

// vpnResultDoc is the VPN result. While conflict-held, ActiveSite and
// StandbySite are the held picture and Deadline and SecondsLeft the hold.
type vpnResultDoc struct {
	State        string `json:"state"`
	ActiveSite   string `json:"active_site,omitempty"`
	StandbySite  string `json:"standby_site,omitempty"`
	Reason       string `json:"reason,omitempty"`
	Detail       string `json:"detail,omitempty"`
	ConflictHeld bool   `json:"conflict_held"`
	Deadline     string `json:"deadline,omitempty"`
	SecondsLeft  *int64 `json:"seconds_left,omitempty"`
}

type vpnEpisodeDoc struct {
	Opened          string `json:"opened"`
	Deadline        string `json:"deadline"`
	SecondsLeft     int64  `json:"seconds_left"`
	HeldActiveSite  string `json:"held_active_site,omitempty"`
	HeldStandbySite string `json:"held_standby_site,omitempty"`
}

type slotDoc struct {
	Slot    string     `json:"slot"`
	Outcome outcomeDoc `json:"outcome"`
}

// outcomeDoc is a route or slot outcome: State is the route_state word.
type outcomeDoc struct {
	State       string `json:"state"`
	Kind        string `json:"kind"`
	Node        string `json:"node,omitempty"`
	Reason      string `json:"reason,omitempty"`
	Deadline    string `json:"deadline,omitempty"`
	SecondsLeft *int64 `json:"seconds_left,omitempty"`
	Cause       string `json:"cause,omitempty"`
	Detail      string `json:"detail,omitempty"`
}

type listenerDoc struct {
	Name       string     `json:"name"`
	Bind       string     `json:"bind"`
	Protocol   string     `json:"protocol"`
	SourceMode string     `json:"source_mode"`
	Topology   string     `json:"topology,omitempty"`
	Open       int64      `json:"open"`
	Routes     []routeDoc `json:"routes"`
}

type routeDoc struct {
	Route    string      `json:"route"`
	Outcome  outcomeDoc  `json:"outcome"`
	Counters countersDoc `json:"counters"`
}

type countersDoc struct {
	Connections   uint64 `json:"connections"`
	Refused       uint64 `json:"refused"`
	TargetChanges uint64 `json:"target_changes"`
}

func fmtTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

// secondsLeft is the whole seconds from now to until, never negative.
func secondsLeft(now, until time.Time) int64 {
	if d := until.Sub(now); d > 0 {
		return int64(d / time.Second)
	}
	return 0
}

// ageSeconds is the whole seconds since t, nil when t is not set.
func ageSeconds(now, t time.Time) *int64 {
	if t.IsZero() {
		return nil
	}
	var s int64
	if d := now.Sub(t); d > 0 {
		s = int64(d / time.Second)
	}
	return &s
}

// buildStatus assembles /status from the header, the snapshot and the
// listener statuses, with now read once so that every age and every seconds
// left in the document agree.
func buildStatus(h model.StatusHeader, snap *model.Snapshot, ls []model.ListenerStatus, now time.Time) statusDoc {
	ready := h.Readiness
	ready.WarmingUp = snap.WarmingUp()
	rd := snap.Round()
	doc := statusDoc{Schema: statusSchema, Ready: ready.Ready()}
	doc.Version, doc.Commit = h.Build.Version, h.Build.Commit
	doc.Instance = model.BrokerText(h.Instance)
	doc.Mode = h.Mode.String()
	doc.Group = model.BrokerText(h.Group)
	doc.Readiness = readinessDoc{ListenersBound: ready.ListenersBound, WarmingUp: ready.WarmingUp, Draining: ready.Draining}
	doc.ConfigHash = h.ConfigHash
	doc.Reload = reloadDoc{Result: h.Reload.Result.String(), At: fmtTime(h.Reload.At), ConfigHash: h.Reload.ConfigHash}
	doc.Round = roundDoc{Number: rd.Number, Tick: fmtTime(rd.Tick), Synthetic: rd.Synthetic}
	doc.Round.Published, doc.Round.ValidUntil = fmtTime(rd.Published), fmtTime(rd.ValidUntil)
	doc.SempOutage.Classes = []outageClassDoc{}
	doc.Nodes, doc.Sites, doc.VPNs, doc.Listeners = []nodeDoc{}, []siteDoc{}, []vpnDoc{}, []listenerDoc{}
	out := snap.SempOutage()
	doc.SempOutage.InForce = out.InForce
	for _, c := range out.Classes {
		doc.SempOutage.Classes = append(doc.SempOutage.Classes, outageClassDoc{Node: c.Node.String(), Class: c.Class.String()})
	}
	for _, n := range snap.Nodes() {
		doc.Nodes = append(doc.Nodes, nodeStatus(n, now))
	}
	for _, s := range snap.Sites() {
		doc.Sites = append(doc.Sites, siteStatus(s, now))
	}
	for _, v := range snap.VPNs() {
		doc.VPNs = append(doc.VPNs, vpnStatus(v, now))
	}
	for _, l := range ls {
		doc.Listeners = append(doc.Listeners, listenerStatus(l, now))
	}
	return doc
}

func nodeStatus(n model.NodeView, now time.Time) nodeDoc {
	d := nodeDoc{Site: string(n.Spec.Site), Name: string(n.Spec.Name), Host: n.Spec.Host, ProbeHost: n.Spec.ProbeHost}
	d.SempScheme, d.SempPort = n.Spec.SempScheme.String(), n.Spec.SempPort
	d.Role = model.BrokerText(n.P1.Role)
	d.PrimaryActivity = model.BrokerText(n.P1.PrimaryActivity)
	d.BackupActivity = model.BrokerText(n.P1.BackupActivity)
	d.MateRouterName = model.BrokerText(n.Mate.RouterName)
	d.Sample, d.SampleDetail = n.Sample.Sample.String(), n.Sample.Detail.String()
	d.Verdict, d.Suspect = n.Verdict.Label(), n.Suspect
	d.BackoffUntil = fmtTime(n.BackoffUntil)
	d.Requests = []requestDoc{requestStatus(model.ProbeRedundancy, n.P1.Result, n.P1.Duration, n.P1.End, now)}
	d.Readings = []readingDoc{}
	d.Addresses.Host = make([]string, 0, len(n.Addresses.Host))
	d.Addresses.ProbeHost = make([]string, 0, len(n.Addresses.ProbeHost))
	d.Addresses.LastGood = fmtTime(n.Addresses.LastGood)
	d.Addresses.LastError = model.BrokerText(n.Addresses.LastError)
	for _, a := range n.Addresses.Host {
		d.Addresses.Host = append(d.Addresses.Host, a.String())
	}
	for _, a := range n.Addresses.ProbeHost {
		d.Addresses.ProbeHost = append(d.Addresses.ProbeHost, a.String())
	}
	if n.Mate.Known {
		active := n.Mate.Active
		d.MateActive = &active
	}
	if n.HasP2a {
		d.Requests = append(d.Requests, requestStatus(model.ProbeMessageVPN, n.P2a.Result, n.P2a.Duration, n.P2a.End, now))
	}
	for _, r := range n.Readings {
		rd := readingDoc{VPN: string(r.VPN), Kind: r.Kind.String(), Value: r.Value.Label(), Current: r.Current}
		rd.LocalStatus = model.BrokerText(r.LocalStatus)
		rd.DownReason = model.BrokerText(r.DownReason)
		rd.Enabled = model.BrokerText(r.Enabled)
		rd.Operational = model.BrokerText(r.Operational)
		rd.LocallyConfigured = model.BrokerText(r.LocallyConfigured)
		rd.AgeSeconds = ageSeconds(now, r.LastCurrent)
		rd.KeptUntil = fmtTime(r.KeptUntil)
		d.Readings = append(d.Readings, rd)
	}
	return d
}

func requestStatus(kind model.ProbeKind, res model.ProbeResult, dur time.Duration, end, now time.Time) requestDoc {
	return requestDoc{Probe: kind.String(), Result: res.String(), DurationMS: dur.Milliseconds(), AgeSeconds: ageSeconds(now, end)}
}

func siteStatus(s model.SiteView, now time.Time) siteDoc {
	d := siteDoc{Name: string(s.Name), Result: strings.ToLower(s.Result.Kind.String())}
	d.State, d.Reason = s.Result.State().String(), s.Result.Reason.String()
	d.StandbyNode = string(s.Standby)
	if n, ok := s.Result.ResolvedNode(); ok {
		d.ResolvedNode = string(n)
	}
	if s.Result.Kind == model.SiteHeld {
		d.Hold = &holdDoc{Cause: s.Result.Cause.String(), Until: fmtTime(s.Result.Until)}
		d.Hold.SecondsLeft = secondsLeft(now, s.Result.Until)
	}
	if s.Episode.Open {
		d.Episode = &siteEpisodeDoc{Opened: fmtTime(s.Episode.Opened), Deadline: fmtTime(s.Episode.Deadline)}
		d.Episode.SecondsLeft = secondsLeft(now, s.Episode.Deadline)
		d.Episode.HeldNode = string(s.Episode.HeldNode)
	}
	return d
}

func vpnStatus(v model.VPNView, now time.Time) vpnDoc {
	d := vpnDoc{Name: string(v.Name), PinnedSite: string(v.PinnedSite), Absent: v.Absent}
	d.Values = make([]vpnValueDoc, 0, len(v.Values))
	d.Slots = make([]slotDoc, 0, model.SlotCount)
	d.Result = vpnResultDoc{State: v.Result.State().String(), Reason: v.Result.Reason.String(), ConflictHeld: v.Result.ConflictHeld}
	d.Result.ActiveSite, d.Result.StandbySite = string(v.Result.ActiveSite), string(v.Result.StandbySite)
	d.Result.Detail = model.BrokerText(v.Result.Detail)
	if v.Result.ConflictHeld {
		left := secondsLeft(now, v.Result.Deadline)
		d.Result.Deadline = fmtTime(v.Result.Deadline)
		d.Result.SecondsLeft = &left
	}
	for _, x := range v.Values {
		d.Values = append(d.Values, vpnValueDoc{Site: string(x.Site), Value: x.Value.Label(), Node: string(x.Node), Kept: x.Kept, KeptUntil: fmtTime(x.KeptUntil)})
	}
	if v.Episode.Open {
		d.Episode = &vpnEpisodeDoc{Opened: fmtTime(v.Episode.Opened), Deadline: fmtTime(v.Episode.Deadline)}
		d.Episode.SecondsLeft = secondsLeft(now, v.Episode.Deadline)
		d.Episode.HeldActiveSite, d.Episode.HeldStandbySite = string(v.Episode.HeldActive), string(v.Episode.HeldStandby)
	}
	for _, s := range model.AllSlots() {
		d.Slots = append(d.Slots, slotDoc{Slot: s.String(), Outcome: outcomeStatus(v.Slots[s], now)})
	}
	return d
}

func outcomeStatus(o model.RouteOutcome, now time.Time) outcomeDoc {
	d := outcomeDoc{State: o.State().String(), Kind: strings.ToLower(o.Kind.String()), Detail: model.BrokerText(o.Detail)}
	if o.IsDial() {
		d.Node = o.Node.String()
		if !o.Deadline.IsZero() {
			left := secondsLeft(now, o.Deadline)
			d.Deadline = fmtTime(o.Deadline)
			d.SecondsLeft = &left
			d.Cause = o.DeadlineCause().String()
		}
	} else {
		d.Reason = o.Reason.String()
	}
	return d
}

func listenerStatus(l model.ListenerStatus, now time.Time) listenerDoc {
	d := listenerDoc{Name: string(l.Name), Bind: l.Bind, Protocol: l.Protocol.String(), Open: l.Open}
	d.SourceMode, d.Topology = l.SourceMode.String(), l.Topology.String()
	d.Routes = make([]routeDoc, 0, len(l.Routes))
	for _, r := range l.Routes {
		rd := routeDoc{Route: string(r.ID.Route), Outcome: outcomeStatus(r.Outcome, now)}
		rd.Counters = countersDoc{Connections: r.Counters.Connections, Refused: r.Counters.Refused, TargetChanges: r.Counters.TargetChanges}
		d.Routes = append(d.Routes, rd)
	}
	return d
}
