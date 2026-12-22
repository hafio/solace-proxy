package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/fakebroker"
)

func TestRunMainShowsHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := runMain([]string{"-h"}, &out, &errOut); code != exitOK || !strings.Contains(errOut.String(), "-target") {
		t.Fatalf("code %d, %q", code, errOut.String())
	}
}

func TestRunRefusesABadCommandLine(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run(context.Background(), []string{"-target", "nowhere"}, defaultEnv(&out, &errOut))
	if code != exitUsage || !strings.Contains(errOut.String(), "loadgen: ") {
		t.Fatalf("code %d, %q", code, errOut.String())
	}
}

func TestRunFailsWhenItCannotStartOrReport(t *testing.T) {
	broken := errors.New("broken")
	addr := backend(t, fakebroker.BackendEcho, "a1")
	for _, tc := range []struct {
		want   string
		change func(*env)
		args   []string
		stdout []string // what must not be lost with the files
	}{
		{"read -tls-ca", nil, []string{"-tls", "-tls-ca", filepath.Join(outDir(t), "missing.pem")}, nil},
		{"create the sample file", func(e *env) {
			e.create = func(string) (io.WriteCloser, error) { return nil, broken }
		}, nil, nil},
		{"write the report", func(e *env) {
			e.writeFile = func(string, []byte) error { return broken }
		}, []string{"-duration", "1ms"}, []string{`"attempts"`, `"latency"`}},
	} {
		r := startRun(t, tc.change, append([]string{"-target", addr, "-connections", "1"}, tc.args...)...)
		r.exit(t, exitFailed)
		if !strings.Contains(r.stderr.String(), tc.want) {
			t.Errorf("stderr %q, want %q", r.stderr, tc.want)
		}
		for _, want := range tc.stdout {
			if !strings.Contains(r.stdout.String(), want) {
				t.Errorf("stdout %q lacks %s", r.stdout, want)
			}
		}
	}
}

func TestRunCountsADialErrorFromTheDialer(t *testing.T) {
	r := startRun(t, func(e *env) {
		e.dial = func(context.Context, netip.Addr, string) (tcpConn, error) { return nil, errnoPortExhausted }
	}, "-target", "192.0.2.10:55555", "-connections", "1", "-retry-delay", "1m")
	r.ev.wait(t, eventFailed, 1)
	rep := r.stop(t, exitFailed)
	wantCounts(t, rep.Connections.Errors, map[string]int64{"port-exhausted": 1})
}

func TestSystemDialReportsItsError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c, err := systemDial(ctx, netip.Addr{}, "127.0.0.1:1024")
	if err == nil || c != nil {
		t.Fatalf("%v, %v", c, err)
	}
}

// An address of another host is found before the run, not one dial at a
// time and under the name of port exhaustion.
func TestRunRefusesASourceAddressThisHostLacks(t *testing.T) {
	r := startRun(t, func(e *env) {
		e.dial = func(context.Context, netip.Addr, string) (tcpConn, error) {
			t.Error("dialled")
			return nil, errors.New("not to be called")
		}
	}, "-target", "192.0.2.10:55555", "-source-addr", "192.0.2.1")
	r.exit(t, exitFailed)
	if !strings.Contains(r.stderr.String(), "-source-addr 192.0.2.1:") {
		t.Fatalf("stderr %q", r.stderr)
	}
}

func TestRunKeepsTheFirstErrorText(t *testing.T) {
	r := startRun(t, func(e *env) {
		e.dial = func(context.Context, netip.Addr, string) (tcpConn, error) { return nil, errors.New("no such family") }
	}, "-target", "192.0.2.10:55555", "-connections", "1", "-retry-delay", "1m")
	r.ev.wait(t, eventFailed, 1)
	rep := r.stop(t, exitFailed)
	if rep.Connections.FirstErrors["connect-other"] != "no such family" {
		t.Fatalf("texts %v", rep.Connections.FirstErrors)
	}
	if !strings.Contains(r.stderr.String(), "no such family") {
		t.Fatalf("stderr %q", r.stderr)
	}
}
