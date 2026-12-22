// Package deploy holds no product code: its tests pin the posture of the
// shipped artifacts (docs/plan/design.md 13). The quadlet and Kubernetes
// rows join with their examples.
package deploy

import (
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/hafio/solace-proxy/internal/config"
)

const (
	proxyService = "solace-proxy"
	runtimeUser  = "65532:65532"
	configTarget = "/etc/solace-proxy/config.yaml"
	secretsDir   = "/run/secrets/"
)

// composeSet is one Compose artifact and the config it runs with. A dev set
// meets the reduced rows of design 13: no secret ownership, fd limit or image
// reference, and the admin port on 127.0.0.1.
type composeSet struct {
	file, config string
	dev          bool
	services     []string
}

// composeSets is the artifact table of the Compose files.
func composeSets() []composeSet {
	return []composeSet{
		{file: "compose/compose.yaml", config: "compose/config.yaml", services: []string{proxyService}},
		{file: "dev/compose.yaml", config: "dev/config.yaml", dev: true,
			services: []string{"fake-a1", "fake-a2", "fake-b1", "fake-b2", proxyService}},
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.FromSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func loadConfig(t *testing.T, path string) *config.Config {
	t.Helper()
	cfg, err := config.Parse([]byte(read(t, path)))
	if err != nil {
		t.Fatalf("%s does not parse: %v", path, err)
	}
	return cfg
}

func parseYAML(t *testing.T, raw string) map[string]any {
	t.Helper()
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		t.Fatalf("parse: %v", err)
	}
	return doc
}

func asMap(v any) map[string]any { m, _ := v.(map[string]any); return m }
func asList(v any) []any         { l, _ := v.([]any); return l }
func asString(v any) string      { s, _ := v.(string); return s }

// ---- image reference ---------------------------------------------------------

var imageRef = regexp.MustCompile(`^ghcr\.io/hafio/solace-proxy:` +
	`(REPLACE_TAG@sha256:REPLACE_DIGEST|v?[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.]+)?@sha256:[0-9a-f]{64})$`)

// composeImage is the Compose form of the rule: a required variable whose
// message states the form, so no file names a tag of its own.
const composeImage = "${SOLACE_PROXY_IMAGE:?set it to ghcr.io/hafio/solace-proxy:<tag>@sha256:<digest>}"

func TestImageReferenceRule(t *testing.T) {
	digest := "@sha256:" + strings.Repeat("a", 64)
	for ref, want := range map[string]bool{
		"ghcr.io/hafio/solace-proxy:1.2.3" + digest:                      true,
		"ghcr.io/hafio/solace-proxy:1.2.3-rc.1" + digest:                 true,
		"ghcr.io/hafio/solace-proxy:REPLACE_TAG@sha256:REPLACE_DIGEST":   true,
		"ghcr.io/hafio/solace-proxy:latest":                              false,
		"ghcr.io/hafio/solace-proxy:latest" + digest:                     false,
		"ghcr.io/hafio/solace-proxy:1.2.3":                               false,
		"ghcr.io/hafio/solace-proxy" + digest:                            false,
		"ghcr.io/hafio/solace-proxy:1.2.3@sha256:abc":                    false,
		"ghcr.io/other/solace-proxy:1.2.3" + digest:                      false,
		"ghcr.io/hafio/solace-proxy:1.2.3" + digest + "\nprivileged: ok": false,
	} {
		if got := imageRef.MatchString(ref); got != want {
			t.Errorf("image reference %q: accepted %v, want %v", ref, got, want)
		}
	}
}

// ---- forbidden widening tokens -----------------------------------------------

var forbiddenText = []*regexp.Regexp{
	regexp.MustCompile(`privileged["']?\s*:\s*["']?true`),
	regexp.MustCompile(`\bcap_add\b`),
	regexp.MustCompile(`\bdevices\s*:`),
	regexp.MustCompile(`\bsysctls\s*:`),
	regexp.MustCompile(`\bnetwork_mode\s*:\s*["']?host`),
	regexp.MustCompile(`\bpid\s*:\s*["']?host`),
	regexp.MustCompile(`\bipc\s*:\s*["']?host`),
	regexp.MustCompile(`\bread_only\s*:\s*["']?false`),
	regexp.MustCompile(`no-new-privileges\s*[=:]\s*false`),
	regexp.MustCompile(`(seccomp|apparmor)\s*[=:]\s*unconfined`),
	regexp.MustCompile(`\buser\s*:\s*["']?(root|0)\b`),
	regexp.MustCompile(`:latest\b`),
}

// stripComments removes YAML comments: a # at the start of a line or after a
// blank, outside quotes.
func stripComments(raw string) string {
	var out strings.Builder
	for _, line := range strings.Split(raw, "\n") {
		var quote byte
		end := len(line)
		for i := 0; i < len(line); i++ {
			c := line[i]
			switch {
			case quote != 0:
				if c == quote {
					quote = 0
				}
				continue
			case c == '"' || c == '\'':
				quote = c
				continue
			case c == '#' && (i == 0 || line[i-1] == ' ' || line[i-1] == '\t'):
				end = i
			}
			if end != len(line) {
				break
			}
		}
		out.WriteString(line[:end] + "\n")
	}
	return out.String()
}

// forbiddenKeys walks every parsed key of the file.
func forbiddenKeys(v any) []string {
	var out []string
	for _, item := range asList(v) {
		out = append(out, forbiddenKeys(item)...)
	}
	for key, val := range asMap(v) {
		text := fmt.Sprint(val)
		bad := false
		switch key {
		case "cap_add", "devices", "sysctls":
			bad = true
		case "privileged":
			bad = text != "false"
		case "read_only":
			bad = text != "true"
		case "network_mode", "pid", "ipc":
			bad = text == "host"
		case "user":
			uid, _, _ := strings.Cut(text, ":")
			n, err := strconv.Atoi(uid)
			bad = uid == "root" || (err == nil && n == 0)
		case "security_opt":
			for _, o := range asList(val) {
				s := strings.ReplaceAll(fmt.Sprint(o), ":", "=")
				if s == "no-new-privileges=false" || s == "seccomp=unconfined" || s == "apparmor=unconfined" {
					bad = true
				}
			}
		case "image":
			bad = strings.Contains(text, ":latest")
		}
		if bad {
			out = append(out, fmt.Sprintf("forbidden: %s: %s", key, text))
		}
		out = append(out, forbiddenKeys(val)...)
	}
	return out
}

func forbidden(doc map[string]any, raw string) []string {
	out := forbiddenKeys(doc)
	text := stripComments(raw)
	for _, re := range forbiddenText {
		if m := re.FindString(text); m != "" {
			out = append(out, fmt.Sprintf("forbidden text: %q", m))
		}
	}
	return out
}

// ---- required rows -----------------------------------------------------------

type problems []string

func (p *problems) add(format string, a ...any) { *p = append(*p, fmt.Sprintf(format, a...)) }

// exact fails when the key is absent or holds another value.
func (p *problems) exact(where string, m map[string]any, key string, want any) {
	if got, ok := m[key]; !ok || !reflect.DeepEqual(got, want) {
		p.add("%s: %s is %#v, want %#v", where, key, m[key], want)
	}
}

// serviceKeys are the keys a service may hold; anything else (env_file,
// userns_mode, extends and the like) is a row nobody has looked at.
var serviceKeys = []string{"image", "build", "command", "depends_on", "user", "privileged", "read_only",
	"cap_drop", "security_opt", "networks", "ports", "volumes", "secrets", "environment", "mem_limit",
	"cpus", "ulimits", "healthcheck", "stop_grace_period", "restart"}

var (
	memLimit = regexp.MustCompile(`^([0-9]+)m$`)
	goLimit  = regexp.MustCompile(`^([0-9]+)MiB$`)
)

// commonRows are the rows every service of every Compose set meets.
func (p *problems) commonRows(name string, doc, svc map[string]any) {
	for key := range svc {
		if !slices.Contains(serviceKeys, key) {
			p.add("%s: key %s is not in the list of reviewed keys", name, key)
		}
	}
	p.exact(name, svc, "privileged", false)
	p.exact(name, svc, "read_only", true)
	p.exact(name, svc, "user", runtimeUser)
	p.exact(name, svc, "cap_drop", []any{"ALL"})
	p.exact(name, svc, "security_opt", []any{"no-new-privileges=true"})
	p.exact(name, svc, "restart", "unless-stopped")
	p.exact(name, asMap(svc["ulimits"]), "core", 0)

	nets := asList(svc["networks"])
	if len(nets) != 1 {
		p.add("%s: networks is %v, want one named bridge network", name, nets)
	} else if net := asMap(asMap(doc["networks"])[asString(nets[0])]); !reflect.DeepEqual(net, map[string]any{"driver": "bridge"}) {
		p.add("%s: network %v is %v, want driver bridge and nothing else", name, nets[0], net)
	}

	env := asMap(svc["environment"])
	if len(env) != 2 {
		p.add("%s: environment is %v, want TZ and GOMEMLIMIT only (secrets are files)", name, env)
	}
	p.exact(name, env, "TZ", "UTC")
	mem := memLimit.FindStringSubmatch(asString(svc["mem_limit"]))
	soft := goLimit.FindStringSubmatch(asString(env["GOMEMLIMIT"]))
	if mem == nil || soft == nil {
		p.add("%s: mem_limit %v and GOMEMLIMIT %v, want <n>m and <n>MiB", name, svc["mem_limit"], env["GOMEMLIMIT"])
	} else {
		hard, _ := strconv.Atoi(mem[1])
		if s, _ := strconv.Atoi(soft[1]); s >= hard {
			p.add("%s: GOMEMLIMIT %dMiB is not below mem_limit %dm", name, s, hard)
		}
	}
}

// proxyRows are the rows of the proxy service against its config.
func (p *problems) proxyRows(set composeSet, doc, svc map[string]any, cfg *config.Config) {
	const name = proxyService
	p.exact(name, svc, "healthcheck", map[string]any{
		"test":     []any{"CMD", "/solace-proxy", "healthcheck", "--config", configTarget},
		"interval": "10s", "timeout": "6s", "retries": 3, "start_period": "30s",
	})

	sum := cfg.Shutdown.PreStopDelay + cfg.Shutdown.DrainTimeout + cfg.Shutdown.CloseSpread
	grace, err := time.ParseDuration(asString(svc["stop_grace_period"]))
	if err != nil || grace <= sum {
		p.add("%s: stop_grace_period %v must be a duration above the shutdown sum %s", name, svc["stop_grace_period"], sum)
	}

	p.exact(name, svc, "volumes", []any{map[string]any{
		"type": "bind", "source": "./config.yaml", "target": configTarget, "read_only": true,
		"bind": map[string]any{"create_host_path": false},
	}})

	p.portRows(set, svc, cfg)
	p.secretRows(doc, svc, cfg)

	for _, key := range []string{"command", "entrypoint"} {
		if _, ok := svc[key]; ok {
			p.add("%s: %s is set; the image gives it", name, key)
		}
	}
}

// portRows holds the published ports equal to the listeners of the config.
// The example never publishes the admin port; the dev stack publishes it and
// the listeners on 127.0.0.1.
func (p *problems) portRows(set composeSet, svc map[string]any, cfg *config.Config) {
	binds := make([]string, 0, len(cfg.Listeners)+1)
	for _, l := range cfg.Listeners {
		binds = append(binds, l.Bind)
	}
	prefix := ""
	if set.dev {
		prefix = "127.0.0.1:"
		binds = append(binds, cfg.Admin.Bind)
	}
	var want, got []string
	for _, b := range binds {
		ap, err := netip.ParseAddrPort(b)
		if err != nil {
			p.add("%s: bind %q: %v", proxyService, b, err)
			continue
		}
		port := strconv.Itoa(int(ap.Port()))
		want = append(want, prefix+port+":"+port)
	}
	for _, v := range asList(svc["ports"]) {
		got = append(got, fmt.Sprint(v))
	}
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		p.add("%s: ports are %v, want %v", proxyService, got, want)
	}
}

