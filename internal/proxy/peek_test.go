package proxy

import (
	"bytes"
	"crypto/tls"
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// peekScriptConn is an in-memory client connection for the peek tests. A
// Read returns the next bytes of data, at most step at a time; once data is
// used up it returns end, or io.EOF when end is nil. A Write is kept, so a
// crypto/tls client can write its ClientHello into it. It records everything
// that is done to it.
type peekScriptConn struct {
	// data is what the client has still to send.
	data []byte

	// step is the most bytes one Read returns; 0 means no limit.
	step int

	// end is the error of every Read after the data; nil means io.EOF.
	end error

	// stuck makes every Read after the data return 0 bytes and no error.
	stuck bool

	// boom makes every Read panic, as a fault inside the TLS stack would.
	boom bool

	// setErr is returned when a read deadline is set, clearErr when it is
	// cleared.
	setErr   error
	clearErr error

	// What happened: the number of Reads, the bytes they returned, the bytes
	// written, the number of Closes, the read deadlines asked for, and the
	// number of SetDeadline and SetWriteDeadline calls.
	reads     int
	consumed  []byte
	written   []byte
	closes    int
	deadlines []time.Time
	otherSets int
}

func (c *peekScriptConn) Read(p []byte) (int, error) {
	c.reads++
	if c.boom {
		panic("peek test: the read panics")
	}
	if len(c.data) == 0 {
		switch {
		case c.stuck:
			return 0, nil
		case c.end != nil:
			return 0, c.end
		}
		return 0, io.EOF
	}
	n := len(c.data)
	if c.step > 0 && n > c.step {
		n = c.step
	}
	n = copy(p, c.data[:n])
	c.consumed = append(c.consumed, c.data[:n]...)
	c.data = c.data[n:]
	return n, nil
}

func (c *peekScriptConn) Write(p []byte) (int, error) {
	c.written = append(c.written, p...)
	return len(p), nil
}

func (c *peekScriptConn) Close() error {
	c.closes++
	return nil
}

func (c *peekScriptConn) LocalAddr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 55443}
}

func (c *peekScriptConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(192, 0, 2, 10), Port: 40000}
}

func (c *peekScriptConn) SetDeadline(time.Time) error {
	c.otherSets++
	return nil
}

func (c *peekScriptConn) SetReadDeadline(t time.Time) error {
	c.deadlines = append(c.deadlines, t)
	if t.IsZero() {
		return c.clearErr
	}
	return c.setErr
}

func (c *peekScriptConn) SetWriteDeadline(time.Time) error {
	c.otherSets++
	return nil
}

// peekHelloFrom returns the ClientHello that a crypto/tls client with cfg
// writes. The client handshakes over a script connection that keeps the
// write and then ends, so the hello is real and nothing is pasted in.
func peekHelloFrom(t testing.TB, cfg *tls.Config) []byte {
	t.Helper()
	c := &peekScriptConn{}
	if err := tls.Client(c, cfg).Handshake(); err == nil {
		t.Fatal("the client handshake succeeded against a connection that only ends")
	}
	hello := c.written
	if len(hello) < 5 || hello[0] != 0x16 || len(hello) != 5+(int(hello[3])<<8|int(hello[4])) {
		t.Fatalf("the client wrote %d bytes that are not one handshake record", len(hello))
	}
	return hello
}

// peekHelloSplit re-frames a ClientHello that came as one TLS record into
// records of at most size payload bytes, each with the record type and
// version of the original. The handshake message is unchanged; a TLS stack
// must put it together again.
func peekHelloSplit(hello []byte, size int) []byte {
	payload := hello[5:]
	var out []byte
	for len(payload) > 0 {
		n := min(size, len(payload))
		out = append(out, hello[0], hello[1], hello[2], byte(n>>8), byte(n))
		out = append(out, payload[:n]...)
		payload = payload[n:]
	}
	return out
}

// peekHelloExt returns one ClientHello extension: its type, the length of
// its data and the data.
func peekHelloExt(typ uint16, data []byte) []byte {
	ext := []byte{byte(typ >> 8), byte(typ), byte(len(data) >> 8), byte(len(data))}
	return append(ext, data...)
}

// peekSNIEntry returns one entry of a server_name list: the name type (0 is
// host_name), the length of the name and the name.
func peekSNIEntry(nameType byte, name string) []byte {
	entry := []byte{nameType, byte(len(name) >> 8), byte(len(name))}
	return append(entry, name...)
}

