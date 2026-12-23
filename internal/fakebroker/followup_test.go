package fakebroker

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// rawClient does not add or undo compression, and bounds the response
// header like the prober does (64 KiB, design 4.1) when limit is set.
func rawClient(limit int64) *http.Client {
	return &http.Client{Timeout: testkit.Wait, Transport: &http.Transport{
		DisableKeepAlives: true, DisableCompression: true, MaxResponseHeaderBytes: limit,
	}}
}

func TestGzipReply(t *testing.T) {
	rg := newRig(t, func(s *Script) { s.Failure = Failure{Gzip: true} })
	resp, err := rawClient(0).Post(rg.url+"/SEMP", "text/xml", strings.NewReader(testP1))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.Header.Get("Content-Encoding") != "gzip" {
		t.Fatalf("Content-Encoding = %q", resp.Header.Get("Content-Encoding"))
	}
	raw, _ := io.ReadAll(resp.Body)
	if canonical(string(raw)) != "" {
		t.Error("the body on the wire is not compressed")
	}
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	plain, _ := io.ReadAll(zr)
	if rp := parse(t, string(plain)); rp.Result == nil || rp.Result.Code != "ok" || rp.Redundancy == nil {
		t.Errorf("decompressed reply: %s", plain)
	}
}

func TestHeaderPadding(t *testing.T) {
	tests := []struct {
		name     string
		bytes    int
		wantLen  int
		limit    int64
		wantFail bool
	}{
		{"over 64 KiB is refused by a bounded client", 71680, 71680, 65536, true},
		{"under the limit is read", 1000, 1000, 65536, false},
		{"bounded at 1 MiB", 3145728, MaxHeaderPad, 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rg := newRig(t, func(s *Script) { s.Failure = Failure{HeaderBytes: tc.bytes} })
			resp, err := rawClient(tc.limit).Post(rg.url+"/SEMP", "text/xml", strings.NewReader(testP1))
			if tc.wantFail {
				if err == nil {
					_ = resp.Body.Close()
					t.Fatal("a client bounded at 64 KiB accepted the header")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if got := len(resp.Header.Get("X-Fakebroker-Padding")); got != tc.wantLen {
				t.Errorf("padding header is %d bytes, want %d", got, tc.wantLen)
			}
		})
	}
}

func TestRawBody(t *testing.T) {
	body := []byte("<rpc-reply><rpc><show><message-vpn><vpn><name>a</name><local-status>Up</local-status>" +
		"<down-reason>bad \xff\xfe bytes</down-reason></vpn></message-vpn></show></rpc>" +
		`<execute-result code="ok"/></rpc-reply>`)
	for _, gz := range []bool{false, true} {
		t.Run(fmt.Sprint("gzip=", gz), func(t *testing.T) {
			rg := newRig(t, func(s *Script) { s.Failure = Failure{RawBody: body, Gzip: gz} })
			resp, err := rawClient(0).Post(rg.url+"/SEMP", "text/xml", strings.NewReader(testP2a))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			got, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != 200 {
				t.Errorf("status %d", resp.StatusCode)
			}
			if gz {
				zr, err := gzip.NewReader(bytes.NewReader(got))
				if err != nil {
					t.Fatal(err)
				}
				got, _ = io.ReadAll(zr)
			}
			if !bytes.Equal(got, body) {
				t.Errorf("body not verbatim: %q", got)
			}
		})
	}
}

func TestPagingLimitCookies(t *testing.T) {
	for _, shape := range []CookieShape{CookieLeaf64, CookieTotal64K} {
		t.Run(string(shape), func(t *testing.T) {
			rg := newRig(t, func(s *Script) {
				s.VPNs = names(4)
				s.Paging = Paging{PageSize: 2, BadCookie: shape}
			})
			_, b0 := rg.post(testP2a)
			c := cookieOf(t, b0)
			switch shape {
			case CookieTotal64K:
				if len(c) != 65536 {
					t.Errorf("cookie is %d bytes, want 65536", len(c))
				}
			case CookieLeaf64:
				i := strings.Index(c, "<following-vpn-name>") + len("<following-vpn-name>")
				leaf := c[i:strings.Index(c, "</following-vpn-name>")]
				if len(leaf) != 64 {
					t.Errorf("leaf text is %d bytes, want 64", len(leaf))
				}
			}
			// Accepted as issued: the node serves the next page.
			st, b1 := rg.post(c)
			if rp := parse(t, b1); st != 200 || rp.VPNs == nil || len(rp.VPNs.Entries) != 2 || str(rp.VPNs.Entries[0].Name) != "vpn 2" {
				t.Errorf("next page: %d %s", st, b1)
			}
			// The refused side stays refused: 65 bytes and over 64 KiB.
			if long := cookieXML(CookieLongText, 1, "tok"); !strings.Contains(long, strings.Repeat("x", 65)) {
				t.Error("the 65-byte shape is gone")
			}
			if len(cookieXML(CookieOversize, 1, "tok")) <= 65536 {
				t.Error("the oversize shape is not over 64 KiB")
			}
		})
	}
}

func TestRequestRecordKeepsNoCredential(t *testing.T) {
	rg := newRig(t, func(s *Script) {
		s.Auth = Auth{Required: true, Username: "admin-ro", Password: "pw-record-example"}
	})
	rg.do("POST", "/SEMP", testP1, "admin-ro", "pw-record-example")
	rg.do("POST", "/SEMP", testP1, "admin-ro", "wrong-pw-example")
	rg.do("POST", "/SEMP", testP1)
	big := testP1 + strings.Repeat(" ", 10000)
	rg.do("POST", "/SEMP", big, "admin-ro", "pw-record-example")
	reqs := rg.node.Requests()
	if len(reqs) != 4 {
		t.Fatalf("%d requests logged", len(reqs))
	}
	if r := reqs[0]; r.Proto != "HTTP/1.1" || !r.HasAuth || !r.AuthOK || r.Header.Get("Authorization") != "" ||
		r.Header.Get("User-Agent") == "" || r.Kind != model.ProbeRedundancy || r.Host == "" {
		t.Errorf("record 0 = %+v", r)
	}
	if r := reqs[1]; !r.HasAuth || r.AuthOK {
		t.Errorf("wrong credential: %+v", r)
	}
	if r := reqs[2]; r.HasAuth || r.AuthOK {
		t.Errorf("no credential: %+v", r)
	}
	if r := reqs[3]; len(r.Body) != 4096 || r.BodyLen != len(big) {
		t.Errorf("body %d bytes kept, BodyLen %d, want 4096 and %d", len(r.Body), r.BodyLen, len(big))
	}
	dump := fmt.Sprintf("%+v", reqs)
	for _, secret := range []string{"pw-record-example", "wrong-pw-example",
		base64.StdEncoding.EncodeToString([]byte("admin-ro:pw-record-example"))} {
		if strings.Contains(dump, secret) {
			t.Errorf("the request log holds %q", secret)
		}
	}
}

func TestConnectionsAreCounted(t *testing.T) {
	rg := newRig(t, nil)
	for i := 0; i < 5; i++ {
		rg.post(testP1)
	}
	if c := rg.node.Counts(); c.Connections != 5 || c.Redundancy != 5 {
		t.Errorf("counts = %+v", c)
	}
}

func TestCookiesAreBoundToTheirNode(t *testing.T) {
	setup := func(s *Script) { s.VPNs = names(4); s.Paging = Paging{PageSize: 2} }
	a, b := newRig(t, setup), newRig(t, setup)
	if a.node.token == b.node.token {
		t.Fatal("two nodes share a cookie token")
	}
	_, a0 := a.post(testP2a)
	_, b0 := b.post(testP2a)
	ca, cb := cookieOf(t, a0), cookieOf(t, b0)
	if canonical(ca) == canonical(cb) || len(ca) > 0 && !strings.Contains(ca, a.node.token) {
		t.Fatalf("cookies are not node-specific:\n%s\n%s", ca, cb)
	}
	// A's cookie sent to B is not B's: counted Other, answered fail.
	st, body := b.post(ca)
	if st != 200 || !strings.Contains(body, `code="fail"`) {
		t.Errorf("foreign cookie: %d %s", st, body)
	}
	if c := b.node.Counts(); c.Other != 1 || c.Pages != 0 {
		t.Errorf("counts = %+v", c)
	}
	// Its own cookie still works, also after a script change ...
	b.node.Update(func(s *Script) { s.Redundancy.Role = "Backup" })
	if _, b1 := b.post(cb); parse(t, b1).VPNs == nil || len(parse(t, b1).VPNs.Entries) != 2 {
		t.Errorf("own cookie after Update: %s", b1)
	}
	// ... but not after Reset.
	b.node.Reset()
	if _, body := b.post(cb); !strings.Contains(body, `code="fail"`) {
		t.Errorf("cookie after Reset: %s", body)
	}
}

func TestBodiesAreMatchedExactly(t *testing.T) {
	rg := newRig(t, nil)
	leading := " " + testP1
	trailing := testP1 + "\n"
	both := "\n" + testP2a + "\n"
	trailingSpace := testP2a + " "
	prolog := `<?xml version="1.0"?>` + testP1
	variants := []string{
		leading, trailing, both, trailingSpace, prolog,
		`<rpc><show><redundancy></redundancy></show></rpc>`,
		`<rpc semp-version="soltr/9_0"><show><redundancy/></show></rpc>`,
	}
	for _, v := range variants {
		if _, body := rg.post(v); !strings.Contains(body, `code="fail"`) {
			t.Errorf("body %q was accepted", v)
		}
	}
	if c := rg.node.Counts(); c.Other != len(variants) || c.Redundancy != 0 || c.MessageVPN != 0 {
		t.Errorf("counts = %+v", c)
	}
}

func TestDefaultScriptRequiresAuth(t *testing.T) {
	n := New(testkit.NewFakeClock(time.Time{}), nil)
	l := testkit.Listen(t)
	if err := n.Start(l); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = n.Close() })
	url := "http://" + testkit.Addr(l)
	rg := &rig{t: t, node: n, url: url, client: rawClient(0)}
	if st, _, _ := rg.do("POST", "/SEMP", testP1); st != 401 {
		t.Errorf("no credentials: %d", st)
	}
	if st, _, _ := rg.do("POST", "/SEMP", testP1, "admin-ro", "wrong"); st != 401 {
		t.Errorf("wrong credentials: %d", st)
	}
	if st, _, _ := rg.do("POST", "/SEMP", testP1, DefaultUsername, DefaultPassword); st != 200 {
		t.Errorf("default credentials: %d", st)
	}
	if DefaultUsername != "admin-ro" || DefaultPassword == "" {
		t.Error("the default credential changed")
	}
	n.Update(func(s *Script) { s.Auth.Required = false })
	if st, _, _ := rg.do("POST", "/SEMP", testP1); st != 200 {
		t.Errorf("auth turned off: %d", st)
	}
}

