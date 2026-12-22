package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// fullMap holds one entry of every class; each real text is a made-up one.
func fullMap() scrubMap {
	return scrubMap{
		Hosts:           map[string]string{"real-host.corp.example": "broker-a.lab.test"},
		Addresses:       map[string]string{"203.0.113.77": "192.0.2.10"},
		RouterNames:     map[string]string{"real-router": "router-1"},
		VPNNames:        map[string]string{"real-vpn": "default"},
		ClientUsernames: map[string]string{"real-client-user": "client-user-1"},
		ClientNames:     map[string]string{"real-client-name": "client-1"},
		QueueNames:      map[string]string{"real-queue": "queue-1"},
		TopicNames:      map[string]string{"real/topic/tree": "topic-1"},
		CertSubjects:    map[string]string{"CN=Real Broker, O=Real Corp": "CN=lab"},
		SerialNumbers:   map[string]string{"SN-REAL-0001": "SN-LAB-0001"},
		LicenceDetails:  map[string]string{"Real Corp Licence 42": "Lab Licence"},
	}
}

func writeMap(t *testing.T, dir string, m scrubMap) string {
	t.Helper()
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "map.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func runScrubMode(t *testing.T, mapFile, in, out string) (int, string, string) {
	t.Helper()
	e, stdout, stderr := newTestEnv()
	code := run(t.Context(), []string{"scrub", "-map", mapFile, "-in", in, "-out", out}, e)
	return code, stdout.String(), stderr.String()
}

