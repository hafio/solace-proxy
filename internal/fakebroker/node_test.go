package fakebroker

import (
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

func TestRedundancyReplies(t *testing.T) {
	pad := func(r *Redundancy) {
		r.Role = "  primary\n"
		r.PrimaryActivity = "\tLOCAL ACTIVE "
	}
	tests := []struct {
		name                     string
		set                      func(*Redundancy)
		role, primary, backup    string // "<absent>" when the element is left out
		wantRedundancy, wantMate string
	}{
		{"standalone primary F-M4", func(*Redundancy) {}, "Primary", "Local Active", "Shutdown", "", ""},
		{"backup", func(r *Redundancy) { *r = NewRedundancy("Backup") }, "Backup", "Shutdown", "Local Active", "", ""},
		{"monitor has no own router", func(r *Redundancy) { *r = NewRedundancy("Monitor") }, "Monitor", "<absent>", "<absent>", "", ""},
		{"undefined role", func(r *Redundancy) { *r = NewRedundancy("Undefined") }, "Undefined", "<absent>", "<absent>", "", ""},
		{"mate active", func(r *Redundancy) { r.SetActivities("Mate Active", "Local Inactive") }, "Primary", "Mate Active", "Local Inactive", "", ""},
		{"backup with activities", func(r *Redundancy) {
			*r = NewRedundancy("Backup")
			r.SetActivities("Subscriptions Pending", "Mate Active")
		}, "Backup", "Mate Active", "Subscriptions Pending", "", ""},
		{"other activity text", func(r *Redundancy) { r.SetActivities("Standby?", "Shutdown") }, "Primary", "Standby?", "Shutdown", "", ""},
		{"padded and mixed case", pad, "  primary\n", "\tLOCAL ACTIVE ", "Shutdown", "", ""},
		{"no role element", func(r *Redundancy) { r.OmitRole = true }, "<absent>", "Local Active", "Shutdown", "", ""},
		{"no own router status", func(r *Redundancy) { r.OmitPrimaryActivity = true }, "Primary", "<absent>", "Shutdown", "", ""},
		{"mate router name", func(r *Redundancy) { r.MateRouterName = "broker-a2" }, "Primary", "Local Active", "Shutdown", "", "broker-a2"},
		{"empty role text", func(r *Redundancy) { r.Role = "" }, "", "Local Active", "Shutdown", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rg := newRig(t, func(s *Script) { tc.set(&s.Redundancy) })
			st, body := rg.post(testP1)
			if st != 200 {
				t.Fatalf("status %d", st)
			}
			rp := parse(t, body)
			if rp.Result == nil || rp.Result.Code != "ok" {
				t.Fatalf("execute-result: %+v", rp.Result)
			}
			if rp.Redundancy == nil {
				t.Fatal("no redundancy element")
			}
			var pa, ba *string
			if rp.Redundancy.Primary != nil {
				pa = rp.Redundancy.Primary.Activity
			}
			if rp.Redundancy.Backup != nil {
				ba = rp.Redundancy.Backup.Activity
			}
			if got := str(rp.Redundancy.Role); got != tc.role {
				t.Errorf("role = %q, want %q", got, tc.role)
			}
			if got := str(pa); got != tc.primary {
				t.Errorf("primary activity = %q, want %q", got, tc.primary)
			}
			if got := str(ba); got != tc.backup {
				t.Errorf("backup activity = %q, want %q", got, tc.backup)
			}
			if rp.Redundancy.Mate != tc.wantMate {
				t.Errorf("mate = %q, want %q", rp.Redundancy.Mate, tc.wantMate)
			}
			// The other status elements of the reply (design 4.1 step 3)
			// are present, so a wrong path would read them.
			if !strings.Contains(body, "<vrrp><interface><status><activity>Shutdown</activity>") {
				t.Errorf("the decoy status elements are missing:\n%s", body)
			}
		})
	}
}

