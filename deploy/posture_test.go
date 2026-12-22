// Package deploy holds no product code: its tests pin the posture of the
// shipped artifacts (docs/plan/design.md 13).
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

const composeFloor = "# Floor: Docker Compose v2 with the long `secrets` syntax."

// exampleNofile is the hard descriptor limit of the Compose and quadlet
// examples.
const exampleNofile = 262144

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
	regexp.MustCompile(`(?m)(^|[{,])\s*-?\s*["']?add["']?\s*:`),
	regexp.MustCompile(`allowPrivilegeEscalation["']?\s*:\s*["']?true`),
	regexp.MustCompile(`runAsNonRoot["']?\s*:\s*["']?false`),
	regexp.MustCompile(`runAsUser["']?\s*:\s*["']?0\b`),
	regexp.MustCompile(`readOnlyRootFilesystem["']?\s*:\s*["']?false`),
	regexp.MustCompile(`hostNetwork["']?\s*:\s*["']?true`),
	regexp.MustCompile(`\b(hostPID|hostIPC|hostUsers|hostPort)\b`),
	regexp.MustCompile(`\bUnconfined\b`),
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
		// The Kubernetes keys.
		case "capabilities":
			add := asMap(val)["add"]
			bad = add != nil && fmt.Sprint(add) != "[]"
		case "allowPrivilegeEscalation", "hostNetwork":
			bad = text != "false"
		case "runAsNonRoot", "readOnlyRootFilesystem":
			bad = text != "true"
		case "runAsUser":
			n, err := strconv.Atoi(text)
			bad = err != nil || n == 0
		case "hostPID", "hostIPC", "hostUsers", "hostPort":
			bad = true
		case "seccompProfile":
			bad = asMap(val)["type"] == "Unconfined"
		}
		if bad {
			out = append(out, fmt.Sprintf("forbidden: %s: %s", key, text))
		}
		out = append(out, forbiddenKeys(val)...)
	}
	return out
}

func forbidden(doc map[string]any, raw string) []string {
	return append(forbiddenKeys(doc), forbiddenInText(raw)...)
}

// forbiddenInText matches the raw YAML text without its comments.
func forbiddenInText(raw string) []string {
	var out []string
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
	p.exact(name, asMap(svc["ulimits"]), "nofile", map[string]any{"soft": exampleNofile, "hard": exampleNofile})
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
	p.documentRows(raw, set.dev)
}

// plainNodes refuses anchors, aliases and merge keys: kubectl apply -f applies
// a merge at its position, where this decoder lets the explicit keys win.
func (p *problems) plainNodes(n *yaml.Node) {
	if n.Kind == yaml.AliasNode || n.Anchor != "" || (n.Kind == yaml.ScalarNode && n.Value == "<<") {
		p.add("line %d: anchors, aliases and merge keys are not allowed", n.Line)
	}
	for _, child := range n.Content {
		p.plainNodes(child)
	}
}

// documentRows: a YAML artifact holds one document and no local tag, and
// without anchors no anchor, alias or merge key.
func (p *problems) documentRows(raw string, anchors bool) {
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
		if !anchors {
			p.plainNodes(&n)
		}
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
	p.floorRow(raw, composeFloor)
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
		p.fdRow(cfg)
	}
	return p
}

// fdRow holds the descriptor budget of the self-check (design 8) under the
// limit of the example, and keeps the check enforced.
func (p *problems) fdRow(cfg *config.Config) {
	if need := 6*cfg.Limits.MaxConnections + 1024; need > exampleNofile {
		p.add("limits.max_connections %d needs %d descriptors, the example grants %d",
			cfg.Limits.MaxConnections, need, exampleNofile)
	}
	if cfg.Limits.FdCheck != "enforce" {
		p.add("limits.fd_check is %s, want enforce", cfg.Limits.FdCheck)
	}
}

// composeConfigProblems are the rows of the text of an example's config.
func composeConfigProblems(raw string) []string {
	var p problems
	p.floorRow(raw, composeFloor)
	return p
}

func TestComposePosture(t *testing.T) {
	for _, set := range composeSets() {
		t.Run(set.file, func(t *testing.T) {
			raw := read(t, set.file)
			for _, problem := range composeProblems(set, parseYAML(t, raw), raw, loadConfig(t, set.config)) {
				t.Error(problem)
			}
			if set.dev {
				return
			}
			for _, problem := range composeConfigProblems(read(t, set.config)) {
				t.Error(problem)
			}
		})
	}
}

// The floor comment is required in the config too, and at the top.
func TestComposeFloorFails(t *testing.T) {
	config := plant(t, read(t, "compose/config.yaml"), "# Floor:", "# Flor:")
	if len(composeConfigProblems(config)) == 0 {
		t.Error("a config without the floor comment goes unnoticed")
	}
	set := composeSets()[0]
	raw := read(t, set.file)
	moved := plant(t, raw, composeFloor+"\n", "") + composeFloor + "\n"
	if len(composeProblems(set, parseYAML(t, moved), moved, loadConfig(t, set.config))) == 0 {
		t.Error("a floor comment at the end of the file goes unnoticed")
	}
}

// A connection cap above the descriptor limit, or a check that only warns,
// fails for the Compose and the quadlet example.
func TestDescriptorBudgetFails(t *testing.T) {
	compose := composeSets()[0]
	unitRaw := read(t, "quadlet/"+containerFile)
	composeRaw := read(t, compose.file)
	for name, block := range map[string]string{
		"cap above the limit": "\nlimits:\n  max_connections: 50000\n",
		"check only warns":    "\nlimits:\n  fd_check: warn\n",
	} {
		t.Run(name, func(t *testing.T) {
			parse := func(file string) *config.Config {
				cfg, err := config.Parse([]byte(read(t, file) + block))
				if err != nil {
					t.Fatal(err)
				}
				return cfg
			}
			cfg := parse(compose.config)
			if len(composeProblems(compose, parseYAML(t, composeRaw), composeRaw, cfg)) == 0 {
				t.Error("compose: it goes unnoticed")
			}
			if len(containerProblems(unitRaw, parse("quadlet/config.yaml"))) == 0 {
				t.Error("quadlet: it goes unnoticed")
			}
		})
	}
}

