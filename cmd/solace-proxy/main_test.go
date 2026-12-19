package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

func runArgs(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := execute(args, model.BuildInfo{Version: "v9.9.9", Commit: "deadbeef"}, &out, &errb)
	return code, out.String(), errb.String()
}

func TestVersionFlagPrintsVersionAlone(t *testing.T) {
	code, out, _ := runArgs(t, "--version")
	if code != 0 || out != "v9.9.9\n" {
		t.Fatalf("got code %d, stdout %q", code, out)
	}
}

func TestVersionSubcommandPrintsTwoLines(t *testing.T) {
	code, out, _ := runArgs(t, "version")
	if code != 0 || out != "version v9.9.9\ncommit deadbeef\n" {
		t.Fatalf("got code %d, stdout %q", code, out)
	}
}

func TestUnimplementedCommandsExitTwo(t *testing.T) {
	for _, cmd := range []string{"run", "check-config", "healthcheck"} {
		code, out, errs := runArgs(t, cmd, "--config", "x.yaml")
		if code != 2 || out != "" || !strings.Contains(errs, cmd+": not implemented yet") {
			t.Fatalf("%s: got code %d, stdout %q, stderr %q", cmd, code, out, errs)
		}
	}
}

func TestNoCommandAndUnknownCommandExitTwo(t *testing.T) {
	if code, _, errs := runArgs(t); code != 2 || !strings.Contains(errs, "no command given") {
		t.Fatalf("no args: code %d, stderr %q", code, errs)
	}
	if code, _, errs := runArgs(t, "bogus"); code != 2 || !strings.Contains(errs, `"bogus"`) {
		t.Fatalf("unknown: code %d, stderr %q", code, errs)
	}
}

func TestDefaultLinkTimeValues(t *testing.T) {
	if version != "dev" || commit != "unknown" {
		t.Fatalf("defaults changed: version %q, commit %q", version, commit)
	}
}