func TestRedundancyOmitElement(t *testing.T) {
	rg := newRig(t, func(s *Script) { s.Redundancy.Omit = true })
	_, body := rg.post(testP1)
	rp := parse(t, body)
	if rp.Result == nil || rp.Result.Code != "ok" || rp.Redundancy != nil {
		t.Errorf("want ok and no redundancy element, got %+v / %s", rp.Result, body)
	}
}

func TestNewRedundancyF_M4(t *testing.T) {
	r := NewRedundancy("Primary")
	if r.ConfigStatus != "Shutdown" || r.RedundancyStatus != "Down" {
		t.Errorf("F-M4 statuses: %+v", r)
	}
}

func TestVPNReplies(t *testing.T) {
	down := vpn("vpn-down", model.LocalStatusDown)
	down.DownReason = "Admin shut down"
	down.Enabled, down.Operational = false, false
	noName := vpn("x", model.LocalStatusUp)
	noName.OmitName = true
	noStatus := vpn("no-status", model.LocalStatusUp)
	noStatus.OmitLocalStatus = true
	empty := vpn("empty-status", model.LocalStatusUp)
	empty.LocalStatus = ""
	padded := vpn("padded", model.LocalStatusUp)
	padded.LocalStatus = "  up\n"
	notConf := vpn("#config-sync", model.LocalStatusUp)
	notConf.LocallyConfigured = false

	type want struct{ name, status, reason, enabled, operational, configured string }
	tests := []struct {
		name string
		set  func(*Script)
		want []want
		// noElement: the reply has no message-vpn element at all.
		noElement bool
	}{
		{"F-M1 standalone", func(s *Script) {
			s.VPNs = []VPN{vpn("default", model.LocalStatusUp), vpn("my vpn", model.LocalStatusUp)}
		}, []want{
			{"default", "Up", "<absent>", "true", "true", "true"},
			{"my vpn", "Up", "<absent>", "true", "true", "true"},
		}, false},
		{"F-M7 F-M8 standby with system vpn", func(s *Script) {
			s.VPNs = []VPN{vpn("repl", model.LocalStatusStandby), notConf}
		}, []want{
			{"repl", "Standby", "<absent>", "true", "true", "true"},
			{"#config-sync", "Up", "<absent>", "true", "true", "false"},
		}, false},
		{"down with reason", func(s *Script) { s.VPNs = []VPN{down} }, []want{
			{"vpn-down", "Down", "Admin shut down", "false", "false", "true"},
		}, false},
		{"empty local-status", func(s *Script) { s.VPNs = []VPN{empty} }, []want{
			{"empty-status", "", "<absent>", "true", "true", "true"},
		}, false},
		{"padded status", func(s *Script) { s.VPNs = []VPN{padded} }, []want{
			{"padded", "  up\n", "<absent>", "true", "true", "true"},
		}, false},
		{"duplicate entry keeps both, first one first", func(s *Script) {
			second := vpn("dup", model.LocalStatusStandby)
			s.VPNs = []VPN{vpn("dup", model.LocalStatusUp), second}
		}, []want{
			{"dup", "Up", "<absent>", "true", "true", "true"},
			{"dup", "Standby", "<absent>", "true", "true", "true"},
		}, false},
		{"malformed entries", func(s *Script) { s.VPNs = []VPN{noName, noStatus} }, []want{
			{"<absent>", "Up", "<absent>", "true", "true", "true"},
			{"no-status", "<absent>", "<absent>", "true", "true", "true"},
		}, false},
		{"element with no entries", func(s *Script) { s.VPNs = nil }, nil, false},
		{"no message-vpn element", func(s *Script) {
			s.VPNs = []VPN{vpn("a", model.LocalStatusUp)}
			s.OmitVPNElement = true
		}, nil, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rg := newRig(t, tc.set)
			st, body := rg.post(testP2a)
			if st != 200 {
				t.Fatalf("status %d", st)
			}
			rp := parse(t, body)
			if rp.Result == nil || rp.Result.Code != "ok" {
				t.Fatalf("execute-result: %+v", rp.Result)
			}
			if tc.noElement {
				if rp.VPNs != nil {
					t.Fatalf("message-vpn element present:\n%s", body)
				}
				return
			}
			if rp.VPNs == nil {
				t.Fatalf("message-vpn element missing:\n%s", body)
			}
			if rp.Cookie != nil {
				t.Errorf("unexpected more-cookie")
			}
			if len(rp.VPNs.Entries) != len(tc.want) {
				t.Fatalf("%d entries, want %d", len(rp.VPNs.Entries), len(tc.want))
			}
			for i, e := range rp.VPNs.Entries {
				w := tc.want[i]
				got := want{str(e.Name), str(e.Status), str(e.DownReason), e.Enabled, e.Operational, e.Configured}
				if got != w {
					t.Errorf("entry %d = %+v, want %+v", i, got, w)
				}
			}
		})
	}
}

