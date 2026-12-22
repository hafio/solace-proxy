package main

import (
	"crypto/tls"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
)

const tlsName = "broker.example.internal"

// tlsBackend serves TLS with a certificate for tlsName and localhost, writes
// greeting first and then echoes. It returns its address, the CA file and a
// function that returns how often each server name was asked for.
func tlsBackend(t *testing.T, greeting string) (string, string, func() map[string]int) {
	t.Helper()
	cert, pem, err := fakebroker.SelfSignedCert(model.NewSystemClock(), tlsName, "localhost")
	if err != nil {
		t.Fatal(err)
	}
	ca := filepath.Join(outDir(t), "ca.pem")
	if err := os.WriteFile(ca, pem, 0o600); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	names := map[string]int{}
	cfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
		GetConfigForClient: func(h *tls.ClientHelloInfo) (*tls.Config, error) {
			mu.Lock()
			defer mu.Unlock()
			names[h.ServerName]++
			return &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}, nil
		},
	}
	addr := serve(t, func(c *net.TCPConn) {
		s := tls.Server(c, cfg)
		defer func() { _ = c.Close() }()
		if _, err := io.WriteString(s, greeting); err != nil {
			return
		}
		_, _ = io.Copy(s, s)
	})
	return addr, ca, func() map[string]int {
		mu.Lock()
		defer mu.Unlock()
		out := map[string]int{}
		for k, v := range names {
			out[k] = v
		}
		return out
	}
}

func TestRunTLSWithSNIVerifiesAndEchoes(t *testing.T) {
	addr, ca, names := tlsBackend(t, "")
	r := startRun(t, nil, "-target", addr, "-tls", "-sni", tlsName, "-tls-ca", ca, "-connections", "100",
		"-ramp", "0", "-msg-interval", "10ms")
	r.ev.wait(t, eventEstablished, 100)
	r.ev.wait(t, eventEcho, 100)
	rep := r.stop(t, exitOK)
	if got := names()[tlsName]; got != 100 {
		t.Fatalf("server name %s asked %d times: %v", tlsName, got, names())
	}
	s := rep.Settings
	if !s.TLS || s.SNI != tlsName || s.CAFile != ca || s.VerifyDisabled {
		t.Fatalf("settings %+v", s)
	}
	wantCounts(t, rep.Connections.Errors, nil)
	wantCounts(t, rep.Connections.Unexpected, nil)
}

func TestRunTLSSendsTheTargetHostAsServerName(t *testing.T) {
	addr, ca, names := tlsBackend(t, "")
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	r := startRun(t, nil, "-target", "localhost:"+port, "-tls", "-tls-ca", ca, "-connections", "1")
	r.ev.wait(t, eventEstablished, 1)
	r.stop(t, exitOK)
	if names()["localhost"] != 1 {
		t.Fatalf("server names %v", names())
	}
}

func TestRunTLSWithoutVerificationSaysSo(t *testing.T) {
	addr, _, _ := tlsBackend(t, "")
	r := startRun(t, nil, "-target", addr, "-tls", "-tls-insecure-skip-verify", "-connections", "1")
	r.ev.wait(t, eventEstablished, 1)
	rep := r.stop(t, exitOK)
	md, err := os.ReadFile(r.out + ".md")
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Settings.VerifyDisabled || !strings.Contains(string(md), "certificate verification disabled: true") {
		t.Fatalf("settings %+v\n%s", rep.Settings, md)
	}
}

func TestRunTLSAnnounceWaitsForTheNodeLine(t *testing.T) {
	addr, ca, _ := tlsBackend(t, "a1\n")
	r := startRun(t, nil, "-target", addr, "-tls", "-sni", tlsName, "-tls-ca", ca, "-connections", "1",
		"-expect", "announce")
	r.ev.wait(t, eventEstablished, 1)
	rep := r.stop(t, exitOK)
	if rep.Nodes["a1"].Connections != 1 {
		t.Fatalf("nodes %+v", rep.Nodes)
	}
}

func TestRunTLSHandshakeFailures(t *testing.T) {
	// hello reads the ClientHello, so that what follows meets no unread
	// data.
	hello := func(then func(c *net.TCPConn)) func(*net.TCPConn) {
		return func(c *net.TCPConn) {
			buf := make([]byte, 16<<10)
			if _, err := c.Read(buf); err != nil {
				return
			}
			then(c)
		}
	}
	good, ca, _ := tlsBackend(t, "")
	for _, tc := range []struct {
		kind string
		args []string
	}{
		{"tls-certificate", []string{"-target", good, "-tls", "-sni", "other.example.internal", "-tls-ca", ca}},
		{"proxy-refused", []string{"-target", serve(t, hello(reset)), "-tls"}},
		{"closed-early", []string{"-target", serve(t, hello(func(c *net.TCPConn) { _ = c.CloseWrite() })), "-tls"}},
		{"confirm-timeout", []string{"-target", serve(t, hello(func(c *net.TCPConn) {
			_, _ = io.Copy(io.Discard, c)
		})), "-tls", "-connect-timeout", "1s"}},
		{"tls-other", []string{"-target", serve(t, hello(func(c *net.TCPConn) {
			_, _ = c.Write([]byte("this is not TLS\r\n"))
			_, _ = io.Copy(io.Discard, c)
		})), "-tls"}},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			r := startRun(t, nil, append(tc.args, "-connections", "1", "-retry-delay", "1m")...)
			r.ev.wait(t, eventFailed, 1)
			rep := r.stop(t, exitFailed)
			wantCounts(t, rep.Connections.Errors, map[string]int64{tc.kind: 1})
		})
	}
}

func TestTLSSettings(t *testing.T) {
	read := func(data string, err error) func(string) ([]byte, error) {
		return func(string) ([]byte, error) { return []byte(data), err }
	}
	cfg, err := tlsFor(options{}, nil)
	if cfg != nil || err != nil {
		t.Fatalf("without -tls: %v %v", cfg, err)
	}
	cfg, err = tlsFor(options{useTLS: true}, nil)
	if err != nil || cfg.InsecureSkipVerify || cfg.RootCAs != nil || cfg.MinVersion != tls.VersionTLS12 {
		t.Fatalf("defaults: %+v %v", cfg, err)
	}
	broken := errors.New("broken")
	if _, err := tlsFor(options{useTLS: true, caFile: "/x/ca.pem"}, read("", broken)); !errors.Is(err, broken) {
		t.Fatalf("read error: %v", err)
	}
	_, err = tlsFor(options{useTLS: true, caFile: "/x/ca.pem"}, read("nothing", nil))
	if err == nil || !strings.Contains(err.Error(), "no PEM certificate") {
		t.Fatalf("bad PEM: %v", err)
	}
	if got := serverName(cfg, "", "host.example.internal").ServerName; got != "host.example.internal" {
		t.Fatalf("server name %q", got)
	}
	if got := serverName(cfg, "sni.example.internal", "host.example.internal").ServerName; got != "sni.example.internal" {
		t.Fatalf("server name %q", got)
	}
	if cfg.ServerName != "" {
		t.Fatal("the base config was changed")
	}
}