// credentialFiles are the files the config expects as secrets.
func credentialFiles(cfg *config.Config) []string {
	files := []string{cfg.Probes.Semp.UsernameFile, cfg.Probes.Semp.PasswordFile}
	if ca := cfg.Probes.Semp.TLS.CAFile; strings.HasPrefix(ca, secretsDir) {
		files = append(files, ca)
	}
	return files
}

// secretRows: secrets come from host files, at absolute targets under
// /run/secrets, and are exactly the files the config names.
func (p *problems) secretRows(doc, svc map[string]any, cfg *config.Config) {
	var targets []string
	top := asMap(doc["secrets"])
	for _, v := range asList(svc["secrets"]) {
		s := asMap(v)
		source, target := asString(s["source"]), asString(s["target"])
		targets = append(targets, target)
		if len(s) != 2 || source == "" || target != secretsDir+source {
			p.add("%s: secret %v, want source and the absolute target %s<source>", proxyService, v, secretsDir)
		}
		p.exact("secrets", top, source, map[string]any{"file": "./secrets/" + source})
	}
	if len(top) != len(targets) {
		p.add("secrets: %d defined, %d used", len(top), len(targets))
	}
	want := credentialFiles(cfg)
	slices.Sort(want)
	slices.Sort(targets)
	if !slices.Equal(targets, want) {
		p.add("%s: secret targets are %v, the config names %v", proxyService, targets, want)
	}
}