func TestScrubEveryClass(t *testing.T) {
	dir := tempDir(t)
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	if err := os.MkdirAll(filepath.Join(in, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	reals := []string{"real-host.corp.example", "203.0.113.77", "real-router", "real-vpn", "real-client-user",
		"real-client-name", "real-queue", "real/topic/tree", "CN=Real Broker, O=Real Corp", "SN-REAL-0001", "Real Corp Licence 42"}
	fake := []string{"broker-a.lab.test", "192.0.2.10", "router-1", "default", "client-user-1",
		"client-1", "queue-1", "topic-1", "CN=lab", "SN-LAB-0001", "Lab Licence"}
	body := strings.Join(reals, "\n") + "\nreal-host.corp.example again\n"
	for _, name := range []string{"a.json", "sub/b.log", "real-router_run.txt"} {
		if err := os.WriteFile(filepath.Join(in, filepath.FromSlash(name)), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	rawHello := []byte{0x16, 3, 1, 0, 4, 'r', 'e', 'a', 'l'}
	if err := os.WriteFile(filepath.Join(in, "jcsmp-1.clienthello"), rawHello, 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runScrubMode(t, writeMap(t, dir, fullMap()), in, out)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q, stdout %q", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "3 scrubbed, 1 copied as they are, 0 skipped") {
		t.Errorf("stdout = %q", stdout)
	}
	for _, name := range []string{"a.json", "sub/b.log", "router-1_run.txt"} {
		data, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		text := string(data)
		for i, r := range reals {
			if strings.Contains(text, r) {
				t.Errorf("%s still holds the real text of class %d", name, i)
			}
			if !strings.Contains(text, fake[i]) {
				t.Errorf("%s lacks the replacement %q", name, fake[i])
			}
		}
	}
	if _, err := os.Stat(filepath.Join(out, "real-router_run.txt")); err == nil {
		t.Error("a file name kept its real text")
	}
	got, err := os.ReadFile(filepath.Join(out, "jcsmp-1.clienthello"))
	if err != nil || !bytes.Equal(got, rawHello) {
		t.Errorf("the raw ClientHello was changed: %v, % x", err, got)
	}
}

func TestScrubLongestTextWins(t *testing.T) {
	m := scrubMap{RouterNames: map[string]string{"node": "n1", "node-backup": "n2"}}
	sc, err := newScrubber(m)
	if err != nil {
		t.Fatal(err)
	}
	if got := sc.apply("node-backup and node"); got != "n2 and n1" {
		t.Errorf("apply = %q", got)
	}
}

func TestScrubMappingRefusals(t *testing.T) {
	tests := []struct {
		name string
		edit func(*scrubMap)
		want string
	}{
		{"empty real text", func(m *scrubMap) { m.Hosts[""] = "a.lab.test" }, "class hosts"},
		{"long real text", func(m *scrubMap) { m.Hosts[strings.Repeat("h", maxKeyBytes+1)] = "a.lab.test" }, "class hosts"},
		{"control character", func(m *scrubMap) { m.RouterNames["a\nb"] = "r" }, "class router_names"},
		{"host replacement not .test", func(m *scrubMap) { m.Hosts["x.example"] = "broker.example.com" }, "does not end in .test"},
		{"host replacement not a host", func(m *scrubMap) { m.Hosts["x.example"] = "a;b.test" }, "class hosts"},
		{"address replacement not an address", func(m *scrubMap) { m.Addresses["10.1.1.1"] = "not-an-ip" }, "not an IP address"},
		{"empty replacement", func(m *scrubMap) { m.QueueNames["q"] = "" }, "empty or longer"},
		{"long replacement", func(m *scrubMap) { m.QueueNames["q"] = strings.Repeat("a", maxPlaceText+1) }, "empty or longer"},
		{"address replacement with a zone", func(m *scrubMap) { m.Addresses["10.1.1.1"] = "fe80::1%/../x" }, "not an IP address"},
		{"address replacement not canonical", func(m *scrubMap) { m.Addresses["10.1.1.1"] = "2001:DB8:0::1" }, "not an IP address"},
		{"replacement holds a real text", func(m *scrubMap) { m.QueueNames["prod"] = "nonprod" }, "holds a real text"},
		{"replacement with ampersand", func(m *scrubMap) { m.TopicNames["t"] = "a&b" }, "ampersand"},
		{"replacement with angle bracket", func(m *scrubMap) { m.TopicNames["t"] = "a<b" }, "angle bracket"},
		{"replacement with closing angle bracket", func(m *scrubMap) { m.TopicNames["t"] = "a>b" }, "angle bracket"},
		{"replacement with apostrophe", func(m *scrubMap) { m.TopicNames["t"] = "a'b" }, "apostrophe"},
		{"replacement with slash", func(m *scrubMap) { m.TopicNames["t"] = "a/b" }, "slash"},
		{"replacement with quote", func(m *scrubMap) { m.TopicNames["t"] = `a"b` }, "quote"},
		{"replacement with backslash", func(m *scrubMap) { m.TopicNames["t"] = `a\b` }, "backslash"},
		{"replacement not ASCII", func(m *scrubMap) { m.TopicNames["t"] = "caf\u00e9" }, "non-ASCII"},
		{"replacement with control", func(m *scrubMap) { m.TopicNames["t"] = "a\tb" }, "control"},
		{"replacement starts with dot", func(m *scrubMap) { m.TopicNames["t"] = ".." }, "starts with a dot"},
		{"same text twice, different replacements", func(m *scrubMap) { m.ClientNames["real-vpn"] = "other" }, "mapped twice"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := fullMap()
			tc.edit(&m)
			_, err := newScrubber(m)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want one containing %q", err, tc.want)
			}
			for _, text := range []string{"real-vpn", "real-host.corp.example", "real-router"} {
				if strings.Contains(err.Error(), text) {
					t.Errorf("the error repeats a real text: %v", err)
				}
			}
		})
	}
	// The same text in two classes with the same replacement is fine.
	m := fullMap()
	m.ClientNames["real-vpn"] = "default"
	if _, err := newScrubber(m); err != nil {
		t.Errorf("same replacement refused: %v", err)
	}
}

func TestScrubLeakIsNotWritten(t *testing.T) {
	dir := tempDir(t)
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	if err := os.MkdirAll(in, 0o700); err != nil {
		t.Fatal(err)
	}
	// "foo" becomes "bar", and "foox" then holds the real text "barx".
	m := scrubMap{RouterNames: map[string]string{"foo": "bar", "barx": "zzz"}}
	for name, text := range map[string]string{"leaky.txt": "foox", "fine.txt": "foo", "foox.txt": "plain"} {
		if err := os.WriteFile(filepath.Join(in, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	code, stdout, stderr := runScrubMode(t, writeMap(t, dir, m), in, out)
	if code != 1 || !strings.Contains(stderr, "2 file(s) were skipped") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"skipped leaky.txt", "still in it after the replacement"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q: %q", want, stdout)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "leaky.txt")); err == nil {
		t.Error("a leaking file was written")
	}
	if _, err := os.Stat(filepath.Join(out, "fine.txt")); err != nil {
		t.Errorf("the clean file is missing: %v", err)
	}
}

func TestScrubNameLeakIsNotWritten(t *testing.T) {
	dir := tempDir(t)
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	if err := os.MkdirAll(in, 0o700); err != nil {
		t.Fatal(err)
	}
	m := scrubMap{RouterNames: map[string]string{"foo": "bar", "barx": "zzz"}}
	if err := os.WriteFile(filepath.Join(in, "foox.txt"), []byte("plain"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ := runScrubMode(t, writeMap(t, dir, m), in, out)
	if code != 1 || !strings.Contains(stdout, "its name still holds a real text of class router_names") {
		t.Errorf("exit %d, stdout %q", code, stdout)
	}
}

// scrubWith runs scrub on an env the test has changed.
func scrubWith(t *testing.T, e env, mapFile, in, out string) (int, string, string) {
	t.Helper()
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	e.out, e.errw = &output{w: stdout}, stderr
	code := run(t.Context(), []string{"scrub", "-map", mapFile, "-in", in, "-out", out}, e)
	return code, stdout.String(), stderr.String()
}

func TestScrubSkipsLinksAndReportsWriteFailures(t *testing.T) {
	dir := tempDir(t)
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	if err := os.MkdirAll(in, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(in, "a.json"), []byte("real-vpn"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(in, "jcsmp-1.clienthello"), []byte{0x16}, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(in, "a.json"), filepath.Join(in, "link.json")); err != nil {
		t.Skipf("symbolic links are not available here: %v", err)
	}
	e, _, _ := newTestEnv()
	e.scrubWrite = func(name string, data []byte, perm os.FileMode) error {
		if strings.HasSuffix(name, "a.json") || strings.HasSuffix(name, ".clienthello") {
			return errors.New("disk full for the test")
		}
		return os.WriteFile(name, data, perm)
	}
	code, stdout, stderr := scrubWith(t, e, writeMap(t, dir, fullMap()), in, out)
	if code != 1 || !strings.Contains(stderr, "3 file(s) were skipped") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "link.json: not a regular file") || !strings.Contains(stdout, "disk full for the test") {
		t.Errorf("stdout = %q", stdout)
	}
}

func TestScrubDirectoryCreateFailure(t *testing.T) {
	dir := tempDir(t)
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	if err := os.MkdirAll(filepath.Join(in, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	e, _, _ := newTestEnv()
	e.scrubMkdir = func(path string, perm os.FileMode) error {
		if filepath.Base(path) == "sub" {
			return errors.New("no space for the test")
		}
		return os.MkdirAll(path, perm)
	}
	code, _, stderr := scrubWith(t, e, writeMap(t, dir, fullMap()), in, out)
	if code != 1 || !strings.Contains(stderr, "create the directory for") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
}

func TestScrubOutputDirectorySeams(t *testing.T) {
	dir := tempDir(t)
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	if err := os.MkdirAll(in, 0o700); err != nil {
		t.Fatal(err)
	}
	m := writeMap(t, dir, fullMap())
	e, _, _ := newTestEnv()
	e.scrubMkdir = func(string, os.FileMode) error { return errors.New("read-only for the test") }
	if code, _, stderr := scrubWith(t, e, m, in, out); code != 1 || !strings.Contains(stderr, "create the output directory") {
		t.Errorf("mkdir fails: exit %d, stderr %q", code, stderr)
	}
	e.scrubMkdir = func(string, os.FileMode) error { return nil } // says yes, makes nothing
	if code, _, stderr := scrubWith(t, e, m, in, out); code != 1 || !strings.Contains(stderr, "cannot be inspected") {
		t.Errorf("no directory made: exit %d, stderr %q", code, stderr)
	}
}

func TestScrubRefusesANonEmptyOut(t *testing.T) {
	dir := tempDir(t)
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	for _, d := range []string{in, out} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(in, "a.json"), []byte("real-vpn"), 0o600); err != nil {
		t.Fatal(err)
	}
	stale := writeTestFile(t, out, "real-router_run.txt", "left by an earlier run")
	code, stdout, stderr := runScrubMode(t, writeMap(t, dir, fullMap()), in, out)
	if code != 2 || !strings.Contains(stderr, fmt.Sprintf("%q", out)) || !strings.Contains(stderr, "is not empty") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	entries, err := os.ReadDir(out)
	if err != nil || len(entries) != 1 || filepath.Join(out, entries[0].Name()) != stale || stdout != "" {
		t.Errorf("entries %v, err %v, stdout %q: nothing may be written or reported", entries, err, stdout)
	}
	// An empty directory is fine, and so is one that does not exist.
	if err := os.Remove(stale); err != nil {
		t.Fatal(err)
	}
	if code, _, stderr := runScrubMode(t, writeMap(t, dir, fullMap()), in, out); code != 0 {
		t.Errorf("empty -out: exit %d, stderr %q", code, stderr)
	}
}

func TestScrubRefusesAnOutThatIsADirectoryOfIn(t *testing.T) {
	dir := tempDir(t)
	in, link := filepath.Join(dir, "in"), filepath.Join(dir, "scrubbed")
	if err := os.MkdirAll(filepath.Join(in, "scrubbed"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(in, "scrubbed"), link); err != nil {
		t.Skipf("symbolic links are not available here: %v", err)
	}
	if err := os.WriteFile(filepath.Join(in, "a.json"), []byte("real-vpn"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := runScrubMode(t, writeMap(t, dir, fullMap()), in, link)
	if code != 2 || !strings.Contains(stderr, "overlap") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	if got := files(t, filepath.Join(in, "scrubbed"), "*"); len(got) != 0 {
		t.Errorf("files were written into -in: %v", got)
	}
}

func TestScrubCancelled(t *testing.T) {
	dir := tempDir(t)
	in := filepath.Join(dir, "in")
	if err := os.MkdirAll(in, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(in, "a.json"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	e, _, stderr := newTestEnv()
	cctx, cancel := context.WithCancel(t.Context())
	cancel()
	args := []string{"scrub", "-map", writeMap(t, dir, fullMap()), "-in", in, "-out", filepath.Join(dir, "out")}
	if code := run(cctx, args, e); code != 1 || !strings.Contains(stderr.String(), "context canceled") {
		t.Errorf("exit %d, stderr %q", code, stderr.String())
	}
}

func TestScrubFlagAndSetupErrors(t *testing.T) {
	dir := tempDir(t)
	good := writeMap(t, dir, fullMap())
	in := filepath.Join(dir, "in")
	if err := os.MkdirAll(in, 0o700); err != nil {
		t.Fatal(err)
	}
	file := writeTestFile(t, dir, "a-file", "x")
	badJSON := writeTestFile(t, dir, "bad.json", `{"hosts": [}`)
	unknown := writeTestFile(t, dir, "unknown.json", `{"colour": {}}`)
	trailing := writeTestFile(t, dir, "trailing.json", `{} {}`)
	big := filepath.Join(dir, "big.json")
	if err := os.WriteFile(big, bytes.Repeat([]byte(" "), maxMapBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	badMap := writeTestFile(t, dir, "badmap.json", `{"hosts": {"": "a.lab.test"}}`)
	nonEmpty := filepath.Join(dir, "stale")
	if err := os.MkdirAll(nonEmpty, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, nonEmpty, "real-router_run.txt", "left by an earlier run")
	// Windows reports a path below a file as not existing, so there the
	// refusal comes from creating the directory.
	belowFile := "cannot be checked"
	if runtime.GOOS == "windows" {
		belowFile = "create the output directory"
	}
	tests := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"nothing", nil, 2, "-map, -in and -out are required"},
		{"relative paths", []string{"-map", "m.json", "-in", in, "-out", dir + "/o"}, 2, "-map"},
		{"relative in", []string{"-map", good, "-in", "in", "-out", dir + "/o"}, 2, "-in"},
		{"relative out", []string{"-map", good, "-in", in, "-out", "o"}, 2, "-out"},
		{"out is in", []string{"-map", good, "-in", in, "-out", in}, 2, "overlap"},
		{"out inside in", []string{"-map", good, "-in", in, "-out", in + "/o"}, 2, "overlap"},
		{"in inside out", []string{"-map", good, "-in", in, "-out", dir}, 2, "overlap"},
		{"missing map", []string{"-map", dir + "/none.json", "-in", in, "-out", dir + "/o"}, 1, "open the mapping file"},
		{"map is a directory", []string{"-map", dir, "-in", in, "-out", dir + "/o"}, 1, "read the mapping file"},
		{"map not json", []string{"-map", badJSON, "-in", in, "-out", dir + "/o"}, 1, "is not valid"},
		{"map unknown class", []string{"-map", unknown, "-in", in, "-out", dir + "/o"}, 1, "is not valid"},
		{"map trailing data", []string{"-map", trailing, "-in", in, "-out", dir + "/o"}, 1, "data after the JSON object"},
		{"map too big", []string{"-map", big, "-in", in, "-out", dir + "/o"}, 1, "larger than 1 MiB"},
		{"map with bad entry", []string{"-map", badMap, "-in", in, "-out", dir + "/o"}, 1, "mapping class hosts"},
		{"in missing", []string{"-map", good, "-in", dir + "/nope", "-out", dir + "/o"}, 1, "cannot be read"},
		{"in is a file", []string{"-map", good, "-in", file, "-out", dir + "/o"}, 1, "is not a directory"},
		{"out cannot be checked", []string{"-map", good, "-in", in, "-out", file + "/o"}, 1, belowFile},
		{"out is not empty", []string{"-map", dir + "/none.json", "-in", in, "-out", nonEmpty}, 2, "is not empty"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e, _, stderr := newTestEnv()
			if code := run(t.Context(), append([]string{"scrub"}, tc.args...), e); code != tc.code || !strings.Contains(stderr.String(), tc.want) {
				t.Errorf("exit %d, stderr %q; want exit %d with %q", code, stderr.String(), tc.code, tc.want)
			}
		})
	}
}

func TestReadLimited(t *testing.T) {
	dir := t.TempDir()
	fsys := os.DirFS(dir)
	if _, err := readLimited(fsys, "none"); err == nil || !strings.Contains(err.Error(), "cannot be opened") {
		t.Errorf("missing: %v", err)
	}
	if _, err := readLimited(fsys, "."); err == nil || !strings.Contains(err.Error(), "cannot be read") {
		t.Errorf("directory: %v", err)
	}
	big := filepath.Join(dir, "big")
	f, err := os.Create(big)
	if err != nil {
		t.Fatal(err)
	}
	// Windows cannot remove an open file, so a skip must close it too.
	defer func() { _ = f.Close() }()
	if err := f.Truncate(maxScrubFile + 1); err != nil {
		t.Skipf("a sparse file of that size is not available here: %v", err)
	}
	_ = f.Close()
	if _, err := readLimited(fsys, "big"); err == nil || !strings.Contains(err.Error(), "larger than 64 MiB") {
		t.Errorf("big: %v", err)
	}
}

// failFS fails the read of one directory and the open of one file.
type failFS struct {
	fs.FS
	badDir, badFile string
}

func (f failFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if name == f.badDir {
		return nil, errors.New("directory unreadable for the test")
	}
	return fs.ReadDir(f.FS, name)
}

func (f failFS) Open(name string) (fs.File, error) {
	if name == f.badFile {
		return nil, errors.New("file unreadable for the test")
	}
	return f.FS.Open(name)
}

func TestScrubUnreadableDirectoryAndFile(t *testing.T) {
	dir := tempDir(t)
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	for _, d := range []string{"locked", "open"} {
		if err := os.MkdirAll(filepath.Join(in, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range []string{"open/a.json", "open/b.json"} {
		if err := os.WriteFile(filepath.Join(in, filepath.FromSlash(n)), []byte("real-vpn"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	e, stdout, stderr := newTestEnv()
	e.scrubFS = func(d string) fs.FS {
		return failFS{FS: os.DirFS(d), badDir: "locked", badFile: "open/b.json"}
	}
	args := []string{"scrub", "-map", writeMap(t, dir, fullMap()), "-in", in, "-out", out}
	if code := run(t.Context(), args, e); code != 1 || !strings.Contains(stderr.String(), "2 file(s) were skipped") {
		t.Errorf("exit %d, stderr %q", code, stderr.String())
	}
	for _, want := range []string{"skipped locked: directory unreadable", "skipped open/b.json: cannot be opened"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("stdout lacks %q: %q", want, stdout.String())
		}
	}
	if _, err := os.Stat(filepath.Join(out, "open", "b.json")); err == nil {
		t.Error("an unreadable file was written")
	}
	if _, err := os.Stat(filepath.Join(out, "open", "a.json")); err != nil {
		t.Errorf("the readable file is missing: %v", err)
	}
}

func TestPlainReplacementAcceptsPlaceholders(t *testing.T) {
	for _, ok := range []string{"router-1", "CN=lab, O=Lab", "#config-sync", "SN 0001"} {
		if err := plainReplacement(ok); err != nil {
			t.Errorf("%q refused: %v", ok, err)
		}
	}
	if err := hostReplacement("Broker-A.LAB.TEST"); err != nil {
		t.Errorf("upper-case .test refused: %v", err)
	}
	if err := addressReplacement("2001:db8::10"); err != nil {
		t.Errorf("IPv6 refused: %v", err)
	}
}

func TestScrubDirectoryNameLeakIsNotCreated(t *testing.T) {
	dir := tempDir(t)
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	if err := os.MkdirAll(filepath.Join(in, "foox"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(in, "foox", "a.txt"), []byte("plain"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := scrubMap{RouterNames: map[string]string{"foo": "bar", "barx": "zzz"}}
	code, stdout, stderr := runScrubMode(t, writeMap(t, dir, m), in, out)
	if code != 1 || !strings.Contains(stderr, "1 file(s) were skipped") || !strings.Contains(stdout, "skipped the directory barx") {
		t.Errorf("exit %d, stderr %q, stdout %q", code, stderr, stdout)
	}
	if _, err := os.Stat(filepath.Join(out, "barx")); err == nil {
		t.Error("a directory whose name leaks was made")
	}
}

func TestScrubVerbatimFileWithARealTextIsNotCopied(t *testing.T) {
	dir := tempDir(t)
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	if err := os.MkdirAll(in, 0o700); err != nil {
		t.Fatal(err)
	}
	hello := append([]byte{0x16, 3, 1, 0, 30}, "real-host.corp.example"...)
	if err := os.WriteFile(filepath.Join(in, "jcsmp-1.clienthello"), hello, 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ := runScrubMode(t, writeMap(t, dir, fullMap()), in, out)
	if code != 1 || !strings.Contains(stdout, "copied as it is and holds a real text of class hosts") {
		t.Errorf("exit %d, stdout %q", code, stdout)
	}
	if _, err := os.Stat(filepath.Join(out, "jcsmp-1.clienthello")); err == nil {
		t.Error("the file was copied")
	}
}

func TestStoredForms(t *testing.T) {
	got := storedForms(`a<b>"c'd\e`)
	want := []string{
		`a<b>"c'd\e`,
		`a&lt;b&gt;&quot;c&apos;d\e`,
		`a&lt;b&gt;&#34;c&#39;d\e`,
		`a\u003cb\u003e\"c'd\\e`,
		`a\u0026lt;b\u0026gt;\u0026quot;c\u0026apos;d\\e`,
		`a\u0026lt;b\u0026gt;\u0026#34;c\u0026#39;d\\e`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("forms = %q\nwant    %q", got, want)
	}
}

func TestScrubHostsIgnoreCaseOthersDoNot(t *testing.T) {
	sc, err := newScrubber(scrubMap{
		Hosts:       map[string]string{"broker1.corp.example": "broker-a.lab.test"},
		RouterNames: map[string]string{"Node": "n1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := sc.apply("BROKER1.Corp.Example, broker1.corp.example, node, Node")
	if want := "broker-a.lab.test, broker-a.lab.test, node, n1"; got != want {
		t.Errorf("apply = %q, want %q", got, want)
	}
	if class, leaked := sc.leak("a Broker1.CORP.example b"); !leaked || class != "hosts" {
		t.Errorf("leak = %q, %v: a host in another case must be found", class, leaked)
	}
	if _, leaked := sc.leak("node"); leaked {
		t.Error("a router name in another case was reported")
	}
}

// storedExchange writes an exchange the way a capture stores it and returns
// the directory.
func storedExchange(t *testing.T, dir string, body string) string {
	t.Helper()
	e, _, _ := newTestEnv()
	s, err := newSession(e, "capture", runFlags{out: dir, label: "in"}, labConfig{})
	if err != nil {
		t.Fatal(err)
	}
	s.write(time.Now(), fileEntry{Run: 1, Node: "a1", Kind: "p1"}, exchange{Node: "a1", Kind: "p1", Body: body})
	return s.dir
}

func TestScrubReplacesTheFormsAStoredFileHolds(t *testing.T) {
	tests := []struct {
		name  string
		m     scrubMap
		body  string
		stale []string // forms that must not be left
		want  string
	}{
		{"xml-escaped ampersand", scrubMap{VPNNames: map[string]string{"R&D": "vpn-1"}},
			"<name>R&amp;D</name>", []string{`R\u0026amp;D`, "R&amp;D"}, "vpn-1"},
		{"angle brackets and quotes", scrubMap{CertSubjects: map[string]string{`CN="x" <y>`: "CN=lab"}},
			"<subject>CN=&quot;x&quot; &lt;y&gt;</subject>", []string{"&quot;x&quot;", `\u0026quot;x`}, "CN=lab"},
		{"host in another case", scrubMap{Hosts: map[string]string{"broker1.corp.example": "broker-a.lab.test"}},
			"<host>BROKER1.corp.example</host>", []string{"BROKER1"}, "broker-a.lab.test"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := tempDir(t)
			in := storedExchange(t, dir, tc.body)
			out := filepath.Join(dir, "out")
			code, stdout, stderr := runScrubMode(t, writeMap(t, dir, tc.m), in, out)
			if code != 0 {
				t.Fatalf("exit %d, stderr %q, stdout %q", code, stderr, stdout)
			}
			text := allOutput(t, out)
			for _, stale := range tc.stale {
				if strings.Contains(text, stale) {
					t.Errorf("the scrubbed file still holds %q: %s", stale, text)
				}
			}
			if !strings.Contains(text, tc.want) {
				t.Errorf("the scrubbed file lacks %q: %s", tc.want, text)
			}
		})
	}
}
