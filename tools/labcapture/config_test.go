package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/secret"
)

func goodConfig() labConfig {
	return labConfig{
		Nodes: []nodeConf{
			{Name: "a1", Host: "a1.lab.test", SempPort: 8080, SempScheme: "http"},
			{Name: "m1", Host: "192.0.2.9", SempPort: 8443, SempScheme: "https", Monitor: true},
		},
		VPNs: []vpnConf{
			{Name: "default", Ports: []portConf{{Service: "smf", Port: 55555}, {Service: "rest", Port: 9000}},
				RestUserFile: "/run/secrets/rest-user", RestPasswordFile: "/run/secrets/rest-pass"},
			{Name: "#config-sync"},
		},
		Semp: sempConf{UserFile: "/run/secrets/semp-user", PasswordFile: "/run/secrets/semp-pass", CAFile: "/etc/lab/ca.pem"},
	}
}

func marshal(t *testing.T, c labConfig) []byte {
	t.Helper()
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestParseConfigValid(t *testing.T) {
	cfg, err := parseConfig(marshal(t, goodConfig()))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Nodes) != 2 || !cfg.Nodes[1].Monitor || cfg.VPNs[0].Ports[1].Service != "rest" || cfg.Semp.CAFile != "/etc/lab/ca.pem" {
		t.Errorf("config = %+v", cfg)
	}
}

func TestParseConfigRefusals(t *testing.T) {
	many := func(n int) []nodeConf {
		var out []nodeConf
		for i := 0; i < n; i++ {
			out = append(out, nodeConf{Name: "n" + strings.Repeat("a", i+1), Host: "h.test", SempPort: 8080, SempScheme: "http"})
		}
		return out
	}
	tests := []struct {
		name string
		edit func(*labConfig)
		want string
	}{
		{"no nodes", func(c *labConfig) { c.Nodes = nil }, "nodes: 0 entries"},
		{"too many nodes", func(c *labConfig) { c.Nodes = many(maxNodes + 1) }, "nodes: 17 entries"},
		{"bad node name", func(c *labConfig) { c.Nodes[0].Name = "A1" }, "nodes[0].name"},
		{"bad host", func(c *labConfig) { c.Nodes[0].Host = "a1;rm" }, "nodes[0].host"},
		{"host with port", func(c *labConfig) { c.Nodes[0].Host = "a1.lab.test:8080" }, "nodes[0].host"},
		{"port zero", func(c *labConfig) { c.Nodes[0].SempPort = 0 }, "nodes[0].semp_port"},
		{"port too high", func(c *labConfig) { c.Nodes[1].SempPort = 70000 }, "nodes[1].semp_port"},
		{"bad scheme", func(c *labConfig) { c.Nodes[0].SempScheme = "ftp" }, "nodes[0].semp_scheme"},
		{"duplicate node", func(c *labConfig) { c.Nodes[1].Name = "a1" }, "nodes[1].name"},
		{"relative user file", func(c *labConfig) { c.Semp.UserFile = "user" }, "semp.user_file"},
		{"relative password file", func(c *labConfig) { c.Semp.PasswordFile = "../pass" }, "semp.password_file"},
		{"relative ca file", func(c *labConfig) { c.Semp.CAFile = "ca.pem" }, "semp.ca_file"},
		{"too many vpns", func(c *labConfig) {
			c.VPNs = nil
			for i := 0; i <= maxVPNs; i++ {
				c.VPNs = append(c.VPNs, vpnConf{Name: strings.Repeat("v", 1+i%30) + string(rune('a'+i/30))})
			}
		}, "vpns: 65 entries"},
		{"wildcard vpn", func(c *labConfig) { c.VPNs[1].Name = "v*" }, "vpns[1].name"},
		{"duplicate vpn", func(c *labConfig) { c.VPNs[1].Name = "default" }, "vpns[1].name"},
		{"bad service", func(c *labConfig) { c.VPNs[0].Ports[0].Service = "ssh" }, "vpns[0].ports[0].service"},
		{"bad client port", func(c *labConfig) { c.VPNs[0].Ports[0].Port = 0 }, "vpns[0].ports[0].port"},
		{"duplicate service", func(c *labConfig) { c.VPNs[0].Ports[1].Service = "smf" }, "vpns[0].ports[1].service"},
		{"too many ports", func(c *labConfig) {
			c.VPNs[1].Ports = nil
			for i := 0; i <= maxPortsPerVPN; i++ {
				c.VPNs[1].Ports = append(c.VPNs[1].Ports, portConf{Service: "smf", Port: 1000 + i})
			}
		}, "vpns[1].ports: 17 entries"},
		{"rest without user file", func(c *labConfig) { c.VPNs[0].RestUserFile = "" }, "vpns[0].rest_user_file"},
		{"rest without password file", func(c *labConfig) { c.VPNs[0].RestPasswordFile = "" }, "vpns[0].rest_password_file"},
		{"rest files without rest port", func(c *labConfig) { c.VPNs[1].RestUserFile = "/run/secrets/u" }, "vpns[1].rest_password_file"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := goodConfig()
			tc.edit(&c)
			_, err := parseConfig(marshal(t, c))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want one containing %q", err, tc.want)
			}
		})
	}
}