// The server's ReadTimeout is real time; a handler waiting on the fake clock
// must not lose its request context to it.
func TestReadTimeoutDoesNotCancelADelay(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	n := New(clock, nil)
	n.readTimeout = 50 * time.Millisecond
	n.Update(func(s *Script) { s.Auth.Required = false; s.Failure = Failure{Delay: 5 * time.Second} })
	l := testkit.Listen(t)
	if err := n.Start(l); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = n.Close() })
	url := "http://" + testkit.Addr(l)
	rg := &rig{t: t, node: n, clock: clock, url: url, client: rawClient(0)}
	ch := rg.async(testP1)
	waitPending(t, clock, 1)
	time.Sleep(300 * time.Millisecond) // real time must pass: the read timeout is not on the fake clock
	if clock.Pending() != 1 {
		t.Fatal("the handler stopped waiting when the read timeout passed")
	}
	clock.Advance(5 * time.Second)
	if r := <-ch; r.err != nil || r.status != 200 {
		t.Errorf("reply: %+v", r)
	}
}

func TestStartAfterClose(t *testing.T) {
	n := New(testkit.NewFakeClock(time.Time{}), nil)
	if err := n.Close(); err != nil {
		t.Fatal(err)
	}
	l := testkit.Listen(t)
	addr := testkit.Addr(l)
	err := n.Start(l)
	if err == nil || !strings.Contains(err.Error(), "Start after Close") {
		t.Fatalf("error = %v", err)
	}
	if c, err := net.DialTimeout("tcp", addr, 200*time.Millisecond); err == nil {
		_ = c.Close()
		t.Error("a closed node still listens")
	}
}