// exampleRows are the rows a shipped example meets and the dev stack does not.
func (p *problems) exampleRows(svc map[string]any) {
	const name = proxyService
	p.exact(name, svc, "image", composeImage)
	p.exact(name, svc, "mem_limit", "1536m")
	p.exact(name, svc, "cpus", 2)
	p.exact(name, asMap(svc["environment"]), "GOMEMLIMIT", "900MiB")
	p.exact(name, asMap(svc["ulimits"]), "nofile", map[string]any{"soft": 262144, "hard": 262144})
	if _, ok := svc["build"]; ok {
		p.add("%s: an example runs the release image and builds nothing", name)
	}
}

// devRows: both images are built locally, the fake brokers publish nothing
// and hold no credential.
func (p *problems) devRows(name string, svc map[string]any) {
	want := map[string]any{"context": "../.."}
	if name != proxyService {
		want["target"] = "fakebroker"
		for _, key := range []string{"ports", "volumes", "secrets"} {
			if _, ok := svc[key]; ok {
				p.add("%s: a fake broker has no %s", name, key)
			}
		}
		if command, ok := svc["command"]; ok {
			if _, isList := command.([]any); !isList {
				p.add("%s: command is %#v, want a list", name, command)
			}
		}
		for _, arg := range asList(svc["command"]) {
			a := fmt.Sprint(arg)
			if flag := strings.TrimLeft(a, "-"); strings.HasPrefix(flag, "user") || strings.HasPrefix(flag, "password") {
				p.add("%s: no credential on argv: %s", name, a)
			}
		}
		if _, ok := svc["stop_grace_period"]; !ok {
			p.add("%s: stop_grace_period is missing", name)
		}
	}
	p.exact(name, svc, "build", want)
	if _, ok := svc["image"]; ok {
		p.add("%s: the dev stack builds its images", name)
	}
}