// peekSNIExt returns a server_name extension (type 0) whose list holds the
// entries.
func peekSNIExt(entries ...[]byte) []byte {
	list := bytes.Join(entries, nil)
	data := []byte{byte(len(list) >> 8), byte(len(list))}
	return peekHelloExt(0, append(data, list...))
}

// peekHandHelloFixed is the size of a hand-built ClientHello body without
// its extensions: version, random, session id, cipher suites, compression
// methods and the length of the extensions.
const peekHandHelloFixed = 2 + 32 + 1 + 4 + 2 + 2

// peekHandHello assembles a TLS 1.2 ClientHello around the given extensions,
// field by field, and frames it in records of at most 16384 bytes, the most
// a record carries. It makes the hellos a crypto/tls client cannot be made
// to send: one padded to the largest size, and ones with a server_name list
// no client should write.
func peekHandHello(extensions ...[]byte) []byte {
	exts := bytes.Join(extensions, nil)
	var body []byte
	// Client version 3.3, TLS 1.2.
	body = append(body, 0x03, 0x03)
	// Random: 32 bytes.
	body = append(body, make([]byte, 32)...)
	// Session id: empty.
	body = append(body, 0x00)
	// Cipher suites: 2 bytes, TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256.
	body = append(body, 0x00, 0x02, 0xc0, 0x2f)
	// Compression methods: 1 byte, null.
	body = append(body, 0x01, 0x00)
	// The extensions behind their length.
	body = append(body, byte(len(exts)>>8), byte(len(exts)))
	body = append(body, exts...)
	// A record header, whose length the split fills in, and the handshake
	// header: ClientHello and the length of the body in 3 bytes.
	hello := []byte{0x16, 0x03, 0x01, 0x00, 0x00, 0x01, byte(len(body) >> 16), byte(len(body) >> 8), byte(len(body))}
	return peekHelloSplit(append(hello, body...), 16384)
}

// peekSSLv2Hello returns an SSLv2 CLIENT-HELLO, built by hand: no current
// client sends one, and the TLS stack must turn it down by its first byte
// (F-G6).
func peekSSLv2Hello() []byte {
	var b []byte
	// Two-byte record header: the high bit marks a record without padding,
	// the rest is the length, 28 bytes.
	b = append(b, 0x80, 0x1c)
	// Message type 1, CLIENT-HELLO.
	b = append(b, 0x01)
	// Client version 0.2, SSLv2.
	b = append(b, 0x00, 0x02)
	// Lengths: 3 bytes of cipher specs, no session id, 16 bytes of challenge.
	b = append(b, 0x00, 0x03, 0x00, 0x00, 0x00, 0x10)
	// One cipher spec: SSL_CK_DES_192_EDE3_CBC_WITH_MD5.
	b = append(b, 0x07, 0x00, 0xc0)
	// The challenge.
	for i := 0; i < 16; i++ {
		b = append(b, byte(i))
	}
	return b
}

// peekEndlessRecords returns total bytes of well-formed TLS handshake records
// that never complete a message. The first record opens a ClientHello of
// 65535 bytes, about the largest the TLS stack takes, and every record
// carries 100 bytes of it. With the 5 bytes of each record header that hello
// would end after 68819 bytes, which is past PeekLimit: a peek without the
// limit would read on to there.
func peekEndlessRecords(total int) []byte {
	const payload = 100
	var out []byte
	for first := true; len(out) < total; first = false {
		// Record header: handshake, record version 3.1, 100 bytes.
		out = append(out, 0x16, 0x03, 0x01, 0x00, payload)
		body := make([]byte, payload)
		if first {
			// Handshake header: ClientHello, 0x00ffff bytes.
			copy(body, []byte{0x01, 0x00, 0xff, 0xff})
		}
		out = append(out, body...)
	}
	return out[:total]
}

