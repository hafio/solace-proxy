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
	// targets lifts "target accepts only the default selector" (WO-16).
	targets bool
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
	l := &loader{reg: validate.New(), g: g, errs: problems}
	cfg := l.load(raw)
	if len(l.errs) > 0 {
		return nil, errors.Join(l.errs...)
	}
	cfg.finish()
	return cfg, nil
}

// decode is the strict YAML decode. The first result is nil when the file
// cannot be read at all (empty, not YAML, several documents); otherwise the
// problems are the unknown and repeated keys and the values of the wrong
// shape, and the rest of the file is still checked.
func decode(data []byte) (*rawConfig, []error) {
	if len(data) > MaxFileSize {
		return nil, []error{withheld("file", "larger than 1 MiB",
			"check that --config names the config file")}
	}
	var raw rawConfig
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	err := dec.Decode(&raw)
	var te *yaml.TypeError
	switch {
	case errors.Is(err, io.EOF):
		return nil, []error{withheld("file", "is empty",
			"write the config; deploy/examples has one per deployment shape")}
	case err == nil:
	case errors.As(err, &te):
		return &raw, yamlProblems(te)
	default:
		return nil, []error{withheld("file", "is not valid YAML: "+plain(err.Error()),
			"fix the syntax at the line named")}
	}
	if !errors.Is(dec.Decode(&yaml.Node{}), io.EOF) {
		return nil, []error{withheld("file", "holds more than one YAML document",
			"keep one document and remove the --- separators")}
	}
	return &raw, nil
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

// finish sets the opt-ins and warnings of a successful load.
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
}

func (c *Config) hasClientListener() bool {
	for _, l := range c.Listeners {
		if l.SourceMode == model.SourceClient {
			return true
		}
	}
	return false
}