// tagRows refuses local tags: Compose acts on `!reset` and `!override`, and a
// decode into plain values does not show them.
func (p *problems) tagRows(n *yaml.Node) {
	if strings.HasPrefix(n.Tag, "!") && !strings.HasPrefix(n.Tag, "!!") {
		p.add("line %d: the tag %s is not allowed", n.Line, n.Tag)
	}
	for _, child := range n.Content {
		p.tagRows(child)
	}
}

// fileRows are the rows of the file as Compose loads it: it merges every YAML
// document and follows top-level keys such as `include`.
func (p *problems) fileRows(set composeSet, doc map[string]any, raw string) {
	for key := range doc {
		switch {
		case key == "name" || key == "services" || key == "networks" || key == "secrets":
		case key == "x-fake" && set.dev:
		default:
			p.add("top-level key %s is not in the list of reviewed keys", key)
		}
	}
	dec := yaml.NewDecoder(strings.NewReader(raw))
	docs := 0
	for {
		var n yaml.Node
		err := dec.Decode(&n)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			p.add("parse: %v", err)
			break
		}
		docs++
		p.tagRows(&n)
	}
	if docs != 1 {
		p.add("the file holds %d YAML documents, want 1", docs)
	}
}

// composeProblems is every rule of a Compose set: what it lacks and what it
// must not hold.
func composeProblems(set composeSet, doc map[string]any, raw string, cfg *config.Config) []string {
	p := problems(forbidden(doc, raw))
	p.fileRows(set, doc, raw)
	if !strings.Contains(raw, "# Floor: Docker Compose v2 with the long `secrets` syntax.") {
		p.add("the floor comment is missing")
	}
	services := asMap(doc["services"])
	var names []string
	for name := range services {
		names = append(names, name)
	}
	slices.Sort(names)
	if !slices.Equal(names, set.services) {
		p.add("services are %v, want %v", names, set.services)
	}
	for _, name := range names {
		svc := asMap(services[name])
		p.commonRows(name, doc, svc)
		if set.dev {
			p.devRows(name, svc)
		}
	}
	proxy := asMap(services[proxyService])
	p.proxyRows(set, doc, proxy, cfg)
	if !set.dev {
		p.exampleRows(proxy)
	}
	return p
}