// peekCheck asserts what holds after every peek over a script connection
// (design 6.3): every byte read is recorded, intact and in order; reads are
// bounded; the connection is not written to, closed or given any deadline
// but the one of the peek, which is set once and cleared at the end; and a
// server name is reported exactly for HelloSNI.
func peekCheck(t testing.TB, res PeekResult, c *peekScriptConn, deadline time.Time) {
	t.Helper()
	if !bytes.Equal(res.Recorded, c.consumed) {
		t.Errorf("recorded %d bytes, the connection gave %d: every byte read must be recorded as it was read",
			len(res.Recorded), len(c.consumed))
	}
	if len(c.consumed) > PeekLimit {
		t.Errorf("read %d bytes, more than PeekLimit %d", len(c.consumed), PeekLimit)
	}
	if c.reads > len(c.consumed)+1 {
		t.Errorf("%d reads for %d bytes: a peek makes at most one read per byte and one that fails",
			c.reads, len(c.consumed))
	}
	if len(c.written) != 0 || c.closes != 0 || c.otherSets != 0 {
		t.Errorf("the peek wrote %d bytes, closed %d times and set %d other deadlines; want none of them",
			len(c.written), c.closes, c.otherSets)
	}
	if len(c.deadlines) != 2 || !c.deadlines[0].Equal(deadline) || !c.deadlines[1].IsZero() {
		t.Errorf("read deadlines %v, want %v set once and then cleared", c.deadlines, deadline)
	}
	if (res.Kind == HelloSNI) != (res.ServerName != "") {
		t.Errorf("kind %d with server name %q: a name is reported for HelloSNI and only then",
			res.Kind, model.SNIText(res.ServerName))
	}
}

// peekScript runs Peek over a script connection and applies peekCheck.
func peekScript(t testing.TB, c *peekScriptConn) PeekResult {
	t.Helper()
	deadline := testkit.DefaultStart()
	res := Peek(c, deadline)
	peekCheck(t, res, c, deadline)
	return res
}

// TestPeekClientHello runs the ClientHello cases of design 15 over a script
// connection: what the peek classifies, the name it reports and the bytes it
// hands back for replay.
func TestPeekClientHello(t *testing.T) {
	const host = "orders.msg.example.test"
	sni := peekHelloFrom(t, &tls.Config{ServerName: host})
	// A Go client sends no server name for an IP literal.
	bare := peekHelloFrom(t, &tls.Config{ServerName: "192.0.2.10"})
	alpn := peekHelloFrom(t, &tls.Config{ServerName: host, NextProtos: []string{"h2", "http/1.1"}})
	if !bytes.Contains(alpn, []byte("http/1.1")) {
		t.Fatal("the ALPN hello does not carry its protocol list")
	}
	mixed := peekHelloFrom(t, &tls.Config{ServerName: "Orders.MSG.Example.Test"})
	tls12 := peekHelloFrom(t, &tls.Config{ServerName: host, MaxVersion: tls.VersionTLS12})
	split := peekHelloSplit(sni, 64)
	if len(split) < len(sni)+10 {
		t.Fatalf("the split hello has %d bytes for %d: it is not several records", len(split), len(sni))
	}
	half := sni[:len(sni)/2]
	http := []byte("GET / HTTP/1.1\r\nHost: orders.msg.example.test\r\n\r\n")
	sslv2 := peekSSLv2Hello()
	endless := peekEndlessRecords(70 * 1024)
	// A handshake record that carries a ServerHelloDone (type 14, empty).
	notHello := []byte{0x16, 0x03, 0x01, 0x00, 0x04, 0x0e, 0x00, 0x00, 0x00}
	// A handshake record that carries a ClientHello of 4 bytes that parse as
	// nothing.
	malformed := []byte{0x16, 0x03, 0x01, 0x00, 0x08, 0x01, 0x00, 0x00, 0x04, 0xde, 0xad, 0xbe, 0xef}
	reset := errors.New("read: connection reset by peer")

	cases := []struct {
		name string
		data []byte
		step int
		end  error
		kind HelloKind
		host string
		// want is what the peek must have recorded; nil means the case only
		// checks what peekCheck checks.
		want []byte
	}{
		{name: "sni present", data: sni, kind: HelloSNI, host: host, want: sni},
		{name: "sni absent", data: bare, kind: HelloNoSNI, want: bare},
		{name: "alpn present", data: alpn, kind: HelloSNI, host: host, want: alpn},
		{name: "name reported as sent", data: mixed, kind: HelloSNI, host: "Orders.MSG.Example.Test", want: mixed},
		{name: "tls 1.2 client", data: tls12, kind: HelloSNI, host: host, want: tls12},
		{name: "one byte at a time", data: sni, step: 1, kind: HelloSNI, host: host, want: sni},
		{name: "split across records", data: split, kind: HelloSNI, host: host, want: split},
		{name: "split across records and reads", data: split, step: 7, kind: HelloSNI, host: host, want: split},
		{name: "plain http", data: http, kind: HelloNotTLS, want: http},
		{name: "sslv2 hello", data: sslv2, kind: HelloNotTLS, want: sslv2},
		{name: "junk", data: bytes.Repeat([]byte{0xff}, 70*1024), kind: HelloNotTLS},
		{name: "more than 66 KiB without a hello", data: endless, kind: HelloNotTLS, want: endless[:PeekLimit]},
		{name: "more than 66 KiB one byte at a time", data: endless, step: 1, kind: HelloNotTLS, want: endless[:PeekLimit]},
		{name: "handshake record that is not a hello", data: notHello, kind: HelloNotTLS, want: notHello},
		{name: "malformed hello", data: malformed, kind: HelloNotTLS, want: malformed},
		{name: "client closes at once", kind: HelloNotTLS, want: []byte{}},
		{name: "client closes in the hello", data: half, kind: HelloNotTLS, want: half},
		{name: "client resets in the hello", data: half, end: reset, kind: HelloNotTLS, want: half},
		{name: "sender stalls past the deadline", data: half, end: os.ErrDeadlineExceeded, kind: HelloTimeout, want: half},
		{name: "deadline passes before any byte", end: os.ErrDeadlineExceeded, kind: HelloTimeout, want: []byte{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := peekScript(t, &peekScriptConn{data: tc.data, step: tc.step, end: tc.end})
			if res.Kind != tc.kind {
				t.Errorf("kind %d, want %d", res.Kind, tc.kind)
			}
			if res.ServerName != tc.host {
				t.Errorf("server name %q, want %q", model.SNIText(res.ServerName), tc.host)
			}
			if tc.want != nil && !bytes.Equal(res.Recorded, tc.want) {
				t.Errorf("recorded %d bytes, want the %d bytes the client sent", len(res.Recorded), len(tc.want))
			}
		})
	}
}