func TestOutOfRangeStatusAnswers500(t *testing.T) {
	for status, want := range map[int]int{99: 500, -5: 500, 150: 500, 600: 500, 1000: 500, 200: 200, 404: 404, 599: 599} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			rg := newRig(t, func(s *Script) { s.Failure = Failure{HTTPStatus: status} })
			if st, _, _ := rg.do("POST", "/SEMP", testP1); st != want {
				t.Errorf("status %d answered %d, want %d", status, st, want)
			}
		})
	}
}

// deadWriter is a ResponseWriter whose connection is gone: clearing the read
// deadline fails with an error other than "not supported".
type deadWriter struct{ *httptest.ResponseRecorder }

func (deadWriter) SetReadDeadline(time.Time) error {
	return errors.New("use of closed network connection")
}

func TestDelayOnADeadConnectionEnds(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	n := New(clock, nil)
	n.Update(func(s *Script) { s.Auth.Required = false; s.Failure = Failure{Delay: time.Second} })
	rec := httptest.NewRecorder()
	n.ServeHTTP(deadWriter{rec}, httptest.NewRequest("POST", "/SEMP", strings.NewReader(testP1)))
	if clock.Pending() != 0 || rec.Body.Len() != 0 {
		t.Errorf("the handler went on: %d timers, body %q", clock.Pending(), rec.Body.String())
	}
}

