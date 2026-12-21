package main

import (
	"bytes"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hafio/solace-proxy/internal/secret"
	"github.com/hafio/solace-proxy/internal/validate"
)

const (
	maxConfigBytes = 1 << 20
	maxCABytes     = 1 << 20
	maxNodes       = 16
	maxVPNs        = 64
	maxPortsPerVPN = 16
)

// services are the client services whose ports tcp-probe and rest-probe
// read from the lab config (lab-spike.md section 3).
func services() []string {
	return []string{"smf", "smf-compressed", "smf-tls", "web", "web-tls", "rest", "rest-tls", "mqtt", "amqp"}
}

func isRESTService(s string) bool { return s == "rest" || s == "rest-tls" }

// labConfig is the lab.json of lab-spike.md section 2. VPN names in it are
// compared with reply text for the summary only; they are never sent.
type labConfig struct {
	Nodes []nodeConf `json:"nodes"`
	VPNs  []vpnConf  `json:"vpns"`
	Semp  sempConf   `json:"semp"`
}

type nodeConf struct {
	Name       string `json:"name"`
	Host       string `json:"host"`
	SempPort   int    `json:"semp_port"`
	SempScheme string `json:"semp_scheme"`
	Monitor    bool   `json:"monitor"`
}

type sempConf struct {
	UserFile     string `json:"user_file"`
	PasswordFile string `json:"password_file"`
	CAFile       string `json:"ca_file"`
}

type vpnConf struct {
	Name             string     `json:"name"`
	Ports            []portConf `json:"ports"`
	RestUserFile     string     `json:"rest_user_file"`
	RestPasswordFile string     `json:"rest_password_file"`
}

type portConf struct {
	Service string `json:"service"`
	Port    int    `json:"port"`
}

// loadConfig reads and checks the lab config at path.
func loadConfig(path string) (labConfig, error) {
	f, err := os.Open(path)
	if err != nil {
		return labConfig{}, fmt.Errorf("open the lab config %q: %w; check the -config path and that this user can read it", path, err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxConfigBytes+1))
	if err != nil {
		return labConfig{}, fmt.Errorf("read the lab config %q: %w", path, err)
	}
	if len(data) > maxConfigBytes {
		return labConfig{}, fmt.Errorf("the lab config %q is larger than 1 MiB; name the lab.json file", path)
	}
	cfg, err := parseConfig(data)
	if err != nil {
		return labConfig{}, fmt.Errorf("lab config %q: %w", path, err)
	}
	return cfg, nil
}