// TestPeekRecordsBytesAfterTheHello checks that bytes the client sent behind
// its ClientHello, and that the TLS stack read with it, are handed back too:
// the upstream must get every byte that left the client connection (F-G5,
// F-G6).
func TestPeekRecordsBytesAfterTheHello(t *testing.T) {
	hello := peekHelloFrom(t, &tls.Config{ServerName: "orders.msg.example.test"})
	sent := append(append([]byte(nil), hello...), bytes.Repeat([]byte{0x17}, 200)...)
	c := &peekScriptConn{data: sent}
	res := peekScript(t, c)
	if res.Kind != HelloSNI || res.ServerName != "orders.msg.example.test" {
		t.Fatalf("kind %d, name %q; want the hello's name", res.Kind, model.SNIText(res.ServerName))
	}
	if len(res.Recorded) < len(hello) || !bytes.HasPrefix(sent, res.Recorded) {
		t.Errorf("recorded %d bytes, want the hello's %d and whatever was read behind it, as sent",
			len(res.Recorded), len(hello))
	}
	if rest := sent[len(res.Recorded):]; !bytes.Equal(rest, c.data) {
		t.Errorf("%d bytes are left on the connection, want the %d the peek did not record", len(c.data), len(rest))
	}
}

// TestPeekLargestHello pins the limit: PeekLimit is 66 KiB, and a ClientHello
// of the largest size the TLS stack takes, a body of 65536 bytes in records
// of 16384, fits under it with its headers (65565 bytes) and comes back
// whole. One byte more and the stack turns the hello down.
func TestPeekLargestHello(t *testing.T) {
	if limit := PeekLimit; limit != 66*1024 {
		t.Errorf("PeekLimit = %d, want 66 KiB (design 6.3)", limit)
	}
	const host = "limit.test"
	sni := peekSNIExt(peekSNIEntry(0, host))
	// The padding extension (type 21) fills the body up; its own header
	// takes 4 bytes.
	pad := 65536 - peekHandHelloFixed - len(sni) - 4
	hello := peekHandHello(sni, peekHelloExt(0x0015, make([]byte, pad)))
	if len(hello) != 65565 {
		t.Fatalf("the padded hello has %d bytes, want 65565: a 65536-byte body, 4 bytes of handshake header, 5 record headers", len(hello))
	}
	res := peekScript(t, &peekScriptConn{data: hello})
	if res.Kind != HelloSNI || res.ServerName != host {
		t.Errorf("kind %d, name %q; want the name of the largest hello", res.Kind, model.SNIText(res.ServerName))
	}
	if !bytes.Equal(res.Recorded, hello) {
		t.Errorf("recorded %d bytes, want all %d of the largest hello", len(res.Recorded), len(hello))
	}

	over := peekHandHello(sni, peekHelloExt(0x0015, make([]byte, pad+1)))
	if res := peekScript(t, &peekScriptConn{data: over}); res.Kind != HelloNotTLS {
		t.Errorf("kind %d for a hello body of 65537 bytes, want HelloNotTLS", res.Kind)
	}
}

