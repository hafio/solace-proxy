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
	// A zone is free text (it can hold a slash, a quote or a backslash), and a
	// replacement lands in file names and in JSON: only a plain address in
	// its canonical form is accepted.
	if a, err := netip.ParseAddr(r); err != nil || a.Zone() != "" || a.String() != r {
		return fmt.Errorf("replacement %q is not an IP address in its plain canonical form (no zone); use one from a documentation range such as 192.0.2.10", r)
	}
	return nil
}

// plainReplacement keeps a replacement to plain printable ASCII that cannot
// break a JSON string, an XML text or a path: no ampersand, angle bracket,
// quote, apostrophe, backslash or slash, not starting with a dot. Such a
// character would be written escaped in a stored file, so one replacement
// could not stand for both forms. It is a formatting rule, not a security
// parser.
func plainReplacement(r string) error {
	if r == "" || len(r) > maxPlaceText {
		return fmt.Errorf("replacement %q is empty or longer than %d bytes; write a short placeholder such as router-1", r, maxPlaceText)
	}
	for i := 0; i < len(r); i++ {
		if c := r[i]; c < 0x20 || c > 0x7e || strings.IndexByte(`"'&<>\/`, c) >= 0 {
			return fmt.Errorf("replacement %q has a control, non-ASCII, quote, apostrophe, ampersand, angle bracket, backslash or slash character; use letters, digits and - _ . = , space", r)
		}
	}
	if r[0] == '.' {
		return fmt.Errorf("replacement %q starts with a dot; start it with a letter or digit", r)
	}
	return nil
}

// scrubber replaces every real text of the mapping, longest first, in every
// form the text takes in a stored file (see storedForms).
type scrubber struct {
	keys  []scrubKey       // longest first
	first [256][]*scrubKey // keys by first byte, in the order of keys
	folds bool             // some key is matched without regard to ASCII case
}

// scrubKey is one form of a real text. A fold key (class hosts: host names
// do not depend on case) holds its text in ASCII lower case and is matched
// against the lower-cased input.
type scrubKey struct {
	class, text, repl string
	fold              bool
}

// storedForms returns the forms a real text takes in a stored file, the text
// as written first: XML-escaped with the two spellings of a quote and an
// apostrophe (a reply body holds the XML escaped), and each of these
// JSON-escaped the way encoding/json writes a string (an exchange file holds
// the reply inside a JSON string).
func storedForms(text string) []string {
	xml := []string{
		text,
		strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;").Replace(text),
		strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;", "'", "&#39;").Replace(text),
	}
	forms := xml
	for _, f := range xml {
		quoted, _ := json.Marshal(f) // a string always marshals
		forms = append(forms, string(quoted[1:len(quoted)-1]))
	}
	return forms
}

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}

// newScrubber checks the mapping and builds the replacer. Errors name the
// class, never a real text: the mapping is what must not leak.
func newScrubber(m scrubMap) (*scrubber, error) {
	owner := map[string]string{} // real text -> its replacement
	var texts []scrubKey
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
			texts = append(texts, scrubKey{class: c.name, text: text, repl: repl, fold: c.name == "hosts"})
		}
	}
	// The text as written wins over the escaped form of another text.
	sort.Slice(texts, func(i, j int) bool { return texts[i].text < texts[j].text })
	sc := &scrubber{}
	seen := map[scrubKey]bool{}
	for pass := range 2 {
		for _, k := range texts {
			forms := storedForms(k.text)
			if pass == 0 {
				forms = forms[:1]
			} else {
				forms = forms[1:]
			}
			for _, f := range forms {
				if k.fold {
					f = asciiLower(f)
				}
				if id := (scrubKey{text: f, fold: k.fold}); !seen[id] {
					seen[id] = true
					sc.keys = append(sc.keys, scrubKey{class: k.class, text: f, repl: k.repl, fold: k.fold})
				}
			}
		}
	}
	sort.SliceStable(sc.keys, func(i, j int) bool { return len(sc.keys[i].text) > len(sc.keys[j].text) })
	for i := range sc.keys {
		k := &sc.keys[i]
		sc.folds = sc.folds || k.fold
		sc.first[k.text[0]] = append(sc.first[k.text[0]], k)
		if c := k.text[0]; k.fold && c >= 'a' && c <= 'z' {
			sc.first[c-('a'-'A')] = append(sc.first[c-('a'-'A')], k)
		}
	}
	// A replacement that holds a real text would fail the leak check of every
	// file it lands in: a mistake in the mapping, said once, here.
	for _, c := range m.classes() {
		for _, repl := range c.entries {
			if class, held := sc.leak(repl); held {
				return nil, fmt.Errorf("mapping class %s: a replacement holds a real text of class %s, so every file it lands in would be skipped; pick a replacement that holds no real text", c.name, class)
			}
		}
	}
	return sc, nil
}

