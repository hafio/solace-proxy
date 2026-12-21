package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hafio/solace-proxy/internal/validate"
)

const (
	maxMapBytes  = 1 << 20
	maxScrubFile = 64 << 20
	maxKeyBytes  = 256
	maxPlaceText = 128
	// verbatimExt marks the files that are copied as they are: raw
	// ClientHello bytes, whose length fields a replacement would break.
	verbatimExt = ".clienthello"
)

// scrubMap is the mapping file, kept outside the repo: for each class of
// identifying text, the real text and its replacement.
type scrubMap struct {
	Hosts           map[string]string `json:"hosts"`
	Addresses       map[string]string `json:"addresses"`
	RouterNames     map[string]string `json:"router_names"`
	VPNNames        map[string]string `json:"vpn_names"`
	ClientUsernames map[string]string `json:"client_usernames"`
	ClientNames     map[string]string `json:"client_names"`
	QueueNames      map[string]string `json:"queue_names"`
	TopicNames      map[string]string `json:"topic_names"`
	CertSubjects    map[string]string `json:"certificate_subjects"`
	SerialNumbers   map[string]string `json:"serial_numbers"`
	LicenceDetails  map[string]string `json:"licence_details"`
}

// scrubClass is one class of the mapping and how its replacements are held.
type scrubClass struct {
	name    string
	entries map[string]string
	check   func(replacement string) error
}

func (m scrubMap) classes() []scrubClass {
	return []scrubClass{
		{"hosts", m.Hosts, hostReplacement},
		{"addresses", m.Addresses, addressReplacement},
		{"router_names", m.RouterNames, plainReplacement},
		{"vpn_names", m.VPNNames, plainReplacement},
		{"client_usernames", m.ClientUsernames, plainReplacement},
		{"client_names", m.ClientNames, plainReplacement},
		{"queue_names", m.QueueNames, plainReplacement},
		{"topic_names", m.TopicNames, plainReplacement},
		{"certificate_subjects", m.CertSubjects, plainReplacement},
		{"serial_numbers", m.SerialNumbers, plainReplacement},
		{"licence_details", m.LicenceDetails, plainReplacement},
	}
}

// hostReplacement holds host names to the lab-fixture rule: a valid name
// that ends in .test, so that a fixture never holds a real host name.
func hostReplacement(r string) error {
	if err := validate.Host("replacement", r); err != nil {
		return err
	}
	if !strings.HasSuffix(strings.ToLower(r), dumpSuffix) {
		return fmt.Errorf("replacement %q does not end in %s; use a name such as broker-a.lab.test", r, dumpSuffix)
	}
	return nil
}

func addressReplacement(r string) error {
	if _, err := netip.ParseAddr(r); err != nil {
		return fmt.Errorf("replacement %q is not an IP address; use one from a documentation range such as 192.0.2.10", r)
	}
	return nil
}

// plainReplacement keeps a replacement to plain printable ASCII that cannot
// break a JSON string or a path: no quote, backslash or slash, not starting
// with a dot. It is a formatting rule, not a security parser.
func plainReplacement(r string) error {
	if r == "" || len(r) > maxPlaceText {
		return fmt.Errorf("replacement %q is empty or longer than %d bytes; write a short placeholder such as router-1", r, maxPlaceText)
	}
	for i := 0; i < len(r); i++ {
		if c := r[i]; c < 0x20 || c > 0x7e || strings.IndexByte(`"\/`, c) >= 0 {
			return fmt.Errorf("replacement %q has a control, non-ASCII, quote, backslash or slash character; use letters, digits and - _ . = , space", r)
		}
	}
	if r[0] == '.' {
		return fmt.Errorf("replacement %q starts with a dot; start it with a letter or digit", r)
	}
	return nil
}

// scrubber replaces every real text of the mapping, longest first.
type scrubber struct {
	repl *strings.Replacer
	keys []scrubKey
}

type scrubKey struct{ class, text string }

// newScrubber checks the mapping and builds the replacer. Errors name the
// class, never a real text: the mapping is what must not leak.
func newScrubber(m scrubMap) (*scrubber, error) {
	owner := map[string]string{} // real text -> its replacement
	var keys []scrubKey
	for _, c := range m.classes() {
		for text, repl := range c.entries {
			if text == "" || len(text) > maxKeyBytes || strings.ContainsFunc(text, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
				return nil, fmt.Errorf("mapping class %s: a real text is empty, longer than %d bytes or has a control character; fix the entry", c.name, maxKeyBytes)
			}
			if err := c.check(repl); err != nil {
				return nil, fmt.Errorf("mapping class %s: %w", c.name, err)
			}
			if prev, dup := owner[text]; dup && prev != repl {
				return nil, fmt.Errorf("mapping class %s: a real text is mapped twice with different replacements; keep one entry", c.name)
			}
			owner[text] = repl
			keys = append(keys, scrubKey{class: c.name, text: text})
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i].text) != len(keys[j].text) {
			return len(keys[i].text) > len(keys[j].text)
		}
		return keys[i].text < keys[j].text
	})
	pairs := make([]string, 0, 2*len(keys))
	for _, k := range keys {
		pairs = append(pairs, k.text, owner[k.text])
	}
	return &scrubber{repl: strings.NewReplacer(pairs...), keys: keys}, nil
}

func (s *scrubber) apply(text string) string { return s.repl.Replace(text) }

// leak returns the class of a real text still in text, if any. Two real
// texts that overlap can leave a part of one behind; the file is then not
// written.
func (s *scrubber) leak(text string) (string, bool) {
	for _, k := range s.keys {
		if strings.Contains(text, k.text) {
			return k.class, true
		}
	}
	return "", false
}