// A shutdown sum that outgrows the unchanged kill timeout fails.
func TestShutdownSumAboveTheGraceFails(t *testing.T) {
	longer := func(file string) *config.Config {
		cfg, err := config.Parse([]byte(plant(t, read(t, file), "drain_timeout: 20s", "drain_timeout: 60s")))
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	if len(containerProblems(read(t, "quadlet/"+containerFile), longer("quadlet/config.yaml"))) == 0 {
		t.Error("quadlet: it goes unnoticed")
	}
	if len(kubeProblems("deployment.yaml", read(t, "kubernetes/deployment.yaml"), longer("kubernetes/config.yaml"))) == 0 {
		t.Error("kubernetes: it goes unnoticed")
	}
}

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
			if len(forbiddenKeys(parseYAML(t, changed))) == 0 {
				t.Errorf("%q is not refused on the parsed keys", c[1])
			}
			if len(forbiddenInText(changed)) == 0 {
				t.Errorf("%q is not refused on the text", c[1])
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
	return append(files, "quadlet/config.yaml", "kubernetes/config.yaml")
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

// optInProblems: a shipped example uses no named opt-in and loads without a
// warning.
func optInProblems(cfg *config.Config) []string {
	var p problems
	if len(cfg.OptIns) != 0 {
		p.add("named opt-ins in use: %v", cfg.OptIns)
	}
	if len(cfg.Warnings) != 0 {
		p.add("the load warns: %v", cfg.Warnings)
	}
	return p
}

// probeTLSProblems: the example configs use HTTPS with verification (design
// 10).
func probeTLSProblems(cfg *config.Config) []string {
	var p problems
	semp := cfg.Probes.Semp
	if semp.Scheme != "https" || semp.AllowPlaintext || semp.TLS.InsecureSkipVerify {
		p.add("probes are not HTTPS with verification: scheme %s, allow_plaintext %v, insecure_skip_verify %v",
			semp.Scheme, semp.AllowPlaintext, semp.TLS.InsecureSkipVerify)
	}
	return p
}

func TestUnverifiedProbesFail(t *testing.T) {
	for _, file := range []string{"compose/config.yaml", "quadlet/config.yaml", "kubernetes/config.yaml"} {
		for name, c := range map[string][2]string{
			"plain http":                 {"    scheme: https\n", "    scheme: http\n    allow_plaintext: true\n"},
			"no verification":            {"probes:\n", "probes:\n  tls:\n    insecure_skip_verify: true\n"},
			"no verification after semp": {"\nlisteners:\n", "\n  tls:\n    insecure_skip_verify: true\nlisteners:\n"},
		} {
			t.Run(file+": "+name, func(t *testing.T) {
				cfg, err := config.Parse([]byte(plant(t, read(t, file), c[0], c[1])))
				if err != nil {
					t.Fatal(err)
				}
				if len(optInProblems(cfg)) == 0 || len(probeTLSProblems(cfg)) == 0 {
					t.Errorf("%q goes unnoticed", c[1])
				}
			})
		}
	}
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
			// The dev stack talks to its fake brokers over plain HTTP.
			if file != "dev/config.yaml" {
				for _, problem := range append(optInProblems(cfg), probeTLSProblems(cfg)...) {
					t.Error(problem)
				}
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

// ---- the files of the quadlet and Kubernetes examples -------------------------

const (
	placeholderImage = "ghcr.io/hafio/solace-proxy:REPLACE_TAG@sha256:REPLACE_DIGEST"
	quadletFloor     = "# Floor: Podman 5.0 or later."
	kubeFloor        = "# Floor: Kubernetes 1.25 or later."
	containerFile    = "solace-proxy.container"
	networkFile      = "solace-proxy.network"
	secretPrefix     = "solace-proxy-"
)

// artifactFiles are the files of each example directory. Anything else, a
// drop-in directory included, is a file that nobody has looked at.
func artifactFiles() map[string][]string {
	return map[string][]string{
		".":       {"compose/", "dev/", "examples/", "kubernetes/", "licenses/", "posture_test.go", "quadlet/"},
		"compose": {"README.md", "compose.yaml", "config.yaml"},
		"dev":     {"compose.yaml", "config.yaml"},
		"quadlet": {"README.md", "config.yaml", containerFile, networkFile},
		"kubernetes": {"README.md", "config.yaml", "deployment.yaml", "kustomization.yaml",
			"networkpolicy.yaml", "pdb.yaml", "secret.example.yaml", "service.yaml"},
	}
}

func directoryProblems(dir string, names []string) []string {
	var p problems
	got, want := slices.Clone(names), slices.Clone(artifactFiles()[dir])
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		p.add("%s holds %v, want %v", dir, got, want)
	}
	return p
}

func TestArtifactDirectories(t *testing.T) {
	for dir, files := range artifactFiles() {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() {
				name += "/"
			}
			// What one installation of a Compose set holds, ignored by git.
			if (dir == "compose" || dir == "dev") && (name == "secrets/" || name == ".env") {
				continue
			}
			names = append(names, name)
		}
		for _, problem := range directoryProblems(dir, names) {
			t.Error(problem)
		}
		for _, extra := range []string{"solace-proxy.container.d/", "container.d/", "extra.yaml",
			"compose.override.yaml", "quadlet-rootless/"} {
			if len(directoryProblems(dir, append(slices.Clone(files), extra))) == 0 {
				t.Errorf("%s: %s goes unnoticed", dir, extra)
			}
		}
	}
}

// floorRow: the floor comment stands in the comment block at the top.
func (p *problems) floorRow(raw, floor string) {
	for _, line := range strings.Split(raw, "\n") {
		if !strings.HasPrefix(line, "#") {
			break
		}
		if line == floor {
			return
		}
	}
	p.add("the comment %q is missing at the top", floor)
}

// ---- quadlet units -----------------------------------------------------------

// unitFile is section -> key -> every value, in the order of the file.
type unitFile map[string]map[string][]string

// parseUnit reads the INI form of systemd and quadlet. It is stricter than
// they are: a line continuation and a section written twice are refused, so
// that no line can mean something else than it says.
func parseUnit(raw string) (unitFile, []string) {
	var p problems
	u := unitFile{}
	section := ""
	// systemd also ends a line at a carriage return or a NUL, so a comment
	// could hide a live key.
	if i := strings.IndexFunc(raw, func(r rune) bool { return r != '\n' && (r < ' ' || r > '~') }); i >= 0 {
		p.add("line %d: only printable ASCII and line feeds are allowed", 1+strings.Count(raw[:i], "\n"))
	}
	for i, line := range strings.Split(raw, "\n") {
		text := strings.TrimSpace(line)
		if strings.HasSuffix(text, `\`) {
			p.add("line %d: a line continuation is not allowed", i+1)
		}
		switch {
		case text == "" || text[0] == '#':
		case text[0] == ';':
			p.add("line %d: a comment starts with #; Podman 5.0 refuses ;", i+1)
		case strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]"):
			section = text[1 : len(text)-1]
			if _, ok := u[section]; ok {
				p.add("line %d: the section %s is written twice", i+1, section)
				continue
			}
			u[section] = map[string][]string{}
		default:
			key, value, ok := strings.Cut(text, "=")
			if !ok || section == "" {
				p.add("line %d: %q is not a key of a section", i+1, text)
				continue
			}
			key = strings.TrimSpace(key)
			u[section][key] = append(u[section][key], strings.TrimSpace(value))
		}
	}
	return u, p
}

// sameUnit holds a unit to the reviewed one: no section, key or value more or
// less. A repeated key, an empty assignment and a key in another letter case
// therefore all fail.
func (p *problems) sameUnit(got, want unitFile) {
	for section, keys := range want {
		if _, ok := got[section]; !ok {
			p.add("[%s] is missing", section)
		}
		for key, values := range keys {
			if !slices.Equal(got[section][key], values) {
				p.add("[%s] %s is %q, want %q", section, key, got[section][key], values)
			}
		}
	}
	for section, keys := range got {
		if _, ok := want[section]; !ok {
			p.add("section %s is not in the list of reviewed sections", section)
			continue
		}
		for key := range keys {
			if _, ok := want[section][key]; !ok {
				p.add("[%s] %s is not in the list of reviewed keys", section, key)
			}
		}
	}
}

var forbiddenUnit = []*regexp.Regexp{
	regexp.MustCompile(`(?im)^\s*(AddCapability|AddDevice|Sysctl|SecurityLabelDisable|SeccompProfile|Unmask|PodmanArgs)\s*=`),
	regexp.MustCompile(`(?im)^\s*Network\s*=\s*["']?host`),
	regexp.MustCompile(`(?im)^\s*(Pid|Ipc)\s*=\s*["']?host`),
	regexp.MustCompile(`(?im)^\s*(ReadOnly|NoNewPrivileges)\s*=\s*["']?(false|no|off|0)\b`),
	regexp.MustCompile(`(?im)^\s*User\s*=\s*["']?(root|0)\b`),
	regexp.MustCompile(`(?im)^\s*ReadOnlyTmpfs\s*=\s*["']?(true|yes|on|1)\b`),
	regexp.MustCompile(`:latest\b`),
}

// forbiddenInUnit matches the raw text without its comment lines.
func forbiddenInUnit(raw string) []string {
	var kept []string
	for _, line := range strings.Split(raw, "\n") {
		if text := strings.TrimSpace(line); text != "" && text[0] != '#' && text[0] != ';' {
			kept = append(kept, line)
		}
	}
	text := strings.Join(kept, "\n")
	var out []string
	for _, re := range forbiddenUnit {
		if m := re.FindString(text); m != "" {
			out = append(out, fmt.Sprintf("forbidden text: %q", m))
		}
	}
	return out
}

// bindPort is the port of a bind address of a parsed config; 0 is no port.
func bindPort(bind string) int {
	ap, err := netip.ParseAddrPort(bind)
	if err != nil {
		return 0
	}
	return int(ap.Port())
}

// forbiddenUnitKeys is the same list on the parsed keys, in any letter case.
func forbiddenUnitKeys(u unitFile) []string {
	var out []string
	for _, keys := range u {
		for key, values := range keys {
			for _, value := range values {
				v := strings.ToLower(strings.Trim(value, `"'`))
				off := v == "false" || v == "no" || v == "off" || v == "0"
				on := v == "true" || v == "yes" || v == "on" || v == "1"
				bad := false
				switch strings.ToLower(key) {
				case "addcapability", "adddevice", "sysctl", "securitylabeldisable", "seccompprofile", "unmask", "podmanargs":
					bad = true
				case "network", "pid", "ipc":
					bad = strings.HasPrefix(v, "host")
				case "readonly", "nonewprivileges":
					bad = off
				case "readonlytmpfs":
					bad = on
				case "user":
					uid, _, _ := strings.Cut(v, ":")
					bad = uid == "root" || uid == "0"
				case "image":
					bad = strings.Contains(v, ":latest")
				}
				if bad {
					out = append(out, fmt.Sprintf("forbidden: %s=%s", key, value))
				}
			}
		}
	}
	return out
}

// containerUnit is the reviewed unit for a config: each row of design 13.
func containerUnit(cfg *config.Config) unitFile {
	uid, gid, _ := strings.Cut(runtimeUser, ":")
	var ports, secrets []string
	for _, l := range cfg.Listeners {
		port := strconv.Itoa(bindPort(l.Bind))
		ports = append(ports, port+":"+port)
	}
	for _, f := range credentialFiles(cfg) {
		secrets = append(secrets, secretPrefix+strings.TrimPrefix(f, secretsDir)+
			",type=mount,target="+f+",uid="+uid+",gid="+gid+",mode=0400")
	}
	one := func(v string) []string { return []string{v} }
	return unitFile{
		"Unit": {
			"Description": one("solace-proxy, standard mode"),
			"Wants":       one("network-online.target"),
			"After":       one("network-online.target"),
		},
		"Container": {
			"ContainerName":     one(proxyService),
			"Image":             one(placeholderImage),
			"User":              one(uid),
			"Group":             one(gid),
			"NoNewPrivileges":   one("true"),
			"DropCapability":    one("all"),
			"ReadOnly":          one("true"),
			"ReadOnlyTmpfs":     one("false"),
			"Network":           one(networkFile),
			"PublishPort":       ports,
			"Volume":            one("./config.yaml:" + configTarget + ":ro,Z"),
			"Secret":            secrets,
			"Environment":       {"TZ=UTC", "GOMEMLIMIT=900MiB", "GOMAXPROCS=2"},
			"Ulimit":            {fmt.Sprintf("nofile=%d:%d", exampleNofile, exampleNofile), "core=0:0"},
			"HealthCmd":         one(`["/solace-proxy","healthcheck","--config","` + configTarget + `"]`),
			"HealthInterval":    one("10s"),
			"HealthTimeout":     one("6s"),
			"HealthRetries":     one("3"),
			"HealthStartPeriod": one("30s"),
			"StopTimeout":       one("40"),
		},
		"Service": {
			"MemoryMax":       one("1536M"),
			"CPUQuota":        one("200%"),
			"ExecReload":      one("/usr/bin/podman kill --signal HUP " + proxyService),
			"Restart":         one("always"),
			"RestartSec":      one("5"),
			"TimeoutStartSec": one("300"),
			"TimeoutStopSec":  one("60"),
		},
		"Install": {"WantedBy": one("multi-user.target default.target")},
	}
}

func shutdownSum(cfg *config.Config) time.Duration {
	return cfg.Shutdown.PreStopDelay + cfg.Shutdown.DrainTimeout + cfg.Shutdown.CloseSpread
}

func containerProblems(raw string, cfg *config.Config) []string {
	p := problems(forbiddenInUnit(raw))
	p.floorRow(raw, quadletFloor)
	got, bad := parseUnit(raw)
	p = append(p, bad...)
	p = append(p, forbiddenUnitKeys(got)...)
	p.sameUnit(got, containerUnit(cfg))
	p.fdRow(cfg)

	// The quota is on the service cgroup, which the Go runtime does not see.
	procs := 0
	for _, v := range got["Container"]["Environment"] {
		if value, ok := strings.CutPrefix(v, "GOMAXPROCS="); ok {
			procs, _ = strconv.Atoi(value)
		}
	}
	quota := strings.Join(got["Service"]["CPUQuota"], " ")
	if quota != strconv.Itoa(procs*100)+"%" {
		p.add("GOMAXPROCS %d does not equal CPUQuota %q", procs, quota)
	}

	seconds := func(section, key string) time.Duration {
		values := got[section][key]
		if len(values) != 1 {
			return 0
		}
		n, _ := strconv.Atoi(values[0])
		return time.Duration(n) * time.Second
	}
	stop, kill := seconds("Container", "StopTimeout"), seconds("Service", "TimeoutStopSec")
	if sum := shutdownSum(cfg); stop <= sum || kill <= stop {
		p.add("StopTimeout %s must be above the shutdown sum %s and TimeoutStopSec %s above it", stop, sum, kill)
	}
	return p
}

func networkProblems(raw string) []string {
	p := problems(forbiddenInUnit(raw))
	p.floorRow(raw, quadletFloor)
	got, bad := parseUnit(raw)
	p = append(p, bad...)
	p = append(p, forbiddenUnitKeys(got)...)
	p.sameUnit(got, unitFile{"Network": {"Driver": {"bridge"}}})
	return p
}

// ---- Kubernetes manifests ----------------------------------------------------

// same holds a decoded document to the reviewed one: no key or list item more
// or less, and every value of the same type.
func (p *problems) same(where string, got, want any) {
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			p.add("%s is %#v, want a mapping", where, got)
			return
		}
		for key, value := range w {
			if _, ok := g[key]; !ok {
				p.add("%s.%s is missing", where, key)
				continue
			}
			p.same(where+"."+key, g[key], value)
		}
		for key := range g {
			if _, ok := w[key]; !ok {
				p.add("%s.%s is not in the list of reviewed keys", where, key)
			}
		}
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			p.add("%s is %#v, want %d items", where, got, len(w))
			return
		}
		for i, value := range w {
			p.same(fmt.Sprintf("%s[%d]", where, i), g[i], value)
		}
	default:
		if !reflect.DeepEqual(got, want) {
			p.add("%s is %#v, want %#v", where, got, want)
		}
	}
}

// kubeManifests are the reviewed documents for a config: each row of design 13.
func kubeManifests(cfg *config.Config) map[string]map[string]any {
	type m = map[string]any
	type l = []any
	var containerPorts, servicePorts, policyPorts l
	for _, ln := range cfg.Listeners {
		n := bindPort(ln.Bind)
		containerPorts = append(containerPorts, m{"name": string(ln.Name), "containerPort": n, "protocol": "TCP"})
		servicePorts = append(servicePorts, m{"name": string(ln.Name), "port": n, "targetPort": n, "protocol": "TCP"})
		policyPorts = append(policyPorts, m{"port": n, "protocol": "TCP"})
	}
	admin := bindPort(cfg.Admin.Bind)
	containerPorts = append(containerPorts, m{"name": "admin", "containerPort": admin, "protocol": "TCP"})
	credentials := m{}
	for _, f := range credentialFiles(cfg) {
		name := strings.TrimPrefix(f, secretsDir)
		credentials[name] = "REPLACE_" + strings.ToUpper(strings.TrimPrefix(name, "semp-"))
	}
	probe := func(path string, period, failures int) m {
		return m{"httpGet": m{"path": path, "port": "admin"},
			"periodSeconds": period, "timeoutSeconds": 6, "failureThreshold": failures}
	}
	labels := m{"app.kubernetes.io/name": proxyService}
	selector := m{"matchLabels": labels}
	size := m{"cpu": "2", "memory": "1536Mi"}

	pod := m{
		"automountServiceAccountToken":  false,
		"enableServiceLinks":            false,
		"hostNetwork":                   false,
		"terminationGracePeriodSeconds": 45,
		"affinity": m{"podAntiAffinity": m{"requiredDuringSchedulingIgnoredDuringExecution": l{
			m{"labelSelector": selector, "topologyKey": "kubernetes.io/hostname"},
		}}},
		"securityContext": m{"runAsNonRoot": true, "runAsUser": 65532, "runAsGroup": 65532, "fsGroup": 65532,
			"seccompProfile": m{"type": "RuntimeDefault"}},
		"containers": l{m{
			"name":  proxyService,
			"image": placeholderImage,
			"securityContext": m{"privileged": false, "allowPrivilegeEscalation": false,
				"readOnlyRootFilesystem": true, "capabilities": m{"drop": l{"ALL"}}},
			"env": l{m{"name": "TZ", "value": "UTC"}, m{"name": "GOMEMLIMIT", "value": "900MiB"}},

			"ports":          containerPorts,
			"resources":      m{"requests": size, "limits": size},
			"startupProbe":   probe("/healthz", 5, 12),
			"readinessProbe": probe("/readyz", 10, 3),
			"livenessProbe":  probe("/healthz", 10, 3),
			"volumeMounts": l{
				m{"name": "config", "mountPath": "/etc/solace-proxy", "readOnly": true},
				m{"name": "semp", "mountPath": strings.TrimSuffix(secretsDir, "/"), "readOnly": true},
			},
		}},
		"volumes": l{
			m{"name": "config", "configMap": m{"name": "solace-proxy-config"}},
			m{"name": "semp", "secret": m{"secretName": "solace-proxy-semp", "defaultMode": 0o400}},
		},
	}

	return map[string]map[string]any{
		"deployment.yaml": {
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"metadata":   m{"name": proxyService, "labels": labels},
			"spec": m{
				"replicas": 3,
				"selector": selector,
				"strategy": m{"type": "RollingUpdate", "rollingUpdate": m{"maxSurge": 0, "maxUnavailable": 1}},
				"template": m{"metadata": m{"labels": labels}, "spec": pod},
			},
		},
		"service.yaml": {
			"apiVersion": "v1",
			"kind":       "Service",
			"metadata":   m{"name": proxyService, "labels": labels},
			"spec":       m{"type": "ClusterIP", "selector": labels, "ports": servicePorts},
		},
		"pdb.yaml": {
			"apiVersion": "policy/v1",
			"kind":       "PodDisruptionBudget",
			"metadata":   m{"name": proxyService},
			"spec":       m{"maxUnavailable": 1, "selector": selector},
		},
		"networkpolicy.yaml": {
			"apiVersion": "networking.k8s.io/v1",
			"kind":       "NetworkPolicy",
			"metadata":   m{"name": proxyService},
			"spec": m{"podSelector": selector, "policyTypes": l{"Ingress"}, "ingress": l{
				m{"ports": policyPorts},
				m{
					"from":  l{m{"namespaceSelector": m{"matchLabels": m{"kubernetes.io/metadata.name": "monitoring"}}}},
					"ports": l{m{"port": admin, "protocol": "TCP"}},
				},
			}},
		},
		"secret.example.yaml": {
			"apiVersion": "v1",
			"kind":       "Secret",
			"metadata":   m{"name": "REPLACE_NAME"},
			"type":       "Opaque",
			"stringData": credentials,
		},
		"kustomization.yaml": {
			"apiVersion":         "kustomize.config.k8s.io/v1beta1",
			"kind":               "Kustomization",
			"resources":          l{"deployment.yaml", "service.yaml", "pdb.yaml", "networkpolicy.yaml"},
			"configMapGenerator": l{m{"name": "solace-proxy-config", "files": l{"config.yaml"}}},
			"generatorOptions":   m{"disableNameSuffixHash": true},
		},
	}
}

// kubeProblems is every rule of one manifest against the config of the set.
func kubeProblems(file, raw string, cfg *config.Config) []string {
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(raw), &doc); err != nil {
		return []string{fmt.Sprintf("%s: parse: %v", file, err)}
	}
	p := problems(forbidden(doc, raw))
	p.floorRow(raw, kubeFloor)
	p.documentRows(raw, false)
	want, ok := kubeManifests(cfg)[file]
	if !ok {
		p.add("%s is not a reviewed manifest", file)
		return p
	}
	p.same(file, doc, want)

	if file == "deployment.yaml" {
		spec := asMap(asMap(asMap(doc["spec"])["template"])["spec"])
		grace, _ := spec["terminationGracePeriodSeconds"].(int)
		if sum := shutdownSum(cfg); time.Duration(grace)*time.Second <= sum {
			p.add("terminationGracePeriodSeconds %d must be above the shutdown sum %s", grace, sum)
		}
	}
	return p
}

// kubeConfigProblems are the rows of the config that the ConfigMap holds.
func kubeConfigProblems(raw string, cfg *config.Config) []string {
	p := problems(forbidden(map[string]any{}, raw))
	p.floorRow(raw, kubeFloor)
	p.documentRows(raw, false)
	if cfg.Reload.WatchInterval != 10*time.Second {
		p.add("reload.watch_interval is %s, want 10s", cfg.Reload.WatchInterval)
	}
	if cfg.Shutdown.PreStopDelay != 5*time.Second {
		p.add("shutdown.pre_stop_delay is %s, want 5s", cfg.Shutdown.PreStopDelay)
	}
	return p
}

func kubeFiles() []string {
	var files []string
	for _, f := range artifactFiles()["kubernetes"] {
		if f != "config.yaml" && f != "README.md" {
			files = append(files, f)
		}
	}
	return files
}

func TestQuadletPosture(t *testing.T) {
	cfg := loadConfig(t, "quadlet/config.yaml")
	found := problems(containerProblems(read(t, "quadlet/"+containerFile), cfg))
	found = append(found, networkProblems(read(t, "quadlet/"+networkFile))...)
	found.floorRow(read(t, "quadlet/config.yaml"), quadletFloor)
	for _, problem := range found {
		t.Error(problem)
	}
}

func TestKubernetesPosture(t *testing.T) {
	cfg := loadConfig(t, "kubernetes/config.yaml")
	for _, problem := range kubeConfigProblems(read(t, "kubernetes/config.yaml"), cfg) {
		t.Error(problem)
	}
	for _, file := range kubeFiles() {
		t.Run(file, func(t *testing.T) {
			for _, problem := range kubeProblems(file, read(t, "kubernetes/"+file), cfg) {
				t.Error(problem)
			}
		})
	}
}

// Every line of a unit that holds a key is required.
func TestQuadletMissingLineFails(t *testing.T) {
	cfg := loadConfig(t, "quadlet/config.yaml")
	for file, check := range map[string]func(string) []string{
		containerFile: func(raw string) []string { return containerProblems(raw, cfg) },
		networkFile:   networkProblems,
	} {
		lines := strings.Split(read(t, "quadlet/"+file), "\n")
		for i, line := range lines {
			if strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
				continue
			}
			changed := strings.Join(slices.Delete(slices.Clone(lines), i, i+1), "\n")
			if len(check(changed)) == 0 {
				t.Errorf("%s: removing %q goes unnoticed", file, line)
			}
		}
	}
}

