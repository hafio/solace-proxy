package app

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"time"

	"github.com/hafio/solace-proxy/internal/config"
)

// healthTimeout bounds the whole request of the healthcheck command.
const healthTimeout = 5 * time.Second

// Health is what the healthcheck command takes from the operating system.
type Health struct {
	// ConfigPath is the config file, from --config.
	ConfigPath string
	// ReadFile reads the config file.
	ReadFile func(path string) ([]byte, error)
	// Get makes one GET and returns the status code.
	Get func(ctx context.Context, url string) (int, error)
}

// Healthcheck is `solace-proxy healthcheck`: it reads the admin address from
// the config and asks /readyz there (design 9). It reads only admin.bind: a
// mistake in any other key (an edit that waits for the next start) does not
// make a running instance unhealthy. It returns nil when the answer is 200
// and an error that says what it saw otherwise; main turns that into exit
// code 0 or 1. The image has no shell, so Compose and quadlet health checks
// call this command.
func Healthcheck(ctx context.Context, h Health) error {
	raw, err := h.ReadFile(h.ConfigPath)
	if err != nil {
		return fmt.Errorf("healthcheck: cannot read the config file %q: %w; check the path given with --config", h.ConfigPath, err)
	}
	bind, err := config.AdminBind(raw)
	if err != nil {
		return fmt.Errorf("%w\nhealthcheck: the admin address in the config file %q cannot be read, so it is unknown; fix admin.bind, or run check-config", err, h.ConfigPath)
	}
	url := readyURL(bind)
	status, err := h.Get(ctx, url)
	if err != nil {
		return fmt.Errorf("healthcheck: GET %s failed: %w; the proxy is not running, or admin.bind in the config differs from the running one", url, err)
	}
	if status != http.StatusOK {
		return fmt.Errorf("healthcheck: GET %s answered %d, want 200; the instance is not ready (its listeners are not bound, it is warming up or it is draining); ask /status", url, status)
	}
	return nil
}

// readyURL is the URL of /readyz for an admin.bind. A wildcard or empty host
// binds every address, so the check calls the loopback address of the same
// family. A bind that does not split into host and port (the config never
// holds one) is used as written, so the error of the request names it.
func readyURL(bind string) string {
	host, port, err := net.SplitHostPort(bind)
	if err != nil {
		return "http://" + bind + "/readyz"
	}
	if addr, err := netip.ParseAddr(host); err == nil && addr.IsUnspecified() {
		host = "127.0.0.1"
		if addr.Is6() {
			host = "::1"
		}
	} else if host == "" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/readyz"
}

// osGet is Healthcheck's real Get: no proxy from the environment, no
// redirect followed, the whole request bounded by healthTimeout.
func osGet(ctx context.Context, url string) (int, error) {
	tr := &http.Transport{}
	defer tr.CloseIdleConnections()
	client := &http.Client{
		Transport:     tr,
		Timeout:       healthTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	_ = resp.Body.Close()
	return resp.StatusCode, nil
}