func TestNotFoundPathsAreCounted(t *testing.T) {
	rg := newRig(t, nil)
	paths := []struct{ method, path string }{
		{"GET", "/health-check/readiness"},
		{"GET", "/health-check/direct-active"},
		{"GET", "/health-check/guaranteed-active"},
		{"GET", "/SEMP/v2/monitor/msgVpns"},
		{"POST", "/SEMP/v2/monitor/about/api"},
		{"POST", "/SEMP/"},
		{"POST", "/"},
	}
	for _, p := range paths {
		if st, _, _ := rg.do(p.method, p.path, testP1); st != http.StatusNotFound {
			t.Errorf("%s %s = %d, want 404", p.method, p.path, st)
		}
	}
	c := rg.node.Counts()
	if c.NotFound != len(paths) || c.Total != len(paths) || c.Redundancy != 0 || c.MessageVPN != 0 {
		t.Errorf("counts = %+v", c)
	}
	reqs := rg.node.Requests()
	if len(reqs) != len(paths) || reqs[0].Path != "/health-check/readiness" || reqs[3].Method != "GET" {
		t.Errorf("request log = %+v", reqs)
	}
}

func TestCountersAndLog(t *testing.T) {
	rg := newRig(t, nil)
	rg.post(testP1)
	rg.post(testP1)
	rg.post(testP2a)
	// The bodies are matched byte for byte: surrounding whitespace is not P1.
	rg.post("\n" + testP1 + "\n")
	st, body := rg.post(`<rpc><show><version/></show></rpc>`)
	if st != 200 || !strings.Contains(body, `code="fail"`) || !strings.Contains(body, `reason="unsupported request"`) {
		t.Errorf("other body: %d %s", st, body)
	}
	if st, _, _ := rg.do("GET", "/SEMP", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("GET /SEMP = %d", st)
	}
	c := rg.node.Counts()
	if c.Connections != 6 {
		t.Errorf("Connections = %d, want 6", c.Connections)
	}
	c.Connections = 0
	want := Counts{Total: 6, Redundancy: 2, MessageVPN: 1, Other: 3}
	if c != want {
		t.Errorf("counts = %+v, want %+v", c, want)
	}
	reqs := rg.node.Requests()
	if len(reqs) != 6 || reqs[2].Kind != model.ProbeMessageVPN || reqs[2].Body != testP2a || reqs[4].Kind != "" {
		t.Errorf("log = %+v", reqs)
	}
	rg.node.Reset()
	if c := rg.node.Counts(); c != (Counts{}) || len(rg.node.Requests()) != 0 {
		t.Errorf("after Reset: %+v", c)
	}
}

func TestBodyTooLarge(t *testing.T) {
	rg := newRig(t, nil)
	st, _ := rg.post(strings.Repeat("x", maxBody+1))
	if st != http.StatusRequestEntityTooLarge {
		t.Errorf("status %d, want 413", st)
	}
	if c := rg.node.Counts(); c.Other != 1 {
		t.Errorf("counts = %+v", c)
	}
}

func TestRequestLogIsBounded(t *testing.T) {
	n := New(testkit.NewFakeClock(time.Time{}), nil)
	for i := 0; i < maxLogged+10; i++ {
		req := httptest.NewRequest("GET", "/health-check/readiness", nil)
		n.ServeHTTP(httptest.NewRecorder(), req)
	}
	if got := len(n.Requests()); got != maxLogged {
		t.Errorf("log length %d, want %d", got, maxLogged)
	}
	if c := n.Counts(); c.NotFound != maxLogged+10 {
		t.Errorf("counter %d", c.NotFound)
	}
}