// sessionPost sends body with a Session cookie and no credential, and returns
// the status.
func (r *rig) sessionPost(id, body string) int {
	r.t.Helper()
	req, err := http.NewRequest(http.MethodPost, r.url+"/SEMP", strings.NewReader(body))
	if err != nil {
		r.t.Fatal(err)
	}
	req.AddCookie(&http.Cookie{Name: "Session", Value: id}) // #nosec G124 -- a request cookie in a test
	resp, err := r.client.Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode
}

// login sends body with the default credential and returns the status and the
// session cookie, empty when none was set.
func (r *rig) login(body string) (int, string) {
	r.t.Helper()
	status, header, _ := r.do(http.MethodPost, "/SEMP", body, DefaultUsername, DefaultPassword)
	for _, c := range (&http.Response{Header: header}).Cookies() {
		if c.Name == "Session" {
			return status, c.Value
		}
	}
	return status, ""
}

// TestSessions: a Basic login opens a session whose cookie is accepted alone,
// until the sessions end or the credentials change; the request log keeps no
// cookie.
func TestSessions(t *testing.T) {
	rg := newRig(t, func(s *Script) { s.Auth.Required = true })
	status, id := rg.login(testP1)
	if status != http.StatusOK || id == "" {
		t.Fatalf("login: %d %q", status, id)
	}
	if got := rg.sessionPost(id, testP1); got != http.StatusOK {
		t.Errorf("with the cookie: %d", got)
	}
	if got := rg.sessionPost(id+"x", testP1); got != http.StatusUnauthorized {
		t.Errorf("an unknown cookie: %d", got)
	}
	rg.node.EndSessions()
	if got := rg.sessionPost(id, testP1); got != http.StatusUnauthorized {
		t.Errorf("after EndSessions: %d", got)
	}
	_, id = rg.login(testP1)
	rg.node.Update(func(s *Script) { s.Auth.Password = "another-example" })
	rg.node.Update(func(s *Script) { s.Auth.Password = DefaultPassword })
	if got := rg.sessionPost(id, testP1); got != http.StatusUnauthorized {
		t.Errorf("after a change of the credentials: %d", got)
	}
	c := rg.node.Counts()
	if c.Logins != 2 || c.Unauthorized != 3 {
		t.Errorf("counts %+v", c)
	}
	reqs := rg.node.Requests()
	if !reqs[1].HasSession || !reqs[1].SessionOK || reqs[1].HasAuth || reqs[1].Header.Get("Cookie") != "" {
		t.Errorf("the request with the cookie: %+v", reqs[1])
	}
}

