package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/config"
	"github.com/hafio/solace-proxy/internal/model"
)

func runArgs(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := execute(args, model.BuildInfo{Version: "v9.9.9", Commit: "deadbeef"}, env{}, &out, &errb)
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

// appEnv is an env whose application calls record what they were given and
// answer with the given errors.
func appEnv(runErr, healthErr error, gotPath *string, gotInfo *model.BuildInfo) env {
	return env{
		run: func(info model.BuildInfo, path string) error {
			*gotPath, *gotInfo = path, info
			return runErr
		},
		health: func(path string) error {
			*gotPath = path
			return healthErr
		},
	}
}

func TestRunPassesTheConfigPathAndBuildAndExitsByTheResult(t *testing.T) {
	var path string
	var info model.BuildInfo
	var out, errb bytes.Buffer
	build := model.BuildInfo{Version: "v9.9.9", Commit: "deadbeef"}
	if code := execute([]string{"run", "--config", "/x.yaml"}, build, appEnv(nil, nil, &path, &info), &out, &errb); code != 0 ||
		path != "/x.yaml" || info != build || out.Len() != 0 || errb.Len() != 0 {
		t.Fatalf("clean stop: code %d, path %q, info %+v, stdout %q, stderr %q", code, path, info, out.String(), errb.String())
	}
	execute([]string{"run"}, build, appEnv(nil, nil, &path, &info), &out, &errb)
	if path != defaultConfigPath {
		t.Fatalf("default path = %q, want %q", path, defaultConfigPath)
	}
	code := execute([]string{"run"}, build, appEnv(errors.New("bind failed"), nil, &path, &info), &out, &errb)
	if code != 1 || !strings.Contains(errb.String(), "run: bind failed") {
		t.Fatalf("failed start: code %d, stderr %q", code, errb.String())
	}
}

func TestHealthcheckExitCodes(t *testing.T) {
	var path string
	var info model.BuildInfo
	var out, errb bytes.Buffer
	if code := execute([]string{"healthcheck", "--config", "/h.yaml"}, model.BuildInfo{}, appEnv(nil, nil, &path, &info), &out, &errb); code != 0 ||
		path != "/h.yaml" || out.String() != "ready\n" || errb.Len() != 0 {
		t.Fatalf("ready: code %d, path %q, stdout %q, stderr %q", code, path, out.String(), errb.String())
	}
	out.Reset()
	code := execute([]string{"healthcheck"}, model.BuildInfo{}, appEnv(nil, errors.New("answered 503"), &path, &info), &out, &errb)
	if code != 1 || out.Len() != 0 || !strings.Contains(errb.String(), "answered 503") || path != defaultConfigPath {
		t.Fatalf("not ready: code %d, path %q, stdout %q, stderr %q", code, path, out.String(), errb.String())
	}
}

func TestRunAndHealthcheckRejectABadCommandLine(t *testing.T) {
	var path string
	var info model.BuildInfo
	for _, cmd := range []string{"run", "healthcheck"} {
		var out, errb bytes.Buffer
		e := appEnv(errors.New("must not be called"), errors.New("must not be called"), &path, &info)
		if code := execute([]string{cmd, "--bogus"}, model.BuildInfo{}, e, &out, &errb); code != 2 || !strings.Contains(errb.String(), "bogus") {
			t.Fatalf("%s --bogus: code %d, stderr %q", cmd, code, errb.String())
		}
		errb.Reset()
		if code := execute([]string{cmd, "extra"}, model.BuildInfo{}, e, &out, &errb); code != 2 || !strings.Contains(errb.String(), `unexpected argument "extra"`) {
			t.Fatalf("%s extra: code %d, stderr %q", cmd, code, errb.String())
		}
		if out.Len() != 0 {
			t.Fatalf("%s wrote to stdout: %q", cmd, out.String())
		}
	}
}

func TestHealthcheckOutputWriteFailureExitsOne(t *testing.T) {
	var path string
	var info model.BuildInfo
	var errb bytes.Buffer
	if code := execute([]string{"healthcheck"}, model.BuildInfo{}, appEnv(nil, nil, &path, &info), brokenWriter{}, &errb); code != 1 {
		t.Fatalf("code %d, want 1", code)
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

// brokenWriter fails every write, as a closed pipe does.
type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestVersionOutputWriteFailureExitsOne(t *testing.T) {
	info := model.BuildInfo{Version: "v9.9.9", Commit: "deadbeef"}
	for _, arg := range []string{"--version", "version"} {
		var errb bytes.Buffer
		if code := execute([]string{arg}, info, env{}, brokenWriter{}, &errb); code != 1 {
			t.Fatalf("%s: got code %d, want 1", arg, code)
		}
	}
}

func TestDiagnosticWriteFailureKeepsExitCode(t *testing.T) {
	info := model.BuildInfo{Version: "v9.9.9", Commit: "deadbeef"}
	var out bytes.Buffer
	for _, args := range [][]string{nil, {"bogus"}, {"run", "--bogus"}} {
		if code := execute(args, info, env{}, &out, brokenWriter{}); code != 2 || out.Len() != 0 {
			t.Fatalf("%v: got code %d, stdout %q, want 2 and empty", args, code, out.String())
		}
	}
}

func TestDefaultLinkTimeValues(t *testing.T) {
	if version != "dev" || commit != "unknown" {
		t.Fatalf("defaults changed: version %q, commit %q", version, commit)
	}
}

const haConfig = `version: 1
mode: ha
group: emea-prod
sites:
  - name: site-a
    nodes:
      - { name: a1, host: broker-a1.dc1.example.internal }
      - { name: a2, host: broker-a2.dc1.example.internal }
probes:
  semp:
    username_file: /run/secrets/semp-username
    password_file: /run/secrets/semp-password
listeners:
  - { name: smf, bind: "0.0.0.0:55555", protocol: tcp, backend_port: 55555 }
`

// redirect makes a reader that opens the real path in to for each path in
// from, so a test can name the fixed paths of the examples and use temp files.
func redirect[T any](read func(string) (T, error), to map[string]string) func(string) (T, error) {
	return func(path string) (T, error) {
		if actual, ok := to[path]; ok {
			path = actual
		}
		return read(path)
	}
}

func fileEnv(doc string, onRead *string) env {
	return env{readFile: func(path string) ([]byte, error) {
		if onRead != nil {
			*onRead = path
		}
		return []byte(doc), nil
	}}
}

func checkConfigRun(t *testing.T, e env, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := execute(append([]string{"check-config"}, args...), model.BuildInfo{}, e, &out, &errb)
	return code, out.String(), errb.String()
}

func TestCheckConfigWithoutFilesNeverReadsTheSecrets(t *testing.T) {
	// The zero Reader has no functions: a read of a secret would panic.
	code, out, errs := checkConfigRun(t, fileEnv(haConfig, nil), "--config", "/etc/x.yaml")
	if code != 0 || errs != "" {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	for _, want := range []string{
		`config ok: mode ha, group "emea-prod", 1 site, 2 nodes, 0 VPNs, 1 listener`,
		"requests asked of every node per round: show redundancy\n",
		"round close: 2s after the tick",
		"files: not checked; add --files",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout lacks %q:\n%s", want, out)
		}
	}
}

func TestCheckConfigDefaultsToTheImagePath(t *testing.T) {
	var read string
	if code, _, errs := checkConfigRun(t, fileEnv(haConfig, &read)); code != 0 {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if read != defaultConfigPath {
		t.Fatalf("read %q, want %q", read, defaultConfigPath)
	}
}

func TestCheckConfigWithFiles(t *testing.T) {
	dir := t.TempDir()
	user, pass := filepath.Join(dir, "user"), filepath.Join(dir, "pass")
	if err := os.WriteFile(user, []byte("semp-user\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pass, []byte("semp-password\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e := fileEnv(haConfig, nil)
	e.files = config.OSReader()
	e.files.Secret = redirect(e.files.Secret, map[string]string{
		"/run/secrets/semp-username": user,
		"/run/secrets/semp-password": pass,
	})
	code, out, errs := checkConfigRun(t, e, "--config", "/etc/x.yaml", "--files")
	if code != 0 || !strings.Contains(out, "files: ok;") || strings.Contains(out+errs, "semp-password") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}

	// A file that cannot be read fails the check, naming the key and the path.
	e.files.Secret = redirect(config.OSReader().Secret, map[string]string{
		"/run/secrets/semp-username": user,
		"/run/secrets/semp-password": filepath.Join(dir, "absent"),
	})
	code, out, errs = checkConfigRun(t, e, "--config", "/etc/x.yaml", "--files")
	if code != 1 || out != "" || !strings.Contains(errs, "probes.semp.password_file") || strings.Contains(errs, "probes.semp.username_file") ||
		!strings.Contains(errs, "a file of") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errs)
	}
}

func TestCheckConfigReportsEveryProblemAndExitsOne(t *testing.T) {
	bad := strings.Replace(haConfig, "mode: ha", "mode: ha\ncolour: red", 1)
	bad = strings.Replace(bad, "    password_file: /run/secrets/semp-password\n", "", 1)
	code, out, errs := checkConfigRun(t, fileEnv(bad, nil), "--config", "/etc/x.yaml")
	if code != 1 || out != "" {
		t.Fatalf("code %d, stdout %q", code, out)
	}
	for _, want := range []string{`"colour": unknown key`, "probes.semp.password_file (value not shown)", "has problems"} {
		if !strings.Contains(errs, want) {
			t.Errorf("stderr lacks %q:\n%s", want, errs)
		}
	}
}

func TestCheckConfigUnreadableFileAndBadCommandLine(t *testing.T) {
	e := env{readFile: func(string) ([]byte, error) { return nil, errors.New("open: no such file or directory") }}
	if code, _, errs := checkConfigRun(t, e, "--config", "/nope.yaml"); code != 1 || !strings.Contains(errs, `cannot read the config file "/nope.yaml"`) {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
	if code, _, errs := checkConfigRun(t, e, "--bogus"); code != 2 || !strings.Contains(errs, "bogus") {
		t.Fatalf("unknown flag: code %d, stderr %q", code, errs)
	}
	if code, _, errs := checkConfigRun(t, e, "extra"); code != 2 || !strings.Contains(errs, `unexpected argument "extra"`) {
		t.Fatalf("positional: code %d, stderr %q", code, errs)
	}
}

func TestCheckConfigOutputWriteFailureExitsOne(t *testing.T) {
	var errb bytes.Buffer
	if code := execute([]string{"check-config"}, model.BuildInfo{}, fileEnv(haConfig, nil), brokenWriter{}, &errb); code != 1 {
		t.Fatalf("code %d, want 1", code)
	}
}

func TestOSEnvHasEveryFunction(t *testing.T) {
	e := osEnv()
	if e.readFile == nil || e.files.Secret == nil || e.files.File == nil || e.run == nil || e.health == nil {
		t.Fatalf("osEnv = %+v", e)
	}
}

func TestOSEnvReadsTheConfigWithTheBoundedReader(t *testing.T) {
	// A directory is no config file: check-config says so and exits 1, it does
	// not try to read it.
	dir := t.TempDir()
	code, _, errs := checkConfigRun(t, osEnv(), "--config", dir)
	if code != 1 || !strings.Contains(errs, "is not a regular file") {
		t.Fatalf("code %d, stderr %q", code, errs)
	}
}
