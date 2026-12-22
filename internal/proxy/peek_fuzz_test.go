package proxy

import (
	"bytes"
	"crypto/tls"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

// peekSeedHello returns a minimal TLS 1.2 ClientHello with the server name
// "seed.test", assembled by hand: a crypto/tls client puts fresh random
// bytes into every hello, and the seed corpus on disk needs one hello whose
// bytes never change. testdata/fuzz/FuzzPeek/hello-sni holds these bytes.
func peekSeedHello() []byte {
	var b []byte
	// Record header: handshake, record version 3.1, 65 bytes.
	b = append(b, 0x16, 0x03, 0x01, 0x00, 0x41)
	// Handshake header: ClientHello, 61 bytes.
	b = append(b, 0x01, 0x00, 0x00, 0x3d)
	// Client version 3.3, TLS 1.2.
	b = append(b, 0x03, 0x03)
	// Random: 32 bytes, 0x00 to 0x1f.
	for i := 0; i < 32; i++ {
		b = append(b, byte(i))
	}
	// Session id: empty.
	b = append(b, 0x00)
	// Cipher suites: 2 bytes, TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256.
	b = append(b, 0x00, 0x02, 0xc0, 0x2f)
	// Compression methods: 1 byte, null.
	b = append(b, 0x01, 0x00)
	// Extensions: 18 bytes.
	b = append(b, 0x00, 0x12)
	// The server_name extension (type 0), 14 bytes: a list of 12 bytes with
	// one entry of type host_name (0) and 9 bytes.
	b = append(b, 0x00, 0x00, 0x00, 0x0e, 0x00, 0x0c, 0x00, 0x00, 0x09)
	return append(b, "seed.test"...)
}

// TestPeekSeedHello checks that the hand-built seed is a ClientHello the TLS
// stack takes, and that the corpus file holds the same bytes.
func TestPeekSeedHello(t *testing.T) {
	seed := peekSeedHello()
	res := peekScript(t, &peekScriptConn{data: seed})
	if res.Kind != HelloSNI || res.ServerName != "seed.test" || !bytes.Equal(res.Recorded, seed) {
		t.Errorf("kind %d, name %q, %d of %d bytes recorded; want the whole hello and its name",
			res.Kind, model.SNIText(res.ServerName), len(res.Recorded), len(seed))
	}

	path := filepath.Join("testdata", "fuzz", "FuzzPeek", "hello-sni")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the corpus file: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 3 {
		t.Fatalf("%s has %d lines, want the header and two values", path, len(lines))
	}
	quoted, ok := strings.CutPrefix(strings.TrimSpace(lines[1]), "[]byte(")
	quoted, ok2 := strings.CutSuffix(quoted, ")")
	got, err := strconv.Unquote(quoted)
	if !ok || !ok2 || err != nil {
		t.Fatalf("%s line 2 is not a []byte value: %v", path, err)
	}
	if got != string(seed) {
		t.Errorf("%s holds %d bytes that are not the seed hello", path, len(got))
	}
}

// FuzzPeek feeds arbitrary bytes, cut into reads of at most step bytes, to
// the peek and to a route table. Whatever the client sends, the peek must
// not panic, must stay inside its bounds (peekCheck: reads, limit, no
// write, deadline cleared) and must hand back exactly the bytes it read,
// and the table must answer with a route or a reason out of the fixed
// lists.
func FuzzPeek(f *testing.F) {
	const host = "orders.msg.example.test"
	sni := peekHelloFrom(f, &tls.Config{ServerName: host})
	seeds := [][]byte{
		sni,
		peekHelloFrom(f, &tls.Config{ServerName: "192.0.2.10"}),
		peekHelloFrom(f, &tls.Config{ServerName: "unknown.example.test", NextProtos: []string{"h2", "http/1.1"}}),
		peekHelloFrom(f, &tls.Config{ServerName: "x.pay.example.test", MaxVersion: tls.VersionTLS12}),
		peekHelloSplit(sni, 64),
		sni[:len(sni)/2],
		peekSeedHello(),
		peekSSLv2Hello(),
		[]byte("GET / HTTP/1.1\r\nHost: orders.msg.example.test\r\n\r\n"),
		peekEndlessRecords(PeekLimit + 1024),
		{},
	}
	for _, s := range seeds {
		f.Add(s, byte(0))
		f.Add(s, byte(1))
	}

	def := sniRoute("fallback", "")
	listener := sniRouteListener("tls-shared", "0.0.0.0:55443", model.SNIReject, model.SNIDefault, &def,
		sniRoute("orders", host), sniRoute("payments", "*.pay.example.test"))
	tables, err := NewRouteTables([]model.ListenerSpec{listener}, nil)
	if err != nil {
		f.Fatalf("build the route table: %v", err)
	}
	table, _ := tables.ForBind("0.0.0.0:55443")

	f.Fuzz(func(t *testing.T, data []byte, step byte) {
		res := peekScript(t, &peekScriptConn{data: data, step: int(step)})
		if !bytes.HasPrefix(data, res.Recorded) {
			t.Errorf("the %d recorded bytes are not the start of the input", len(res.Recorded))
		}

		d := table.Decide(res)
		if d.Result == "" {
			t.Error("a decision of an SNI table without a result label")
		}
		if hello := res.Kind == HelloSNI || res.Kind == HelloNoSNI; d.Routed() && !hello {
			t.Errorf("kind %d is routed to %v: only a complete ClientHello is", res.Kind, d.Route.ID)
		}
		rejects := 0
		for _, r := range model.AllRejectReasons() {
			if d.Reject == r {
				rejects++
			}
		}
		if d.Routed() == (rejects == 1) {
			t.Errorf("reject reason %q with route %v: want a route or one reason of the fixed list", d.Reject, d.Route.ID)
		}
	})
}