func TestComposePosture(t *testing.T) {
	for _, set := range composeSets() {
		t.Run(set.file, func(t *testing.T) {
			raw := read(t, set.file)
			for _, problem := range composeProblems(set, parseYAML(t, raw), raw, loadConfig(t, set.config)) {
				t.Error(problem)
			}
		})
	}
}

// A required value that is missing fails as a wrong one does.
func TestComposeMissingValueFails(t *testing.T) {
	for _, set := range composeSets() {
		raw := read(t, set.file)
		cfg := loadConfig(t, set.config)
		keys := []string{"user", "privileged", "read_only", "cap_drop", "security_opt", "networks", "ports",
			"volumes", "secrets", "environment", "mem_limit", "ulimits", "healthcheck", "stop_grace_period", "restart"}
		if set.dev {
			keys = append(keys, "build")
		} else {
			keys = append(keys, "image", "cpus")
		}
		for _, key := range keys {
			doc := parseYAML(t, raw)
			svc := asMap(asMap(doc["services"])[proxyService])
			if _, ok := svc[key]; !ok {
				t.Errorf("%s: the proxy service has no %s", set.file, key)
				continue
			}
			delete(svc, key)
			if len(composeProblems(set, doc, raw, cfg)) == 0 {
				t.Errorf("%s: removing %s goes unnoticed", set.file, key)
			}
		}
	}
}

// plant replaces old, which the file holds exactly once, with new.
func plant(t *testing.T, raw, old, replacement string) string {
	t.Helper()
	if n := strings.Count(raw, old); n != 1 {
		t.Fatalf("anchor %q occurs %d times, want 1", old, n)
	}
	return strings.Replace(raw, old, replacement, 1)
}

func TestComposeWideningTokensAreForbidden(t *testing.T) {
	raw := read(t, "compose/compose.yaml")
	const user = `    user: "65532:65532"` + "\n"
	const opt = "      - no-new-privileges=true\n"
	cases := map[string][2]string{
		"privileged":           {"privileged: false\n", "privileged: true\n"},
		"cap_add":              {user, user + "    cap_add: [NET_ADMIN]\n"},
		"devices":              {user, user + "    devices: [/dev/net/tun]\n"},
		"sysctls":              {user, user + "    sysctls: {net.ipv4.ip_forward: 1}\n"},
		"host network":         {user, user + "    network_mode: host\n"},
		"host pid":             {user, user + "    pid: host\n"},
		"host ipc":             {user, user + "    ipc: host\n"},
		"writable root":        {"    read_only: true\n    cap_drop", "    read_only: false\n    cap_drop"},
		"new privileges":       {opt, "      - no-new-privileges=false\n"},
		"seccomp off":          {opt, opt + "      - seccomp=unconfined\n"},
		"apparmor off":         {opt, opt + "      - apparmor:unconfined\n"},
		"root by name":         {user, "    user: root\n"},
		"uid 0":                {user, `    user: "0:65532"` + "\n"},
		"latest":               {composeImage, "ghcr.io/hafio/solace-proxy:latest"},
		"flow-style privilege": {user, user + "    deploy: {privileged: true}\n"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			changed := plant(t, raw, c[0], c[1])
			if len(forbidden(parseYAML(t, changed), changed)) == 0 {
				t.Errorf("%q is not refused", c[1])
			}
		})
	}
	commented := raw + "# privileged: true, cap_add, network_mode: host\n"
	if got := forbidden(parseYAML(t, commented), commented); len(got) != 0 {
		t.Errorf("a comment is refused: %v", got)
	}
}