func loadScrubMap(path string) (scrubMap, error) {
	f, err := os.Open(path)
	if err != nil {
		return scrubMap{}, fmt.Errorf("open the mapping file %q: %w; check the -map path and that this user can read it", path, err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxMapBytes+1))
	if err != nil {
		return scrubMap{}, fmt.Errorf("read the mapping file %q: %w", path, err)
	}
	if len(data) > maxMapBytes {
		return scrubMap{}, fmt.Errorf("the mapping file %q is larger than 1 MiB; name the mapping JSON file", path)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var m scrubMap
	if err := dec.Decode(&m); err != nil {
		return scrubMap{}, fmt.Errorf("the mapping file %q is not valid: %w; its keys are the class names of docs/plan/lab-spike.md section 7", path, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return scrubMap{}, fmt.Errorf("the mapping file %q has data after the JSON object; keep one object", path)
	}
	return m, nil
}

func runScrub(ctx context.Context, e env, args []string) error {
	var mapFile, in, out string
	flags := newFlagSet("scrub", e.errw)
	flags.StringVar(&mapFile, "map", "", "absolute path of the mapping file, kept outside the repo (required)")
	flags.StringVar(&in, "in", "", "absolute path of the directory to scrub (required)")
	flags.StringVar(&out, "out", "", "absolute path of the directory for the scrubbed copy (required)")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if mapFile == "" || in == "" || out == "" {
		return usagef("-map, -in and -out are required")
	}
	if err := firstError(validate.FilePath("-map", mapFile), validate.FilePath("-in", in), validate.FilePath("-out", out)); err != nil {
		return &usageError{err: err}
	}
	if err := checkDisjoint(in, out); err != nil {
		return &usageError{err: err}
	}
	m, err := loadScrubMap(mapFile)
	if err != nil {
		return err
	}
	sc, err := newScrubber(m)
	if err != nil {
		return err
	}
	info, err := os.Stat(in)
	if err != nil {
		return fmt.Errorf("-in %q cannot be read: %w; name the capture directory", in, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("-in %q is not a directory; name the capture directory", in)
	}
	if err := os.MkdirAll(out, 0o700); err != nil {
		return fmt.Errorf("create the output directory %q: %w; check its parent and the permissions", out, err)
	}
	var scrubbed, copied, skipped int
	fsys := e.scrubFS(in)
	walkErr := fs.WalkDir(fsys, ".", func(rel string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if rel == "." {
			return err
		}
		name := sc.apply(rel)
		switch {
		case err != nil:
			skipped++
			e.out.printf("scrub: skipped %s: %v\n", name, err)
			return nil
		case d.IsDir():
			if merr := os.MkdirAll(filepath.Join(out, filepath.FromSlash(name)), 0o700); merr != nil {
				return fmt.Errorf("create the directory for %q: %w", name, merr)
			}
			return nil
		case !d.Type().IsRegular():
			skipped++
			e.out.printf("scrub: skipped %s: not a regular file (links are not followed); copy it by hand if it is needed\n", name)
			return nil
		}
		verbatim, serr := scrubFile(sc, fsys, rel, out)
		switch {
		case serr != nil:
			skipped++
			e.out.printf("scrub: skipped %s: %v\n", name, serr)
		case verbatim:
			copied++
		default:
			scrubbed++
		}
		return nil
	})
	if walkErr != nil {
		return walkErr
	}
	e.out.printf("scrub: %d scrubbed, %d copied as they are, %d skipped\n", scrubbed, copied, skipped)
	if skipped > 0 {
		return fmt.Errorf("%d file(s) were skipped and are not in %q; the lines above say why", skipped, out)
	}
	return nil
}

// checkDisjoint refuses an output directory that is the input or inside it
// (or the other way round), so that a scrub never reads its own output.
func checkDisjoint(in, out string) error {
	for _, p := range [][2]string{{in, out}, {out, in}} {
		rel, err := filepath.Rel(p[0], p[1])
		if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("-in %q and -out %q overlap: the scrubbed copy needs a directory of its own", in, out)
		}
	}
	return nil
}

// scrubFile writes the scrubbed copy of one file under out and reports
// whether it was copied as it is.
func scrubFile(sc *scrubber, fsys fs.FS, rel, out string) (bool, error) {
	name := sc.apply(rel)
	dest := filepath.Join(out, filepath.FromSlash(name))
	if class, leaked := sc.leak(name); leaked {
		return false, fmt.Errorf("its name still holds a real text of class %s after the replacement; add the longer text to the mapping", class)
	}
	data, err := readLimited(fsys, rel)
	if err != nil {
		return false, err
	}
	if strings.HasSuffix(rel, verbatimExt) {
		return true, os.WriteFile(dest, data, 0o600)
	}
	text := sc.apply(string(data))
	if class, leaked := sc.leak(text); leaked {
		return false, fmt.Errorf("a real text of class %s is still in it after the replacement (overlapping entries?); fix the mapping", class)
	}
	return false, os.WriteFile(dest, []byte(text), 0o600)
}

func readLimited(fsys fs.FS, name string) ([]byte, error) {
	f, err := fsys.Open(name)
	if err != nil {
		return nil, fmt.Errorf("cannot be opened: %w", err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxScrubFile+1))
	if err != nil {
		return nil, fmt.Errorf("cannot be read: %w", err)
	}
	if len(data) > maxScrubFile {
		return nil, errors.New("is larger than 64 MiB; split it or scrub it by hand")
	}
	return data, nil
}