func TestAuth(t *testing.T) {
	rg := newRig(t, func(s *Script) {
		s.Auth = Auth{Required: true, Username: "admin-ro", Password: "pw-one-example"}
	})
	post := func(creds ...string) int {
		st, _, _ := rg.do("POST", "/SEMP", testP1, creds...)
		return st
	}
	if st := post(); st != 401 {
		t.Errorf("no credentials: %d", st)
	}
	_, h, _ := rg.do("POST", "/SEMP", testP1)
	if h.Get("WWW-Authenticate") == "" {
		t.Error("no WWW-Authenticate header")
	}
	if st := post("admin-ro", "wrong"); st != 401 {
		t.Errorf("wrong password: %d", st)
	}
	if st := post("other", "pw-one-example"); st != 401 {
		t.Errorf("wrong user: %d", st)
	}
	if st := post("admin-ro", "pw-one-example"); st != 200 {
		t.Errorf("right credentials: %d", st)
	}
	// The credential file changed: the old one is rejected, the new accepted.
	rg.node.Update(func(s *Script) { s.Auth.Password = "pw-two-example" })
	if st := post("admin-ro", "pw-one-example"); st != 401 {
		t.Errorf("old credential after change: %d", st)
	}
	if st := post("admin-ro", "pw-two-example"); st != 200 {
		t.Errorf("new credential: %d", st)
	}
	// Auth off accepts anything.
	rg.node.Update(func(s *Script) { s.Auth.Required = false })
	if st := post(); st != 200 {
		t.Errorf("auth off: %d", st)
	}
	c := rg.node.Counts()
	if c.Unauthorized != 5 || c.Redundancy != 8 {
		t.Errorf("counts = %+v", c)
	}
}

func TestFailures(t *testing.T) {
	tests := []struct {
		name       string
		f          Failure
		body       string
		wantStatus int
		check      func(t *testing.T, h http.Header, body string)
	}{
		{"fixed 500", Failure{HTTPStatus: 500}, testP1, 500, nil},
		{"fixed 403", Failure{HTTPStatus: 403}, testP2a, 403, nil},
		{"3xx with Location", Failure{HTTPStatus: 301, Location: "https://elsewhere.example.internal/x"}, testP1, 301,
			func(t *testing.T, h http.Header, _ string) {
				if h.Get("Location") != "https://elsewhere.example.internal/x" {
					t.Errorf("Location = %q", h.Get("Location"))
				}
			}},
		{"Location alone is a 302", Failure{Location: "/elsewhere"}, testP1, 302, nil},
		{"execute fail with reason", Failure{ExecuteCode: "fail", Reason: `bad "thing" <x>`}, testP1, 200,
			func(t *testing.T, _ http.Header, body string) {
				rp := parse(t, body)
				if rp.Result == nil || rp.Result.Code != "fail" || rp.Result.Reason != `bad "thing" <x>` || rp.Redundancy != nil {
					t.Errorf("reply: %+v", rp.Result)
				}
			}},
		{"execute code without reason", Failure{ExecuteCode: "denied"}, testP2a, 200,
			func(t *testing.T, _ http.Header, body string) {
				if rp := parse(t, body); rp.Result == nil || rp.Result.Code != "denied" || rp.Result.Reason != "" {
					t.Errorf("reply: %+v", rp.Result)
				}
			}},
		{"malformed document", Failure{Malformed: true}, testP1, 200,
			func(t *testing.T, _ http.Header, body string) {
				if canonical(body) != "" {
					t.Errorf("reply is well formed: %s", body)
				}
			}},
		{"no execute-result, P1", Failure{NoExecuteResult: true}, testP1, 200,
			func(t *testing.T, _ http.Header, body string) {
				if rp := parse(t, body); rp.Result != nil || rp.Redundancy == nil {
					t.Errorf("reply: %s", body)
				}
			}},
		{"no execute-result, P2a", Failure{NoExecuteResult: true}, testP2a, 200,
			func(t *testing.T, _ http.Header, body string) {
				if rp := parse(t, body); rp.Result != nil || rp.VPNs == nil {
					t.Errorf("reply: %s", body)
				}
			}},
		{"oversize reply", Failure{OversizeBytes: 5 << 20}, testP1, 200,
			func(t *testing.T, _ http.Header, body string) {
				if len(body) <= 4<<20 {
					t.Errorf("reply is %d bytes", len(body))
				}
				if rp := parse(t, body); rp.Result == nil || rp.Result.Code != "ok" {
					t.Error("padded reply no longer parses")
				}
			}},
		{"failure of another kind does not apply", Failure{Kind: model.ProbeMessageVPN, HTTPStatus: 500}, testP1, 200, nil},
		{"failure of this kind applies", Failure{Kind: model.ProbeRedundancy, HTTPStatus: 500}, testP1, 500, nil},
		{"FromPage never touches the first request", Failure{FromPage: 1, HTTPStatus: 500}, testP2a, 200, nil},
		{"FromPage never touches P1", Failure{FromPage: 1, HTTPStatus: 500}, testP1, 200, nil},
		{"kind-less failure reaches other bodies", Failure{HTTPStatus: 502}, `<rpc><x/></rpc>`, 502, nil},
		{"kinded failure spares other bodies", Failure{Kind: model.ProbeRedundancy, HTTPStatus: 502}, `<rpc><x/></rpc>`, 200, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rg := newRig(t, func(s *Script) { s.Failure = tc.f; s.VPNs = []VPN{vpn("a", model.LocalStatusUp)} })
			st, h, body := rg.do("POST", "/SEMP", tc.body)
			if st != tc.wantStatus {
				t.Fatalf("status %d, want %d", st, tc.wantStatus)
			}
			if tc.check != nil {
				tc.check(t, h, body)
			}
		})
	}
}