func TestComposeWrongValueFails(t *testing.T) {
	set := composeSets()[0]
	raw := read(t, set.file)
	cfg := loadConfig(t, set.config)
	const port = `      - "55443:55443"` + "\n"
	cases := map[string][2]string{
		"admin port published":        {port, port + `      - "9900:9900"` + "\n"},
		"listener not published":      {port, ""},
		"relative secret target":      {"target: /run/secrets/semp-password", "target: semp-password"},
		"secret from the environment": {"file: ./secrets/semp-password", "environment: SEMP_PASSWORD"},
		"env file":                    {"    restart:", "    env_file: .env\n    restart:"},
		"grace below the sum":         {"stop_grace_period: 40s", "stop_grace_period: 25s"},
		"writable config":             {"        read_only: true\n", "        read_only: true\n        consistency: cached\n"},
		"floor comment absent":        {"# Floor:", "# Flor:"},
		"second document": {"    file: ./secrets/semp-password\n",
			"    file: ./secrets/semp-password\n---\nservices:\n  solace-proxy:\n    ports: [\"9900:9900\"]\n"},
		"include":                          {"name: solace-proxy\nservices:\n", "name: solace-proxy\ninclude: [extra.yaml]\nservices:\n"},
		"reset capabilities":               {"    cap_drop:\n      - ALL\n", "    cap_drop: !reset [ALL]\n"},
		"reset user":                       {`    user: "65532:65532"`, `    user: !reset "65532:65532"`},
		"health check off":                 {"      start_period: 30s\n", "      start_period: 30s\n      disable: true\n"},
		"health timeout below the command": {"      timeout: 6s\n", "      timeout: 1s\n"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			changed := plant(t, raw, c[0], c[1])
			if len(composeProblems(set, parseYAML(t, changed), changed, cfg)) == 0 {
				t.Errorf("replacing %q by %q goes unnoticed", c[0], c[1])
			}
		})
	}
}

func TestDevComposeWrongValueFails(t *testing.T) {
	set := composeSets()[1]
	raw := read(t, set.file)
	cfg := loadConfig(t, set.config)
	const node = "      - -node=a1=0.0.0.0:8080,role=Primary,vpn=orders:Up\n"
	cases := map[string][2]string{
		"credential with two dashes": {node, node + "      - --user=dev-user\n"},
		"command as one string": {"    command:\n      - -control=127.0.0.1:9100\n" + node +
			"      - -backend=a1=0.0.0.0:55555,mode=announce\n",
			"    command: \"-control=127.0.0.1:9100 -user=dev-user\"\n"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			changed := plant(t, raw, c[0], c[1])
			if len(composeProblems(set, parseYAML(t, changed), changed, cfg)) == 0 {
				t.Errorf("replacing %q by %q goes unnoticed", c[0], c[1])
			}
		})
	}
}

// ---- configs of the sets -----------------------------------------------------

func configFiles(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob("examples/*.yaml")
	if err != nil || len(files) == 0 {
		t.Fatalf("no example config found: %v", err)
	}
	for _, set := range composeSets() {
		files = append(files, set.config)
	}
	return files
}

// instanceProblems is the instance-agnostic rule of design 3 for a standard
// set: wildcard binds, no value that names the host the proxy runs on, and
// the fixed credential paths.
func instanceProblems(cfg *config.Config) []string {
	var p problems
	binds := map[string]string{"admin.bind": cfg.Admin.Bind}
	for _, l := range cfg.Listeners {
		binds["listener "+string(l.Name)] = l.Bind
	}
	for what, bind := range binds {
		if ap, err := netip.ParseAddrPort(bind); err != nil || !ap.Addr().IsUnspecified() {
			p.add("%s %q is not the wildcard address", what, bind)
		}
	}
	for _, n := range cfg.Nodes() {
		for _, host := range []string{n.Host, n.ProbeHost} {
			ip, err := netip.ParseAddr(host)
			if strings.EqualFold(host, "localhost") || (err == nil && (ip.IsLoopback() || ip.IsUnspecified())) {
				p.add("node %s points at %q, the host of one instance", n.Name, host)
			}
		}
	}
	for _, f := range []string{cfg.Probes.Semp.UsernameFile, cfg.Probes.Semp.PasswordFile} {
		if !strings.HasPrefix(f, secretsDir) {
			p.add("probes.semp credential file %q is not under %s", f, secretsDir)
		}
	}
	return p
}

