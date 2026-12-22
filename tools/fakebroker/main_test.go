package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/testkit"
)

const (
	p1  = `<rpc><show><redundancy/></show></rpc>`
	p2a = `<rpc><show><message-vpn><vpn-name>*</vpn-name></message-vpn></show></rpc>`
)

func freePort(t *testing.T) int {
	t.Helper()
	l := testkit.Listen(t)
	port := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()
	return port
}

func loop(port int) string { return fmt.Sprintf("127.0.0.1:%d", port) }

func TestParseFlags(t *testing.T) {
	ok := []string{"-control", "127.0.0.1:9100", "-node", "a1=127.0.0.1:8081"}
	with := func(extra ...string) []string { return append(append([]string(nil), ok...), extra...) }
	tests := []struct {
		name string
		args []string
		err  string // substring of the error; empty means success
	}{
		{"minimal", ok, ""},
		{"loopback block control", []string{"-control", "127.0.0.2:9100", "-node", "a1=127.0.0.1:8081"}, ""},
		{"ipv4-mapped loopback control is accepted (netip unmaps it)", []string{"-control", "[::ffff:127.0.0.1]:9100", "-node", "a1=127.0.0.1:8081"}, ""},
		{"ipv4-mapped public control", []string{"-control", "[::ffff:10.1.2.3]:9100", "-node", "a1=127.0.0.1:8081"}, "not a loopback address"},
		{"ipv6 loopback control", []string{"-control", "[::1]:9100", "-node", "a1=0.0.0.0:8081"}, ""},
		{"everything", with("-node", "b2=127.0.0.1:8082,tls,role=Backup", "-tls-self-signed",
			"-backend", "a1=127.0.0.1:55001", "-backend", "b2=127.0.0.1:55002,mode=announce",
			"-user", "admin-ro", "-password-file", "/run/secrets/pw"), ""},
		{"tls from files", with("-node", "b2=127.0.0.1:8082,tls", "-tls-cert", "/etc/c.pem", "-tls-key", "/etc/k.pem"), ""},
		{"no control", []string{"-node", "a1=127.0.0.1:8081"}, "-control is required"},
		{"wildcard control", []string{"-control", "0.0.0.0:9100", "-node", "a1=127.0.0.1:8081"}, "not a loopback address"},
		{"public control", []string{"-control", "10.1.2.3:9100", "-node", "a1=127.0.0.1:8081"}, "not a loopback address"},
		{"ipv6 any control", []string{"-control", "[::]:9100", "-node", "a1=127.0.0.1:8081"}, "not a loopback address"},
		{"host name control", []string{"-control", "localhost:9100", "-node", "a1=127.0.0.1:8081"}, "-control"},
		{"low port control", []string{"-control", "127.0.0.1:80", "-node", "a1=127.0.0.1:8081"}, "1024"},
		{"no node", []string{"-control", "127.0.0.1:9100"}, "at least one -node"},
		{"node without equals", []string{"-control", "127.0.0.1:9100", "-node", "a1"}, "NAME=ADDR"},
		{"node name with metacharacter", []string{"-control", "127.0.0.1:9100", "-node", "a;rm=127.0.0.1:8081"}, "-node.name"},
		{"node bad address", []string{"-control", "127.0.0.1:9100", "-node", "a1=example.com:8081"}, "-node[a1].addr"},
		{"duplicate node", with("-node", "a1=127.0.0.1:8082"), "used twice"},
		{"unknown node option", with("-node", "b2=127.0.0.1:8082,fast"), "unknown option"},
		{"tls with value", with("-node", "b2=127.0.0.1:8082,tls=1", "-tls-self-signed"), "tls takes no value"},
		{"repeated option", with("-node", "b2=127.0.0.1:8082,tls,tls", "-tls-self-signed"), "given twice"},
		{"bad role", with("-node", "b2=127.0.0.1:8082,role=Boss"), "-node[b2].role"},
		{"activity and two vpns", with("-node", "b2=127.0.0.1:8082,role=Backup,activity=Mate Active,vpn=orders:Up,vpn=a:b:Standby"), ""},
		{"bad activity", with("-node", "b2=127.0.0.1:8082,activity=Busy"), "-node[b2].activity"},
		{"activity without a messaging role", with("-node", "b2=127.0.0.1:8082,activity=Shutdown,role=Monitor"), "needs role Primary or Backup"},
		{"vpn without status", with("-node", "b2=127.0.0.1:8082,vpn=orders"), "vpn=NAME:STATUS"},
		{"vpn bad name", with("-node", "b2=127.0.0.1:8082,vpn=a*:Up"), "-node[b2].vpn"},
		{"vpn bad status", with("-node", "b2=127.0.0.1:8082,vpn=orders:Fine"), "vpn.status"},
		{"vpn twice", with("-node", "b2=127.0.0.1:8082,vpn=orders:Up,vpn=orders:Down"), "given twice"},
		{"tls without certificate", with("-node", "b2=127.0.0.1:8082,tls"), "-tls-self-signed"},
		{"cert without key", with("-tls-cert", "/etc/c.pem"), "go together"},
		{"cert and self-signed", with("-tls-cert", "/etc/c.pem", "-tls-key", "/etc/k.pem", "-tls-self-signed"), "alternatives"},
		{"relative cert path", with("-tls-cert", "c.pem", "-tls-key", "/etc/k.pem"), "-tls-cert"},
		{"user without file", with("-user", "admin-ro"), "go together"},
		{"file without user", with("-password-file", "/run/secrets/pw"), "go together"},
		{"bad user", with("-user", "Admin RO", "-password-file", "/run/secrets/pw"), "-user"},
		{"relative password path", with("-user", "admin-ro", "-password-file", "pw"), "-password-file"},
		{"backend without equals", with("-backend", "x"), "NAME=ADDR"},
		{"backend bad name", with("-backend", "A=127.0.0.1:55001"), "-backend.name"},
		{"backend bad address", with("-backend", "x=nowhere"), "-backend[x].addr"},
		{"backend bad mode", with("-backend", "x=127.0.0.1:55001,mode=loud"), "-backend[x].mode"},
		{"backend unknown option", with("-backend", "x=127.0.0.1:55001,speed=1"), "unknown option"},
		{"backend two options", with("-backend", "x=127.0.0.1:55001,mode=echo,mode=sink"), "only one option"},
		{"duplicate backend", with("-backend", "x=127.0.0.1:55001", "-backend", "x=127.0.0.1:55002"), "used twice"},
		{"leftover argument", with("extra"), "unexpected argument"},
		{"unknown flag", with("-bogus"), "bogus"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			cfg, err := parseFlags(tc.args, &stderr)
			switch {
			case tc.err == "" && err != nil:
				t.Fatalf("unexpected error: %v", err)
			case tc.err != "" && err == nil:
				t.Fatalf("no error, want one containing %q", tc.err)
			case tc.err != "" && !strings.Contains(err.Error()+stderr.String(), tc.err):
				t.Fatalf("error %q does not contain %q", err, tc.err)
			}
			if tc.err == "" && (len(cfg.nodes) == 0 || !cfg.control.IsValid()) {
				t.Errorf("config not filled: %+v", cfg)
			}
		})
	}
}