// TestPeekStandardLibraryParsing pins what crypto/tls does today with
// hellos no client should send, so that a change of the standard library
// shows here: which server_name lists it refuses, and that it hands a name
// over verbatim, whatever its bytes. The route table then decides; names
// that are no host name are unknown to it.
func TestPeekStandardLibraryParsing(t *testing.T) {
	const bind = "0.0.0.0:55443"
	table := routeTableFor(t, bind, sniRouteListener("tls-shared", bind, model.SNIReject, model.SNIReject, nil,
		sniRoute("public", "public.example.test"), sniRoute("wild", "*.a.b")))
	named := func(name string) []byte { return peekHandHello(peekSNIExt(peekSNIEntry(0, name))) }
	// An outer encrypted_client_hello extension (type 0xfe0d): type outer,
	// KDF and AEAD ids, a config id, one byte of encapsulated key and one of
	// payload. The proxy holds no ECH key, so the outer hello is the hello.
	ech := peekHelloExt(0xfe0d, []byte{0x00, 0x00, 0x01, 0x00, 0x01, 0x07, 0x00, 0x01, 0xaa, 0x00, 0x01, 0xbb})

	cases := []struct {
		name string
		data []byte
		kind HelloKind
		host string
		want model.SNIPeekResult
	}{
		{"name with a trailing dot", named("seed.test."), HelloNotTLS, "", model.PeekNotTLS},
		{"empty host name", named(""), HelloNotTLS, "", model.PeekNotTLS},
		{"two host names", peekHandHello(peekSNIExt(peekSNIEntry(0, "one.test"), peekSNIEntry(0, "two.test"))),
			HelloNotTLS, "", model.PeekNotTLS},
		{"only a name of another type", peekHandHello(peekSNIExt(peekSNIEntry(1, "x.a.b"))),
			HelloNoSNI, "", model.PeekNoSNI},
		{"upper case name", named("X.NOPE.TEST"), HelloSNI, "X.NOPE.TEST", model.PeekUnknownSNI},
		{"ip literal", named("192.0.2.10"), HelloSNI, "192.0.2.10", model.PeekUnknownSNI},
		{"name with a nul", named("x\x00y.a.b"), HelloSNI, "x\x00y.a.b", model.PeekUnknownSNI},
		{"name with a non-ascii byte", named("\xc3\xa4.a.b"), HelloSNI, "\xc3\xa4.a.b", model.PeekUnknownSNI},
		{"alert record first", []byte{0x15, 0x03, 0x01, 0x00, 0x02, 0x02, 0x28}, HelloNotTLS, "", model.PeekNotTLS},
		{"outer ech hello", peekHandHello(peekSNIExt(peekSNIEntry(0, "public.example.test")), ech),
			HelloSNI, "public.example.test", model.PeekMatched},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := peekScript(t, &peekScriptConn{data: tc.data})
			if res.Kind != tc.kind || res.ServerName != tc.host {
				t.Errorf("kind %d, name %q; want kind %d, name %q", res.Kind, res.ServerName, tc.kind, tc.host)
			}
			if !bytes.Equal(res.Recorded, tc.data) {
				t.Errorf("recorded %d bytes, want the %d that were sent", len(res.Recorded), len(tc.data))
			}
			if d := table.Decide(res); d.Result != tc.want {
				t.Errorf("the table says %q, want %q", d.Result, tc.want)
			}
		})
	}
}

// TestPeekClearsDeadlineOnPanic checks that the read deadline is cleared
// even when the read below the TLS stack panics (design 6.3: on every
// path), and that the panic still reaches the caller.
func TestPeekClearsDeadlineOnPanic(t *testing.T) {
	c := &peekScriptConn{boom: true}
	deadline := testkit.DefaultStart()
	func() {
		defer func() {
			if recover() == nil {
				t.Error("the panic of the read did not reach the caller")
			}
		}()
		Peek(c, deadline)
	}()
	if len(c.deadlines) != 2 || !c.deadlines[0].Equal(deadline) || !c.deadlines[1].IsZero() {
		t.Errorf("read deadlines %v, want %v set once and then cleared", c.deadlines, deadline)
	}
}