// Every example config is instance-agnostic and carries probes.semp with
// both credential files, and the Compose example's secrets hold both.
func TestConfigsAreInstanceAgnostic(t *testing.T) {
	mounted := map[string]bool{}
	doc := parseYAML(t, read(t, "compose/compose.yaml"))
	for _, v := range asList(asMap(asMap(doc["services"])[proxyService])["secrets"]) {
		mounted[asString(asMap(v)["target"])] = true
	}
	for _, file := range configFiles(t) {
		t.Run(file, func(t *testing.T) {
			cfg := loadConfig(t, file)
			for _, problem := range instanceProblems(cfg) {
				t.Error(problem)
			}
			for _, f := range credentialFiles(cfg) {
				if !mounted[f] {
					t.Errorf("the Compose secrets list does not hold %q", f)
				}
			}
		})
	}
}

func TestInstanceSpecificValuesFail(t *testing.T) {
	raw := read(t, "compose/config.yaml")
	for name, c := range map[string][2]string{
		"listener bound to one address": {`"0.0.0.0:55555"`, `"192.0.2.10:55555"`},
		"admin on loopback":             {`"0.0.0.0:9900"`, `"127.0.0.1:9900"`},
		"broker on this host":           {"host: broker-a1.dc1.example.internal", "host: localhost"},
		"credential elsewhere":          {"/run/secrets/semp-password", "/etc/semp-password"},
	} {
		t.Run(name, func(t *testing.T) {
			cfg, err := config.Parse([]byte(plant(t, raw, c[0], c[1])))
			if err != nil {
				t.Fatal(err)
			}
			if len(instanceProblems(cfg)) == 0 {
				t.Errorf("%q goes unnoticed", c[1])
			}
		})
	}
}

// ---- Dockerfile --------------------------------------------------------------

type stage struct {
	from  []string // the words of the FROM line after FROM
	lines []string
}

