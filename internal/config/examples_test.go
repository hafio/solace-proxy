package config

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

const examplesDir = "../../deploy/examples"

// shapes are the four named deployment shapes (H16, design 2): the complete
// list of valid topologies, one example file each.
var shapes = map[string]struct {
	mode  model.Mode
	nodes []int // nodes per site
}{
	"config-ha.yaml":        {model.ModeHA, []int{2}},
	"config-dr-single.yaml": {model.ModeDR, []int{1, 1}},
	"config-dr.yaml":        {model.ModeDR, []int{2, 2}},
	"config-dr-mixed.yaml":  {model.ModeDR, []int{2, 1}},
}

func TestExamplesAreExactlyTheNamedShapes(t *testing.T) {
	entries, err := os.ReadDir(examplesDir)
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	for _, e := range entries {
		found = append(found, e.Name())
	}
	sort.Strings(found)
	for name := range shapes {
		if i := sort.SearchStrings(found, name); i == len(found) || found[i] != name {
			t.Errorf("deploy/examples has no file for the named shape %s", name)
		}
	}
	for _, name := range found {
		if _, ok := shapes[name]; !ok {
			t.Errorf("deploy/examples/%s is not one of the named shapes; add it to shapes (design 2) or remove it", name)
		}
	}
}

func TestExamplesParseWithoutTheirSecrets(t *testing.T) {
	for name, shape := range shapes {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(examplesDir, name))
			if err != nil {
				t.Fatal(err)
			}
			// Parse reads no file: the secret paths do not exist here.
			cfg, err := Parse(data)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if cfg.Mode != shape.mode || len(cfg.Sites) != len(shape.nodes) {
				t.Fatalf("mode %q with %d sites, want %q with %d", cfg.Mode, len(cfg.Sites), shape.mode, len(shape.nodes))
			}
			for i, n := range shape.nodes {
				if len(cfg.Sites[i].Nodes) != n {
					t.Errorf("site %d has %d nodes, want %d", i, len(cfg.Sites[i].Nodes), n)
				}
			}
			// SEMP is the only signal, in every mode (H30).
			if cfg.Probes.Semp.UsernameFile == "" || cfg.Probes.Semp.PasswordFile == "" {
				t.Errorf("probes.semp lacks a credential file: %+v", cfg.Probes.Semp)
			}
			if cfg.Admin.Bind != "0.0.0.0:9900" {
				t.Errorf("admin.bind = %q: the standard examples bind the wildcard address (H25)", cfg.Admin.Bind)
			}
			if len(cfg.OptIns) != 0 || len(cfg.Warnings) != 0 {
				t.Errorf("opt-ins %v, warnings %v: an example must not need either", cfg.OptIns, cfg.Warnings)
			}
			declared := map[model.VPNName]bool{}
			for _, v := range cfg.VPNs {
				declared[v.Name] = true
			}
			if cfg.Mode == model.ModeDR && len(declared) == 0 {
				t.Error("a dr example declares no VPN")
			}
			// Every VPN a route uses is declared (the loader enforces it; the
			// example states it).
			for _, l := range cfg.Listeners {
				for _, r := range l.Routes {
					if r.VPN != "" && !declared[r.VPN] {
						t.Errorf("listener %s route %s uses the undeclared VPN %q", l.Name, r.Name, r.VPN)
					}
				}
			}
		})
	}
}

func TestSingleBrokerHAIsRefused(t *testing.T) {
	// config-ha.yaml with one node removed is the case of H24.
	data, err := os.ReadFile(filepath.Join(examplesDir, "config-ha.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	// A Windows checkout may hold CRLF line ends.
	doc := mut(t, strings.ReplaceAll(string(data), "\r\n", "\n"), "      - name: a2\n        host: broker-a2.dc1.example.internal\n", "")
	refuse(t, doc, `group "emea-prod" in mode ha names one broker`)
}