// TestPeekDeadlineFailure checks the two paths on which the connection
// refuses its read deadline: it is closed or broken, so the peek reports the
// class of a client that went away.
func TestPeekDeadlineFailure(t *testing.T) {
	hello := peekHelloFrom(t, &tls.Config{ServerName: "orders.msg.example.test"})
	closed := errors.New("use of closed network connection")

	t.Run("cannot be set", func(t *testing.T) {
		c := &peekScriptConn{data: hello, setErr: closed}
		res := Peek(c, testkit.DefaultStart())
		if res.Kind != HelloNotTLS || res.ServerName != "" || len(res.Recorded) != 0 {
			t.Errorf("kind %d, name %q, %d bytes recorded; want HelloNotTLS and nothing else",
				res.Kind, model.SNIText(res.ServerName), len(res.Recorded))
		}
		if c.reads != 0 || len(c.deadlines) != 1 {
			t.Errorf("%d reads and %d deadline calls; want no read without a deadline and no second call",
				c.reads, len(c.deadlines))
		}
	})

	t.Run("cannot be cleared", func(t *testing.T) {
		c := &peekScriptConn{data: hello, clearErr: closed}
		res := Peek(c, testkit.DefaultStart())
		if res.Kind != HelloNotTLS || res.ServerName != "" {
			t.Errorf("kind %d, name %q; want HelloNotTLS without a name", res.Kind, model.SNIText(res.ServerName))
		}
		if !bytes.Equal(res.Recorded, hello) {
			t.Errorf("recorded %d bytes, want the %d that were read", len(res.Recorded), len(hello))
		}
	})
}

// TestPeekWithoutDeadline checks that the zero time, which a socket reads as
// no deadline, is refused: the peek is never unbounded in time.
func TestPeekWithoutDeadline(t *testing.T) {
	c := &peekScriptConn{data: peekHelloFrom(t, &tls.Config{ServerName: "orders.msg.example.test"})}
	res := Peek(c, time.Time{})
	if res.Kind != HelloTimeout || res.ServerName != "" || len(res.Recorded) != 0 {
		t.Errorf("kind %d, name %q, %d bytes recorded; want HelloTimeout and nothing else",
			res.Kind, model.SNIText(res.ServerName), len(res.Recorded))
	}
	if c.reads != 0 || len(c.deadlines) != 0 {
		t.Errorf("%d reads and %d deadline calls on the connection, want it left alone", c.reads, len(c.deadlines))
	}
}

// TestPeekFaultText checks that the peek's own errors say where they come
// from; they are fixed texts and hold nothing a client sent.
func TestPeekFaultText(t *testing.T) {
	for _, f := range []peekFault{peekStopped, peekNoWrite, peekTooLarge} {
		if err := error(f); !strings.HasPrefix(err.Error(), "sni peek: ") {
			t.Errorf("error %q, want it to start with %q", err, "sni peek: ")
		}
	}
}

