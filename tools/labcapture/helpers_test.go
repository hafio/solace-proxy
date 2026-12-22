package main

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// syncBuf is a buffer a test can read while a mode still writes to it.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// harness is a lab of fake brokers, a lab.json and an env on the real clock
// with short waits.
type harness struct {
	t       *testing.T
	env     env
	stdout  *syncBuf
	stderr  *syncBuf
	dir     string
	out     string
	cfg     labConfig
	cfgPath string
	nodes   []*fakebroker.Node
}

// newHarness starts n fake nodes on loopback and writes their lab.json.
func newHarness(t *testing.T, n int) *harness {
	t.Helper()
	h := &harness{t: t, stdout: &syncBuf{}, stderr: &syncBuf{}, dir: tempDir(t)}
	h.out = filepath.Join(h.dir, "out")
	h.env = defaultEnv(h.stdout, h.stderr)
	h.env.requestWait = 10 * time.Second
	h.env.firstByteWait = 100 * time.Millisecond
	h.cfg = labConfig{
		Semp: sempConf{UserFile: h.write("semp-user", fakebroker.DefaultUsername), PasswordFile: h.write("semp-pass", fakebroker.DefaultPassword)},
		VPNs: []vpnConf{{Name: "default"}, {Name: "#config-sync"}},
	}
	for i := 1; i <= n; i++ {
		node := fakebroker.New(testkit.NewFakeClock(time.Time{}), nil)
		l := testkit.Listen(t)
		if err := node.Start(l); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = node.Close() })
		h.nodes = append(h.nodes, node)
		host, port := splitAddr(t, testkit.Addr(l))
		h.cfg.Nodes = append(h.cfg.Nodes, nodeConf{Name: "a" + strconv.Itoa(i), Host: host, SempPort: port, SempScheme: "http"})
	}
	h.writeConfig()
	return h
}

// tempDir is t.TempDir under a name that passes the path rule. The temp
// directory of a Windows runner is a short name (RUNNER~1), which the rule
// refuses: the long name of the same directory is used.
func tempDir(t *testing.T) string {
	t.Helper()
	long, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return long
}

// write stores a file in the harness directory and returns its path.
func (h *harness) write(name, content string) string {
	h.t.Helper()
	return writeTestFile(h.t, h.dir, name, content)
}

func writeTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func (h *harness) writeConfig() {
	h.t.Helper()
	data, err := json.Marshal(h.cfg)
	if err != nil {
		h.t.Fatal(err)
	}
	h.cfgPath = filepath.Join(h.dir, "lab.json")
	if err := os.WriteFile(h.cfgPath, data, 0o600); err != nil {
		h.t.Fatal(err)
	}
}

// run runs a mode to its end.
func (h *harness) run(args ...string) int {
	h.t.Helper()
	return run(context.Background(), args, h.env)
}

// capture runs `capture` with the flags of the harness plus extra ones.
func (h *harness) capture(label string, extra ...string) int {
	h.t.Helper()
	return h.run(append([]string{"capture", "-config", h.cfgPath, "-label", label, "-out", h.out}, extra...)...)
}

// labDir is the directory the files of a label are in.
func (h *harness) labDir(label string) string { return filepath.Join(h.out, label) }

func splitAddr(t *testing.T, addr string) (string, int) {
	t.Helper()
	host, p, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(p)
	if err != nil {
		t.Fatal(err)
	}
	return host, port
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// files returns the paths in dir that match the glob pattern.
func files(t *testing.T, dir, pattern string) []string {
	t.Helper()
	m, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// exchanges reads every stored exchange of a node and kind, oldest first.
func exchanges(t *testing.T, dir, node, kind string) []exchange {
	t.Helper()
	var out []exchange
	for _, p := range files(t, dir, "*_"+node+"_"+kind+"*.json") {
		var ex exchange
		readJSON(t, p, &ex)
		out = append(out, ex)
	}
	return out
}

func readManifest(t *testing.T, dir string) manifest {
	t.Helper()
	var m manifest
	found := files(t, dir, "*_manifest.json")
	if len(found) != 1 {
		t.Fatalf("%d manifests in %s, want 1", len(found), dir)
	}
	readJSON(t, found[0], &m)
	return m
}

// allOutput returns the text of every file under dir.
func allOutput(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	entries, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range entries {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(data)
	}
	return b.String()
}

// waitFor polls until buf holds text, or fails the test.
func waitFor(t *testing.T, buf *syncBuf, text string) {
	t.Helper()
	deadline := time.Now().Add(testkit.Wait)
	for !strings.Contains(buf.String(), text) {
		if time.Now().After(deadline) {
			t.Fatalf("output never held %q; it is:\n%s", text, buf.String())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// goRun runs a mode in the background and returns a stop function that
// cancels it and returns the exit code.
func goRun(h *harness, args ...string) (stop func() int) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan int, 1)
	go func() { done <- run(ctx, args, h.env) }()
	return func() int {
		cancel()
		select {
		case code := <-done:
			return code
		case <-time.After(testkit.Wait):
			h.t.Fatal("the mode did not stop after its context ended")
			return -1
		}
	}
}

// listenerFor makes env.listen hand out l whatever address is asked.
func listenerFor(l net.Listener) func(network, address string) (net.Listener, error) {
	return func(string, string) (net.Listener, error) { return l, nil }
}

// failingListener is a listener whose Accept fails at once.
type failingListener struct{ net.Listener }

func (failingListener) Accept() (net.Conn, error) {
	return nil, errors.New("accept refused for the test")
}

func (failingListener) Close() error { return nil }

func (failingListener) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 55443} }

// pemOf returns the PEM of the certificate a TLS test server presents.
func pemOf(srv *httptest.Server) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
}

// expectPipeClosed expects the read side of a net.Pipe end to see io.EOF. It
// reads in a goroutine because a pipe end refuses SetReadDeadline once its
// peer is closed, so testkit.ExpectClosed cannot be used on a pipe.
func expectPipeClosed(t *testing.T, c net.Conn) {
	t.Helper()
	res := make(chan error, 1)
	go func() {
		_, err := c.Read(make([]byte, 1))
		res <- err
	}()
	select {
	case err := <-res:
		if !errors.Is(err, io.EOF) {
			t.Errorf("read = %v, want io.EOF", err)
		}
	case <-time.After(testkit.Wait):
		t.Fatal("the pipe was not closed")
	}
}
