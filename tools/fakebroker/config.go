package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/netip"
	"strings"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/validate"
)

var errHelp = errors.New("help requested")

// maxPerKind bounds the nodes and the backends of one run.
const maxPerKind = 64

// roles is the fixed list of role texts a node can be given (F-H7).
func roles() []string { return []string{"Primary", "Backup", "Monitor", "Undefined"} }

type nodeSpec struct {
	name string
	addr netip.AddrPort
	tls  bool
	role string

	// activity is the activity of the node's own-role virtual router at the
	// start; empty keeps what the role gives. vpns are its VPN entries.
	activity string
	vpns     []vpnSpec
}

type vpnSpec struct {
	name   string
	status model.LocalStatus
}

type backendSpec struct {
	name string
	addr netip.AddrPort
	mode fakebroker.BackendMode
}

type config struct {
	nodes        []nodeSpec
	backends     []backendSpec
	control      netip.AddrPort
	user         string
	passwordFile string
	tlsCert      string
	tlsKey       string
	selfSigned   bool
}

// multiFlag collects a repeatable flag.
type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, " ") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func parseFlags(args []string, stderr io.Writer) (config, error) {
	var (
		cfg      config
		nodes    multiFlag
		backends multiFlag
		control  string
	)
	fs := flag.NewFlagSet("fakebroker", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Var(&nodes, "node", "NAME=ADDR[,tls][,role=ROLE][,activity=TEXT][,vpn=NAME:STATUS]: a fake SEMP node (repeatable)")
	fs.Var(&backends, "backend", "NAME=ADDR[,mode=echo|sink|announce]: a TCP backend (repeatable)")
	fs.StringVar(&control, "control", "", "loopback ADDR:PORT of the control endpoint (required)")
	fs.StringVar(&cfg.user, "user", "", "Basic auth user name for every node (with -password-file)")
	fs.StringVar(&cfg.passwordFile, "password-file", "", "absolute path of the password file")
	fs.StringVar(&cfg.tlsCert, "tls-cert", "", "absolute path of the certificate for nodes with tls")
	fs.StringVar(&cfg.tlsKey, "tls-key", "", "absolute path of the key for nodes with tls")
	fs.BoolVar(&cfg.selfSigned, "tls-self-signed", false, "use a throw-away certificate for nodes with tls")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return config{}, errHelp
		}
		return config{}, err
	}
	if fs.NArg() > 0 {
		return config{}, fmt.Errorf("unexpected argument %q: every setting is a flag", fs.Arg(0))
	}
	if err := cfg.fill(nodes, backends, control); err != nil {
		return config{}, err
	}
	return cfg, nil
}

// fill validates every flag value through internal/validate (design 10)
// and the fixed word lists.
func (c *config) fill(nodes, backends []string, control string) error {
	if control == "" {
		return errors.New("-control is required: give a loopback address such as 127.0.0.1:9100")
	}
	ap, err := validate.BindAddr("-control", control)
	if err != nil {
		return err
	}
	if !ap.Addr().IsLoopback() {
		return fmt.Errorf("-control %s is not a loopback address: the endpoint changes broker state without "+
			"authentication, so bind 127.0.0.1 or [::1]", ap)
	}
	c.control = ap
	if len(nodes) == 0 {
		return errors.New("at least one -node is required, for example -node a1=127.0.0.1:8080")
	}
	if len(nodes) > maxPerKind || len(backends) > maxPerKind {
		return fmt.Errorf("at most %d -node and %d -backend flags are allowed", maxPerKind, maxPerKind)
	}
	seen := map[string]bool{}
	for _, v := range nodes {
		n, err := parseNode(v)
		if err != nil {
			return err
		}
		if seen[n.name] {
			return fmt.Errorf("-node name %q is used twice: node names must be unique", n.name)
		}
		seen[n.name] = true
		c.nodes = append(c.nodes, n)
	}
	seen = map[string]bool{}
	for _, v := range backends {
		b, err := parseBackend(v)
		if err != nil {
			return err
		}
		if seen[b.name] {
			return fmt.Errorf("-backend name %q is used twice: backend names must be unique", b.name)
		}
		seen[b.name] = true
		c.backends = append(c.backends, b)
	}
	return c.checkShared()
}

// checkShared validates the settings every node shares.
func (c *config) checkShared() error {
	if (c.user == "") != (c.passwordFile == "") {
		return errors.New("-user and -password-file go together: give both for Basic auth, or neither")
	}
	if c.user != "" {
		if err := validate.Name("-user", c.user); err != nil {
			return err
		}
		if err := validate.FilePath("-password-file", c.passwordFile); err != nil {
			return err
		}
	}
	for _, p := range []struct{ flag, v string }{{"-tls-cert", c.tlsCert}, {"-tls-key", c.tlsKey}} {
		if p.v != "" {
			if err := validate.FilePath(p.flag, p.v); err != nil {
				return err
			}
		}
	}
	if (c.tlsCert == "") != (c.tlsKey == "") {
		return errors.New("-tls-cert and -tls-key go together")
	}
	if c.selfSigned && c.tlsCert != "" {
		return errors.New("-tls-self-signed and -tls-cert are alternatives: give one")
	}
	hasTLS := false
	for _, n := range c.nodes {
		hasTLS = hasTLS || n.tls
	}
	if hasTLS && !c.selfSigned && c.tlsCert == "" {
		return errors.New("a node asks for tls: give -tls-cert and -tls-key, or -tls-self-signed")
	}
	return nil
}