// TestPeekRecorder checks the recording connection on its own: it does
// nothing to the client connection but read it (design 6.3).
func TestPeekRecorder(t *testing.T) {
	t.Run("only reads", func(t *testing.T) {
		c := &peekScriptConn{data: []byte("abc")}
		r := &peekRecorder{conn: c}
		if n, err := r.Write([]byte("alert")); n != 0 || !errors.Is(err, peekNoWrite) {
			t.Errorf("Write = %d, %v; want 0 and the refusal", n, err)
		}
		if err := r.Close(); err != nil {
			t.Errorf("Close = %v", err)
		}
		at := testkit.DefaultStart()
		if err := errors.Join(r.SetDeadline(at), r.SetReadDeadline(at), r.SetWriteDeadline(at)); err != nil {
			t.Errorf("deadline calls = %v", err)
		}
		if len(c.written) != 0 || c.closes != 0 || len(c.deadlines) != 0 || c.otherSets != 0 {
			t.Errorf("the connection saw %d written bytes, %d closes, %d read deadlines, %d other deadlines; want none",
				len(c.written), c.closes, len(c.deadlines), c.otherSets)
		}
		if r.LocalAddr().String() != c.LocalAddr().String() || r.RemoteAddr().String() != c.RemoteAddr().String() {
			t.Errorf("addresses %v and %v, want those of the connection", r.LocalAddr(), r.RemoteAddr())
		}
		p := make([]byte, 8)
		if n, err := r.Read(p); n != 3 || err != nil || string(r.data) != "abc" {
			t.Errorf("Read = %d, %v with %q recorded; want the 3 bytes", n, err, r.data)
		}
	})

	t.Run("first error is final", func(t *testing.T) {
		c := &peekScriptConn{}
		r := &peekRecorder{conn: c}
		p := make([]byte, 8)
		for i := 0; i < 3; i++ {
			if n, err := r.Read(p); n != 0 || !errors.Is(err, io.EOF) {
				t.Errorf("read %d = %d, %v; want io.EOF", i, n, err)
			}
		}
		if c.reads != 1 || r.timedOut {
			t.Errorf("%d reads of the connection, timedOut %v; want one read and no timeout", c.reads, r.timedOut)
		}
	})

	t.Run("timeout is told apart", func(t *testing.T) {
		r := &peekRecorder{conn: &peekScriptConn{end: os.ErrDeadlineExceeded}}
		if _, err := r.Read(make([]byte, 8)); !errors.Is(err, os.ErrDeadlineExceeded) || !r.timedOut {
			t.Errorf("Read = %v, timedOut %v; want the deadline error marked as a timeout", err, r.timedOut)
		}
	})

	t.Run("read without progress ends the peek", func(t *testing.T) {
		c := &peekScriptConn{stuck: true}
		r := &peekRecorder{conn: c}
		for i := 0; i < 3; i++ {
			if n, err := r.Read(make([]byte, 8)); n != 0 || !errors.Is(err, io.ErrNoProgress) {
				t.Errorf("read %d = %d, %v; want io.ErrNoProgress", i, n, err)
			}
		}
		if c.reads != 1 {
			t.Errorf("%d reads of the connection, want one", c.reads)
		}
		if res := peekScript(t, &peekScriptConn{stuck: true}); res.Kind != HelloNotTLS {
			t.Errorf("kind %d for a connection that returns nothing, want HelloNotTLS", res.Kind)
		}
	})

	t.Run("limit", func(t *testing.T) {
		c := &peekScriptConn{data: make([]byte, PeekLimit+4096)}
		r := &peekRecorder{conn: c}
		p := make([]byte, 5000)
		var err error
		for i := 0; err == nil && i <= PeekLimit; i++ {
			_, err = r.Read(p)
		}
		if !errors.Is(err, peekTooLarge) {
			t.Errorf("the last read gave %v, want the limit", err)
		}
		if len(r.data) != PeekLimit || len(c.consumed) != PeekLimit || len(c.data) != 4096 {
			t.Errorf("recorded %d, read %d, left %d; want PeekLimit %d read and recorded and 4096 left",
				len(r.data), len(c.consumed), len(c.data), PeekLimit)
		}
		reads := c.reads
		if _, err := r.Read(p); !errors.Is(err, peekTooLarge) || c.reads != reads {
			t.Errorf("a read past the limit gave %v after %d more reads of the connection; want the limit and none",
				err, c.reads-reads)
		}
	})
}

// peekTeeConn keeps what a client writes to its connection.
type peekTeeConn struct {
	net.Conn
	sent []byte
}

func (c *peekTeeConn) Write(p []byte) (int, error) {
	c.sent = append(c.sent, p...)
	return c.Conn.Write(p)
}

// TestPeekLoopbackClient peeks a real crypto/tls client over a loopback
// socket. The client must get nothing back: when the proxy end closes, its
// handshake ends in an end of stream and not in an alert from the peer
// (design 6.3).
func TestPeekLoopbackClient(t *testing.T) {
	client, server := testkit.Pair(t)
	tee := &peekTeeConn{Conn: client}
	done := make(chan error, 1)
	go func() {
		done <- tls.Client(tee, &tls.Config{ServerName: "orders.msg.example.test"}).Handshake()
	}()

	res := Peek(server, time.Now().Add(testkit.Wait))
	if res.Kind != HelloSNI || res.ServerName != "orders.msg.example.test" {
		t.Errorf("kind %d, name %q; want the client's server name", res.Kind, model.SNIText(res.ServerName))
	}
	if err := server.Close(); err != nil {
		t.Fatalf("close the proxy end: %v", err)
	}
	var herr error
	select {
	case herr = <-done:
	case <-time.After(testkit.Wait):
		t.Fatal("the client handshake did not end after the proxy end closed")
	}
	var op *net.OpError
	if herr == nil || (errors.As(herr, &op) && op.Op == "remote error") {
		t.Errorf("the client handshake ended with %v; want a closed connection and no alert", herr)
	}
	if !bytes.Equal(res.Recorded, tee.sent) {
		t.Errorf("recorded %d bytes, the client sent %d: every byte must come back for replay",
			len(res.Recorded), len(tee.sent))
	}
}

