package integration

import (
	"bufio"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// Shutdown spread (design 8): /readyz is 503 from the start of the stop, the
// listeners accept through pre_stop_delay and close after it, the open
// connections relay through drain_timeout and are then closed with a FIN,
// evenly over close_spread (four connections over 8 s: one each 2 s, the first
// at once), and Run returns nil.
func TestIntegrationShutdownSpreadsTheCloses(t *testing.T) {
	const preStop, drain, spread, conns = 7 * time.Second, 40 * time.Second, 8 * time.Second, 4
	const step = spread / conns
	nodes := []string{"a1", "a2"}
	cfg := configYAML(model.ModeHA, nodes, nil, listenerYAML("smf", 0, ""))
	cfg = strings.Replace(cfg, "shutdown:\n  pre_stop_delay: 0s\n  drain_timeout: 0s\n  close_spread: 0s\n",
		"shutdown:\n  pre_stop_delay: 7s\n  drain_timeout: 40s\n  close_spread: 8s\n", 1)
	h := startHarness(t, options{config: cfg, nodes: nodes})
	h.Step()
	var open []*client
	for i := 0; i < conns-1; i++ {
		open = append(open, h.ExpectNode("smf", "a1"))
	}
	addr := h.Addr("smf")
	notReady := func() {
		t.Helper()
		if code, body := h.Get("/readyz"); code != 503 || !strings.Contains(body, "draining") {
			t.Errorf("t=%v: /readyz = %d %s, want 503 draining", h.T(), code, body)
		}
	}
	// armed waits until the stop waits on the control clock for d.
	armed := func(d time.Duration) {
		t.Helper()
		h.wait("a wait of "+d.String(), func() bool { return h.clock.armedUntil(d).After(h.clock.Now()) })
	}
	expectOpen := func(want float64) {
		t.Helper()
		if n, _ := ftOpen(h, "smf"); n != want {
			h.fail("t=%v: %v connections open, want %v", h.T(), n, want)
		}
	}
	reaches := func(want float64) {
		t.Helper()
		h.wait("the number of open connections to fall", func() bool {
			n, _ := ftOpen(h, "smf")
			return n == want
		})
	}

	h.Cancel()
	armed(preStop)
	notReady()
	open = append(open, h.ExpectNode("smf", "a1")) // still accepting
	h.clock.Advance(preStop)
	armed(drain)
	notReady()
	ftExpectRefusedDial(h, addr)
	for _, c := range open {
		c.ExpectRelays()
	}
	h.clock.Advance(drain - time.Second)
	notReady()
	expectOpen(conns)
	for _, c := range open {
		c.ExpectRelays()
	}
	h.clock.Advance(time.Second)
	reaches(conns - 1)
	for left := conns - 2; left >= 1; left-- {
		h.clock.Advance(step - time.Millisecond)
		expectOpen(float64(left + 1))
		h.clock.Advance(time.Millisecond)
		reaches(float64(left))
		notReady()
	}
	select {
	case <-h.done:
		h.fail("t=%v: Run returned (%v) before the last close was due", h.T(), h.runErr)
	default:
	}
	h.clock.Advance(step)
	if err := h.Wait(); err != nil {
		t.Errorf("Run = %v, want nil", err)
	}
	for i, c := range open {
		if line, err := c.readLine(); !errors.Is(err, io.EOF) {
			t.Errorf("connection %d: read %q, %v; want a FIN", i, line, err)
		}
	}
	if n := len(h.logs.Lines("step=close-rest", "closed=4", "open_at_end=0")); n != 1 {
		t.Errorf("%d lines say that the rest was closed, 4 closed and none left, want 1", n)
	}
}

// Caps (design 6.1, 6.5): the global cap, a listener's cap and the per-source
// cap reset with their reason, and a connection that closes frees its place.
func TestIntegrationCaps(t *testing.T) {
	capped := func(line string) string {
		return strings.Replace(line, " }\n", ", max_connections: 1 }\n", 1)
	}
	one := listenerYAML("one", 0, "")
	two := listenerYAML("two", 1, "")
	cases := []struct {
		name, limits string
		first        string
		// open are admitted, refused is the listener of the one too many.
		open    []string
		refused string
		reason  model.RejectReason
	}{
		{"global", "  max_connections: 2\n", one, []string{"one", "two"}, "two", model.RejectCapGlobal},
		{"listener", "  max_connections: 100\n", capped(one), []string{"one", "two", "two"}, "one", model.RejectCapListener},
		{"per-source", "  max_connections: 100\n  max_per_source: 2\n", one, []string{"one", "two"}, "one", model.RejectCapSource},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			nodes := []string{"a1", "a2"}
			cfg := configYAML(model.ModeHA, nodes, nil, tc.first, two)
			cfg = strings.Replace(cfg, "  max_connections: 100\n  fd_check", tc.limits+"  fd_check", 1)
			h := startHarness(t, options{config: cfg, nodes: nodes})
			h.Step()
			var open []*client
			for _, l := range tc.open {
				open = append(open, h.ExpectNode(l, "a1"))
			}
			h.ExpectReset(tc.refused, tc.reason)
			h.ExpectReset(tc.refused, tc.reason) // a refusal takes no place and frees none
			for _, c := range open {
				c.ExpectRelays()
			}

			other := 0
			if tc.name == "per-source" && ftExpectOtherSourceAdmitted(h, "one") {
				other = 1
			}

			// The first connection of the refusing cap ends: its place is free.
			total := func() float64 {
				a, _ := ftOpen(h, "one")
				b, _ := ftOpen(h, "two")
				return a + b
			}
			h.wait("the gauges to show every open connection", func() bool { return total() == float64(len(open)) })
			open[0].Close()
			h.wait("the place of the closed connection to be free", func() bool { return total() == float64(len(open)-1) })
			// The gauge can fall a moment before the place is free.
			var admitted *client
			h.wait("a new connection to take the free place", func() bool {
				admitted = h.Connect(tc.refused)
				return admitted.Node == "a1"
			})
			admitted.ExpectRelays()
			// The backend counts in its accept loop before it serves, in
			// order: once admitted has read its node, every earlier dial is in.
			if got, want := h.Accepted("a1"), len(open)+1+other; got != want {
				t.Errorf("a1 accepted %d connections, want %d: a refused connection is never dialled (design 6.1)", got, want)
			}
			h.ExpectReset(tc.refused, tc.reason)
		})
	}
}

// ftExpectOtherSourceAdmitted connects from a second loopback address, which
// has places of its own under the per-source cap, and closes again. It reports
// false when this host cannot dial from that address.
func ftExpectOtherSourceAdmitted(h *harness, listener string) bool {
	h.t.Helper()
	d := net.Dialer{Timeout: testkit.Wait, LocalAddr: &net.TCPAddr{IP: net.ParseIP(ipA2)}}
	conn, err := d.Dial("tcp", h.Addr(listener))
	if proxy.IsPortExhausted(err) { // EADDRNOTAVAIL, also on Windows
		h.t.Logf("this host cannot dial from %s; the second source is not tried", ipA2)
		return false
	}
	if err != nil {
		h.fail("dial from %s: %v", ipA2, err)
	}
	defer func() { _ = conn.Close() }()
	c := &client{h: h, conn: conn, r: bufio.NewReader(conn)}
	line, err := c.readLine()
	if err != nil || line != "a1\n" {
		h.fail("a second source under the per-source cap read %q, %v; want the node a1", line, err)
	}
	return true
}
