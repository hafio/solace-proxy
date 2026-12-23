package integration

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
)

// No SEMP user name or password reaches /status, /metrics or a log line, in
// any form of a whole run at log level debug (design 4.1, 9, 10): start,
// rounds, a rejected credential and its backoff, a credential file that cannot
// be read, a rotated credential, a rejected and an accepted reload, a stop.
// The path of a credential file reaches neither /status nor /metrics, and the
// log only in the lines of a rejected credential and of a file that cannot be
// read.
func TestIntegrationSecretsReachNoOutput(t *testing.T) {
	const (
		user     = "Zq7-planted-user-Xylophone"
		password = "Vn4-planted-password-Griffin"
		rotated  = "Kd9-planted-rotated-Ocelot"
		wrong    = "Ht2-planted-only-at-the-broker"
		userPath = "/run/secrets/planted-userfile-kx31"
		passPath = "/run/secrets/planted-passfile-mb72"
	)
	nodes := []string{"a1", "a2"}
	cfg := configYAML(model.ModeHA, nodes, nil, listenerYAML("smf", 0, ""))
	cfg = strings.Replace(cfg, usernameFile, userPath, 1)
	cfg = strings.Replace(cfg, passwordFile, passPath, 1)
	cfg += "log:\n  level: debug\n"
	h := startHarness(t, options{
		config:   cfg,
		nodes:    nodes,
		username: user,
		password: password,
		files:    map[string]string{userPath: user, passPath: password},
	})

	// Every answer of the admin endpoint, by the stage it was taken at.
	outputs := map[string]string{}
	capture := func(stage string) {
		t.Helper()
		for _, path := range []string{"/status", "/metrics", "/readyz", "/healthz"} {
			code, body := h.Get(path)
			if code == 0 {
				h.fail("%s: %s was not reached", stage, path)
			}
			outputs[stage+" "+path] = body
		}
	}
	must := func(stage, path, part string) {
		t.Helper()
		if !strings.Contains(outputs[stage+" "+path], part) {
			t.Errorf("%s: %s lacks %q, so the run did not reach the state the test is about:\n%s",
				stage, path, part, outputs[stage+" "+path])
		}
	}
	setPassword := func(node, value string) {
		h.Update(node, func(s *fakebroker.Script) { s.Auth.Password = value })
	}

	capture("start")
	h.Step()
	capture("steady")
	// The active node is confirmed only when the brokers took the credential.
	h.ExpectVerdict("a1", "active", false)
	c := h.ExpectNode("smf", "a1")
	c.ExpectRelays()
	c.Close()
	h.wait("the DEBUG line of the closed connection", func() bool {
		return len(h.logs.Lines("level=DEBUG", `msg="connection closed"`)) > 0
	})

	setPassword("a2", wrong)
	h.Step()
	capture("rejected-credential")
	must("rejected-credential", "/status", `"backoff_until"`)
	must("rejected-credential", "/metrics", `solace_proxy_probe_auth_backoff{node="a2",site="site-a"} 1`)
	must("rejected-credential", "/metrics", `result="auth"`)
	h.Step() // rejected again: the backoff doubles
	capture("backoff")

	h.mu.Lock()
	delete(h.files, passPath)
	h.mu.Unlock()
	h.Step()
	capture("unreadable")
	if h.Reload(h.text) {
		h.fail("a reload with an unreadable password file was accepted")
	}
	capture("reload-rejected")
	must("reload-rejected", "/status", `"rejected"`)

	// The credential is rotated, in the file and at both brokers; the change
	// of the file ends the backoff (R6).
	h.SetFile(passPath, rotated)
	setPassword("a1", rotated)
	setPassword("a2", rotated)
	h.Step()
	h.Step()
	capture("rotated")
	must("rotated", "/metrics", `solace_proxy_probe_auth_backoff{node="a2",site="site-a"} 0`)
	h.ExpectVerdict("a1", "active", false)

	if !h.Reload(h.text) {
		h.fail("the reload was rejected")
	}
	h.Step()
	capture("reload-accepted")
	must("reload-accepted", "/metrics", `solace_proxy_reload_total{result="ok"} 1`)
	must("reload-accepted", "/metrics", `solace_proxy_reload_total{result="rejected"} 1`)
	if err := h.Stop(); err != nil {
		t.Errorf("Run = %v, want nil", err)
	}

	logs := h.logs.String()
	for _, want := range []string{
		"level=DEBUG", `msg="solace-proxy starting"`, `msg="semp credentials rejected"`,
		`msg="credential files could not be read during the auth backoff"`, `msg="semp auth backoff ended"`,
		`msg="reload rejected`, `msg="reload accepted"`, "msg=stopped",
	} {
		if !strings.Contains(logs, want) {
			t.Errorf("the log lacks %q, so the run did not produce the line the test is about:\n%s", want, logs)
		}
	}

	// The secrets as they are, as Basic authentication would carry them, and
	// as the hash that the auth backoff keeps (E22, E67).
	var forbidden []string
	encode := func(s string) string {
		return strings.TrimRight(base64.StdEncoding.EncodeToString([]byte(s)), "=")
	}
	for _, s := range []string{user, password, rotated} {
		sum := sha256.Sum256([]byte(s))
		plain, hashed := hex.EncodeToString([]byte(s)), hex.EncodeToString(sum[:])
		forbidden = append(forbidden, s, encode(s),
			plain, strings.ToUpper(plain), hashed, strings.ToUpper(hashed),
			base64.RawStdEncoding.EncodeToString(sum[:]))
	}
	forbidden = append(forbidden, encode(user+":"+password), encode(user+":"+rotated))
	// the session cookies of the fake brokers
	forbidden = append(forbidden, "fbsess", "fbproxy")
	for _, secret := range forbidden {
		for where, body := range outputs {
			if strings.Contains(body, secret) {
				t.Errorf("%s holds the secret %q:\n%s", where, secret, body)
			}
		}
		if lines := h.logs.Lines(secret); len(lines) != 0 {
			t.Errorf("the log holds the secret %q: %q", secret, lines)
		}
	}

	for _, path := range []string{userPath, passPath} {
		name := path[strings.LastIndexByte(path, '/')+1:]
		for where, body := range outputs {
			if strings.Contains(body, name) {
				t.Errorf("%s holds the credential file path %q:\n%s", where, path, body)
			}
		}
		for _, line := range h.logs.Lines(name) {
			rejected := strings.Contains(line, "level=ERROR") && strings.Contains(line, `msg="semp credentials rejected"`)
			unreadable := strings.Contains(line, "credential files could not be") ||
				strings.Contains(line, `msg="reload rejected`)
			if !rejected && !unreadable {
				t.Errorf("a log line that design 4.1 and 9 do not name holds the path %q: %s", path, line)
			}
		}
	}
	// Both kinds of line do name the path, so the check above had lines to see.
	if n := len(h.logs.Lines("level=ERROR", `msg="semp credentials rejected"`, userPath, passPath)); n != 1 {
		t.Errorf("%d ERROR lines of the rejected credential name both paths, want 1", n)
	}
	if len(h.logs.Lines("credential files could not be", passPath)) == 0 {
		t.Errorf("no line of the unreadable file names its path:\n%s", logs)
	}
}