// splitSpec splits "NAME=ADDR,opt,opt" into the name, the address and the
// options.
func splitSpec(flagName, v string) (name, addr string, opts []string, err error) {
	parts := strings.Split(v, ",")
	name, addr, ok := strings.Cut(parts[0], "=")
	if !ok {
		return "", "", nil, fmt.Errorf("%s: want NAME=ADDR[,option...], got %q", flagName, v)
	}
	return name, addr, parts[1:], nil
}

func parseNode(v string) (nodeSpec, error) {
	name, addr, opts, err := splitSpec("-node", v)
	if err != nil {
		return nodeSpec{}, err
	}
	if err := validate.Name("-node.name", name); err != nil {
		return nodeSpec{}, err
	}
	ap, err := validate.BindAddr("-node["+name+"].addr", addr)
	if err != nil {
		return nodeSpec{}, err
	}
	n := nodeSpec{name: name, addr: ap, role: "Primary"}
	seen := map[string]bool{}
	for _, o := range opts {
		key, val, _ := strings.Cut(o, "=")
		if seen[key] && key != "vpn" { // vpn repeats, once per VPN
			return nodeSpec{}, fmt.Errorf("-node %s: option %q is given twice", name, key)
		}
		seen[key] = true
		switch key {
		case "tls":
			if o != "tls" {
				return nodeSpec{}, fmt.Errorf("-node %s: tls takes no value", name)
			}
			n.tls = true
		case "role":
			if err := validate.Enum("-node["+name+"].role", val, roles()...); err != nil {
				return nodeSpec{}, err
			}
			n.role = val
		case "activity":
			if err := validate.Enum("-node["+name+"].activity", val, texts(model.AllActivities())...); err != nil {
				return nodeSpec{}, err
			}
			n.activity = val
		case "vpn":
			v, err := parseVPN(name, val)
			if err != nil {
				return nodeSpec{}, err
			}
			for _, have := range n.vpns {
				if have.name == v.name {
					return nodeSpec{}, fmt.Errorf("-node %s: VPN %q is given twice", name, v.name)
				}
			}
			n.vpns = append(n.vpns, v)
		default:
			return nodeSpec{}, fmt.Errorf("-node %s: unknown option (use tls, role=ROLE, activity=TEXT or vpn=NAME:STATUS)", name)
		}
	}
	if n.activity != "" && n.role != "Primary" && n.role != "Backup" {
		return nodeSpec{}, fmt.Errorf("-node %s: activity needs role Primary or Backup, not %s", name, n.role)
	}
	return n, nil
}

// parseVPN reads "NAME:STATUS"; the last colon splits, since a VPN name may
// hold one and a status never does.
func parseVPN(node, v string) (vpnSpec, error) {
	i := strings.LastIndexByte(v, ':')
	if i < 0 {
		return vpnSpec{}, fmt.Errorf("-node %s: want vpn=NAME:STATUS, got %q", node, v)
	}
	if err := validate.VPNName("-node["+node+"].vpn", v[:i]); err != nil {
		return vpnSpec{}, err
	}
	if err := validate.Enum("-node["+node+"].vpn.status", v[i+1:], texts(model.AllLocalStatuses())...); err != nil {
		return vpnSpec{}, err
	}
	return vpnSpec{name: v[:i], status: model.LocalStatus(v[i+1:])}, nil
}

func parseBackend(v string) (backendSpec, error) {
	name, addr, opts, err := splitSpec("-backend", v)
	if err != nil {
		return backendSpec{}, err
	}
	if err := validate.Name("-backend.name", name); err != nil {
		return backendSpec{}, err
	}
	ap, err := validate.BindAddr("-backend["+name+"].addr", addr)
	if err != nil {
		return backendSpec{}, err
	}
	b := backendSpec{name: name, addr: ap, mode: fakebroker.BackendEcho}
	if len(opts) > 1 {
		return backendSpec{}, fmt.Errorf("-backend %s: only one option is allowed (mode=MODE)", name)
	}
	for _, o := range opts {
		key, val, _ := strings.Cut(o, "=")
		if key != "mode" {
			return backendSpec{}, fmt.Errorf("-backend %s: unknown option (use mode=MODE)", name)
		}
		var words []string
		for _, m := range fakebroker.BackendModes() {
			words = append(words, string(m))
		}
		if err := validate.Enum("-backend["+name+"].mode", val, words...); err != nil {
			return backendSpec{}, err
		}
		b.mode = fakebroker.BackendMode(val)
	}
	return b, nil
}
