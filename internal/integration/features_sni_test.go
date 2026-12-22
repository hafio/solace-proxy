package integration

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// ftSNILog records the server name of every handshake a TLS backend saw.
type ftSNILog struct {
	mu    sync.Mutex
	names map[string][]string
}

func (l *ftSNILog) seen(node string) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.names[node])
}

// backend is the TLS of one node's backend with a certificate for names.
func (l *ftSNILog) backend(t *testing.T, node string, pool *x509.CertPool, names ...string) *tls.Config {
	t.Helper()
	cert, pem, err := fakebroker.SelfSignedCert(model.NewSystemClock(), names...)
	if err != nil {
		t.Fatalf("certificate of %s: %v", node, err)
	}
	if !pool.AppendCertsFromPEM(pem) {
		t.Fatalf("the certificate of %s is not usable PEM", node)
	}
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
		GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
			l.mu.Lock()
			defer l.mu.Unlock()
			l.names[node] = append(l.names[node], hello.ServerName)
			return nil, nil
		},
	}
}

// ftDialRaw opens a connection to a listener that closes with the test.
func ftDialRaw(h *harness, listener string) net.Conn {
	h.t.Helper()
	conn, err := net.DialTimeout("tcp", h.Addr(listener), testkit.Wait)
	if err != nil {
		h.fail("dial %s: %v", listener, err)
	}
	h.t.Cleanup(func() { _ = conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(testkit.Wait)); err != nil {
		h.fail("set the deadline: %v", err)
	}
	return conn
}

// ftTLS makes a TLS client connection that asks for name and checks the
// backend's certificate for it. An IP literal as name sends no SNI.
func ftTLS(h *harness, listener, name string, roots *x509.CertPool) (*client, error) {
	h.t.Helper()
	raw := ftDialRaw(h, listener)
	conn := tls.Client(raw, &tls.Config{ServerName: name, RootCAs: roots, MinVersion: tls.VersionTLS12})
	if err := conn.Handshake(); err != nil {
		return nil, err
	}
	if err := raw.SetDeadline(time.Time{}); err != nil {
		h.fail("clear the deadline: %v", err)
	}
	c := &client{h: h, conn: conn, r: bufio.NewReader(conn)}
	line, err := c.readLine()
	if err != nil {
		return nil, err
	}
	c.Node = strings.TrimSuffix(line, "\n")
	return c, nil
}

// ftExpectTLSNode requires a handshake with a valid certificate that reaches
// node, and that the connection then relays.
func ftExpectTLSNode(h *harness, listener, name, node string, roots *x509.CertPool) *client {
	h.t.Helper()
	c, err := ftTLS(h, listener, name, roots)
	if err != nil {
		h.fail("t=%v: TLS to %s for %q: %v (%v)", h.T(), listener, name, err, h.Rejects(listener))
	}
	if c.Node != node {
		h.fail("t=%v: TLS to %s for %q reached %q, want %s", h.T(), listener, name, c.Node, node)
	}
	c.ExpectRelays()
	return c
}

// ftExpectOneReject requires that err is a reset and that exactly one reject,
// with reason, was counted since before.
func ftExpectOneReject(h *harness, listener string, before map[model.RejectReason]float64, reason model.RejectReason, err error) {
	h.t.Helper()
	if !proxy.IsReset(err) {
		h.fail("t=%v: %s: got %v, want a reset", h.T(), listener, err)
	}
	after := h.Rejects(listener)
	for r, n := range after {
		want := before[r]
		if r == reason {
			want++
		}
		if n != want {
			h.t.Errorf("t=%v: %s: rejects of %s went from %v to %v, want %v", h.T(), listener, r, before[r], n, want)
		}
	}
}

// One SNI listener with routes for two VPNs of a dr group that are active at
// different sites (design 6.1, 6.3): the client's TLS ends at the backend, so
// it validates the backend's certificate for the name it asked for and the
// backend sees that name. An unknown name, no SNI and plain text are reset
// with their reasons under the policy reject, and follow sni.default under the
// policy default; plain text is reset under both.
func TestIntegrationSNIRoutingPassesTLSThrough(t *testing.T) {
	const orders, payments, unknown = "orders.example.test", "payments.example.test", "other.example.test"
	routes := "      routes:\n" +
		"        - { host: " + orders + ", vpn: orders }\n" +
		"        - { host: " + payments + ", vpn: payments }\n"
	strict := "  - name: tls\n    bind: \"127.0.0.1:55443\"\n    protocol: tcps\n    backend_port: " + backendPortMark + "\n    sni:\n" + routes
	lax := "  - name: tls-default\n    bind: \"127.0.0.1:55444\"\n    protocol: tcps\n    backend_port: " + backendPortMark + "\n    sni:\n" +
		"      no_sni: default\n      unknown_sni: default\n      default: { vpn: payments }\n" +
		"      routes:\n        - { host: " + orders + ", vpn: orders }\n"

	roots := x509.NewCertPool()
	sni := &ftSNILog{names: map[string][]string{}}
	nodes := []string{"a1", "a2", "b1", "b2"}
	h := startHarness(t, options{
		config: configYAML(model.ModeDR, nodes, []string{"orders", "payments"}, strict, lax),
		nodes:  nodes,
		// Each certificate names only what its node is to serve, so that the
		// validation by the client says which backend answered. 127.0.0.1 is
		// what the client without SNI checks.
		backendTLS: map[string]*tls.Config{
			"a1": sni.backend(t, "a1", roots, orders),
			"b1": sni.backend(t, "b1", roots, payments, unknown, "127.0.0.1"),
		},
		before: func(h *harness) {
			h.VPN("a1", "payments", model.LocalStatusStandby)
			h.VPN("b1", "payments", model.LocalStatusUp)
		},
	})
	h.Step()
	for vpn, site := range map[string]string{"orders": "site-a", "payments": "site-b"} {
		if got := h.VPNStatus(vpn).Result.ActiveSite; got != site {
			t.Fatalf("%s is active at %q, want %s", vpn, got, site)
		}
	}

	ftExpectTLSNode(h, "tls", orders, "a1", roots)
	ftExpectTLSNode(h, "tls", payments, "b1", roots)
	if got := sni.seen("a1"); !slices.Equal(got, []string{orders}) {
		t.Errorf("the backend of a1 saw the server names %q, want %q", got, orders)
	}
	if got := sni.seen("b1"); !slices.Equal(got, []string{payments}) {
		t.Errorf("the backend of b1 saw the server names %q, want %q", got, payments)
	}

	// The policy reject, which is the default of both keys.
	before := h.Rejects("tls")
	_, err := ftTLS(h, "tls", unknown, roots)
	ftExpectOneReject(h, "tls", before, model.RejectUnknownSNI, err)

	before = h.Rejects("tls")
	_, err = ftTLS(h, "tls", "127.0.0.1", roots)
	ftExpectOneReject(h, "tls", before, model.RejectNoSNI, err)

	for _, listener := range []string{"tls", "tls-default"} {
		before = h.Rejects(listener)
		conn := ftDialRaw(h, listener)
		if _, err := io.WriteString(conn, "PLAIN TEXT, NOT A TLS CLIENT HELLO\r\n"); err != nil && !proxy.IsReset(err) {
			t.Fatalf("write plain text to %s: %v", listener, err)
		}
		_, err = conn.Read(make([]byte, 1))
		ftExpectOneReject(h, listener, before, model.RejectNotTLS, err)
	}

	metrics := h.Metrics()
	for result, want := range map[string]float64{"matched": 2, "unknown-sni": 1, "no-sni": 1, "not-tls": 1} {
		series := fmt.Sprintf(`solace_proxy_sni_peek_total{listener="tls",result="%s"}`, result)
		if metrics[series] != want {
			t.Errorf("%s = %v, want %v", series, metrics[series], want)
		}
	}

	// The policy default: both go to sni.default, payments at site B.
	ftExpectTLSNode(h, "tls-default", unknown, "b1", roots)
	ftExpectTLSNode(h, "tls-default", "127.0.0.1", "b1", roots)
	if got, want := sni.seen("b1"), []string{payments, unknown, ""}; !slices.Equal(got, want) {
		t.Errorf("the backend of b1 saw the server names %q, want %q", got, want)
	}
	for _, standby := range []string{"a2", "b2"} {
		if n := h.Accepted(standby); n != 0 {
			t.Errorf("the standby node %s accepted %d connections, want 0", standby, n)
		}
	}
}
