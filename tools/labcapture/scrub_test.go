package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	dir := t.TempDir()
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
	dir := t.TempDir()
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
	dir := t.TempDir()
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

func TestScrubSkipsLinksAndReportsWriteFailures(t *testing.T) {
	dir := t.TempDir()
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
	// Directories where the output files go make both writes fail.
	for _, name := range []string{"a.json", "jcsmp-1.clienthello"} {
		if err := os.MkdirAll(filepath.Join(out, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	code, stdout, stderr := runScrubMode(t, writeMap(t, dir, fullMap()), in, out)
	if code != 1 || !strings.Contains(stderr, "3 file(s) were skipped") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "link.json: not a regular file") {
		t.Errorf("stdout = %q", stdout)
	}
}

func TestScrubDirectoryCreateFailure(t *testing.T) {
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	if err := os.MkdirAll(filepath.Join(in, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(out, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(out, "sub"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := runScrubMode(t, writeMap(t, dir, fullMap()), in, out)
	if code != 1 || !strings.Contains(stderr, "create the directory for") {
		t.Errorf("exit %d, stderr %q", code, stderr)
	}
}

func TestScrubCancelled(t *testing.T) {
	dir := t.TempDir()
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
	dir := t.TempDir()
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
		{"out cannot be made", []string{"-map", good, "-in", in, "-out", file + "/o"}, 1, "create the output directory"},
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
	dir := t.TempDir()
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