// Every key of a manifest, at any depth, is required.
func TestKubernetesMissingKeyFails(t *testing.T) {
	cfg := loadConfig(t, "kubernetes/config.yaml")
	for _, file := range kubeFiles() {
		doc := parseYAML(t, read(t, "kubernetes/"+file))
		check := func() []string {
			out, err := yaml.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			return kubeProblems(file, kubeFloor+"\n"+string(out), cfg)
		}
		if got := check(); len(got) != 0 {
			t.Fatalf("%s: written out again it fails: %v", file, got)
		}
		var walk func(v any)
		walk = func(v any) {
			for _, item := range asList(v) {
				walk(item)
			}
			m := asMap(v)
			var keys []string
			for key := range m {
				keys = append(keys, key)
			}
			for _, key := range keys {
				value := m[key]
				delete(m, key)
				if len(check()) == 0 {
					t.Errorf("%s: removing %s goes unnoticed", file, key)
				}
				m[key] = value
				walk(value)
			}
		}
		walk(doc)
	}
}

// The forbidden lists refuse each token by themselves, without the help of the
// list of reviewed keys.
func TestQuadletWideningTokensAreForbidden(t *testing.T) {
	raw := read(t, "quadlet/"+containerFile)
	const at = "ReadOnly=true\n"
	cases := map[string][2]string{
		"added capability":   {at, at + "AddCapability=NET_ADMIN\n"},
		"device":             {at, at + "AddDevice=/dev/net/tun\n"},
		"sysctl":             {at, at + "Sysctl=net.ipv4.ip_forward=1\n"},
		"label off":          {at, at + "SecurityLabelDisable=true\n"},
		"seccomp":            {at, at + "SeccompProfile=unconfined\n"},
		"unmask":             {at, at + "Unmask=ALL\n"},
		"podman arguments":   {at, at + "PodmanArgs=--privileged\n"},
		"host network":       {"Network=solace-proxy.network\n", "Network=host\n"},
		"host pid":           {at, at + "Pid=host\n"},
		"host ipc":           {at, at + "Ipc=host\n"},
		"writable root":      {at, "ReadOnly=false\n"},
		"writable root as 0": {at, "ReadOnly = 0\n"},
		"writable tmpfs":     {at, at + "ReadOnlyTmpfs=true\n"},
		"new privileges":     {"NoNewPrivileges=true\n", "NoNewPrivileges=false\n"},
		"uid 0":              {"User=65532\n", "User=0\n"},
		"uid 0 with group":   {"User=65532\n", "User=0:0\n"},
		"root by name":       {"User=65532\n", "User=root\n"},
		"latest":             {placeholderImage, "ghcr.io/hafio/solace-proxy:latest"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			changed := plant(t, raw, c[0], c[1])
			u, _ := parseUnit(changed)
			if len(forbiddenUnitKeys(u)) == 0 {
				t.Errorf("%q is not refused on the parsed keys", c[1])
			}
			if len(forbiddenInUnit(changed)) == 0 {
				t.Errorf("%q is not refused on the text", c[1])
			}
		})
	}
	commented := raw + "# AddCapability=NET_ADMIN\n; PodmanArgs=--privileged\n"
	if got := forbiddenInUnit(commented); len(got) != 0 {
		t.Errorf("a comment is refused: %v", got)
	}
}

