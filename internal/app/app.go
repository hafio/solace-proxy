// Package app wires the product together (design 8, 11): it loads the
// config, maps it to the settings of the other packages, runs the
// self-checks, binds the admin endpoint and the listeners, starts the probe
// rounds and the state store, and stops everything again. It owns no rule of
// the control plane or the data plane; it only connects them through the
// seams of internal/model.
//
// Everything that touches the operating system comes in through Process: the
// config file, the credential files, the host name, the sockets, the signals,
// the clocks, the log writer, the dialer, the resolver and the system reads of
// internal/sysinfo. The package keeps no package-level state, so a test fails
// each of them in turn.
//
// The start (build.go) brings the pieces up in order; the stop (stop.go) runs
// the shutdown sequence of design 8 (pre_stop_delay, drain_timeout,
// close_spread) and then ends every goroutine, listener and connection in
// bounded time. The reload (reload.go) is design 7: SIGHUP and the file
// watcher are its triggers, it validates, prepares and commits one new
// configuration, and it feeds the pieces that start once (the route tables,
// the accept loops, the heartbeats, the probe settings, the status header).
package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/hafio/solace-proxy/internal/config"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/sysinfo"
)

// Process is everything that Run takes from the operating system. Every field
// but Signals and Reload is required: Run refuses to start without it and names the
// field. main passes the real ones (OSProcess); tests pass fakes.
type Process struct {
	// Build is the version and commit stamped into the binary.
	Build model.BuildInfo
	// ConfigPath is the config file, from --config.
	ConfigPath string
	// ReadFile reads the config file.
	ReadFile func(path string) ([]byte, error)
	// Files reads the credential files and the CA file.
	Files config.Reader
	// Hostname gives the host name that /status and the startup summary show
	// as the instance (design 3).
	Hostname func() (string, error)
	// Listen binds one address: a data-plane listener (with the keepalive of
	// the client leg) or the admin endpoint.
	Listen func(ctx context.Context, bind string, client model.KeepaliveLeg) (proxy.Socket, error)
	// Signals delivers SIGINT and SIGTERM, each a stop. A nil channel never
	// delivers, which is what a test that stops by cancelling the context
	// passes.
	Signals <-chan os.Signal
	// Reload delivers SIGHUP, each a reload attempt (design 7). A nil channel
	// never delivers. Triggers that arrive while a reload runs are coalesced
	// into one further attempt.
	Reload <-chan os.Signal
	// Clock is the clock of the control plane: the log time, the probe
	// rounds, the state store, the heartbeats, the admin endpoint, the
	// registry's close spread, the bound of the stop, and the time at which
	// the connection path judges a route's outcome (valid_until and the
	// holds are stamped on this clock). Tests pass the fake clock.
	Clock model.Clock
	// WallClock is the clock of the data plane, for socket deadlines and what
	// is measured against them: the accept loops, the handshake deadline, the
	// dial budget and the half-close timer. A socket deadline is an absolute
	// wall time, so this clock must read wall time: production passes the
	// system clock, and a test with a fake Clock passes the system clock here
	// too.
	WallClock model.Clock
	// LogWriter receives every log line: stderr in production.
	LogWriter io.Writer
	// Dialer opens the upstream leg of a relayed connection.
	Dialer model.Dialer
	// Resolver looks up the node addresses for the probes and the dial.
	Resolver model.Resolver
	// Sys holds the self-check reads: the fd limit, the port range, the pipe
	// probe, somaxconn and the Go runtime limits.
	Sys sysinfo.Reader
}

// validate names the first fields that Run cannot do without.
func (p Process) validate() error {
	var missing []string
	for _, f := range []struct {
		name  string
		unset bool
	}{
		{"ConfigPath", p.ConfigPath == ""},
		{"ReadFile", p.ReadFile == nil},
		{"Files.Secret", p.Files.Secret == nil},
		{"Files.File", p.Files.File == nil},
		{"Hostname", p.Hostname == nil},
		{"Listen", p.Listen == nil},
		{"Clock", p.Clock == nil},
		{"WallClock", p.WallClock == nil},
		{"LogWriter", p.LogWriter == nil},
		{"Dialer", p.Dialer == nil},
		{"Resolver", p.Resolver == nil},
		{"Sys.FdLimit", p.Sys.FdLimit == nil},
		{"Sys.PortRange", p.Sys.PortRange == nil},
		{"Sys.Pipe", p.Sys.Pipe == nil},
		{"Sys.Somaxconn", p.Sys.Somaxconn == nil},
		{"Sys.Runtime", p.Sys.Runtime == nil},
	} {
		if f.unset {
			missing = append(missing, f.name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("app: the process is missing %s; set every field of app.Process (OSProcess does it for production)", strings.Join(missing, ", "))
	}
	return nil
}

// Run starts the proxy and serves until a signal arrives, ctx is cancelled or
// the admin endpoint fails, then stops it. It returns nil after a clean stop.
// A start that fails stops what it had started and returns the error, which
// says what failed, why and what to do; nothing of it holds a secret.
func Run(ctx context.Context, p Process) error {
	a, err := start(ctx, p)
	if err != nil {
		return err
	}
	return a.wait(ctx, p.Signals)
}

// wait blocks until something ends the run, then stops it.
func (a *instance) wait(ctx context.Context, signals <-chan os.Signal) error {
	var cause string
	var failed error
	select {
	case <-ctx.Done():
		cause = "context cancelled"
	case s := <-signals:
		cause = "signal " + s.String()
	case failed = <-a.adminErr:
		cause = "admin endpoint failed"
	}
	a.log.Info("stopping", "cause", cause)
	a.step.Store(stepNotReady) // before the loop below can read it
	stopped := make(chan error, 1)
	go func() { stopped <- a.stop() }()
	var err error
	for done := false; !done; {
		select {
		case err = <-stopped:
			done = true
		case s := <-signals:
			// A further signal does not shorten the sequence (design 7 and 8).
			a.log.Info("shutdown is running; the signal is ignored", "signal", s.String(), "step", a.step.Load())
		}
	}
	if failed == nil {
		// The endpoint may have failed after the stop began, or together with
		// its cause. The stop has joined Serve, so a failure is in the channel.
		select {
		case failed = <-a.adminErr:
		default:
		}
	}
	if err != nil {
		a.log.Error("stop did not complete", "err", err)
	} else {
		a.log.Info("stopped")
	}
	return errors.Join(failed, err)
}