func TestParseFlagsValues(t *testing.T) {
	cfg, err := parseFlags([]string{
		"-control", "127.0.0.1:9100",
		"-node", "a1=127.0.0.1:8081", "-node", "b2=127.0.0.1:8082,role=Monitor,tls",
		"-backend", "a1=127.0.0.1:55001,mode=sink", "-backend", "b2=127.0.0.1:55002",
		"-tls-self-signed",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.nodes[0].role != "Primary" || cfg.nodes[0].tls || cfg.nodes[1].role != "Monitor" || !cfg.nodes[1].tls {
		t.Errorf("nodes = %+v", cfg.nodes)
	}
	if cfg.backends[0].mode != fakebroker.BackendSink || cfg.backends[1].mode != fakebroker.BackendEcho {
		t.Errorf("backends = %+v", cfg.backends)
	}
	if got := (&multiFlag{"a", "b"}).String(); got != "a b" {
		t.Errorf("multiFlag.String = %q", got)
	}
}

func TestNodeStartStateFromFlags(t *testing.T) {
	cfg, err := parseFlags([]string{
		"-control", "127.0.0.1:9100",
		"-node", "a2=127.0.0.1:8081,role=Backup,activity=Mate Active,vpn=orders:Standby",
	}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := stackFor(t, cfg)
	sc := s.nodes["a2"].Script()
	if sc.Redundancy.BackupActivity != "Mate Active" || sc.Redundancy.PrimaryActivity != "Shutdown" {
		t.Errorf("activities = %+v", sc.Redundancy)
	}
	if want := []fakebroker.VPN{fakebroker.NewVPN("orders", "Standby")}; !reflect.DeepEqual(sc.VPNs, want) {
		t.Errorf("VPNs = %+v, want %+v", sc.VPNs, want)
	}
}

func TestTooManyNodes(t *testing.T) {
	args := []string{"-control", "127.0.0.1:9100"}
	for i := 0; i <= maxPerKind; i++ {
		args = append(args, "-node", fmt.Sprintf("n%d=127.0.0.1:%d", i, 20000+i))
	}
	if _, err := parseFlags(args, io.Discard); err == nil || !strings.Contains(err.Error(), "at most") {
		t.Errorf("error = %v", err)
	}
}

func TestHelpIsNotAnError(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-h"}, &stdout, &stderr); code != 0 {
		t.Errorf("exit %d", code)
	}
	if !strings.Contains(stderr.String(), "-control") {
		t.Errorf("no usage printed: %q", stderr.String())
	}
}

func TestRunUsageError(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"-node", "a1=127.0.0.1:8081"}, io.Discard, &stderr); code != 2 {
		t.Errorf("exit %d, stderr %q", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "-control is required") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

// stackFor starts a stack on loopback ports the system picks.
func stackFor(t *testing.T, cfg config) (*stack, string) {
	t.Helper()
	loopPort0 := netip.MustParseAddrPort("127.0.0.1:0")
	cfg.control = loopPort0
	for i := range cfg.nodes {
		cfg.nodes[i].addr = loopPort0
	}
	for i := range cfg.backends {
		cfg.backends[i].addr = loopPort0
	}
	var out bytes.Buffer
	s, err := start(cfg, &out)
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(s.close)
	return s, out.String()
}

func nodeSpecs(names ...string) []nodeSpec {
	var out []nodeSpec
	for _, n := range names {
		out = append(out, nodeSpec{name: n, role: "Primary"})
	}
	return out
}

func httpDo(t *testing.T, method, url, body string, creds ...string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if method == "POST" {
		req.Header.Set("Content-Type", "application/json")
	}
	if len(creds) == 2 {
		req.SetBasicAuth(creds[0], creds[1])
	}
	c := &http.Client{Timeout: testkit.Wait, Transport: &http.Transport{DisableKeepAlives: true}}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestStackAndControl(t *testing.T) {
	cfg := config{
		nodes:    []nodeSpec{{name: "a1", role: "Primary"}, {name: "b2", role: "Backup"}, {name: "m3", role: "Monitor"}},
		backends: []backendSpec{{name: "a1", mode: fakebroker.BackendAnnounce}, {name: "b2", mode: fakebroker.BackendEcho}},
	}
	s, out := stackFor(t, cfg)
	for _, want := range []string{"node a1 http://127.0.0.1:", "role Backup", "role Monitor",
		"backend a1 tcp://127.0.0.1:", "mode announce", "control http://127.0.0.1:"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	node := func(name string) string { return "http://" + s.nodeAddrs[name].String() + "/SEMP" }
	ctl := "http://" + s.ctlAddr.String() + "/control"

	// Initial roles.
	for name, role := range map[string]string{"a1": "Primary", "b2": "Backup", "m3": "Monitor"} {
		_, body := httpDo(t, "POST", node(name), p1)
		if !strings.Contains(body, "<active-standby-role>"+role+"</active-standby-role>") {
			t.Errorf("node %s reply lacks role %s:\n%s", name, role, body)
		}
	}
	// The backends: a1 announces its name, b2 echoes.
	c := testkit.Dial(t, s.backendAddrs["a1"].String(), testkit.Wait)
	if got := testkit.ReadFull(t, c, 3, testkit.Wait); string(got) != fakebroker.Announcement("a1") {
		t.Errorf("announcement %q", got)
	}

	// Fail over: a1 to Backup/Local Inactive, b2 to Local Active, then VPNs.
	post := func(body string) (int, string) { return httpDo(t, "POST", ctl, body) }
	steps := []string{
		`{"node":"a1","role":"Backup","activity":"Local Inactive","mate_activity":"Shutdown"}`,
		`{"node":"b2","activity":"Local Active"}`,
		`{"node":"b2","vpn":{"name":"my vpn","local_status":"Standby"}}`,
		`{"node":"b2","vpn":{"name":"other"}}`,
		`{"node":"b2","vpn":{"name":"my vpn","local_status":"Up"}}`,
		`{"node":"b2","vpn":{"name":"other","remove":true}}`,
		`{"node":"b2","vpn":{"name":"absent","remove":true}}`,
	}
	for _, b := range steps {
		if st, body := post(b); st != 200 || !strings.Contains(body, `"ok":true`) {
			t.Fatalf("%s -> %d %s", b, st, body)
		}
	}
	_, a1 := httpDo(t, "POST", node("a1"), p1)
	if !strings.Contains(a1, "<active-standby-role>Backup</active-standby-role>") ||
		!strings.Contains(a1, "<backup><status><activity>Local Inactive</activity>") ||
		!strings.Contains(a1, "<primary><status><activity>Shutdown</activity>") {
		t.Errorf("a1 after failover:\n%s", a1)
	}
	_, b2 := httpDo(t, "POST", node("b2"), p1)
	if !strings.Contains(b2, "<backup><status><activity>Local Active</activity>") {
		t.Errorf("b2 after failover:\n%s", b2)
	}
	_, vpns := httpDo(t, "POST", node("b2"), p2a)
	if strings.Count(vpns, "<vpn>") != 1 || !strings.Contains(vpns, "<name>my vpn</name>") ||
		!strings.Contains(vpns, "<local-status>Up</local-status>") {
		t.Errorf("b2 VPNs:\n%s", vpns)
	}

	// Failure modes.
	words, modes := failureModes()
	for _, w := range words {
		if st, body := post(`{"node":"m3","failure":"` + w + `"}`); st != 200 {
			t.Errorf("failure %s -> %d %s", w, st, body)
		}
	}
	// The last word set was malformed; none restores the node.
	if st, _ := httpDo(t, "POST", node("m3"), p1); st != 200 {
		t.Errorf("malformed mode still answers 200: %d", st)
	}
	post(`{"node":"m3","failure":"http-500"}`)
	if st, _ := httpDo(t, "POST", node("m3"), p1); st != 500 {
		t.Errorf("http-500 mode: %d", st)
	}
	post(`{"node":"m3","failure":"none"}`)
	if st, _ := httpDo(t, "POST", node("m3"), p1); st != 200 {
		t.Errorf("none mode: %d", st)
	}
	if len(modes) != len(words) {
		t.Errorf("%d words, %d modes", len(words), len(modes))
	}

	// A role change keeps the mate router name.
	s.nodes["a1"].Update(func(sc *fakebroker.Script) { sc.Redundancy.MateRouterName = "broker-a2.example.internal" })
	post(`{"node":"a1","role":"Primary"}`)
	if got := s.nodes["a1"].Script().Redundancy; got.MateRouterName != "broker-a2.example.internal" || got.Role != "Primary" {
		t.Errorf("redundancy = %+v", got)
	}
	// On a Primary node the activity is the primary router's.
	post(`{"node":"a1","activity":"Mate Active","mate_activity":"Local Inactive"}`)
	if got := s.nodes["a1"].Script().Redundancy; got.PrimaryActivity != "Mate Active" || got.BackupActivity != "Local Inactive" {
		t.Errorf("redundancy = %+v", got)
	}
}

func TestControlRejects(t *testing.T) {
	s, _ := stackFor(t, config{nodes: nodeSpecs("a1")})
	ctl := "http://" + s.ctlAddr.String()
	before := s.nodes["a1"].Script()

	tests := []struct {
		name         string
		method, path string
		body         string
		status       int
		contains     string
	}{
		{"get", "GET", "/control", "", 405, "use POST"},
		{"other path", "POST", "/", `{}`, 404, "POST /control"},
		{"other path 2", "POST", "/control/x", `{}`, 404, "POST /control"},
		{"not json", "POST", "/control", `node=a1`, 400, "not a valid control request"},
		{"empty body", "POST", "/control", ``, 400, "not a valid control request"},
		{"unknown field", "POST", "/control", `{"node":"a1","role":"Primary","cmd":"x"}`, 400, "unknown field"},
		{"unknown vpn field", "POST", "/control", `{"node":"a1","vpn":{"name":"v","extra":1}}`, 400, "unknown field"},
		{"wrong type", "POST", "/control", `{"node":"a1","role":7}`, 400, "not a valid control request"},
		{"two documents", "POST", "/control", `{"node":"a1","role":"Backup"}{"node":"a1"}`, 400, "more than one"},
		{"trailing text", "POST", "/control", `{"node":"a1","role":"Backup"} x`, 400, "more than one"},
		{"too large", "POST", "/control", `{"node":"a1","failure":"` + strings.Repeat("a", 5000) + `"}`, 413, "larger than 4096"},
		{"no node", "POST", "/control", `{"role":"Backup"}`, 400, "node"},
		{"bad node name", "POST", "/control", `{"node":"a1; rm -rf /","role":"Backup"}`, 400, "node"},
		{"unknown node", "POST", "/control", `{"node":"zz","role":"Backup"}`, 404, "unknown node"},
		{"nothing to change", "POST", "/control", `{"node":"a1"}`, 400, "nothing to change"},
		{"bad role", "POST", "/control", `{"node":"a1","role":"Boss"}`, 400, "role"},
		{"lower-case role", "POST", "/control", `{"node":"a1","role":"primary"}`, 400, "role"},
		{"bad activity", "POST", "/control", `{"node":"a1","activity":"Local active"}`, 400, "activity"},
		{"bad mate activity", "POST", "/control", `{"node":"a1","mate_activity":"x"}`, 400, "mate_activity"},
		{"bad failure", "POST", "/control", `{"node":"a1","failure":"explode"}`, 400, "failure"},
		{"bad vpn name", "POST", "/control", `{"node":"a1","vpn":{"name":"a?b"}}`, 400, "vpn.name"},
		{"wildcard vpn name", "POST", "/control", `{"node":"a1","vpn":{"name":"*"}}`, 400, "vpn.name"},
		{"empty vpn name", "POST", "/control", `{"node":"a1","vpn":{}}`, 400, "vpn.name"},
		{"bad local status", "POST", "/control", `{"node":"a1","vpn":{"name":"v","local_status":"up"}}`, 400, "local_status"},
		{"remove with status", "POST", "/control", `{"node":"a1","vpn":{"name":"v","remove":true,"local_status":"Up"}}`, 400, "do not go together"},
		// A valid part does not apply when another part is refused.
		{"atomic", "POST", "/control", `{"node":"a1","role":"Backup","failure":"explode"}`, 400, "failure"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st, body := httpDo(t, tc.method, ctl+tc.path, tc.body)
			if st != tc.status || !strings.Contains(body, tc.contains) {
				t.Errorf("-> %d %s, want %d containing %q", st, body, tc.status, tc.contains)
			}
			if strings.Contains(body, "rm -rf") {
				t.Errorf("the reply echoes the input unescaped: %s", body)
			}
			after := s.nodes["a1"].Script()
			if after.Redundancy != before.Redundancy || len(after.VPNs) != 0 || !reflect.DeepEqual(after.Failure, before.Failure) {
				t.Errorf("a refused request changed the node: %+v", after)
			}
		})
	}
}

func TestStackTLSAndAuth(t *testing.T) {
	dir := t.TempDir()
	pwFile := filepath.Join(dir, "pw")
	if err := os.WriteFile(pwFile, []byte("not-a-real-password\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config{
		nodes:        []nodeSpec{{name: "a1", role: "Primary", tls: true}, {name: "b2", role: "Primary"}},
		user:         "admin-ro",
		passwordFile: pwFile,
		selfSigned:   true,
	}
	s, out := stackFor(t, cfg)
	if strings.Contains(out, "not-a-real-password") {
		t.Error("the password is in the output")
	}
	if !strings.Contains(out, "node a1 https://") || !strings.Contains(out, "node b2 http://") {
		t.Errorf("schemes:\n%s", out)
	}
	plain := "http://" + s.nodeAddrs["b2"].String() + "/SEMP"
	if st, _ := httpDo(t, "POST", plain, p1); st != 401 {
		t.Errorf("no credentials: %d", st)
	}
	if st, _ := httpDo(t, "POST", plain, p1, "admin-ro", "not-a-real-password"); st != 200 {
		t.Errorf("credentials: %d", st)
	}
	// The TLS node completes a handshake and then answers.
	c := &http.Client{Timeout: testkit.Wait, Transport: &http.Transport{
		DisableKeepAlives: true,
		TLSClientConfig:   &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}, // the cert is throw-away
	}}
	req, _ := http.NewRequest("POST", "https://"+s.nodeAddrs["a1"].String()+"/SEMP", strings.NewReader(p1))
	req.SetBasicAuth("admin-ro", "not-a-real-password")
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Errorf("tls status %d", resp.StatusCode)
	}
}

func TestStackTLSFromFiles(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	cert, _, err := fakebroker.SelfSignedCert(clock, "127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(cert.PrivateKey.(*ecdsa.PrivateKey))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile, keyFile := filepath.Join(dir, "c.pem"), filepath.Join(dir, "k.pem")
	writePEM(t, certFile, "CERTIFICATE", cert.Certificate[0])
	writePEM(t, keyFile, "PRIVATE KEY", keyDER)
	s, _ := stackFor(t, config{nodes: []nodeSpec{{name: "a1", role: "Primary", tls: true}}, tlsCert: certFile, tlsKey: keyFile})
	if s.nodes["a1"] == nil {
		t.Fatal("no node")
	}

	// A missing file is an error that names both paths.
	cfg := config{nodes: []nodeSpec{{name: "a1", role: "Primary", tls: true, addr: netip.MustParseAddrPort("127.0.0.1:0")}},
		control: netip.MustParseAddrPort("127.0.0.1:0"), tlsCert: filepath.Join(dir, "none.pem"), tlsKey: keyFile}
	if _, err := start(cfg, io.Discard); err == nil || !strings.Contains(err.Error(), "none.pem") {
		t.Errorf("error = %v", err)
	}
}

func writePEM(t *testing.T, path, typ string, der []byte) {
	t.Helper()
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestStartErrors(t *testing.T) {
	zero := netip.MustParseAddrPort("127.0.0.1:0")
	busy := testkit.Listen(t)
	busyAddr := netip.MustParseAddrPort(testkit.Addr(busy))
	dir := t.TempDir()

	t.Run("password file missing", func(t *testing.T) {
		cfg := config{nodes: []nodeSpec{{name: "a1", addr: zero}}, control: zero,
			user: "admin-ro", passwordFile: filepath.Join(dir, "none")}
		if _, err := start(cfg, io.Discard); err == nil || !strings.Contains(err.Error(), "-password-file") {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("node port busy", func(t *testing.T) {
		cfg := config{nodes: []nodeSpec{{name: "a1", addr: busyAddr}}, control: zero}
		if _, err := start(cfg, io.Discard); err == nil || !strings.Contains(err.Error(), "node a1") {
			t.Errorf("error = %v", err)
		}
	})
	t.Run("backend port busy, earlier listeners released", func(t *testing.T) {
		first := testkit.Listen(t)
		firstAddr := netip.MustParseAddrPort(testkit.Addr(first))
		_ = first.Close() // a known free port for the node
		cfg := config{
			nodes:    []nodeSpec{{name: "a1", addr: firstAddr}},
			backends: []backendSpec{{name: "x", addr: busyAddr}},
			control:  zero,
		}
		if _, err := start(cfg, io.Discard); err == nil || !strings.Contains(err.Error(), "backend x") {
			t.Fatalf("error = %v", err)
		}
		l, err := net.Listen("tcp", firstAddr.String())
		if err != nil {
			t.Fatalf("the node's port was left bound: %v", err)
		}
		_ = l.Close()
	})
	t.Run("control port busy", func(t *testing.T) {
		cfg := config{nodes: []nodeSpec{{name: "a1", addr: zero}}, control: busyAddr}
		if _, err := start(cfg, io.Discard); err == nil || !strings.Contains(err.Error(), "control endpoint") {
			t.Errorf("error = %v", err)
		}
	})
}

// The config asks for port 0, which the flags refuse: a port that a test picks
// itself and releases can be taken again before the stack binds it.
func TestServeServesAndStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	port0 := netip.MustParseAddrPort("127.0.0.1:0")
	cfg := config{
		control:  port0,
		nodes:    []nodeSpec{{name: "a1", addr: port0, role: "Primary"}},
		backends: []backendSpec{{name: "a1", addr: port0, mode: fakebroker.BackendEcho}},
	}
	var out, errb syncBuffer
	done := make(chan int, 1)
	go func() { done <- serve(ctx, cfg, &out, &errb) }()
	// The control line is the last one printed; wait for it, then stop.
	waitFor(t, func() bool { return strings.Contains(out.String(), "control http://") })
	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Errorf("exit %d, stderr %q", code, errb.String())
		}
	case <-time.After(testkit.Wait):
		t.Fatal("did not stop")
	}
	if !strings.Contains(out.String(), "stopping") {
		t.Errorf("output %q", out.String())
	}
}

func TestRunUntilStartFailure(t *testing.T) {
	busy := testkit.Listen(t)
	var errb bytes.Buffer
	code := runUntil(context.Background(), []string{"-control", loop(freePort(t)), "-node", "a1=" + testkit.Addr(busy)}, io.Discard, &errb)
	if code != 1 || !strings.Contains(errb.String(), "node a1") {
		t.Errorf("exit %d, stderr %q", code, errb.String())
	}
}

// ctlDo sends one control request with the given Content-Type and Host
// ("" leaves the header out or the default).
func ctlDo(t *testing.T, url, contentType, host, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest("POST", url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if host != "" {
		req.Host = host
	}
	c := &http.Client{Timeout: testkit.Wait, Transport: &http.Transport{DisableKeepAlives: true}}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestControlContentType(t *testing.T) {
	s, _ := stackFor(t, config{nodes: nodeSpecs("a1")})
	url := "http://" + s.ctlAddr.String() + "/control"
	const body = `{"node":"a1","failure":"none"}`
	tests := []struct {
		ct     string
		status int
	}{
		{"", 415},
		{"text/plain", 415},
		{"application/x-www-form-urlencoded", 415},
		{"multipart/form-data; boundary=x", 415},
		{"application/jsonx", 415},
		{"application/json; charset=", 415},
		{"application/json", 200},
		{"Application/JSON; charset=utf-8", 200},
	}
	for _, tc := range tests {
		if st, b := ctlDo(t, url, tc.ct, "", body); st != tc.status {
			t.Errorf("Content-Type %q -> %d %s, want %d", tc.ct, st, b, tc.status)
		}
	}
}

func TestControlHost(t *testing.T) {
	s, _ := stackFor(t, config{nodes: nodeSpecs("a1")})
	url := "http://" + s.ctlAddr.String() + "/control"
	port := strconv.Itoa(s.ctlAddr.(*net.TCPAddr).Port)
	const body = `{"node":"a1","failure":"none"}`
	tests := []struct {
		host   string
		status int
	}{
		{"127.0.0.1:" + port, 200},
		{"127.0.0.2:" + port, 200},
		{"[::1]:" + port, 200},
		{"[::ffff:127.0.0.1]:" + port, 200},
		{"localhost:" + port, 200},
		{"LOCALHOST:" + port, 200},
		{"evil.example.com:" + port, 403},
		{"evil.example.com", 403},
		{"127.0.0.1.evil.example.com:" + port, 403},
		{"localhost.evil.example.com:" + port, 403},
		{"10.1.2.3:" + port, 403},
		{"8.8.8.8:" + port, 403},
		{"0.0.0.0:" + port, 403},
		// No port, another port, a port that only starts like the control port.
		{"127.0.0.1", 403},
		{"127.0.0.1:1", 403},
		{"127.0.0.1:" + port + "0", 403},
		{"[::1]", 403},
	}
	for _, tc := range tests {
		if st, b := ctlDo(t, url, "application/json", tc.host, body); st != tc.status {
			t.Errorf("Host %q -> %d %s, want %d", tc.host, st, b, tc.status)
		}
	}
	// Refused before the body is read, whatever the method and path.
	req, _ := http.NewRequest("GET", "http://"+s.ctlAddr.String()+"/anything", nil)
	req.Host = "evil.example.com:" + port
	resp, err := (&http.Client{Timeout: testkit.Wait}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Errorf("GET with a public Host -> %d", resp.StatusCode)
	}
}

func TestControlActivityNeedsAMessagingRole(t *testing.T) {
	cfg := config{nodes: []nodeSpec{{name: "a1", role: "Primary"}, {name: "m1", role: "Monitor"}}}
	s, _ := stackFor(t, cfg)
	url := "http://" + s.ctlAddr.String() + "/control"
	m1, a1 := s.nodes["m1"], s.nodes["a1"]
	beforeM, beforeA := m1.Script(), a1.Script()

	refused := []struct{ node, body string }{
		{"m1", `{"node":"m1","activity":"Local Active"}`},
		{"m1", `{"node":"m1","mate_activity":"Shutdown"}`},
		{"m1", `{"node":"m1","role":"Undefined","activity":"Local Active"}`},
		{"a1", `{"node":"a1","role":"Monitor","activity":"Local Active"}`},
		{"a1", `{"node":"a1","role":"Monitor","mate_activity":"Local Active","failure":"hang"}`},
	}
	for _, tc := range refused {
		st, body := httpDo(t, "POST", url, tc.body)
		if st != 400 || !strings.Contains(body, "Primary or Backup") {
			t.Errorf("%s -> %d %s", tc.body, st, body)
		}
	}
	if !reflect.DeepEqual(m1.Script(), beforeM) || !reflect.DeepEqual(a1.Script(), beforeA) {
		t.Error("a refused request changed a node")
	}
	// With a messaging role in the same request it works.
	if st, body := httpDo(t, "POST", url, `{"node":"m1","role":"Backup","activity":"Local Active"}`); st != 200 {
		t.Fatalf("role and activity together -> %d %s", st, body)
	}
	if got := m1.Script().Redundancy; got.Role != "Backup" || got.BackupActivity != "Local Active" || got.OmitBackupActivity {
		t.Errorf("redundancy = %+v", got)
	}
}