// waitPending waits until the fake clock has exactly n armed timers, so a
// test advances the clock only after the handler is waiting on it (or, with
// zero, after it stopped waiting). It yields instead of sleeping.
func waitPending(t *testing.T, c *testkit.FakeClock, n int) {
	t.Helper()
	deadline := time.Now().Add(testkit.Wait)
	for c.Pending() != n {
		if time.Now().After(deadline) {
			t.Fatalf("clock has %d timers, want %d", c.Pending(), n)
		}
		runtime.Gosched()
	}
}

type result struct {
	status int
	body   string
	err    error
}

// async sends a P1 request in the background.
func (r *rig) async(body string) <-chan result {
	ch := make(chan result, 1)
	go func() {
		resp, err := r.client.Post(r.url+"/SEMP", "text/xml", strings.NewReader(body))
		if err != nil {
			ch <- result{err: err}
			return
		}
		defer func() { _ = resp.Body.Close() }()
		b, err := io.ReadAll(resp.Body)
		ch <- result{status: resp.StatusCode, body: string(b), err: err}
	}()
	return ch
}

func TestAnswerDelay(t *testing.T) {
	for _, d := range []time.Duration{2500 * time.Millisecond, 4 * time.Second} {
		t.Run(d.String(), func(t *testing.T) {
			rg := newRig(t, func(s *Script) { s.Failure = Failure{Delay: d} })
			ch := rg.async(testP1)
			waitPending(t, rg.clock, 1)
			rg.clock.Advance(d - time.Millisecond)
			select {
			case r := <-ch:
				t.Fatalf("answered before the delay: %+v", r)
			default:
			}
			rg.clock.Advance(time.Millisecond)
			select {
			case r := <-ch:
				if r.err != nil || r.status != 200 || parse(t, r.body).Result.Code != "ok" {
					t.Errorf("reply after the delay: %+v", r)
				}
			case <-time.After(testkit.Wait):
				t.Fatal("no answer after the delay")
			}
		})
	}
}