func TestKubernetesWideningTokensAreForbidden(t *testing.T) {
	raw := read(t, "kubernetes/deployment.yaml")
	const at = "            privileged: false\n"
	const drop = "              drop:\n                - ALL\n"
	const spec = "      hostNetwork: false\n"
	const pod = "        fsGroup: 65532\n"
	cases := map[string][2]string{
		"privileged":            {at, "            privileged: true\n"},
		"added capability":      {drop, drop + "              add: [NET_ADMIN]\n"},
		"added in flow style":   {"            capabilities:\n" + drop, "            capabilities: {drop: [ALL], add: [NET_RAW]}\n"},
		"privilege escalation":  {"allowPrivilegeEscalation: false", "allowPrivilegeEscalation: true"},
		"root allowed":          {"runAsNonRoot: true", "runAsNonRoot: false"},
		"uid 0":                 {"runAsUser: 65532", "runAsUser: 0"},
		"writable root":         {"readOnlyRootFilesystem: true", "readOnlyRootFilesystem: false"},
		"host network":          {spec, "      hostNetwork: true\n"},
		"host pid":              {spec, spec + "      hostPID: true\n"},
		"host ipc":              {spec, spec + "      hostIPC: true\n"},
		"host users":            {spec, spec + "      hostUsers: true\n"},
		"host port":             {"containerPort: 55555\n", "containerPort: 55555\n              hostPort: 55555\n"},
		"sysctls":               {pod, pod + "        sysctls: [{name: net.core.somaxconn, value: \"1\"}]\n"},
		"seccomp off":           {"type: RuntimeDefault", "type: Unconfined"},
		"device":                {at, at + "            devices: [/dev/net/tun]\n"},
		"latest":                {placeholderImage, "ghcr.io/hafio/solace-proxy:latest"},
		"in an init container":  {spec, spec + "      initContainers: [{name: x, securityContext: {privileged: true}}]\n"},
		"in a second container": {spec, spec + "      ephemeralContainers: [{name: x, securityContext: {runAsUser: 0}}]\n"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			changed := plant(t, raw, c[0], c[1])
			if len(forbiddenKeys(parseYAML(t, changed))) == 0 {
				t.Errorf("%q is not refused on the parsed keys", c[1])
			}
			if len(forbiddenInText(changed)) == 0 {
				t.Errorf("%q is not refused on the text", c[1])
			}
		})
	}
}