// stages splits a Dockerfile into its stages; comments are dropped and
// continued lines joined.
func stages(raw string) []stage {
	var out []stage
	var held strings.Builder
	for _, line := range strings.Split(raw, "\n") {
		text := strings.TrimSpace(line)
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		if part, more := strings.CutSuffix(text, `\`); more {
			held.WriteString(part)
			continue
		}
		held.WriteString(text)
		full := held.String()
		held.Reset()
		if rest, ok := strings.CutPrefix(full, "FROM "); ok {
			out = append(out, stage{from: strings.Fields(rest)})
		} else if len(out) > 0 {
			out[len(out)-1].lines = append(out[len(out)-1].lines, full)
		}
	}
	return out
}

var pinned = regexp.MustCompile(`@sha256:[0-9a-f]{64}$`)

// copiedFrom finds the source of `COPY --from=` and `RUN --mount=...,from=`.
var copiedFrom = regexp.MustCompile(`(?:--from=|--mount=\S*?\bfrom=)([^,\s]+)`)

func dockerfileProblems(raw string) []string {
	var p problems
	first, _, _ := strings.Cut(raw, "\n")
	if !strings.HasPrefix(first, "# syntax=") || !pinned.MatchString(first) {
		p.add("the syntax frontend is not pinned by digest")
	}
	all := stages(raw)
	if len(all) == 0 {
		return append(p, "no stage")
	}
	names := map[string]int{}
	byName := map[string]stage{}
	for i, s := range all {
		words := s.from
		if len(words) > 0 && strings.HasPrefix(words[0], "--platform=") {
			words = words[1:]
		}
		if len(words) == 0 {
			p.add("stage %d names no image", i)
			continue
		}
		if _, ok := names[words[0]]; !ok && words[0] != "scratch" && !pinned.MatchString(words[0]) {
			p.add("image %s is not pinned by digest", words[0])
		}
		// names holds the earlier stages only at this point.
		for _, line := range s.lines {
			for _, m := range copiedFrom.FindAllStringSubmatch(line, -1) {
				if _, ok := names[m[1]]; !ok && !pinned.MatchString(m[1]) {
					p.add("image %s is not pinned by digest", m[1])
				}
			}
		}
		if len(words) == 3 {
			names[words[2]] = i
			byName[words[2]] = s
		}
	}

	last := all[len(all)-1]
	if !slices.Equal(last.from, []string{"scratch"}) {
		p.add("the last stage is FROM %v, want the unnamed runtime stage FROM scratch", last.from)
	}
	want := []string{
		"COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt",
		"COPY --from=builder /solace-proxy /solace-proxy",
		"COPY --from=builder /staging/licenses/ /licenses/",
		"USER " + runtimeUser,
		`ENTRYPOINT ["/solace-proxy"]`,
		`CMD ["run", "--config", "` + configTarget + `"]`,
	}
	if !slices.Equal(last.lines, want) {
		p.add("the runtime stage holds %q, want %q", last.lines, want)
	}
	if i, ok := names["fakebroker"]; !ok || i >= len(all)-1 {
		p.add("the fakebroker stage must exist and sit before the runtime stage")
	}
	if !slices.Contains(byName["fakebroker"].lines, "USER "+runtimeUser) {
		p.add("the fakebroker stage does not run as %s", runtimeUser)
	}
	if from := byName["builder"].from; len(from) == 0 || from[0] != "--platform=$BUILDPLATFORM" {
		p.add("the builder stage is not cross-compiled with --platform=$BUILDPLATFORM")
	}
	build := strings.Join(byName["builder"].lines, "\n")
	for _, need := range []string{
		"ENV GOTOOLCHAIN=local", "ARG VERSION", "ARG COMMIT",
		"CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build", "-trimpath",
		`for f in "$d"/LICEN[CS]E* "$d"/NOTICE* "$d"/COPYING* "$d"/PATENTS*; do`,
		"-X main.version=$VERSION -X main.commit=$COMMIT",
		`cp LICENSE "$out/LICENSE"`, `cp "$(go env GOROOT)/LICENSE"`,
		`cp deploy/licenses/ca-certificates/NOTICE "$out/ca-certificates/NOTICE"`, "go list -deps", "out=/staging/licenses",
	} {
		if !strings.Contains(build, need) {
			p.add("the builder stage lacks %q", need)
		}
	}
	return p
}

func TestDockerfile(t *testing.T) {
	raw := read(t, "../Dockerfile")
	for _, problem := range dockerfileProblems(raw) {
		t.Error(problem)
	}
	if _, err := os.Stat("../LICENSE"); err != nil {
		t.Errorf("the LICENSE file that the image ships: %v", err)
	}
	if notice := read(t, "licenses/ca-certificates/NOTICE"); !strings.Contains(notice, "Mozilla Public License, version 2.0") {
		t.Error("the notice of the CA bundle does not name its licence, the Mozilla Public License 2.0")
	}
	for name, c := range map[string][2]string{
		"no licences":     {"COPY --from=builder /staging/licenses/ /licenses/\n", ""},
		"root":            {"COPY --from=builder /staging/licenses/ /licenses/\nUSER 65532:65532\n", "COPY --from=builder /staging/licenses/ /licenses/\n"},
		"stage appended":  {`CMD ["run", "--config", "/etc/solace-proxy/config.yaml"]`, `CMD ["run", "--config", "/etc/solace-proxy/config.yaml"]` + "\nFROM scratch AS extra"},
		"unpinned image":  {"golang:1.27.5-alpine@sha256:", "golang:1.27.5-alpine AS x\nFROM builder@"},
		"host toolchain":  {"ENV GOTOOLCHAIN=local\n", ""},
		"no licence text": {`cp LICENSE "$out/LICENSE"; `, ""},
		"no CA notice":    {`cp deploy/licenses/ca-certificates/NOTICE "$out/ca-certificates/NOTICE"; `, ""},
		"unpinned copy source": {"ENV GOTOOLCHAIN=local\n", "ENV GOTOOLCHAIN=local\n" +
			"COPY --from=alpine:3 /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt\n"},
		"no module notices": {` "$d"/NOTICE*`, ""},
		"cgo left on": {`RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build \` + "\n        -trimpath -ldflags \"-s -w -X",
			`RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build \` + "\n        -trimpath -ldflags \"-s -w -X"},
	} {
		t.Run(name, func(t *testing.T) {
			if len(dockerfileProblems(plant(t, raw, c[0], c[1]))) == 0 {
				t.Errorf("replacing %q by %q goes unnoticed", c[0], c[1])
			}
		})
	}
}

// Secret files and the .env file created beside a Compose file reach neither
// git nor the image build context.
func TestSecretFilesAreIgnored(t *testing.T) {
	for _, file := range []string{"../.gitignore", "../.dockerignore"} {
		lines := strings.Split(read(t, file), "\n")
		for _, want := range []string{"deploy/*/secrets/", "deploy/*/.env"} {
			if !slices.Contains(lines, want) {
				t.Errorf("%s does not ignore %s", file, want)
			}
		}
	}
}
