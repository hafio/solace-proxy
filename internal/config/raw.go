package config

import (
	"slices"

	"gopkg.in/yaml.v3"
)

// The raw types mirror the file, key for key. Every scalar is a text: the
// loader hands the text exactly as the file wrote it to the rule registered
// in internal/validate, so a number, a duration or a word is judged by the
// one grammar and never by the YAML decoder. A key that is absent, or null,
// leaves its text unset and the default applies. The strict decode refuses a
// key that no field names (KnownFields) and a key written twice.

// text is one scalar of the file as written.
type text struct {
	Value string
	// Kind is the YAML node kind of the value; a value that is not a scalar
	// (a list or a block) is refused by the loader. An alias or an anchor
	// never gets here: lint refuses them in the whole file.
	Kind yaml.Kind
	// Set is true when the key is present with a value.
	Set bool
}

// UnmarshalYAML never fails: a problem is recorded and reported by the loader
// with the path of the key, so that every problem of the file is collected.
func (t *text) UnmarshalYAML(n *yaml.Node) error {
	t.take(n)
	return nil
}

// take records a node. A null leaves the text unset, as an absent key does
// (the decoder never calls UnmarshalYAML for a null, so only the hand-walked
// sni.default block gets here with one).
func (t *text) take(n *yaml.Node) {
	if n.ShortTag() == "!!null" {
		return
	}
	t.Set, t.Kind = true, n.Kind
	if n.Kind == yaml.ScalarNode {
		t.Value = n.Value
	}
}

type rawConfig struct {
	Version     text           `yaml:"version"`
	Mode        text           `yaml:"mode"`
	Group       text           `yaml:"group"`
	Sites       []rawSite      `yaml:"sites"`
	Probes      rawProbes      `yaml:"probes"`
	Resolution  rawResolution  `yaml:"resolution"`
	Transparent rawTransparent `yaml:"transparent"`
	VPNs        []rawVPN       `yaml:"vpns"`
	Listeners   []rawListener  `yaml:"listeners"`
	Limits      rawLimits      `yaml:"limits"`
	Keepalive   rawKeepalive   `yaml:"keepalive"`
	Admin       rawAdmin       `yaml:"admin"`
	Log         rawLog         `yaml:"log"`
	Reload      rawReload      `yaml:"reload"`
	Shutdown    rawShutdown    `yaml:"shutdown"`
}

type rawSite struct {
	Name  text      `yaml:"name"`
	Nodes []rawNode `yaml:"nodes"`
}

type rawNode struct {
	Name      text `yaml:"name"`
	Host      text `yaml:"host"`
	ProbeHost text `yaml:"probe_host"`
}

type rawProbes struct {
	Interval   text    `yaml:"interval"`
	Rise       text    `yaml:"rise"`
	Fall       text    `yaml:"fall"`
	DNSRefresh text    `yaml:"dns_refresh"`
	Semp       rawSemp `yaml:"semp"`
	TLS        rawTLS  `yaml:"tls"`
}

type rawSemp struct {
	Scheme         text `yaml:"scheme"`
	Port           text `yaml:"port"`
	AllowPlaintext text `yaml:"allow_plaintext"`
	Timeout        text `yaml:"timeout"`
	UsernameFile   text `yaml:"username_file"`
	PasswordFile   text `yaml:"password_file"`
}

type rawTLS struct {
	CAFile             text `yaml:"ca_file"`
	ServerName         text `yaml:"server_name"`
	InsecureSkipVerify text `yaml:"insecure_skip_verify"`
}

type rawResolution struct {
	Hold text `yaml:"hold"`
}

type rawTransparent struct {
	Topology text `yaml:"topology"`
}

type rawVPN struct {
	Name       text `yaml:"name"`
	PinnedSite text `yaml:"pinned_site"`
}

type rawListener struct {
	Name                 text            `yaml:"name"`
	Bind                 text            `yaml:"bind"`
	Protocol             text            `yaml:"protocol"`
	BackendPort          text            `yaml:"backend_port"`
	BackendPortOverrides map[string]text `yaml:"backend_port_overrides"`
	VPN                  text            `yaml:"vpn"`
	Target               rawTarget       `yaml:"target"`
	MaxConnections       text            `yaml:"max_connections"`
	AllowSources         []text          `yaml:"allow_sources"`
	UpstreamSource       text            `yaml:"upstream_source"`
	// SNI is nil when the listener has no sni block.
	SNI *rawSNI `yaml:"sni"`
}