func TestParseConfigJSONProblems(t *testing.T) {
	good := string(marshal(t, goodConfig()))
	for name, text := range map[string]string{
		"not json":       "nodes: []",
		"empty":          "",
		"unknown field":  strings.Replace(good, `"semp":`, `"extra":1,"semp":`, 1),
		"trailing data":  good + " {}",
		"wrong type":     strings.Replace(good, `"semp_port":8080`, `"semp_port":"8080"`, 1),
		"unknown nested": strings.Replace(good, `"monitor":true`, `"monitor":true,"colour":"red"`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseConfig([]byte(text)); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lab.json")
	if err := os.WriteFile(path, marshal(t, goodConfig()), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(path); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(filepath.Join(dir, "missing.json")); err == nil || !strings.Contains(err.Error(), "open the lab config") {
		t.Errorf("missing: %v", err)
	}
	big := filepath.Join(dir, "big.json")
	if err := os.WriteFile(big, bytes.Repeat([]byte(" "), maxConfigBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(big); err == nil || !strings.Contains(err.Error(), "larger than 1 MiB") {
		t.Errorf("big: %v", err)
	}
	bad := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(bad, []byte(`{"nodes":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(bad); err == nil || !strings.Contains(err.Error(), fmt.Sprintf("%q", bad)) {
		t.Errorf("bad: %v, want the path in the error", err)
	}
	if _, err := loadConfig(dir); err == nil || !strings.Contains(err.Error(), "read the lab config") {
		t.Errorf("directory: %v", err)
	}
}

func TestLoadCredentialsAndMasker(t *testing.T) {
	load := func(path string) (secret.Secret, error) {
		switch path {
		case "/u":
			return secret.New("some-user"), nil
		case "/p":
			return secret.New("some-password"), nil
		}
		return secret.Secret{}, errors.New("no such secret")
	}
	c, err := loadCredentials(load, "/u", "/p")
	if err != nil {
		t.Fatal(err)
	}
	m := newMasker(c, credentials{})
	if got := m.mask("pw some-password end"); got != "pw "+maskText+" end" {
		t.Errorf("mask = %q", got)
	}
	if got := m.mask("nothing here"); got != "nothing here" {
		t.Errorf("mask = %q", got)
	}
	if _, err := loadCredentials(load, "/nope", "/p"); err == nil || !strings.Contains(err.Error(), "user file") {
		t.Errorf("user: %v", err)
	}
	if _, err := loadCredentials(load, "/u", "/nope"); err == nil || !strings.Contains(err.Error(), "password file") {
		t.Errorf("password: %v", err)
	}
}

func TestLoadCAPool(t *testing.T) {
	dir := t.TempDir()
	if pool, err := loadCAPool(""); pool != nil || err != nil {
		t.Errorf("no file: %v, %v", pool, err)
	}
	if _, err := loadCAPool(filepath.Join(dir, "missing.pem")); err == nil || !strings.Contains(err.Error(), "open semp.ca_file") {
		t.Errorf("missing: %v", err)
	}
	if _, err := loadCAPool(dir); err == nil || !strings.Contains(err.Error(), "read semp.ca_file") {
		t.Errorf("directory: %v", err)
	}
	big := filepath.Join(dir, "big.pem")
	if err := os.WriteFile(big, bytes.Repeat([]byte("x"), maxCABytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadCAPool(big); err == nil || !strings.Contains(err.Error(), "larger than 1 MiB") {
		t.Errorf("big: %v", err)
	}
	junk := writeTestFile(t, dir, "junk.pem", "not pem")
	if _, err := loadCAPool(junk); err == nil || !strings.Contains(err.Error(), "no PEM certificate") {
		t.Errorf("junk: %v", err)
	}
}
