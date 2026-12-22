// Package config is the typed, validated form of the one YAML file of
// design section 3. Parse does the strict decode, the defaults and every
// rule without touching the file system; ResolveFiles reads the credential
// and CA files; Hash (of the config bytes only), Diff and Report serve reload
// and check-config.
//
// Every scalar is judged by the rule registered in internal/validate; the
// rules that need more than one field (references, exclusivity, counts per
// mode, uniqueness across entries) live here and build their errors with
// validate.NewError, so the format and the echo policy stay the same. All
// problems of a file are collected and reported together.
package config

import (
	"bytes"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/validate"
)

// MaxFileSize is the largest config file Parse accepts: 1 MiB. The file
// bounds every list of it.
const MaxFileSize = 1 << 20

// Site is a configured site and its nodes.
type Site struct {
	Name  model.SiteName
	Nodes []model.NodeSpec
}

// AdminSpec is the `admin` block. Bind is the canonical form of the address.
type AdminSpec struct {
	Bind  string
	Pprof bool
}

// LogSpec is the `log` block.
type LogSpec struct {
	Level       string
	Connections model.LogConnections
}

// ReloadSpec is the `reload` block.
type ReloadSpec struct {
	WatchInterval time.Duration
}

// ShutdownSpec is the `shutdown` block.
type ShutdownSpec struct {
	PreStopDelay time.Duration
	DrainTimeout time.Duration
	CloseSpread  time.Duration
}

// Config is a validated configuration. The settings are the model structs
// that the packages take, so the mapping of design 11 is a field read.
type Config struct {
	Mode       model.Mode
	Group      string
	Sites      []Site
	Probes     model.ProbeSpec
	Resolution model.ResolutionSpec
	Topology   model.Topology
	// VPNs is empty in ha mode.
	VPNs      []model.VPNSpec
	Listeners []model.ListenerSpec
	Limits    model.LimitsSpec
	Keepalive model.KeepaliveSpec
	Admin     AdminSpec
	Log       LogSpec
	Reload    ReloadSpec
	Shutdown  ShutdownSpec

	// OptIns names the named opt-ins in use (`probes.tls.insecure_skip_verify`,
	// `probes.semp.allow_plaintext`). `run` and reload log one warning for
	// each at every load and set the gauge; check-config lists them.
	OptIns []string
	// Warnings are the other warnings of a successful load: `run` and reload
	// log each at every load, check-config prints them. The config package
	// has no logger, so it returns them.
	Warnings []string
	// Notices state what a client meets on the broker of every selector other
	// than the default (design 5). `run` and reload log each at INFO at every
	// load, check-config prints them.
	Notices []string
}

// Nodes returns every node of the group in site order.
func (c *Config) Nodes() []model.NodeSpec {
	var out []model.NodeSpec
	for _, s := range c.Sites {
		out = append(out, s.Nodes...)
	}
	return out
}

// gates are the stage gates of the work orders still to come: a rule that
// refuses a key until the feature behind it ships. The validator runs every
// other rule whatever the gate says.
type gates struct {
	// transparent lifts "upstream_source accepts only proxy" (WO-22).
	transparent bool
}

// Parse decodes and validates a config file. It reads no file: the
// credential and CA files are ResolveFiles' business. On failure it returns
// every problem of the file as one error (errors.Join; one per line).
func Parse(data []byte) (*Config, error) {
	return parse(data, gates{})
}

func parse(data []byte, g gates) (*Config, error) {
	raw, problems := decode(data)
	if raw == nil {
		return nil, errors.Join(problems...)
	}
	l := &loader{reg: validate.New(), g: g, errs: problems, badSources: map[int]bool{}}
	cfg := l.load(raw)
	if len(l.errs) > 0 {
		return nil, errors.Join(l.errs...)
	}
	cfg.finish()
	return cfg, nil
}

// defaultAdminBind is the value of admin.bind when the key is absent.
const defaultAdminBind = "0.0.0.0:9900"