func TestDelayIsClamped(t *testing.T) {
	rg := newRig(t, func(s *Script) { s.Failure = Failure{Delay: 24 * time.Hour} })
	ch := rg.async(testP1)
	waitPending(t, rg.clock, 1)
	rg.clock.Advance(MaxWait)
	if r := <-ch; r.err != nil || r.status != 200 {
		t.Errorf("reply: %+v", r)
	}
}

func TestHang(t *testing.T) {
	rg := newRig(t, func(s *Script) { s.Failure = Failure{Hang: true, HangFor: 10 * time.Second} })
	ch := rg.async(testP1)
	waitPending(t, rg.clock, 1)
	rg.clock.Advance(9 * time.Second)
	select {
	case r := <-ch:
		t.Fatalf("answered while hanging: %+v", r)
	default:
	}
	rg.clock.Advance(time.Second)
	if r := <-ch; r.err == nil {
		t.Errorf("a hung request ended with an answer: %+v", r)
	}
	if c := rg.node.Counts(); c.Redundancy != 1 {
		t.Errorf("counts = %+v", c)
	}
}

func TestHangEndsWhenTheClientGivesUp(t *testing.T) {
	rg := newRig(t, func(s *Script) { s.Failure = Failure{Hang: true} })
	rg.client.Timeout = 50 * time.Millisecond
	if _, err := rg.client.Post(rg.url+"/SEMP", "text/xml", strings.NewReader(testP1)); err == nil {
		t.Fatal("a hung request was answered")
	}
	// The handler's timer is stopped when the client's connection closes.
	waitPending(t, rg.clock, 0)
}

func TestDelayEndsWhenTheClientGivesUp(t *testing.T) {
	rg := newRig(t, func(s *Script) { s.Failure = Failure{Delay: time.Hour} })
	rg.client.Timeout = 50 * time.Millisecond
	if _, err := rg.client.Post(rg.url+"/SEMP", "text/xml", strings.NewReader(testP1)); err == nil {
		t.Fatal("a delayed request was answered")
	}
	waitPending(t, rg.clock, 0)
}

func TestCloseWakesHang(t *testing.T) {
	rg := newRig(t, func(s *Script) { s.Failure = Failure{Hang: true} })
	ch := rg.async(testP1)
	waitPending(t, rg.clock, 1)
	if err := rg.node.Close(); err != nil {
		t.Fatal(err)
	}
	if r := <-ch; r.err == nil {
		t.Errorf("answered: %+v", r)
	}
	if err := rg.node.Close(); err != nil {
		t.Errorf("second Close: %v", err)
	}
}

func TestCloseBeforeStart(t *testing.T) {
	n := New(testkit.NewFakeClock(time.Time{}), nil)
	if err := n.Close(); err != nil {
		t.Error(err)
	}
}

// A ResponseWriter that cannot be hijacked: the hang just ends.
func TestHangWithoutHijack(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	n := New(clock, nil)
	n.Update(func(s *Script) { s.Auth.Required = false; s.Failure = Failure{Hang: true, HangFor: time.Second} })
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/SEMP", strings.NewReader(testP1))
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); n.ServeHTTP(rec, req) }()
	waitPending(t, clock, 1)
	clock.Advance(time.Second)
	wg.Wait()
	if rec.Body.Len() != 0 {
		t.Errorf("a hang wrote %q", rec.Body.String())
	}
}

func TestScriptCopyAndUpdate(t *testing.T) {
	n := New(testkit.NewFakeClock(time.Time{}), nil)
	n.Update(func(s *Script) { s.VPNs = append(s.VPNs, vpn("a", model.LocalStatusUp)) })
	got := n.Script()
	got.VPNs[0].Name = "changed"
	if n.Script().VPNs[0].Name != "a" {
		t.Error("Script returned the live slice")
	}
}

func TestCredentialAlwaysComparesBoth(t *testing.T) {
	req := httptest.NewRequest("POST", "/SEMP", nil)
	if credentialOK(req, Auth{Username: "u", Password: "p"}) {
		t.Error("accepted a request without credentials")
	}
}