type rawTarget struct {
	Site text `yaml:"site"`
	Node text `yaml:"node"`
}

type rawSNI struct {
	PeekTimeout text       `yaml:"peek_timeout"`
	NoSNI       text       `yaml:"no_sni"`
	UnknownSNI  text       `yaml:"unknown_sni"`
	Default     rawDefault `yaml:"default"`
	Routes      []rawRoute `yaml:"routes"`
}

type rawRoute struct {
	Host   text      `yaml:"host"`
	VPN    text      `yaml:"vpn"`
	Target rawTarget `yaml:"target"`
}

// rawDefault is the sni.default key, which has two shapes: a scalar, the
// name of a site, or a block with vpn and target. It decodes itself, because
// a struct decode cannot take both; the block is checked for unknown and
// repeated keys here, as the strict decode does elsewhere.
type rawDefault struct {
	// Site is the scalar form. cfg:"self" tells the reflection test that the
	// field stands for the key itself.
	Site   text      `yaml:"-" cfg:"self"`
	VPN    text      `yaml:"vpn"`
	Target rawTarget `yaml:"target"`

	set      bool
	problems []keyProblem
}

type problemKind int

const (
	problemUnknown problemKind = iota // a key the block does not have
	problemRepeat                     // a key written twice
	problemShape                      // a block expected, another shape written
)

// keyProblem is a problem found by the hand-walk of the sni.default block.
type keyProblem struct {
	key  string
	line int
	kind problemKind
}

func (d *rawDefault) UnmarshalYAML(n *yaml.Node) error {
	d.set = true
	if n.Kind != yaml.MappingNode {
		d.Site.take(n)
		return nil
	}
	fields := d.strictFields(n, "vpn", "target")
	if v, ok := fields["vpn"]; ok {
		d.VPN.take(v)
	}
	if v, ok := fields["target"]; ok {
		d.takeTarget(v)
	}
	return nil
}

func (d *rawDefault) takeTarget(n *yaml.Node) {
	if n.ShortTag() == "!!null" {
		return
	}
	if n.Kind != yaml.MappingNode {
		d.problems = append(d.problems, keyProblem{key: "target", line: n.Line, kind: problemShape})
		return
	}
	fields := d.strictFields(n, "site", "node")
	if v, ok := fields["site"]; ok {
		d.Target.Site.take(v)
	}
	if v, ok := fields["node"]; ok {
		d.Target.Node.take(v)
	}
}

// strictFields returns the value node of each allowed key of a mapping node
// and records every other key, and every repeated key, as a problem.
func (d *rawDefault) strictFields(n *yaml.Node, allowed ...string) map[string]*yaml.Node {
	found := make(map[string]*yaml.Node, len(allowed))
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		_, seen := found[k.Value]
		switch {
		case !slices.Contains(allowed, k.Value):
			d.problems = append(d.problems, keyProblem{key: k.Value, line: k.Line, kind: problemUnknown})
		case seen:
			d.problems = append(d.problems, keyProblem{key: k.Value, line: k.Line, kind: problemRepeat})
		default:
			found[k.Value] = v
		}
	}
	return found
}

type rawLimits struct {
	MaxConnections   text `yaml:"max_connections"`
	MaxPeeks         text `yaml:"max_peeks"`
	MaxDialsPerNode  text `yaml:"max_dials_per_node"`
	MaxPerSource     text `yaml:"max_per_source"`
	HandshakeTimeout text `yaml:"handshake_timeout"`
	DialTimeout      text `yaml:"dial_timeout"`
	HalfCloseTimeout text `yaml:"half_close_timeout"`
	FdCheck          text `yaml:"fd_check"`
}

type rawKeepalive struct {
	Client      rawLeg `yaml:"client"`
	Upstream    rawLeg `yaml:"upstream"`
	UserTimeout text   `yaml:"user_timeout"`
}

type rawLeg struct {
	Idle     text `yaml:"idle"`
	Interval text `yaml:"interval"`
	Count    text `yaml:"count"`
}

type rawAdmin struct {
	Bind  text `yaml:"bind"`
	Pprof text `yaml:"pprof"`
}

type rawLog struct {
	Level       text `yaml:"level"`
	Connections text `yaml:"connections"`
}

type rawReload struct {
	WatchInterval text `yaml:"watch_interval"`
}

type rawShutdown struct {
	PreStopDelay text `yaml:"pre_stop_delay"`
	DrainTimeout text `yaml:"drain_timeout"`
	CloseSpread  text `yaml:"close_spread"`
}