// AdminBind returns the canonical admin.bind of a config file and nothing
// else: the key is decoded without the strict rules of Parse and the default
// applies when it is absent. The value is held to the same rule as Parse
// holds it to (validate.BindAddr). It is for `healthcheck`, which must reach
// the running instance's /readyz even when the file on disk has a mistake in
// another key (an edit waiting for the next start, design 9). The error says
// that the YAML cannot be read, or names admin.bind and what is wrong with it.
func AdminBind(data []byte) (string, error) {
	var doc struct {
		Admin struct {
			Bind text `yaml:"bind"`
		} `yaml:"admin"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return "", notYAML(err)
	}
	bind := doc.Admin.Bind
	if !bind.Set {
		bind.Value, bind.Kind = defaultAdminBind, yaml.ScalarNode
	}
	if bind.Kind != yaml.ScalarNode {
		return "", withheld("admin.bind", "not a single value (a list or a block was written)", "write one value after the key")
	}
	addr, err := validate.BindAddr("admin.bind", bind.Value)
	if err != nil {
		return "", err
	}
	return addr.String(), nil
}

// decode is the YAML decode. The first result is nil when the file cannot be
// read at all (empty, not YAML), when it holds what the strict decoder takes
// without a word or that the loader would misread (a null list entry, a null
// key, an anchor, an alias, a merge key, a second document, see lint), or
// when the decoder dropped part of it (a repeated key, a value of the wrong
// shape): the loader would then report keys as missing that the file holds,
// or number entries wrongly. Otherwise the problems are the unknown keys, and
// the rest of the file is still checked.
func decode(data []byte) (*rawConfig, []error) {
	if len(data) > MaxFileSize {
		return nil, []error{withheld("file", "larger than 1 MiB",
			"check that --config names the config file")}
	}
	// The first pass reads the document as nodes: syntax errors, and what lint
	// refuses. The second is the strict typed decode.
	var doc yaml.Node
	first := yaml.NewDecoder(bytes.NewReader(data))
	switch err := first.Decode(&doc); {
	case errors.Is(err, io.EOF):
		return nil, []error{withheld("file", "is empty",
			"write the config; deploy/examples has one per deployment shape")}
	case err != nil:
		return nil, []error{notYAML(err)}
	}
	problems := lint(&doc)
	if !errors.Is(first.Decode(&yaml.Node{}), io.EOF) {
		problems = append(problems, withheld("file", "holds more than one YAML document",
			"keep one document and remove the --- separators"))
	}
	var raw rawConfig
	strict := yaml.NewDecoder(bytes.NewReader(data))
	strict.KnownFields(true)
	err := strict.Decode(&raw)
	var te *yaml.TypeError
	dropped := len(problems) > 0
	switch {
	case err == nil:
	case errors.As(err, &te):
		dropped = dropped || lossy(te)
		problems = append(problems, yamlProblems(te)...)
	default:
		return nil, append(problems, notYAML(err))
	}
	if dropped {
		return nil, problems
	}
	return &raw, problems
}

// notYAML is the error of a file that the decoder cannot read.
func notYAML(err error) error {
	return withheld("file", "is not valid YAML: "+decoderText(err.Error()),
		"fix the syntax; the line is named when the decoder knows it")
}

// decoderText is the decoder's message without any text of the file: two of
// its messages quote the file (an alias name, the text of a value), and a
// credential path key must never echo what was pasted in its place.
func decoderText(msg string) string {
	switch {
	case strings.Contains(msg, "unknown anchor "):
		return "an alias (*name) names no anchor"
	case strings.Contains(msg, "cannot decode "):
		return "a value does not fit its tag"
	}
	return plain(msg)
}

const (
	anchorRule = "uses a YAML anchor, alias or merge key"
	anchorHint = "write the value out; YAML anchors, aliases and merge keys are not accepted in this file"
)

// lint reports what the strict decoder takes without a word, or in a way
// that the loader would misread:
//   - a null entry of a list is dropped, so `allow_sources: [~]` would read as
//     the empty list (every source allowed) and later entries would move up
//     one index;
//   - a null key is skipped with its value;
//   - an anchor, an alias and a merge key are not accepted anywhere: a merged
//     key is a key written twice in effect, and the decoder resolves an alias
//     before the loader sees it.
//
// Null values stay "not set": `rise: ~` is the default.
func lint(n *yaml.Node) []error {
	var out []error
	at := func(c *yaml.Node) string { return "line[" + strconv.Itoa(c.Line) + "]" }
	if n.Anchor != "" || n.Kind == yaml.AliasNode {
		out = append(out, withheld(at(n), anchorRule, anchorHint))
	}
	switch n.Kind {
	case yaml.DocumentNode:
		for _, c := range n.Content {
			out = append(out, lint(c)...)
		}
	case yaml.SequenceNode:
		for _, c := range n.Content {
			if c.Kind == yaml.ScalarNode && c.ShortTag() == "!!null" {
				out = append(out, withheld(at(c), "empty list entry", "write the entry, or remove the dash"))
				continue
			}
			out = append(out, lint(c)...)
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i]
			if k.Kind == yaml.ScalarNode {
				switch k.ShortTag() {
				case "!!null":
					out = append(out, withheld(at(k), "empty key", "name the key, or remove the line"))
				case "!!merge":
					out = append(out, withheld(at(k), anchorRule, anchorHint))
				}
			}
			out = append(out, lint(k)...)
			out = append(out, lint(n.Content[i+1])...)
		}
	}
	return out
}

// yamlProblems turns the messages of the YAML decoder into errors of the
// design's format. The decoder's messages carry the Go type names and part of
// the value, so only the kind of problem, the line and, for a key, the key
// are taken from them; the key is echoed under the validate policy.
func yamlProblems(te *yaml.TypeError) []error {
	out := make([]error, len(te.Errors))
	for i, m := range te.Errors {
		out[i] = yamlProblem(m)
	}
	return out
}

// lossy reports whether the decoder dropped part of the file: any problem
// other than an unknown key. A repeated key makes it skip the whole block,
// and a value of the wrong shape is dropped, a list entry with it.
func lossy(te *yaml.TypeError) bool {
	for _, m := range te.Errors {
		_, body, _ := strings.Cut(m, ": ")
		if !strings.HasPrefix(body, "field ") || !strings.Contains(body, " not found in type ") {
			return true
		}
	}
	return false
}

func yamlProblem(msg string) error {
	line := 0
	body := msg
	if rest, ok := strings.CutPrefix(msg, "line "); ok {
		num, b, _ := strings.Cut(rest, ": ")
		line, _ = strconv.Atoi(num)
		body = b
	}
	path := "line[" + strconv.Itoa(line) + "]"
	switch {
	case strings.HasPrefix(body, "field ") && strings.Contains(body, " not found in type "):
		key, _, _ := strings.Cut(strings.TrimPrefix(body, "field "), " not found in type ")
		return validate.NewError(path, key, "unknown key",
			"remove it or fix the spelling; a key removed from this proxy is refused the same way, see docs/configuration.md")
	case strings.HasPrefix(body, "field ") && strings.Contains(body, " already set in type "):
		key, _, _ := strings.Cut(strings.TrimPrefix(body, "field "), " already set in type ")
		return validate.NewError(path, key, "key written twice", "keep one of the two")
	case strings.HasPrefix(body, "mapping key "):
		key, _, _ := strings.Cut(strings.TrimPrefix(body, "mapping key "), " already defined at line ")
		if u, err := strconv.Unquote(key); err == nil {
			key = u
		}
		return validate.NewError(path, key, "key written twice", "keep one of the two")
	}
	return withheld(path, "wrong shape of value: a single value stands where a block or a list is expected, or the reverse",
		"compare the key with its example in deploy/examples and docs/configuration.md")
}

// plain reduces decoder text to a short, safe line: letters, digits and a few
// marks, at most 160 bytes.
func plain(s string) string {
	b := []byte(s)
	if len(b) > 160 {
		b = b[:160]
	}
	for i, c := range b {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte(" .,:;_-()'", c) >= 0) {
			b[i] = '?'
		}
	}
	return string(b)
}

// finish sets the opt-ins, warnings and notices of a successful load.
func (c *Config) finish() {
	if c.Probes.Semp.TLS.InsecureSkipVerify {
		c.OptIns = append(c.OptIns, "probes.tls.insecure_skip_verify")
	}
	if c.Probes.Semp.AllowPlaintext {
		c.OptIns = append(c.OptIns, "probes.semp.allow_plaintext")
	}
	if f := c.Figures(); f.EndOfHold > WarnHold {
		c.Warnings = append(c.Warnings, "probes.fall x probes.interval + resolution.hold is "+f.EndOfHold.String()+
			", above "+WarnHold.String()+": a silent target stays dialled and a kept VPN reading blocks a promotion that long, and an unread node of a conflict keeps it refused as long; lower resolution.hold, probes.fall or probes.interval")
	}
	if c.Topology == model.TopologyMultiActive && !c.hasClientListener() {
		c.Warnings = append(c.Warnings, "transparent.topology is multi-active but no listener has upstream_source client; the setting has no effect")
	}
	c.Notices = c.targetNotices()
}

func (c *Config) hasClientListener() bool {
	for _, l := range c.Listeners {
		if l.SourceMode == model.SourceClient {
			return true
		}
	}
	return false
}