// TestPeekLoopbackStall checks a sender that stalls past the deadline on a
// real socket, and that the deadline is gone afterwards: a later read with
// no deadline of its own still gets the client's next byte.
func TestPeekLoopbackStall(t *testing.T) {
	client, server := testkit.Pair(t)
	hello := peekHelloFrom(t, &tls.Config{ServerName: "orders.msg.example.test"})
	half := hello[:len(hello)/2]
	if _, err := client.Write(half); err != nil {
		t.Fatalf("write half a hello: %v", err)
	}

	res := Peek(server, time.Now().Add(200*time.Millisecond))
	if res.Kind != HelloTimeout || res.ServerName != "" {
		t.Errorf("kind %d, name %q; want HelloTimeout", res.Kind, model.SNIText(res.ServerName))
	}
	if !bytes.Equal(res.Recorded, half) {
		t.Errorf("recorded %d bytes, want the %d the client sent before it stalled", len(res.Recorded), len(half))
	}

	// The peek's deadline has passed by now. Had it stayed on the socket, the
	// read below would fail at once; the close keeps the read from waiting
	// should the byte be lost.
	if _, err := client.Write([]byte{'x'}); err != nil {
		t.Fatalf("write after the peek: %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("close the client: %v", err)
	}
	var one [1]byte
	if n, err := server.Read(one[:]); n != 1 || one[0] != 'x' {
		t.Errorf("read after the peek = %d, %v; want the next byte: the read deadline must be cleared", n, err)
	}
}

// TestPeekLoopbackClientCloses checks a client that closes during the peek
// on a real socket: it counts as not TLS (design 6.3, E51).
func TestPeekLoopbackClientCloses(t *testing.T) {
	client, server := testkit.Pair(t)
	hello := peekHelloFrom(t, &tls.Config{ServerName: "orders.msg.example.test"})
	half := hello[:len(hello)/2]
	if _, err := client.Write(half); err != nil {
		t.Fatalf("write half a hello: %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("close the client: %v", err)
	}

	res := Peek(server, time.Now().Add(testkit.Wait))
	if res.Kind != HelloNotTLS || res.ServerName != "" {
		t.Errorf("kind %d, name %q; want HelloNotTLS", res.Kind, model.SNIText(res.ServerName))
	}
	if !bytes.Equal(res.Recorded, half) {
		t.Errorf("recorded %d bytes, want the %d the client sent before it closed", len(res.Recorded), len(half))
	}
}

// peekCheckFixture asserts what a captured ClientHello must give: a complete
// hello, with or without a server name, a name that ends in .test, since a
// fixture never holds a real host name (the capture tool refuses any other),
// and a recording that is the fixture, byte for byte: a fixture is one
// ClientHello and nothing else.
func peekCheckFixture(t *testing.T, data []byte) {
	t.Helper()
	res := peekScript(t, &peekScriptConn{data: data})
	switch res.Kind {
	case HelloSNI:
		if !strings.HasSuffix(sniLower(res.ServerName), ".test") {
			t.Errorf("the fixture names %q, want a name that ends in .test", model.SNIText(res.ServerName))
		}
	case HelloNoSNI:
	default:
		t.Errorf("kind %d, want a complete ClientHello", res.Kind)
	}
	if !bytes.Equal(res.Recorded, data) {
		t.Errorf("recorded %d bytes, want the %d of the fixture", len(res.Recorded), len(data))
	}
}

// TestPeekFixtureCheck runs the fixture check on hellos made here, so that
// it is exercised before the first captured fixture exists.
func TestPeekFixtureCheck(t *testing.T) {
	peekCheckFixture(t, peekHelloFrom(t, &tls.Config{ServerName: "client-api.fixture.test"}))
	peekCheckFixture(t, peekHelloFrom(t, &tls.Config{ServerName: "192.0.2.10"}))
}

// TestPeekClientHelloFixtures runs the peek over the ClientHellos captured
// from real client APIs, one file each under testdata/clienthello. It skips
// while the directory holds none; dot files are not fixtures.
func TestPeekClientHelloFixtures(t *testing.T) {
	dir := filepath.Join("testdata", "clienthello")
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("read %s: %v", dir, err)
	}
	var names []string
	for _, e := range entries {
		if e.Type().IsRegular() && !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		t.Skipf("no ClientHello fixture in %s yet", dir)
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatalf("read the fixture: %v", err)
			}
			peekCheckFixture(t, data)
		})
	}
}