func TestQuadletWrongValueFails(t *testing.T) {
	cfg := loadConfig(t, "quadlet/config.yaml")
	raw := read(t, "quadlet/"+containerFile)
	const at = "ReadOnly=true\n"
	const port = "PublishPort=55443:55443\n"
	const user = "User=65532\n"
	const health = "HealthStartPeriod=30s\n"
	cases := map[string][2]string{
		"another image":                 {placeholderImage, "ghcr.io/hafio/solace-proxy:1.2.3"},
		"admin port published":          {port, port + "PublishPort=9900:9900\n"},
		"listener not published":        {port, ""},
		"container network":             {"Network=solace-proxy.network\n", "Network=container:other\n"},
		"second network":                {"Network=solace-proxy.network\n", "Network=solace-proxy.network\nNetwork=podman\n"},
		"second user wins":              {user, user + "User=1000\n"},
		"empty assignment":              {at, at + "DropCapability=\n"},
		"other letter case":             {at, at + "readonly=false\n"},
		"health check none":             {health, health + "HealthCmd=none\n"},
		"health interval off":           {"HealthInterval=10s", "HealthInterval=disable"},
		"health timeout short":          {"HealthTimeout=6s", "HealthTimeout=5s"},
		"health through a shell":        {`HealthCmd=["/solace-proxy",`, `HealthCmd=["CMD","/solace-proxy",`},
		"kill on unhealthy":             {health, health + "HealthOnFailure=kill\n"},
		"environment secret":            {",type=mount,target=/run/secrets/semp-password,", ",type=env,target=SEMP_PASSWORD,"},
		"relative secret target":        {"target=/run/secrets/semp-password", "target=semp-password"},
		"secret mode":                   {"target=/run/secrets/semp-password,uid=65532,gid=65532,mode=0400", "target=/run/secrets/semp-password,uid=65532,gid=65532,mode=0444"},
		"environment file":              {at, at + "EnvironmentFile=.env\n"},
		"writable config":               {":ro,Z", ":Z"},
		"second mount":                  {at, at + "Volume=/:/host\n"},
		"grace below the sum":           {"StopTimeout=40", "StopTimeout=25"},
		"systemd kills first":           {"TimeoutStopSec=60", "TimeoutStopSec=30"},
		"restart off":                   {"Restart=always", "Restart=no"},
		"memory unlimited":              {"MemoryMax=1536M", "MemoryMax=infinity"},
		"host user for podman":          {"RestartSec=5\n", "RestartSec=5\nUser=1000\n"},
		"command replaced":              {"RestartSec=5\n", "RestartSec=5\nExecStartPre=/bin/true\n"},
		"line continuation":             {"RestartSec=5\n", "RestartSec=5 \\\n"},
		"section twice":                 {"[Install]\n", "[Container]\n[Install]\n"},
		"comment hiding a continuation": {at, "# note \\\n" + at},
		"floor comment absent":          {"# Floor:", "# Flor:"},
		"quota above GOMAXPROCS":        {"CPUQuota=200%", "CPUQuota=400%"},
		"GOMAXPROCS above quota":        {"GOMAXPROCS=2", "GOMAXPROCS=8"},
		"semicolon comment":             {at, at + "; note\n"},
		"key behind a carriage return":  {"# The first start may have to pull the image.\n", "# The first start may have to pull the image.\rExecStartPre=/bin/true\n"},
		"key behind a NUL":              {"# The first start may have to pull the image.\n", "# The first start may have to pull the image.\x00ExecStartPre=/bin/true\n"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if len(containerProblems(plant(t, raw, c[0], c[1]), cfg)) == 0 {
				t.Errorf("replacing %q by %q goes unnoticed", c[0], c[1])
			}
		})
	}

	network := read(t, "quadlet/"+networkFile)
	for name, c := range map[string][2]string{
		"another driver":       {"Driver=bridge", "Driver=macvlan"},
		"podman arguments":     {"Driver=bridge\n", "Driver=bridge\nPodmanArgs=--opt x=y\n"},
		"floor comment absent": {"# Floor:", "# Flor:"},
	} {
		t.Run("network: "+name, func(t *testing.T) {
			if len(networkProblems(plant(t, network, c[0], c[1]))) == 0 {
				t.Errorf("replacing %q by %q goes unnoticed", c[0], c[1])
			}
		})
	}
}