// apply replaces the real texts in text, the longest first at each position.
func (s *scrubber) apply(text string) string {
	lower := text
	if s.folds {
		lower = asciiLower(text)
	}
	var b strings.Builder
	start := 0
	for i := 0; i < len(text); {
		k := s.match(text, lower, i)
		if k == nil {
			i++
			continue
		}
		b.WriteString(text[start:i])
		b.WriteString(k.repl)
		i += len(k.text)
		start = i
	}
	b.WriteString(text[start:])
	return b.String()
}

func (s *scrubber) match(text, lower string, i int) *scrubKey {
	for _, k := range s.first[text[i]] {
		src := text
		if k.fold {
			src = lower
		}
		if strings.HasPrefix(src[i:], k.text) {
			return k
		}
	}
	return nil
}

// leak returns the class of a real text still in text, if any. Two real
// texts that overlap can leave a part of one behind; the file is then not
// written.
func (s *scrubber) leak(text string) (string, bool) {
	lower := text
	if s.folds {
		lower = asciiLower(text)
	}
	for _, k := range s.keys {
		src := text
		if k.fold {
			src = lower
		}
		if strings.Contains(src, k.text) {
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
	if err := checkOutEmpty(out); err != nil {
		return err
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
	if err := e.scrubMkdir(out, 0o700); err != nil {
		return fmt.Errorf("create the output directory %q: %w; check its parent and the permissions", out, err)
	}
	outInfo, err := os.Stat(out)
	if err != nil {
		return fmt.Errorf("-out %q cannot be inspected: %w; check the permissions", out, err)
	}
	var scrubbed, copied, skipped int
	fsys := e.scrubFS(in)
	if err := checkOutNotInIn(fsys, outInfo, in, out); err != nil {
		return err
	}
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
			if class, leaked := sc.leak(name); leaked {
				skipped++
				e.out.printf("scrub: skipped the directory %s: its name still holds a real text of class %s after the replacement; add the longer text to the mapping\n", name, class)
				return fs.SkipDir
			}
			if merr := e.scrubMkdir(filepath.Join(out, filepath.FromSlash(name)), 0o700); merr != nil {
				return fmt.Errorf("create the directory for %q: %w", name, merr)
			}
			return nil
		case !d.Type().IsRegular():
			skipped++
			e.out.printf("scrub: skipped %s: not a regular file (links are not followed); copy it by hand if it is needed\n", name)
			return nil
		}
		verbatim, serr := scrubFile(e, sc, fsys, rel, out)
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

// checkOutEmpty refuses an -out that exists and holds anything: a stale file
// of an earlier run (named after a real host) would stay next to the new ones
// and the run would still end well. It runs before anything is read.
func checkOutEmpty(out string) error {
	entries, err := os.ReadDir(out)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("-out %q cannot be checked: %w; name a directory that does not exist yet", out, err)
	case len(entries) > 0:
		return &usageError{err: fmt.Errorf("-out %q is not empty; remove it or name a new directory", out)}
	}
	return nil
}

// checkOutNotInIn refuses an -out that is, through a link, a directory of
// -in: the text test of checkDisjoint cannot see that. It walks the
// directories of -in before anything is written.
func checkOutNotInIn(fsys fs.FS, outInfo fs.FileInfo, in, out string) error {
	return fs.WalkDir(fsys, ".", func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil // the walk that writes reports it
		}
		if di, _ := d.Info(); os.SameFile(di, outInfo) {
			return &usageError{err: fmt.Errorf("-in %q and -out %q overlap: -out is a directory of -in (through a link); the scrubbed copy needs a directory of its own", in, out)}
		}
		return nil
	})
}

// scrubFile writes the scrubbed copy of one file under out and reports
// whether it was copied as it is.
func scrubFile(e env, sc *scrubber, fsys fs.FS, rel, out string) (bool, error) {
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
		// Copied as it is, so nothing in it was replaced: a real text stays.
		if class, leaked := sc.leak(string(data)); leaked {
			return false, fmt.Errorf("it is copied as it is and holds a real text of class %s; dump the ClientHello again with a %s name that is not in the mapping", class, dumpSuffix)
		}
		return true, e.scrubWrite(dest, data, 0o600)
	}
	text := sc.apply(string(data))
	if class, leaked := sc.leak(text); leaked {
		return false, fmt.Errorf("a real text of class %s is still in it after the replacement (overlapping entries?); fix the mapping", class)
	}
	return false, e.scrubWrite(dest, []byte(text), 0o600)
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
