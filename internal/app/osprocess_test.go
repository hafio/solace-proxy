package app

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

func TestOSProcessHasEverySeam(t *testing.T) {
	p, done := OSProcess(model.BuildInfo{Version: "v1", Commit: "c"}, "/etc/x.yaml")
	defer done()
	if err := p.validate(); err != nil {
		t.Fatalf("OSProcess is incomplete: %v", err)
	}
	if p.Signals == nil || p.Build.Version != "v1" || p.ConfigPath != "/etc/x.yaml" {
		t.Fatalf("OSProcess = %+v", p)
	}
	if host, err := p.Hostname(); err != nil || host == "" {
		t.Errorf("Hostname = %q, %v", host, err)
	}
	// The sys reads run on every system: on Linux they read /proc, elsewhere
	// they report "not supported".
	_, _ = p.Sys.FdLimit()
	_, _ = p.Sys.PortRange()
	_, _ = p.Sys.Pipe()
	_, _ = p.Sys.Somaxconn()
	if rt := p.Sys.Runtime(); rt.MaxProcs < 1 {
		t.Errorf("Runtime = %+v", rt)
	}
}

func TestOSListenBindsAndReportsAFailureAsAnError(t *testing.T) {
	p, done := OSProcess(model.BuildInfo{}, "/x")
	defer done()
	sock, err := p.Listen(context.Background(), "127.0.0.1:0", model.KeepaliveLeg{Idle: 15e9, Interval: 5e9, Count: 3})
	if err != nil || sock == nil {
		t.Fatalf("Listen = %v, %v", sock, err)
	}
	taken := sock.Addr().String()
	defer func() { _ = sock.Close() }()
	if s, err := p.Listen(context.Background(), taken, model.KeepaliveLeg{Idle: 15e9, Interval: 5e9, Count: 3}); err == nil || s != nil || !strings.Contains(err.Error(), taken) {
		t.Fatalf("a second bind of %s = %v, %v, want an error that names it and no socket", taken, s, err)
	}
}

func TestRunOSAndHealthcheckOSFailOnAMissingConfig(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent.yaml")
	if err := RunOS(model.BuildInfo{}, missing); err == nil || !strings.Contains(err.Error(), missing) {
		t.Errorf("RunOS = %v, want an error that names the file", err)
	}
	if err := HealthcheckOS(missing); err == nil || !strings.Contains(err.Error(), missing) {
		t.Errorf("HealthcheckOS = %v, want an error that names the file", err)
	}
}

func TestHealthcheckOSAsksARunningEndpoint(t *testing.T) {
	// Nothing listens on the admin address of the config, so the real Get
	// fails; the command names the URL it asked.
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := free.Addr().String()
	_ = free.Close()
	path := filepath.Join(t.TempDir(), "config.yaml")
	cfg := strings.Replace(baseConfig, "127.0.0.1:9900", addr, 1)
	if err := os.WriteFile(path, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := HealthcheckOS(path); err == nil || !strings.Contains(err.Error(), "http://"+addr+"/readyz") {
		t.Errorf("HealthcheckOS = %v, want a failure that names http://%s/readyz", err, addr)
	}
}

func TestOSProcessReadsTheConfigWithTheBoundedReader(t *testing.T) {
	p, done := OSProcess(model.BuildInfo{}, "/x")
	defer done()
	if _, err := p.ReadFile(t.TempDir()); err == nil || !strings.Contains(err.Error(), "is not a regular file") {
		t.Fatalf("a directory as config file: %v", err)
	}
}
