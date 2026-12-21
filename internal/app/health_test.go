package app

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// healthRig is a Health over fakes that records the URL it was asked for.
type healthRig struct {
	h      Health
	asked  string
	status int
	getErr error
}

func newHealthRig(cfg string) *healthRig {
	r := &healthRig{status: http.StatusOK}
	r.h = Health{
		ConfigPath: "/etc/solace-proxy/config.yaml",
		ReadFile:   func(string) ([]byte, error) { return []byte(cfg), nil },
		Get: func(_ context.Context, url string) (int, error) {
			r.asked = url
			return r.status, r.getErr
		},
	}
	return r
}

func TestHealthcheckAsksReadyzOnTheAdminAddress(t *testing.T) {
	r := newHealthRig(baseConfig)
	if err := Healthcheck(context.Background(), r.h); err != nil {
		t.Fatalf("Healthcheck = %v, want nil on 200", err)
	}
	if r.asked != "http://127.0.0.1:9900/readyz" {
		t.Fatalf("asked %q", r.asked)
	}
}

// A mistake outside admin.bind must not make a running instance unhealthy:
// the check still asks /readyz and the exit follows the answer.
func TestHealthcheckIgnoresMistakesOutsideAdminBind(t *testing.T) {
	cases := map[string]string{
		"an unknown top-level key": baseConfig + "colour: red\n",
		"a broken listener":        strings.Replace(baseConfig, "protocol: tcp", "protocol: smtp", 1),
	}
	if cases["a broken listener"] == baseConfig {
		t.Fatal("the broken-listener case did not change the config")
	}
	for name, cfg := range cases {
		t.Run(name, func(t *testing.T) {
			r := newHealthRig(cfg)
			if err := Healthcheck(context.Background(), r.h); err != nil {
				t.Fatalf("Healthcheck = %v, want nil on 200", err)
			}
			if r.asked != "http://127.0.0.1:9900/readyz" {
				t.Fatalf("asked %q", r.asked)
			}
			r.status = http.StatusServiceUnavailable
			if err := Healthcheck(context.Background(), r.h); err == nil || !strings.Contains(err.Error(), "answered 503") {
				t.Fatalf("Healthcheck = %v, want the 503 to fail it", err)
			}
		})
	}
}

func TestHealthcheckFailures(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*healthRig)
		want  []string
	}{
		{"not ready", func(r *healthRig) { r.status = http.StatusServiceUnavailable },
			[]string{"answered 503, want 200", "http://127.0.0.1:9900/readyz", "warming up"}},
		{"redirected", func(r *healthRig) { r.status = http.StatusFound }, []string{"answered 302"}},
		{"not reachable", func(r *healthRig) { r.getErr = errors.New("connection refused") },
			[]string{"failed: connection refused", "not running"}},
		{"config unreadable", func(r *healthRig) {
			r.h.ReadFile = func(string) ([]byte, error) { return nil, errors.New("no such file") }
		}, []string{`cannot read the config file "/etc/solace-proxy/config.yaml"`, "no such file", "--config"}},
		{"admin.bind invalid", func(r *healthRig) {
			r.h.ReadFile = func(string) ([]byte, error) { return []byte("admin:\n  bind: \"127.0.0.1:80\"\n"), nil }
		}, []string{"admin.bind", "admin address", "unknown", "check-config"}},
		{"config is not YAML", func(r *healthRig) {
			r.h.ReadFile = func(string) ([]byte, error) { return []byte("admin: [\n"), nil }
		}, []string{"not valid YAML", "unknown", "check-config"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newHealthRig(baseConfig)
			c.setup(r)
			err := Healthcheck(context.Background(), r.h)
			if err == nil {
				t.Fatalf("Healthcheck = nil, want an error")
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error lacks %q: %v", w, err)
				}
			}
		})
	}
}

func TestReadyURL(t *testing.T) {
	cases := map[string]string{
		"0.0.0.0:9900":     "http://127.0.0.1:9900/readyz",
		":9900":            "http://127.0.0.1:9900/readyz",
		"[::]:9900":        "http://[::1]:9900/readyz",
		"127.0.0.1:9900":   "http://127.0.0.1:9900/readyz",
		"[::1]:9900":       "http://[::1]:9900/readyz",
		"10.1.2.3:9900":    "http://10.1.2.3:9900/readyz",
		"mgmt.example:80":  "http://mgmt.example:80/readyz",
		"not-a-host-port":  "http://not-a-host-port/readyz",
		"[2001:db8::1]:81": "http://[2001:db8::1]:81/readyz",
	}
	for bind, want := range cases {
		if got := readyURL(bind); got != want {
			t.Errorf("readyURL(%q) = %q, want %q", bind, got, want)
		}
	}
}

func TestOSGetReturnsTheStatusAndFollowsNoRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/readyz":
			_, _ = w.Write([]byte(`{"status":"ready"}`))
		case "/redirect":
			http.Redirect(w, r, "/readyz", http.StatusFound)
		default:
			http.Error(w, "not ready", http.StatusServiceUnavailable)
		}
	}))
	defer srv.Close()
	for path, want := range map[string]int{"/readyz": 200, "/redirect": 302, "/other": 503} {
		got, err := osGet(context.Background(), srv.URL+path)
		if err != nil || got != want {
			t.Errorf("osGet(%s) = %d, %v, want %d", path, got, err, want)
		}
	}
	if _, err := osGet(context.Background(), "http://[::1"); err == nil {
		t.Errorf("osGet of a malformed URL returned no error")
	}
	url := srv.URL
	srv.Close()
	if _, err := osGet(context.Background(), url+"/readyz"); err == nil {
		t.Errorf("osGet of a closed server returned no error")
	}
}
