package main

import (
	"encoding/base64"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/probe"
	"github.com/hafio/solace-proxy/internal/secret"
	"github.com/hafio/solace-proxy/internal/testkit"
)

const (
	wantP1  = `<rpc><show><redundancy/></show></rpc>`
	wantP2a = `<rpc><show><message-vpn><vpn-name>*</vpn-name></message-vpn></show></rpc>`
)

func TestCaptureTwoRequestsPerNode(t *testing.T) {
	h := newHarness(t, 2)
	h.env.clock = testkit.NewFakeClock(time.Time{})
	h.nodes[0].Update(func(s *fakebroker.Script) {
		s.VPNs = []fakebroker.VPN{fakebroker.NewVPN("default", model.LocalStatusUp)}
	})
	if code := h.capture("steady"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	for i, n := range h.nodes {
		c := n.Counts()
		if c.Total != 2 || c.Redundancy != 1 || c.MessageVPN != 1 || c.Pages != 0 || c.Other != 0 {
			t.Errorf("node %d counts = %+v, want exactly P1 and P2a", i, c)
		}
		reqs := n.Requests()
		if reqs[0].Body != wantP1 || reqs[1].Body != wantP2a {
			t.Errorf("node %d bodies = %q, %q", i, reqs[0].Body, reqs[1].Body)
		}
		for _, r := range reqs {
			if r.Method != http.MethodPost || r.Path != "/SEMP" || r.Proto != "HTTP/1.1" || !r.AuthOK {
				t.Errorf("request = %+v", r)
			}
			for _, v := range h.cfg.VPNs {
				if strings.Contains(r.Body, v.Name) || strings.Contains(r.Path, v.Name) {
					t.Errorf("a request holds the VPN name %q: %+v", v.Name, r)
				}
			}
		}
	}
	dir := h.labDir("steady")
	p1 := exchanges(t, dir, "a1", "p1")
	p2a := exchanges(t, dir, "a1", "p2a")
	if len(p1) != 1 || len(p2a) != 1 {
		t.Fatalf("exchanges: p1 %d, p2a %d", len(p1), len(p2a))
	}
	want := exchange{Time: "2026-01-01T00:00:00.000Z", Run: 1, Node: "a1", Kind: "p1", RequestLine: "POST /SEMP HTTP/1.1", RequestBody: wantP1, Status: 200}
	got := p1[0]
	if got.Time != want.Time || got.Run != want.Run || got.Node != want.Node || got.Kind != want.Kind ||
		got.RequestLine != want.RequestLine || got.RequestBody != want.RequestBody || got.Status != want.Status ||
		got.Error != "" || !strings.Contains(got.Body, "<redundancy>") || got.Headers["Content-Type"] == "" {
		t.Errorf("p1 exchange = %+v", got)
	}
	if p2a[0].Page != 1 || p2a[0].RequestBody != wantP2a {
		t.Errorf("p2a exchange = %+v", p2a[0])
	}
	if _, err := os.Stat(filepath.Join(dir, "20260101T000000.000Z_r1_a1_p1.json")); err != nil {
		t.Errorf("file name: %v", err)
	}
	m := readManifest(t, dir)
	if m.Tool != "labcapture" || m.Mode != "capture" || m.Label != "steady" || m.Runs != 1 || len(m.Files) != 4 || len(m.Stops) != 0 || len(m.Nodes) != 2 {
		t.Errorf("manifest = %+v", m)
	}
	if got := m.VPNsSeen["a1"]; len(got) != 1 || got[0] != "default" {
		t.Errorf("vpns_seen = %v, want [default] for a1 only", m.VPNsSeen)
	}
	if _, ok := m.VPNsSeen["a2"]; ok {
		t.Errorf("vpns_seen holds a2: %v", m.VPNsSeen)
	}
	if !strings.Contains(h.stdout.String(), "lists the configured VPNs: default") {
		t.Errorf("no summary in %q", h.stdout.String())
	}
}

func TestCapturePagingFollowsCookies(t *testing.T) {
	h := newHarness(t, 1)
	h.nodes[0].Update(func(s *fakebroker.Script) {
		for _, n := range []string{"v1", "v2", "v3", "v4", "v5"} {
			s.VPNs = append(s.VPNs, fakebroker.NewVPN(n, model.LocalStatusUp))
		}
		s.Paging = fakebroker.Paging{PageSize: 2}
	})
	if code := h.capture("paging-chain"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	c := h.nodes[0].Counts()
	if c.Redundancy != 1 || c.MessageVPN != 1 || c.Pages != 2 {
		t.Fatalf("counts = %+v, want P1, the first page and two more", c)
	}
	pages := exchanges(t, h.labDir("paging-chain"), "a1", "p2a")
	if len(pages) != 3 {
		t.Fatalf("%d stored pages, want 3", len(pages))
	}
	reqs := h.nodes[0].Requests()
	next := reqs[2]
	if next.Kind != model.ProbeMessageVPN || next.Page != 1 || !strings.HasPrefix(next.Body, "<rpc") {
		t.Errorf("next-page request = %+v", next)
	}
	again, err := probe.CheckMoreCookie(next.Body)
	if err != nil || again != next.Body {
		t.Errorf("the next-page body is not its own re-encoding: %q, %v", next.Body, err)
	}
	if pages[1].RequestBody != next.Body {
		t.Errorf("stored request body %q differs from the one sent %q", pages[1].RequestBody, next.Body)
	}
	m := readManifest(t, h.labDir("paging-chain"))
	if len(m.Stops) != 0 {
		t.Errorf("stops = %+v", m.Stops)
	}
}

func TestCaptureBadCookiesStopTheNode(t *testing.T) {
	shapes := []struct {
		shape  fakebroker.CookieShape
		reason string
	}{
		{fakebroker.CookieWrongShowChild, "instead of a plain message-vpn"},
		{fakebroker.CookieSecondCommand, "second element"},
		{fakebroker.CookieForeignElement, "not in the allow-list"},
		{fakebroker.CookieOversize, "over 64 KiB"},
		{fakebroker.CookieLongText, "over 64 bytes"},
		{fakebroker.CookieWrongRoot, "not rpc"},
	}
	for _, tc := range shapes {
		t.Run(string(tc.shape), func(t *testing.T) {
			h := newHarness(t, 2)
			h.nodes[0].Update(func(s *fakebroker.Script) {
				s.VPNs = []fakebroker.VPN{fakebroker.NewVPN("v1", model.LocalStatusUp), fakebroker.NewVPN("v2", model.LocalStatusUp)}
				s.Paging = fakebroker.Paging{PageSize: 1, BadCookie: tc.shape}
			})
			if code := h.capture("cookie"); code != 0 {
				t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
			}
			if c := h.nodes[0].Counts(); c.Pages != 0 {
				t.Errorf("a page was requested after a refused cookie: %+v", c)
			}
			m := readManifest(t, h.labDir("cookie"))
			if len(m.Stops) != 1 || m.Stops[0].Node != "a1" || m.Stops[0].Page != 1 || !strings.Contains(m.Stops[0].Reason, tc.reason) {
				t.Errorf("stops = %+v, want one for a1 page 1 holding %q", m.Stops, tc.reason)
			}
			// The other node was captured in full.
			if c := h.nodes[1].Counts(); c.Redundancy != 1 || c.MessageVPN != 1 {
				t.Errorf("node a2 counts = %+v", c)
			}
		})
	}
}

func TestCaptureRepeatedCookieStops(t *testing.T) {
	h := newHarness(t, 1)
	h.nodes[0].Update(func(s *fakebroker.Script) {
		s.VPNs = []fakebroker.VPN{fakebroker.NewVPN("v1", model.LocalStatusUp), fakebroker.NewVPN("v2", model.LocalStatusUp), fakebroker.NewVPN("v3", model.LocalStatusUp)}
		s.Paging = fakebroker.Paging{PageSize: 1, RepeatCookie: true}
	})
	if code := h.capture("repeat-cookie"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	m := readManifest(t, h.labDir("repeat-cookie"))
	if len(m.Stops) != 1 || m.Stops[0].Page != 2 || !strings.Contains(m.Stops[0].Reason, "repeats") {
		t.Errorf("stops = %+v", m.Stops)
	}
}

func TestCaptureMoreThan100PagesStops(t *testing.T) {
	h := newHarness(t, 1)
	h.nodes[0].Update(func(s *fakebroker.Script) { s.Paging = fakebroker.Paging{PageSize: 1, Pages: 150} })
	if code := h.capture("long-chain"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	if c := h.nodes[0].Counts(); c.MessageVPN+c.Pages != probe.MaxPages {
		t.Errorf("P2a requests = %d, want %d", c.MessageVPN+c.Pages, probe.MaxPages)
	}
	m := readManifest(t, h.labDir("long-chain"))
	if len(m.Stops) != 1 || m.Stops[0].Page != probe.MaxPages || !strings.Contains(m.Stops[0].Reason, "more than 100 pages") {
		t.Errorf("stops = %+v", m.Stops)
	}
	if got := len(exchanges(t, h.labDir("long-chain"), "a1", "p2a")); got != probe.MaxPages {
		t.Errorf("%d stored pages, want %d", got, probe.MaxPages)
	}
}

// recordingServer answers every request with a reply body, logging the
// request lines and bodies it saw.
type recordingServer struct {
	*httptest.Server
	mu     sync.Mutex
	lines  []string
	bodies []string
}

func newRecordingServer(t *testing.T, reply func(w http.ResponseWriter, r *http.Request, body string)) *recordingServer {
	t.Helper()
	rs := &recordingServer{}
	rs.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		rs.mu.Lock()
		rs.lines = append(rs.lines, r.Method+" "+r.URL.RequestURI()+" "+r.Proto)
		rs.bodies = append(rs.bodies, string(data))
		rs.mu.Unlock()
		reply(w, r, string(data))
	}))
	t.Cleanup(rs.Close)
	return rs
}

func okReply(w http.ResponseWriter, _ *http.Request, _ string) {
	_, _ = io.WriteString(w, `<rpc-reply><execute-result code="ok"/></rpc-reply>`)
}

// pointAt makes the only node of the harness the recording server.
func (h *harness) pointAt(rs *httptest.Server) {
	host, port := splitAddr(h.t, strings.TrimPrefix(rs.URL, "http://"))
	h.cfg.Nodes = []nodeConf{{Name: "a1", Host: host, SempPort: port, SempScheme: "http"}}
	h.writeConfig()
}

func TestCaptureCountForm(t *testing.T) {
	h := newHarness(t, 1)
	rs := newRecordingServer(t, okReply)
	h.pointAt(rs.Server)
	if code := h.capture("paging", "-count", "2"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	wantCount := `<rpc><show><message-vpn><vpn-name>*</vpn-name><count></count><num-elements>2</num-elements></message-vpn></show></rpc>`
	if len(rs.bodies) != 2 || rs.bodies[0] != wantP1 || rs.bodies[1] != wantCount {
		t.Fatalf("bodies = %q", rs.bodies)
	}
	if rs.lines[0] != "POST /SEMP HTTP/1.1" || rs.lines[1] != "POST /SEMP HTTP/1.1" {
		t.Errorf("request lines = %q", rs.lines)
	}
	if got := exchanges(t, h.labDir("paging"), "a1", "p2a-count"); len(got) != 1 || got[0].RequestBody != wantCount {
		t.Errorf("stored p2a-count = %+v", got)
	}
	if m := readManifest(t, h.labDir("paging")); m.Count != 2 {
		t.Errorf("manifest count = %d", m.Count)
	}
}

func TestCaptureCountRefusedBeforeAnyRequest(t *testing.T) {
	for _, bad := range []string{"0", "101", "x", "1;2", "-1", "01"} {
		t.Run("count "+bad, func(t *testing.T) {
			h := newHarness(t, 1)
			rs := newRecordingServer(t, okReply)
			h.pointAt(rs.Server)
			code := h.capture("paging", "-count", bad)
			if code != 2 || !strings.Contains(h.stderr.String(), "-count") {
				t.Errorf("exit %d, stderr %q", code, h.stderr.String())
			}
			if len(rs.bodies) != 0 {
				t.Errorf("%d request(s) made after a refused -count: %q", len(rs.bodies), rs.bodies)
			}
			if _, err := os.Stat(h.labDir("paging")); err == nil {
				t.Error("an output directory was made for a refused run")
			}
		})
	}
}

func TestCaptureNoVPNNameInAnyRequest(t *testing.T) {
	h := newHarness(t, 1)
	rs := newRecordingServer(t, okReply)
	h.pointAt(rs.Server)
	if code := h.capture("names", "-count", "5"); code != 0 {
		t.Fatalf("exit %d", code)
	}
	for i, line := range rs.lines {
		for _, v := range h.cfg.VPNs {
			if strings.Contains(line, v.Name) || strings.Contains(rs.bodies[i], v.Name) {
				t.Errorf("request %d holds the VPN name %q: %q %q", i, v.Name, line, rs.bodies[i])
			}
		}
	}
}

func TestCaptureMasksCredentials(t *testing.T) {
	h := newHarness(t, 1)
	h.write("planted-user", "planted-user-example")
	pass := h.write("planted-pass", "planted-secret-example")
	h.cfg.Semp.UserFile = filepath.Join(h.dir, "planted-user")
	h.cfg.Semp.PasswordFile = pass
	rs := newRecordingServer(t, func(w http.ResponseWriter, r *http.Request, _ string) {
		// A broker or a proxy that echoes the request header back.
		// A long header: the cut to 256 bytes must not leave the head of the token.
		w.Header().Set("Server", strings.Repeat("x", 230)+" "+r.Header.Get("Authorization"))
		_, _ = io.WriteString(w, `<rpc-reply>`+r.Header.Get("Authorization")+` planted-secret-example</rpc-reply>`)
	})
	h.pointAt(rs.Server)
	if code := h.capture("masked"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	all := allOutput(t, h.labDir("masked")) + h.stdout.String() + h.stderr.String()
	token := base64.StdEncoding.EncodeToString([]byte("planted-user-example:planted-secret-example"))
	for _, secretText := range []string{"planted-secret-example", token, token[:12]} {
		if strings.Contains(all, secretText) {
			t.Errorf("the output holds %q", secretText)
		}
	}
	if !strings.Contains(all, maskText) {
		t.Errorf("nothing was masked: %s", all)
	}
}

func TestCaptureNodeFailures(t *testing.T) {
	h := newHarness(t, 3)
	h.nodes[0].Update(func(s *fakebroker.Script) { s.Auth.Password = "another-password-example" })
	_ = h.nodes[1].Close()
	if code := h.capture("failures"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	dir := h.labDir("failures")
	if got := exchanges(t, dir, "a1", "p1"); len(got) != 1 || got[0].Status != 401 || got[0].Error != "" {
		t.Errorf("a1 p1 = %+v", got)
	}
	if got := exchanges(t, dir, "a1", "p2a"); len(got) != 1 || got[0].Status != 401 {
		t.Errorf("a1 p2a = %+v, want one refused page and no paging", got)
	}
	got := exchanges(t, dir, "a2", "p1")
	if len(got) != 1 || got[0].Status != 0 || !strings.Contains(got[0].Error, "request to node a2 failed") {
		t.Errorf("a2 p1 = %+v", got)
	}
	if got := exchanges(t, dir, "a3", "p1"); len(got) != 1 || got[0].Status != 200 {
		t.Errorf("a3 p1 = %+v", got)
	}
}

func TestCaptureReplyProblems(t *testing.T) {
	tests := []struct {
		name    string
		reply   func(w http.ResponseWriter, r *http.Request, body string)
		stop    string
		wantErr string
	}{
		{"not xml", func(w http.ResponseWriter, r *http.Request, body string) {
			if body == wantP1 {
				okReply(w, r, body)
				return
			}
			_, _ = io.WriteString(w, "this is not xml <<<")
		}, "not well-formed XML", ""},
		{"truncated", func(w http.ResponseWriter, _ *http.Request, _ string) {
			w.Header().Set("Content-Length", "1000")
			_, _ = io.WriteString(w, "short")
		}, "", "reading the reply of node a1 failed"},
		{"oversize", func(w http.ResponseWriter, _ *http.Request, _ string) {
			_, _ = io.WriteString(w, strings.Repeat("x", maxReplyBytes+10))
		}, "", "is over 4 MiB"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, 1)
			h.pointAt(newRecordingServer(t, tc.reply).Server)
			if code := h.capture("problems"); code != 0 {
				t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
			}
			m := readManifest(t, h.labDir("problems"))
			if tc.stop != "" && (len(m.Stops) != 1 || !strings.Contains(m.Stops[0].Reason, tc.stop)) {
				t.Errorf("stops = %+v, want %q", m.Stops, tc.stop)
			}
			if tc.wantErr != "" {
				found := false
				for _, f := range m.Files {
					found = found || strings.Contains(f.Error, tc.wantErr)
				}
				if !found {
					t.Errorf("no stored exchange has the error %q: %+v", tc.wantErr, m.Files)
				}
			}
		})
	}
}

func TestCaptureRepeats(t *testing.T) {
	h := newHarness(t, 1)
	if code := h.capture("repeat", "-every", "50ms", "-for", "500ms"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	// Runs 1 to 11 start at 0, 50, ... 500 ms; a loaded runner may drop some.
	m := readManifest(t, h.labDir("repeat"))
	made := m.NodeRuns["a1"]
	if len(made) < 2 || made[0] != 1 || m.Runs != made[len(made)-1] || m.Runs > 11 || m.Every != "50ms" || m.For != "500ms" || len(m.Files) != 2*len(made) {
		t.Errorf("manifest = %+v", m)
	}
	if c := h.nodes[0].Counts(); c.Redundancy != len(made) || c.MessageVPN != len(made) {
		t.Errorf("counts = %+v, want %d runs of two requests", c, len(made))
	}
}

// slowNode makes a second node of the harness: an HTTP server whose handler
// holds every request until the test ends.
func (h *harness) slowNode() {
	h.t.Helper()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	h.t.Cleanup(srv.Close)
	h.t.Cleanup(func() { close(release) })
	host, port := splitAddr(h.t, strings.TrimPrefix(srv.URL, "http://"))
	h.cfg.Nodes = append(h.cfg.Nodes, nodeConf{Name: "a2", Host: host, SempPort: port, SempScheme: "http"})
	h.writeConfig()
}

func TestCaptureSlowNodeDelaysOnlyItself(t *testing.T) {
	h := newHarness(t, 1)
	h.slowNode()
	h.env.requestWait = time.Second
	start := time.Now()
	if code := h.capture("slow", "-every", "50ms", "-for", "500ms"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("the capture took %v, want about -for plus one request wait", took)
	}
	dir := h.labDir("slow")
	if got := len(exchanges(t, dir, "a1", "p1")); got < 8 {
		t.Errorf("a1 made %d runs, want at least 8 of 11 (the slow node must not hold it)", got)
	}
	slow := exchanges(t, dir, "a2", "p1")
	if len(slow) != 1 || slow[0].Error == "" {
		t.Errorf("a2 p1 = %+v, want one exchange with an error", slow)
	}
	m := readManifest(t, dir)
	if got := m.NodeRuns["a2"]; len(got) != 1 || got[0] != 1 {
		t.Errorf("node_runs of a2 = %v, want [1]: the dropped ticks are the gap", got)
	}
	if fast := m.NodeRuns["a1"]; len(fast) < 8 || m.Runs != fast[len(fast)-1] {
		t.Errorf("node_runs of a1 = %v, runs = %d", fast, m.Runs)
	}
}

func TestCaptureStopsWhenCancelled(t *testing.T) {
	h := newHarness(t, 1)
	stop := goRun(h, "capture", "-config", h.cfgPath, "-label", "cancel", "-out", h.out, "-every", "10ms", "-for", "24h")
	deadline := time.Now().Add(testkit.Wait)
	for h.nodes[0].Counts().Redundancy < 2 {
		if time.Now().After(deadline) {
			t.Fatal("the capture never repeated")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if code := stop(); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	if m := readManifest(t, h.labDir("cancel")); m.Runs < 2 || m.Runs > int(24*time.Hour/(10*time.Millisecond)) {
		t.Errorf("runs = %d", m.Runs)
	}
}

func TestCaptureTLSNode(t *testing.T) {
	h := newHarness(t, 1)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { okReply(w, r, "") }))
	t.Cleanup(srv.Close)
	host, port := splitAddr(t, strings.TrimPrefix(srv.URL, "https://"))
	h.cfg.Nodes = []nodeConf{{Name: "a1", Host: host, SempPort: port, SempScheme: "https"}}
	ca := h.write("ca.pem", string(pemOf(srv)))
	h.cfg.Semp.CAFile = ca
	h.writeConfig()
	if code := h.capture("tls"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	if got := exchanges(t, h.labDir("tls"), "a1", "p1"); len(got) != 1 || got[0].Status != 200 || got[0].Error != "" {
		t.Errorf("p1 over TLS = %+v", got)
	}
	// Without the CA file the certificate is not trusted: the request fails
	// and the failure is stored, not fatal.
	h.cfg.Semp.CAFile = ""
	h.writeConfig()
	if code := h.capture("tls-untrusted"); code != 0 {
		t.Fatalf("exit %d", code)
	}
	got := exchanges(t, h.labDir("tls-untrusted"), "a1", "p1")
	if len(got) != 1 || got[0].Status != 0 || got[0].Error == "" {
		t.Errorf("p1 without the CA = %+v", got)
	}
}

func TestCaptureStartupFailures(t *testing.T) {
	t.Run("missing credential file", func(t *testing.T) {
		h := newHarness(t, 1)
		h.cfg.Semp.PasswordFile = filepath.Join(h.dir, "no-such-file")
		h.writeConfig()
		if code := h.capture("x"); code != 1 || !strings.Contains(h.stderr.String(), "password file") {
			t.Errorf("exit %d, stderr %q", code, h.stderr.String())
		}
		if c := h.nodes[0].Counts(); c.Total != 0 {
			t.Errorf("a request was made: %+v", c)
		}
	})
	t.Run("missing user file", func(t *testing.T) {
		h := newHarness(t, 1)
		h.cfg.Semp.UserFile = filepath.Join(h.dir, "no-such-file")
		h.writeConfig()
		if code := h.capture("x"); code != 1 || !strings.Contains(h.stderr.String(), "user file") {
			t.Errorf("exit %d, stderr %q", code, h.stderr.String())
		}
	})
	t.Run("bad CA file", func(t *testing.T) {
		h := newHarness(t, 1)
		h.cfg.Semp.CAFile = h.write("not-a-ca.pem", "not a certificate")
		h.writeConfig()
		if code := h.capture("x"); code != 1 || !strings.Contains(h.stderr.String(), "no PEM certificate") {
			t.Errorf("exit %d, stderr %q", code, h.stderr.String())
		}
	})
	t.Run("output directory cannot be made", func(t *testing.T) {
		h := newHarness(t, 1)
		h.out = h.write("a-file", "x")
		if code := h.capture("x"); code != 1 || !strings.Contains(h.stderr.String(), "create the output directory") {
			t.Errorf("exit %d, stderr %q", code, h.stderr.String())
		}
	})
}

func TestCaptureWriteErrors(t *testing.T) {
	t.Run("exchange file", func(t *testing.T) {
		h := newHarness(t, 1)
		h.env.clock = testkit.NewFakeClock(time.Time{})
		blocked := filepath.Join(h.labDir("blocked"), "20260101T000000.000Z_r1_a1_p1.json")
		if err := os.MkdirAll(blocked, 0o700); err != nil {
			t.Fatal(err)
		}
		if code := h.capture("blocked"); code != 1 || !strings.Contains(h.stderr.String(), "_p1.json") {
			t.Errorf("exit %d, stderr %q", code, h.stderr.String())
		}
		if c := h.nodes[0].Counts(); c.Redundancy != 1 || c.MessageVPN != 1 {
			t.Errorf("the other items were not captured: %+v", c)
		}
	})
	t.Run("manifest", func(t *testing.T) {
		h := newHarness(t, 1)
		h.env.clock = testkit.NewFakeClock(time.Time{})
		name := "20260101T000000.000Z_capture_manifest.json"
		if err := os.MkdirAll(filepath.Join(h.labDir("blocked"), name), 0o700); err != nil {
			t.Fatal(err)
		}
		if code := h.capture("blocked"); code != 1 || !strings.Contains(h.stderr.String(), "write "+name) {
			t.Errorf("exit %d, stderr %q", code, h.stderr.String())
		}
	})
}

func TestCaptureStoresNoCredentials(t *testing.T) {
	// The credential files hold the fake credentials; no stored file or
	// printed line may hold the password (internal/secret masks it too).
	h := newHarness(t, 2)
	if code := h.capture("secrets"); code != 0 {
		t.Fatalf("exit %d", code)
	}
	all := allOutput(t, h.labDir("secrets")) + h.stdout.String() + h.stderr.String()
	if strings.Contains(all, fakebroker.DefaultPassword) {
		t.Error("the password is in the output")
	}
	if strings.Contains(strings.ToLower(all), "authorization") {
		t.Error("a request header leaked into the output")
	}
}

func TestCaptureDoesNotFollowRedirects(t *testing.T) {
	var mu sync.Mutex
	var hits []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits = append(hits, r.URL.Path)
		mu.Unlock()
		http.Redirect(w, r, "/elsewhere", http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	h := newHarness(t, 1)
	h.pointAt(srv)
	if code := h.capture("redirect"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	for _, p := range hits {
		if p != "/SEMP" {
			t.Errorf("a redirect was followed to %q", p)
		}
	}
	if got := exchanges(t, h.labDir("redirect"), "a1", "p1"); len(got) != 1 || got[0].Status != http.StatusFound || got[0].Headers["Location"] == "" {
		t.Errorf("p1 = %+v", got)
	}
}

func TestDoPostRefusesAnUnbuildableURL(t *testing.T) {
	creds := credentials{user: secret.New("some-user"), pass: secret.New("some-secret-example")}
	resp, err := doPost(t.Context(), newHTTPClient(time.Second, nil), "http://bad host.test/SEMP", "text/plain", "x", creds)
	if err == nil || resp != nil {
		t.Fatalf("resp %v, err %v; want a refusal", resp, err)
	}
	if !strings.Contains(err.Error(), "cannot build the request") || strings.Contains(err.Error(), "some-secret-example") {
		t.Errorf("error = %v", err)
	}
}

func TestOneManifestPerRunOfAMode(t *testing.T) {
	h := newHarness(t, 1)
	h.nodes[0].Update(func(s *fakebroker.Script) {
		s.VPNs = []fakebroker.VPN{fakebroker.NewVPN("v1", model.LocalStatusUp), fakebroker.NewVPN("v2", model.LocalStatusUp)}
		s.Paging = fakebroker.Paging{PageSize: 1, BadCookie: fakebroker.CookieWrongRoot}
	})
	if code := h.capture("shared"); code != 0 {
		t.Fatalf("capture: exit %d, stderr %q", code, h.stderr.String())
	}
	l := testkit.Listen(t)
	serveConns(t, l, func(net.Conn) {})
	_, p := splitAddr(t, l.Addr().String())
	h.cfg.VPNs = []vpnConf{{Name: "default", Ports: []portConf{{Service: "smf", Port: p}}}}
	h.writeConfig()
	h.env.firstByteWait = 2 * time.Millisecond
	if code := h.run("tcp-probe", "-config", h.cfgPath, "-label", "shared", "-out", h.out); code != 0 {
		t.Fatalf("tcp-probe: exit %d, stderr %q", code, h.stderr.String())
	}
	dir := h.labDir("shared")
	if got := files(t, dir, "*_manifest.json"); len(got) != 2 {
		t.Fatalf("manifests = %v, want one per run of a mode", got)
	}
	var capM, tcpM manifest
	readJSON(t, files(t, dir, "*_capture_manifest.json")[0], &capM)
	readJSON(t, files(t, dir, "*_tcp-probe_manifest.json")[0], &tcpM)
	if capM.Mode != "capture" || len(capM.Stops) != 1 || capM.Stops[0].Node != "a1" {
		t.Errorf("capture manifest = %+v, want its stop kept", capM)
	}
	if tcpM.Mode != "tcp-probe" || len(tcpM.Stops) != 0 {
		t.Errorf("tcp-probe manifest = %+v", tcpM)
	}
}

// plantCredentials gives the harness SEMP credentials the tests can look for.
func plantCredentials(h *harness) {
	h.write("planted-user", "planted-user-example")
	h.cfg.Semp.UserFile = filepath.Join(h.dir, "planted-user")
	h.cfg.Semp.PasswordFile = h.write("planted-pass", "planted-secret-example")
}

func TestCaptureMasksTheNextPageBodyAndTheStopReason(t *testing.T) {
	cases := []struct {
		name   string
		cookie string // the content of the more-cookie of page 1
		stop   bool   // the cookie is refused
	}{
		{"leaf text", `<rpc><show><message-vpn><vpn-name>planted-secret-example</vpn-name></message-vpn></show></rpc>`, false},
		{"root name", `<planted-secret-example><show/></planted-secret-example>`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, 1)
			plantCredentials(h)
			rs := newRecordingServer(t, func(w http.ResponseWriter, _ *http.Request, body string) {
				if body == wantP2a {
					_, _ = io.WriteString(w, `<rpc-reply><more-cookie>`+tc.cookie+`</more-cookie></rpc-reply>`)
					return
				}
				okReply(w, nil, "")
			})
			h.pointAt(rs.Server)
			if code := h.capture("cookie-mask"); code != 0 {
				t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
			}
			all := allOutput(t, h.labDir("cookie-mask")) + h.stdout.String() + h.stderr.String()
			if strings.Contains(all, "planted-secret-example") {
				t.Errorf("the password is in the output: %s", all)
			}
			pages := exchanges(t, h.labDir("cookie-mask"), "a1", "p2a")
			switch {
			case tc.stop && (len(pages) != 1 || len(readManifest(t, h.labDir("cookie-mask")).Stops) != 1):
				t.Errorf("pages %d, want one stop and no page 2", len(pages))
			case !tc.stop && (len(pages) != 2 || !strings.Contains(pages[1].RequestBody, maskText) || pages[1].Masked == 0):
				t.Errorf("pages = %+v, want page 2 sent with the cookie and stored masked", pages)
			}
		})
	}
}

func TestCaptureCountsWhatTheMaskChanged(t *testing.T) {
	h := newHarness(t, 1)
	plantCredentials(h)
	twice := newRecordingServer(t, func(w http.ResponseWriter, _ *http.Request, _ string) {
		_, _ = io.WriteString(w, `<rpc-reply>planted-secret-example and planted-secret-example</rpc-reply>`)
	})
	h.pointAt(twice.Server)
	if code := h.capture("masked-twice"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	dir := h.labDir("masked-twice")
	got := exchanges(t, dir, "a1", "p1")
	if len(got) != 1 || got[0].Masked != 2 || strings.Contains(got[0].Body, "planted-secret-example") {
		t.Errorf("p1 = %+v, want 2 replacements and no password", got)
	}
	clean := newRecordingServer(t, okReply)
	h.pointAt(clean.Server)
	if code := h.capture("masked-none"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	dir = h.labDir("masked-none")
	if got := exchanges(t, dir, "a1", "p1"); len(got) != 1 || got[0].Masked != 0 {
		t.Errorf("p1 = %+v, want none masked", got)
	}
	if strings.Contains(allOutput(t, dir), `"masked"`) {
		t.Error("an exchange the mask did not change holds a masked field")
	}
}

// TestCaptureReusesTheSession: the requests of the runs use one connection and
// one SEMP session, and the cookie is in no stored file and no printed line.
func TestCaptureReusesTheSession(t *testing.T) {
	h := newHarness(t, 1)
	if code := h.capture("session", "-every", "50ms", "-for", "200ms"); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
	}
	c := h.nodes[0].Counts()
	if c.Total < 4 || c.Connections != 1 || c.Logins != 1 {
		t.Errorf("counts = %+v, want one connection and one login", c)
	}
	for i, r := range h.nodes[0].Requests() {
		if first := i == 0; r.HasAuth != first || r.SessionOK == first {
			t.Errorf("request %d = %+v", i, r)
		}
	}
	all := allOutput(t, h.labDir("session")) + h.stdout.String() + h.stderr.String()
	if strings.Contains(all, "fbsess") || strings.Contains(all, "fbproxy") {
		t.Error("a session cookie is in the output")
	}
}

// TestCaptureLogsInAgainWhenTheCookieIsRefused: a refused cookie costs a
// second request with Basic auth; the stored exchange is that one's.
func TestCaptureLogsInAgainWhenTheCookieIsRefused(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		h := newHarness(t, 1)
		h.nodes[0].Update(func(s *fakebroker.Script) {
			s.Sessions = fakebroker.Sessions{Refuse: true, RefusalStatus: status}
		})
		if code := h.capture("refused"); code != 0 {
			t.Fatalf("exit %d, stderr %q", code, h.stderr.String())
		}
		if c := h.nodes[0].Counts(); c.Total != 3 || c.Unauthorized != 1 || c.Logins != 2 {
			t.Errorf("counts = %+v", c)
		}
		if got := exchanges(t, h.labDir("refused"), "a1", "p2a"); len(got) != 1 || got[0].Status != http.StatusOK {
			t.Errorf("p2a = %+v", got)
		}
	}
}