// parseConfig decodes the JSON strictly (no unknown field, no trailing
// data) and checks every value through internal/validate.
func parseConfig(data []byte) (labConfig, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var cfg labConfig
	if err := dec.Decode(&cfg); err != nil {
		return labConfig{}, fmt.Errorf("not valid lab.json: %w; compare it with the example in docs/plan/lab-spike.md section 2", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return labConfig{}, errors.New("not valid lab.json: data after the JSON object; keep one object in the file")
	}
	if err := cfg.check(); err != nil {
		return labConfig{}, err
	}
	return cfg, nil
}

func (c *labConfig) check() error {
	if n := len(c.Nodes); n == 0 || n > maxNodes {
		return fmt.Errorf("nodes: %d entries; list 1 to %d nodes", n, maxNodes)
	}
	if len(c.VPNs) > maxVPNs {
		return fmt.Errorf("vpns: %d entries; list at most %d", len(c.VPNs), maxVPNs)
	}
	names := make([]string, len(c.Nodes))
	for i, n := range c.Nodes {
		at := func(k string) string { return fmt.Sprintf("nodes[%d].%s", i, k) }
		names[i] = n.Name
		if err := firstError(
			validate.Name(at("name"), n.Name),
			validate.Host(at("host"), n.Host),
			portError(at("semp_port"), n.SempPort),
			validate.Enum(at("semp_scheme"), n.SempScheme, "http", "https"),
		); err != nil {
			return err
		}
	}
	if err := validate.Unique(func(i int) string { return fmt.Sprintf("nodes[%d].name", i) }, names); err != nil {
		return err
	}
	if err := firstError(
		validate.FilePath("semp.user_file", c.Semp.UserFile),
		validate.FilePath("semp.password_file", c.Semp.PasswordFile),
		validate.Optional(validate.FilePath)("semp.ca_file", c.Semp.CAFile),
	); err != nil {
		return err
	}
	vpns := make([]string, len(c.VPNs))
	for i, v := range c.VPNs {
		vpns[i] = v.Name
		if err := v.check(i); err != nil {
			return err
		}
	}
	return validate.Unique(func(i int) string { return fmt.Sprintf("vpns[%d].name", i) }, vpns)
}

func (v vpnConf) check(i int) error {
	at := func(k string) string { return fmt.Sprintf("vpns[%d].%s", i, k) }
	if err := validate.VPNName(at("name"), v.Name); err != nil {
		return err
	}
	if len(v.Ports) > maxPortsPerVPN {
		return fmt.Errorf("%s: %d entries; list at most %d", at("ports"), len(v.Ports), maxPortsPerVPN)
	}
	seen := make([]string, len(v.Ports))
	rest := false
	for j, p := range v.Ports {
		seen[j] = p.Service
		rest = rest || isRESTService(p.Service)
		if err := firstError(
			validate.Enum(fmt.Sprintf("vpns[%d].ports[%d].service", i, j), p.Service, services()...),
			portError(fmt.Sprintf("vpns[%d].ports[%d].port", i, j), p.Port),
		); err != nil {
			return err
		}
	}
	if err := validate.Unique(func(j int) string { return fmt.Sprintf("vpns[%d].ports[%d].service", i, j) }, seen); err != nil {
		return err
	}
	if rest || v.RestUserFile != "" || v.RestPasswordFile != "" {
		return firstError(
			validate.FilePath(at("rest_user_file"), v.RestUserFile),
			validate.FilePath(at("rest_password_file"), v.RestPasswordFile),
		)
	}
	return nil
}

// portError checks a port number through internal/validate.
func portError(field string, port int) error {
	_, err := validate.Port(field, strconv.Itoa(port))
	return err
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// credentials is a user name and a password read from files.
type credentials struct{ user, pass secret.Secret }

// loadCredentials reads both files; an error names the file, never the
// content (internal/secret).
func loadCredentials(load func(string) (secret.Secret, error), userFile, passFile string) (credentials, error) {
	user, err := load(userFile)
	if err != nil {
		return credentials{}, fmt.Errorf("user file: %w", err)
	}
	pass, err := load(passFile)
	if err != nil {
		return credentials{}, fmt.Errorf("password file: %w", err)
	}
	return credentials{user: user, pass: pass}, nil
}

// masker removes credentials from any text before it is stored or printed:
// a broker or a proxy on the path could echo a request header back.
type masker struct{ needles []string }

const maskText = "(masked)"

func newMasker(creds ...credentials) *masker {
	var needles []string
	for _, c := range creds {
		if c.pass.IsZero() {
			continue
		}
		token := base64.StdEncoding.EncodeToString([]byte(c.user.Reveal() + ":" + c.pass.Reveal()))
		needles = append(needles, token, c.pass.Reveal())
	}
	return &masker{needles: needles}
}

// maskN replaces every credential in s and says how many replacements it
// made, so that a stored exchange can say the mask altered it.
func (m *masker) maskN(s string) (string, int) {
	n := 0
	for _, x := range m.needles {
		n += strings.Count(s, x)
		s = strings.ReplaceAll(s, x, maskText)
	}
	return s, n
}

func (m *masker) mask(s string) string {
	out, _ := m.maskN(s)
	return out
}

// loadCAPool reads a PEM file of CA certificates, nil for no file.
func loadCAPool(path string) (*x509.CertPool, error) {
	if path == "" {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open semp.ca_file %q: %w; check the path and that this user can read it", path, err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxCABytes+1))
	if err != nil {
		return nil, fmt.Errorf("read semp.ca_file %q: %w", path, err)
	}
	if len(data) > maxCABytes {
		return nil, fmt.Errorf("semp.ca_file %q is larger than 1 MiB; name a PEM file of CA certificates", path)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(data) {
		return nil, fmt.Errorf("semp.ca_file %q holds no PEM certificate; name a PEM file of CA certificates", path)
	}
	return pool, nil
}

// runFlags are the flags of capture, tcp-probe and rest-probe.
type runFlags struct {
	config, label, out string
	every, forDur      time.Duration
	count              int    // 0: not given
	countBody          string // the VPN-list body of -count, made from the validated number
}

var repeatRange = validate.DurationRange{Min: time.Millisecond, Max: 24 * time.Hour}

// parseRunFlags reads and validates the flags of a repeating mode. Nothing
// reaches a broker before every value has passed internal/validate.
func parseRunFlags(mode string, args []string, errw io.Writer, withCount bool) (runFlags, error) {
	var f runFlags
	var every, forDur, count string
	fs := newFlagSet(mode, errw)
	fs.StringVar(&f.config, "config", "", "absolute path of the lab.json file (required)")
	fs.StringVar(&f.label, "label", "", "the state being captured, such as ha-steady (required)")
	fs.StringVar(&f.out, "out", "", "absolute path of the output directory, outside the repo (required)")
	fs.StringVar(&every, "every", "", "repeat at this interval, such as 1s (with -for)")
	fs.StringVar(&forDur, "for", "", "repeat for this long, such as 120s (with -every)")
	if withCount {
		fs.StringVar(&count, "count", "", "paging capture only: ask for this many VPN entries per page, 1 to 100")
	}
	if err := parseFlags(fs, args); err != nil {
		return runFlags{}, err
	}
	for _, r := range []struct{ name, v string }{{"-config", f.config}, {"-label", f.label}, {"-out", f.out}} {
		if r.v == "" {
			return runFlags{}, usagef("%s is required", r.name)
		}
	}
	if err := firstError(
		validate.FilePath("-config", f.config),
		validate.Name("-label", f.label),
		validate.FilePath("-out", f.out),
	); err != nil {
		return runFlags{}, &usageError{err: err}
	}
	if (every == "") != (forDur == "") {
		return runFlags{}, usagef("-every and -for go together: give both to repeat, or neither to run once")
	}
	if every != "" {
		var err error
		if f.every, err = validate.Duration("-every", every, repeatRange); err != nil {
			return runFlags{}, &usageError{err: err}
		}
		if f.forDur, err = validate.Duration("-for", forDur, repeatRange); err != nil {
			return runFlags{}, &usageError{err: err}
		}
		if f.forDur < f.every {
			return runFlags{}, usagef("-for %v is shorter than -every %v: the first run would be the only one; raise -for or drop both", f.forDur, f.every)
		}
	}
	if count != "" {
		n, err := validate.Int("-count", count, validate.IntRange{Min: 1, Max: 100})
		if err == nil {
			f.countBody, err = countBody(int(n))
		}
		if err != nil {
			return runFlags{}, &usageError{err: err}
		}
		f.count = int(n)
	}
	return f, nil
}
