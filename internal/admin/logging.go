package admin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// LimitWindow is the window of the shared log limiter: one line per key and
// minute, the same for every rate-limited line (design 9, E65).
const LimitWindow = time.Minute

// The logging setup of design 9 and 11. The format is the `log/slog` text
// handler on one writer (stderr in production), UTC, time read from the
// injected clock, one `component` attribute per line, facts as attributes and
// fixed message texts. Values that hold spaces, quotes, line feeds or invalid
// UTF-8 are quoted by the handler, so broker text and VPN names stay inside
// their attribute; callers cut broker text with model.BrokerText first
// (design 4.1 step 6). Levels follow design 9: ERROR needs attention, WARN is
// recoverable, INFO is lifecycle and state changes, DEBUG is per connection.
//
// The per-connection lines themselves (the close line and the reject line,
// and how `log.connections` raises them) are written by internal/proxy; this
// setup owns the logger they write to, the shared limiter that rate-limits
// them and the `log.connections` value they read.

// LogConfig is what the setup takes from the config: `log.level` and
// `log.connections`.
type LogConfig struct {
	Level       slog.Level
	Connections model.LogConnections
}

// Logging is the process's logging: a base logger, the shared limiter, and
// the level and `log.connections` that a reload can change (conns holds a
// model.LogConnections).
type Logging struct {
	w       io.Writer
	clock   model.Clock
	base    *slog.Logger
	limiter model.LogLimiter
	level   *slog.LevelVar
	conns   atomic.Value
}

// NewLogging builds the logging on w, which production passes as stderr. The
// clock stamps every line and drives the limiter. w must be safe for
// concurrent use: LogStartup writes through a second handler on the same
// writer, so Write can be called by two goroutines at once (os.Stderr is).
func NewLogging(w io.Writer, clock model.Clock, cfg LogConfig) (*Logging, error) {
	if w == nil || clock == nil {
		return nil, errors.New("admin: NewLogging needs a writer and a clock; pass os.Stderr and the system clock")
	}
	if err := checkConnections(cfg.Connections); err != nil {
		return nil, err
	}
	l := &Logging{w: w, clock: clock, level: new(slog.LevelVar), limiter: model.NewLogLimiter(clock, LimitWindow)}
	l.level.Set(cfg.Level)
	l.conns.Store(cfg.Connections)
	l.base = slog.New(newHandler(w, clock, l.level))
	return l, nil
}

// Validate reports whether Apply would take the value: a reload checks it in
// its prepare step, so that the commit cannot fail.
func (c LogConfig) Validate() error { return checkConnections(c.Connections) }

func checkConnections(c model.LogConnections) error {
	if !slices.Contains(model.AllLogConnections(), c) {
		return fmt.Errorf("admin: log.connections %q is not one of %v; use off, errors or all", string(c), model.AllLogConnections())
	}
	return nil
}

// Apply changes the level and `log.connections` at a reload (design 7); the
// limiter and the writer stay. An invalid value changes nothing.
func (l *Logging) Apply(cfg LogConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	l.level.Set(cfg.Level)
	l.conns.Store(cfg.Connections)
	return nil
}

// Logger returns the logger of one component: every line it writes carries
// `component=<name>` once.
func (l *Logging) Logger(component string) *slog.Logger {
	return l.base.With(slog.String("component", component))
}

// Base returns the logger without a `component` attribute, for a package that
// adds its own (the prober, the state store, the accept path and the admin
// endpoint do), so that no line carries the attribute twice.
func (l *Logging) Base() *slog.Logger { return l.base }

// Limiter returns the shared limiter for every rate-limited line.
func (l *Logging) Limiter() model.LogLimiter { return l.limiter }

// Connections returns the `log.connections` policy in force.
func (l *Logging) Connections() model.LogConnections {
	return l.conns.Load().(model.LogConnections)
}