// TestSessionScripts: a broker that sets no cookie, one that refuses its own
// with the scripted status, and one with no free session.
func TestSessionScripts(t *testing.T) {
	rg := newRig(t, func(s *Script) { s.Auth.Required = true })
	rg.node.Update(func(s *Script) { s.Sessions.NoCookie = true })
	if status, id := rg.login(testP1); status != http.StatusOK || id != "" {
		t.Errorf("no cookie: %d %q", status, id)
	}
	rg.node.Update(func(s *Script) { s.Sessions = Sessions{Refuse: true, RefusalStatus: http.StatusForbidden} })
	_, id := rg.login(testP1)
	if got := rg.sessionPost(id, testP1); got != http.StatusForbidden {
		t.Errorf("a refusing broker: %d", got)
	}
	rg.node.Update(func(s *Script) { s.Sessions = Sessions{Max: 2} })
	if status, _ := rg.login(testP1); status != statusNoSession {
		t.Errorf("with two sessions open and a cap of two: %d", status)
	}
	rg.node.EndSessions()
	if status, _ := rg.login(testP1); status != http.StatusOK {
		t.Errorf("after the sessions ended: %d", status)
	}
}

// TestSessionsStayBounded: a node that nobody asks with its cookies forgets
// the open sessions at the bound instead of growing.
func TestSessionsStayBounded(t *testing.T) {
	rg := newRig(t, func(s *Script) { s.Auth.Required = true })
	rg.node.mu.Lock()
	for i := 0; i < maxLogged; i++ {
		rg.node.sessions[fmt.Sprintf("old-%d", i)] = true
	}
	rg.node.mu.Unlock()
	_, id := rg.login(testP1)
	if got := rg.sessionPost(id, testP1); got != http.StatusOK {
		t.Errorf("the session of the last login: %d", got)
	}
	rg.node.mu.Lock()
	defer rg.node.mu.Unlock()
	if n := len(rg.node.sessions); n != 1 {
		t.Errorf("%d sessions, want the last one only", n)
	}
}

// TestDropConnections: an idle connection is counted while it is open and is
// closed by DropConnections; the sessions stay.
func TestDropConnections(t *testing.T) {
	rg := newRig(t, func(s *Script) { s.Auth.Required = true })
	waitOpen := func(want int) {
		t.Helper()
		for end := time.Now().Add(testkit.Wait); rg.node.OpenConnections() != want; time.Sleep(time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("%d open connections, want %d", rg.node.OpenConnections(), want)
			}
		}
	}
	_, id := rg.login(testP1)
	waitOpen(0) // the connection of the login has gone
	conn := testkit.Dial(t, strings.TrimPrefix(rg.url, "http://"), testkit.Wait)
	waitOpen(1)
	rg.node.DropConnections()
	_ = testkit.ExpectClosed(t, conn, testkit.Wait) // it fails the test itself
	waitOpen(0)
	if got := rg.sessionPost(id, testP1); got != http.StatusOK {
		t.Errorf("the session after the drop: %d", got)
	}
}
