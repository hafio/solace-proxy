package main

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/testkit"
)

func newTestEnv() (env, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	return defaultEnv(&stdout, &stderr), &stdout, &stderr
}

func TestDefaultEnv(t *testing.T) {
	e, _, _ := newTestEnv()
	if e.clock == nil || e.out == nil || e.loadSecret == nil || e.resolver == nil || e.dialer == nil ||
		e.listen == nil || e.dialTCP == nil || e.transparent == nil || e.requestWait <= 0 {
		t.Errorf("a default is missing: %+v", e)
	}
}

func TestDialWithin(t *testing.T) {
	dial := dialWithin(50 * time.Millisecond)
	l := testkit.Listen(t)
	conn, err := dial(t.Context(), l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	_ = conn.Close()
}

func TestRunDispatch(t *testing.T) {
	tests := []struct {
		name string
		args []string
		code int
		err  string
	}{
		{"no mode", nil, 2, "usage: labcapture"},
		{"help", []string{"-h"}, 0, "usage: labcapture"},
		{"long help", []string{"--help"}, 0, "scrub"},
		{"unknown mode", []string{"bogus"}, 2, `unknown mode "bogus"`},
		{"mode help", []string{"capture", "-h"}, 0, "-config"},
		{"tcp-probe help", []string{"tcp-probe", "-h"}, 0, "-config"},
		{"rest-probe help", []string{"rest-probe", "-h"}, 0, "-config"},
		{"sni-listen help", []string{"sni-listen", "-h"}, 0, "-bind"},
		{"forward help", []string{"forward", "-h"}, 0, "-bind"},
		{"scrub help", []string{"scrub", "-h"}, 0, "-map"},
		{"unknown flag", []string{"capture", "-bogus"}, 2, "bogus"},
		{"leftover argument", []string{"forward", "extra"}, 2, "unexpected argument"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e, _, stderr := newTestEnv()
			if code := run(t.Context(), tc.args, e); code != tc.code || !strings.Contains(stderr.String(), tc.err) {
				t.Errorf("exit %d, stderr %q; want exit %d with %q", code, stderr.String(), tc.code, tc.err)
			}
		})
	}
}

func TestRunFlagErrors(t *testing.T) {
	cfg := []string{"-config", "/etc/lab/lab.json", "-label", "steady", "-out", "/var/lab/out"}
	with := func(drop string, extra ...string) []string {
		var out []string
		for i := 0; i < len(cfg); i += 2 {
			if cfg[i] != drop {
				out = append(out, cfg[i], cfg[i+1])
			}
		}
		return append(out, extra...)
	}
	tests := []struct {
		name string
		mode string
		args []string
		want string
	}{
		{"no config", "capture", with("-config"), "-config is required"},
		{"no label", "capture", with("-label"), "-label is required"},
		{"no out", "capture", with("-out"), "-out is required"},
		{"relative config", "capture", with("-config", "-config", "lab.json"), "-config"},
		{"bad label", "capture", with("-label", "-label", "Bad Label"), "-label"},
		{"label with metacharacter", "capture", with("-label", "-label", "a;b"), "-label"},
		{"relative out", "capture", with("-out", "-out", "out"), "-out"},
		{"every without for", "capture", with("", "-every", "1s"), "go together"},
		{"for without every", "capture", with("", "-for", "1s"), "go together"},
		{"bad every", "capture", with("", "-every", "1x", "-for", "1s"), "-every"},
		{"zero every", "capture", with("", "-every", "0s", "-for", "1s"), "-every"},
		{"bad for", "capture", with("", "-every", "1s", "-for", "99h"), "-for"},
		{"for below every", "tcp-probe", with("", "-every", "2s", "-for", "1s"), "shorter than -every"},
		{"count on tcp-probe", "tcp-probe", with("", "-count", "2"), "-count"},
		{"count on rest-probe", "rest-probe", with("", "-count", "2"), "-count"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e, _, stderr := newTestEnv()
			if code := run(t.Context(), append([]string{tc.mode}, tc.args...), e); code != 2 || !strings.Contains(stderr.String(), tc.want) {
				t.Errorf("exit %d, stderr %q; want exit 2 with %q", code, stderr.String(), tc.want)
			}
		})
	}
}

func TestRunConfigErrorsExitOne(t *testing.T) {
	dir := t.TempDir()
	for _, mode := range []string{"capture", "tcp-probe", "rest-probe"} {
		t.Run(mode, func(t *testing.T) {
			e, _, stderr := newTestEnv()
			args := []string{mode, "-config", filepath.Join(dir, "missing.json"), "-label", "x", "-out", filepath.Join(dir, "out")}
			if code := run(t.Context(), args, e); code != 1 || !strings.Contains(stderr.String(), "open the lab config") {
				t.Errorf("exit %d, stderr %q", code, stderr.String())
			}
		})
	}
}

func TestUsageErrorUnwrap(t *testing.T) {
	inner := errors.New("inner")
	if err := error(&usageError{err: inner}); !errors.Is(err, inner) || err.Error() != "inner" {
		t.Errorf("usageError does not unwrap: %v", err)
	}
}

func TestRunMain(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := runMain(nil, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), "usage: labcapture") {
		t.Errorf("no mode: exit %d, stderr %q", code, stderr.String())
	}
	stderr.Reset()
	if code := runMain([]string{"-h"}, &stdout, &stderr); code != 0 || !strings.Contains(stderr.String(), "scrub") {
		t.Errorf("help: exit %d, stderr %q", code, stderr.String())
	}
}
