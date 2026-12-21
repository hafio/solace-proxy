//go:build !linux

package main

import (
	"strings"
	"testing"
)

func TestTransparentRefusedOffLinux(t *testing.T) {
	e, _, stderr := newTestEnv()
	args := []string{"forward", "-bind", "127.0.0.1:55443", "-to", "broker.lab.test:55443", "-transparent"}
	if code := run(t.Context(), args, e); code != 2 || !strings.Contains(stderr.String(), "not supported") {
		t.Errorf("exit %d, stderr %q", code, stderr.String())
	}
	if _, _, err := platformTransparent(); err == nil {
		t.Error("platformTransparent must refuse")
	}
}