func TestKubernetesWrongValueFails(t *testing.T) {
	cfg := loadConfig(t, "kubernetes/config.yaml")
	const spec = "      hostNetwork: false\n"
	const volume = "            defaultMode: 0400\n"
	cases := []struct{ name, file, old, replacement string }{
		{"second document", "deployment.yaml", volume, volume + "---\nkind: Pod\n"},
		{"local tag", "deployment.yaml", "replicas: 3", "replicas: !x 3"},
		{"repeated key", "deployment.yaml", spec, spec + "      hostNetwork: false\n"},
		{"unreviewed pod key", "deployment.yaml", spec, spec + "      shareProcessNamespace: true\n"},
		{"init container", "deployment.yaml", spec, spec + "      initContainers: [{name: x, image: busybox}]\n"},
		{"second container", "deployment.yaml", "      volumes:\n", "        - name: side\n          image: busybox\n      volumes:\n"},
		{"unreviewed container key", "deployment.yaml", "          env:\n", "          command: [/x]\n          env:\n"},
		{"env from a secret", "deployment.yaml", "          env:\n", "          envFrom: [{secretRef: {name: x}}]\n          env:\n"},
		{"token mounted", "deployment.yaml", "automountServiceAccountToken: false", "automountServiceAccountToken: true"},
		{"one replica", "deployment.yaml", "replicas: 3", "replicas: 1"},
		{"surge", "deployment.yaml", "maxSurge: 0", "maxSurge: 1"},
		{"soft anti-affinity", "deployment.yaml", "requiredDuringScheduling", "preferredDuringScheduling"},
		{"grace below the sum", "deployment.yaml", "terminationGracePeriodSeconds: 45", "terminationGracePeriodSeconds: 30"},
		{"secret mode", "deployment.yaml", volume, "            defaultMode: 0444\n"},
		{"relative mount path", "deployment.yaml", "mountPath: /run/secrets", "mountPath: run/secrets"},
		{"sub path", "deployment.yaml", "mountPath: /etc/solace-proxy\n", "mountPath: /etc/solace-proxy/config.yaml\n              subPath: config.yaml\n"},
		{"readiness on liveness", "deployment.yaml", "path: /readyz", "path: /healthz"},
		{"probe switched off", "deployment.yaml", "          livenessProbe:\n            httpGet:\n              path: /healthz\n" +
			"              port: admin\n            periodSeconds: 10\n            timeoutSeconds: 6\n            failureThreshold: 3\n",
			"          livenessProbe: null\n"},
		{"memory limit", "deployment.yaml", "limits:\n              cpu: \"2\"\n              memory: 1536Mi", "limits:\n              cpu: \"2\"\n              memory: 512Mi"},
		{"floor comment absent", "deployment.yaml", "# Floor:", "# Flor:"},
		{"node port", "service.yaml", "type: ClusterIP", "type: NodePort"},
		{"admin in the service", "service.yaml", "  ports:\n", "  ports:\n    - {name: admin, port: 9900, targetPort: 9900, protocol: TCP}\n"},
		{"wrong target port", "service.yaml", "targetPort: 55443", "targetPort: 55555"},
		{"admin open to all", "networkpolicy.yaml", "        - port: 55443\n          protocol: TCP\n", "        - port: 55443\n          protocol: TCP\n        - port: 9900\n          protocol: TCP\n"},
		{"every namespace", "networkpolicy.yaml", "        - namespaceSelector:\n            matchLabels:\n              kubernetes.io/metadata.name: monitoring\n", "        - namespaceSelector: {}\n"},
		{"egress shut silently", "networkpolicy.yaml", "    - Ingress\n", "    - Ingress\n    - Egress\n"},
		{"no disruption bound", "pdb.yaml", "maxUnavailable: 1", "maxUnavailable: 3"},
		{"name hash", "kustomization.yaml", "disableNameSuffixHash: true", "disableNameSuffixHash: false"},
		{"example secret applied", "kustomization.yaml", "  - pdb.yaml\n", "  - pdb.yaml\n  - secret.example.yaml\n"},
		{"patch", "kustomization.yaml", "resources:\n", "patches: [{path: x.yaml}]\nresources:\n"},
		{"real value", "secret.example.yaml", "REPLACE_PASSWORD", "hunter2"},
		{"example with the live name", "secret.example.yaml", "name: REPLACE_NAME", "name: solace-proxy-semp"},
		{"merge key", "deployment.yaml", "            readOnlyRootFilesystem: true\n", "            readOnlyRootFilesystem: true\n            <<: {privileged: True}\n"},
		{"one credential", "secret.example.yaml", "  semp-password: REPLACE_PASSWORD\n", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			changed := plant(t, read(t, "kubernetes/"+c.file), c.old, c.replacement)
			if len(kubeProblems(c.file, changed, cfg)) == 0 {
				t.Errorf("%s: replacing %q by %q goes unnoticed", c.file, c.old, c.replacement)
			}
		})
	}

	raw := read(t, "kubernetes/config.yaml")
	for name, c := range map[string][2]string{
		"no watcher":           {"watch_interval: 10s", "watch_interval: 0s"},
		"no pre-stop delay":    {"pre_stop_delay: 5s", "pre_stop_delay: 0s"},
		"floor comment absent": {"# Floor:", "# Flor:"},
	} {
		t.Run("config: "+name, func(t *testing.T) {
			changed := plant(t, raw, c[0], c[1])
			parsed, err := config.Parse([]byte(changed))
			if err != nil {
				t.Fatal(err)
			}
			if len(kubeConfigProblems(changed, parsed)) == 0 {
				t.Errorf("replacing %q by %q goes unnoticed", c[0], c[1])
			}
		})
	}
}