// Startup is the content of the startup summary (design 9): the `/status`
// header facts, so that `instance` is in the first line of the log, and the
// admin settings. Listeners is the comma-joined list of listener names. OptIns
// are the names of the opt-ins in use (design 3) and Checks the results of the
// self-checks (design 8), so that the one line every log.level shows records
// them.
type Startup struct {
	Header    model.StatusHeader
	AdminBind string
	Pprof     bool
	Listeners []model.ListenerName
	OptIns    []string
	Checks    SelfChecks
}

// SelfChecks are the figures that the self-checks read, as words: a number, a
// range or a short status (`unreadable` when the read failed). An empty field
// is left out of the line. The text of an error is never here; the warning
// line of the check has it.
type SelfChecks struct {
	// FdHard is the hard file descriptor limit and FdNeed the budget for
	// limits.max_connections.
	FdHard, FdNeed string
	// PortRange is the ephemeral port range as low-high.
	PortRange string
	// Pipe is ok, hard-limit-set or probe-failed.
	Pipe string
	// Somaxconn, MemLimit (GOMEMLIMIT in bytes, or unset) and MaxProcs
	// (GOMAXPROCS).
	Somaxconn, MemLimit, MaxProcs string
}

// attrs returns the non-empty figures as log attributes.
func (c SelfChecks) attrs() []any {
	var out []any
	for _, f := range []struct{ key, val string }{
		{"fd_hard", c.FdHard}, {"fd_need", c.FdNeed}, {"port_range", c.PortRange}, {"pipe", c.Pipe},
		{"somaxconn", c.Somaxconn}, {"gomemlimit_bytes", c.MemLimit}, {"gomaxprocs", c.MaxProcs},
	} {
		if f.val != "" {
			out = append(out, slog.String(f.key, f.val))
		}
	}
	return out
}

// LogStartup writes the startup summary, the one line every level shows: it
// goes through its own handler on the same writer, without the level filter.
func (l *Logging) LogStartup(s Startup) {
	names := make([]string, len(s.Listeners))
	for i, n := range s.Listeners {
		names[i] = string(n)
	}
	optIns := "none"
	if len(s.OptIns) > 0 {
		optIns = strings.Join(s.OptIns, ",")
	}
	args := []any{
		slog.String("component", "startup"),
		slog.String("version", s.Header.Build.Version),
		slog.String("commit", s.Header.Build.Commit),
		slog.String("instance", model.BrokerText(s.Header.Instance)),
		slog.String("mode", s.Header.Mode.String()),
		slog.String("group", model.BrokerText(s.Header.Group)),
		slog.String("config_hash", s.Header.ConfigHash),
		slog.String("admin_bind", s.AdminBind),
		slog.Bool("pprof", s.Pprof),
		slog.String("listeners", strings.Join(names, ",")),
		slog.String("log_level", l.level.Level().String()),
		slog.String("log_connections", l.Connections().String()),
		slog.String("opt_ins", optIns),
	}
	slog.New(newHandler(l.w, l.clock, nil)).Info("solace-proxy starting", append(args, s.Checks.attrs()...)...)
}

// newHandler is the text handler of design 9 on w, wrapped so that the
// record time is the clock's. level nil means the handler's default, INFO.
func newHandler(w io.Writer, clock model.Clock, level slog.Leveler) slog.Handler {
	return clockHandler{clock: clock, inner: slog.NewTextHandler(w, &slog.HandlerOptions{Level: level, ReplaceAttr: utcTime})}
}

// utcTime writes the built-in time attribute in UTC.
func utcTime(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.TimeKey {
		a.Value = slog.TimeValue(a.Value.Time().UTC())
	}
	return a
}

// clockHandler stamps each record with the injected clock.
type clockHandler struct {
	clock model.Clock
	inner slog.Handler
}

func (h clockHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h clockHandler) Handle(ctx context.Context, r slog.Record) error {
	r.Time = h.clock.Now()
	return h.inner.Handle(ctx, r)
}

func (h clockHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return clockHandler{clock: h.clock, inner: h.inner.WithAttrs(attrs)}
}

func (h clockHandler) WithGroup(name string) slog.Handler {
	return clockHandler{clock: h.clock, inner: h.inner.WithGroup(name)}
}
