package app

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hafio/solace-proxy/internal/admin"
	"github.com/hafio/solace-proxy/internal/config"
	"github.com/hafio/solace-proxy/internal/metrics"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/probe"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/state"
)

// instance is one running proxy: what start built and stop takes down.
type instance struct {
	p Process
	// ctx is the run's context, which a reload binds new sockets under.
	ctx context.Context
	// cur is the config in force and the hash of its file; a reload swaps it
	// as one value, so a reader never sees the one with the other's.
	cur atomic.Pointer[loaded]
	// rl owns the reloads (reload.go); lastReload is what /status shows of the
	// last one.
	rl         *reloader
	lastReload atomic.Pointer[model.ReloadStatus]

	// logging is the process's logging; base is its logger without a
	// component attribute, for the packages that add their own, and log is the
	// logger of this package.
	logging *admin.Logging
	base    *slog.Logger
	log     *slog.Logger

	rec    *metrics.Recorder
	counts *counting
	host   string

	// checks holds the figures of the self-checks for the startup summary;
	// queued holds their log lines until the summary is written.
	checks admin.SelfChecks
	queued *queue

	store        *state.Store
	ready        *readiness
	beats        *beats
	runnerBeat   model.Heartbeat
	watchdogBeat model.Heartbeat

	tableStore *proxy.RouteTableStore
	relayer    *proxy.Relayer
	registry   *proxy.Registry
	handler    *proxy.Handler

	prober *probe.Prober
	// applyProbes is prober.Apply.
	applyProbes func(*probe.Prepared) error

	admin     *admin.Server
	adminSock proxy.Socket
	// adminErr carries the failure of the admin endpoint's own listener;
	// adminDone is closed when Serve has returned.
	adminErr  chan error
	adminDone chan struct{}

	// socks are the sockets of the start, bound by bindListeners and taken
	// by startLoops. loopMu guards loops, the accept loops of the binds in
	// force, and retired, those of the binds a reload removed: their sockets
	// are closed and their connections go on (design 7). Both lists end up
	// in the stop.
	socks   []proxy.Socket
	loopMu  sync.Mutex
	loops   []*proxy.Listener
	retired []*proxy.Listener

	// step is the step of the shutdown in progress, for the line that a
	// further signal gets; drained is set when the shutdown sequence is over.
	step    atomic.Value
	drained bool
	// stopOnce runs the stop once; stopErr is its result.
	stopOnce sync.Once
	stopErr  error

	// teardown holds one function per piece that start brought up, in start
	// order; a stop, and a start that fails half way, run them last first.
	teardown []func() error
}

// loaded is a config with the hash of its file.
type loaded struct {
	cfg  *config.Config
	hash string
}

// conf returns the config in force. It changes at a reload commit only.
func (a *instance) conf() *config.Config { return a.cur.Load().cfg }

// confHash returns the config.Hash of the config in force.
func (a *instance) confHash() string { return a.cur.Load().hash }

// step is one named stage of the start. Naming it lets the error say which
// stage failed, and keeps the stages in the order of design 8: load the
// config, self-checks, summary, bind, start the rounds, ready.
type step struct {
	name string
	run  func() error
}

// start loads the config and brings every piece up (design 8: load config,
// self-checks, bind, start rounds). A config that cannot be read, parsed or
// resolved stops it before anything starts.
func start(ctx context.Context, p Process) (*instance, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	// The watcher's first digest is taken before the files are read: a change
	// during the start is then a change at a poll (design 7). A file that
	// cannot be read here leaves no digest, and the start says why below.
	first, _ := takeDigest(p, "")
	raw, err := p.ReadFile(p.ConfigPath)
	if err != nil {
		return nil, fmt.Errorf("app: cannot read the config file %q: %w; check the path given with --config and that the file is mounted", p.ConfigPath, err)
	}
	cfg, err := config.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%w\napp: the config file %q has problems; fix every line above and start again", err, p.ConfigPath)
	}
	if _, err := config.ResolveFiles(cfg, p.Files); err != nil {
		return nil, fmt.Errorf("%w\napp: a file that the config file %q names cannot be read; fix every line above and start again", err, p.ConfigPath)
	}
	return up(ctx, p, cfg, config.Hash(raw), first)
}

// up brings the pieces up in order. When a stage fails the pieces already up
// are taken down again and the error says which stage failed. first is the
// digest of the files that cfg was read from.
func up(ctx context.Context, p Process, cfg *config.Config, hash string, first seen) (*instance, error) {
	a := &instance{p: p, ctx: ctx, adminErr: make(chan error, 1), adminDone: make(chan struct{})}
	a.cur.Store(&loaded{cfg: cfg, hash: hash})
	a.rl = newReloader(a)
	a.rl.applied, a.rl.haveApplied = first.d, first.ok
	for _, s := range a.steps(ctx) {
		if err := s.run(); err != nil {
			// The pieces that are up come down again; the start's own error is
			// the one to report, so what the unwind adds is dropped.
			_ = a.unwind()
			return nil, fmt.Errorf("app: start failed at %s: %w", s.name, err)
		}
	}
	return a, nil
}

// steps lists the stages of the start, in order.
func (a *instance) steps(ctx context.Context) []step {
	return []step{
		{"logging", a.openLogging},
		{"metrics", a.openMetrics},
		{"self-checks", a.selfChecks},
		{"startup summary", a.announce},
		{"state store", a.openState},
		{"route tables", a.openTables},
		{"relayer", a.openRelayer},
		{"registry", a.openRegistry},
		{"connection handler", a.openHandler},
		{"prober", a.openProber},
		{"admin endpoint", a.openAdmin},
		{"admin bind", func() error { return a.bindAdmin(ctx) }},
		{"listener bind", func() error { return a.bindListeners(ctx) }},
		{"probe rounds", a.startProber},
		{"admin serve", func() error { return a.serveAdmin(ctx) }},
		{"accept loops", a.startLoops},
		{"ready", a.markBound},
		{"reload triggers", a.rl.start},
	}
}

func (a *instance) openLogging() (err error) {
	a.logging, err = admin.NewLogging(a.p.LogWriter, a.p.Clock, admin.LogConfig{Level: logLevel(a.conf().Log.Level), Connections: a.conf().Log.Connections})
	if err == nil {
		a.base = a.logging.Base()
		a.log = a.logging.Logger("app")
	}
	return err
}

func (a *instance) openMetrics() (err error) {
	a.rec, err = metrics.New(metrics.NewRegistry(), a.onDrop)
	a.counts = newCounting(a.rec)
	return err
}

// onDrop is the metrics drop hook: a bad metric call is a bug in the program,
// so it is logged, once per window through the shared limiter.
func (a *instance) onDrop(err error) {
	if a.logging.Limiter().Allow("metric-dropped") {
		a.log.Warn("a metric call was dropped; this is a bug, report it", "err", err)
	}
}

func (a *instance) openState() (err error) {
	a.store, err = state.New(state.Deps{
		Clock:    a.p.Clock,
		Recorder: a.counts,
		Logger:   a.base,
		Limiter:  a.logging.Limiter(),
		Settings: stateSettings(a.conf()),
	})
	if err == nil {
		a.ready = &readiness{snaps: a.store}
		a.runnerBeat = model.NewHeartbeat("rounds", a.p.Clock)
		a.watchdogBeat = model.NewHeartbeat("watchdog", a.p.Clock)
		a.beats = &beats{}
		a.beats.set([]model.Heartbeat{a.runnerBeat, a.watchdogBeat})
	}
	return err
}

func (a *instance) openTables() error {
	tables, err := proxy.NewRouteTables(a.conf().Listeners, a.conf().Nodes())
	if err != nil {
		return err
	}
	// The settings are required: a table set without them admits nothing.
	a.tableStore = proxy.NewRouteTableStore(tables.WithSettings(proxySettings(a.conf())))
	return nil
}

func (a *instance) openRelayer() (err error) {
	a.relayer, err = proxy.NewRelayer(proxy.RelayOptions{Clock: a.p.WallClock, HalfCloseTimeout: a.conf().Limits.HalfCloseTimeout})
	return err
}

func (a *instance) openRegistry() (err error) {
	// The registry sets no socket deadline: its clock stamps the admission
	// time and paces the spread of CloseAll, which the stop bounds on the
	// control clock (design 8 step 5). So it is on the control clock.
	a.registry, err = proxy.NewRegistry(proxy.RegistryOptions{Clock: a.p.Clock, Recorder: a.rec})
	return err
}

func (a *instance) openHandler() (err error) {
	a.handler, err = proxy.NewHandler(proxy.HandlerOptions{
		// The wall clock sets socket deadlines; the decision is judged on the
		// control clock, which stamped valid_until and the holds (design 8).
		Clock:         a.p.WallClock,
		DecisionClock: a.p.Clock,
		Recorder:      a.rec,
		Logger:        a.base,
		Limiter:       a.logging.Limiter(),
		Snapshots:     a.store,
		Tables:        a.tableStore,
		Registry:      a.registry,
		Relayer:       a.relayer,
		Dialer:        a.p.Dialer,
	})
	return err
}

func (a *instance) openProber() (err error) {
	d := probe.Deps{
		Clock:        a.p.Clock,
		Recorder:     a.rec,
		Logger:       a.base,
		Limiter:      a.logging.Limiter(),
		Resolver:     a.p.Resolver,
		Snapshots:    a.store,
		RunnerBeat:   a.runnerBeat,
		WatchdogBeat: a.watchdogBeat,
	}
	d.Sink = a.sink
	// The commit of a reload hands the probe set over through this, so that a
	// test can hold the round runner.
	a.applyProbes = func(p *probe.Prepared) error { return a.prober.Apply(p) }
	d.LoadSecret = a.p.Files.Secret
	d.LoadCA = a.p.Files.File
	a.prober, err = probe.New(d)
	return err
}

// sink takes the round results of the prober into the state store. The store
// serialises Apply under one mutex and never waits on anything else, so the
// sink is safe for concurrent use (the runner and the watchdog both call it)
// and cannot block past the prober's Close (design 4.2, E57).
func (a *instance) sink(r model.RoundResult) { a.store.Apply(r) }

func (a *instance) openAdmin() (err error) {
	a.admin, err = admin.New(admin.Deps{
		Snapshots:  a.store,
		Status:     a,
		Listeners:  statusSource{inner: a.handler, counts: a.counts},
		Heartbeats: a.beats,
		Readiness:  a.ready,
		Metrics:    a.rec.Handler(),
		Clock:      a.p.Clock,
		Interval:   a.probeInterval,
		Pprof:      a.conf().Admin.Pprof,
		Logger:     a.base,
	})
	return err
}

// probeInterval is the interval in force, which /healthz measures staleness
// against; a reload publishes the new one, and the accept loops read it
// before every accept.
func (a *instance) probeInterval() time.Duration { return a.conf().Probes.Interval }

// StatusHeader implements model.StatusSource: the top of /status.
func (a *instance) StatusHeader() model.StatusHeader {
	cur := a.cur.Load()
	h := model.StatusHeader{
		Build:      a.p.Build,
		Instance:   a.host,
		Mode:       cur.cfg.Mode,
		Group:      cur.cfg.Group,
		Readiness:  a.ready.Readiness(),
		ConfigHash: cur.hash,
	}
	if r := a.lastReload.Load(); r != nil {
		h.Reload = *r
	}
	return h
}

func (a *instance) bindAdmin(ctx context.Context) error {
	sock, err := a.p.Listen(ctx, a.conf().Admin.Bind, a.conf().Keepalive.Client)
	if err != nil {
		return fmt.Errorf("admin.bind: %w", err)
	}
	a.adminSock = sock
	a.onStop(closer(sock))
	return nil
}

func (a *instance) bindListeners(ctx context.Context) error {
	for _, l := range a.conf().Listeners {
		sock, err := a.p.Listen(ctx, l.Bind, a.conf().Keepalive.Client)
		if err != nil {
			return fmt.Errorf("listener %q: %w", l.Name, err)
		}
		a.socks = append(a.socks, sock)
		a.onStop(closer(sock))
	}
	return nil
}

// closer closes a socket that an accept loop or the admin server may have
// closed already: the second close fails with "use of closed network
// connection", which says nothing new.
func closer(s proxy.Socket) func() error {
	return func() error {
		_ = s.Close()
		return nil
	}
}

func (a *instance) startProber() error {
	if err := a.prober.Start(probeSettings(a.conf())); err != nil {
		return err
	}
	a.onStop(func() error {
		// A read of a credential file on a stalled mount takes no context.
		return a.bounded("the probe rounds", func(context.Context) error {
			a.prober.Close()
			return nil
		})
	})
	return nil
}

// serveAdmin serves the admin endpoint on the bound socket. The context that
// ends it is not the run's: the endpoint stays up through the stop, so that
// /readyz can say "draining", and ends with its own teardown.
func (a *instance) serveAdmin(ctx context.Context) error {
	sctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	go func() {
		defer close(a.adminDone)
		if err := a.admin.Serve(sctx, a.adminSock); err != nil {
			// Logged here, when it happens: a drain can go on for an hour.
			a.log.Error("the admin endpoint failed: /healthz, /readyz, /status and /metrics are gone", "err", err)
			a.adminErr <- err
		}
	}()
	a.onStop(func() error {
		cancel()
		return a.bounded("the admin endpoint", func(context.Context) error {
			<-a.adminDone
			return nil
		})
	})
	return nil
}

func (a *instance) startLoops() error {
	a.onStop(a.closeLoops)
	for i, spec := range a.conf().Listeners {
		l, err := proxy.StartListener(a.listenerOptions(spec, a.socks[i]))
		if err != nil {
			return fmt.Errorf("listener %q: %w", spec.Name, err)
		}
		a.loopMu.Lock()
		a.loops = append(a.loops, l)
		a.loopMu.Unlock()
	}
	a.beats.set(a.heartbeats())
	return nil
}

// listenerOptions are the options of the accept loop of one bound socket.
// The loop reads the interval in force before every accept, so a reload that
// lowers probes.interval reaches it (design 7, 8). Its heartbeat is named by
// the bind, which is the identity of the socket: a reload that renames or
// swaps listeners keeps the loop.
func (a *instance) listenerOptions(spec model.ListenerSpec, sock proxy.Socket) proxy.ListenerOptions {
	return proxy.ListenerOptions{
		Socket:       sock,
		Bind:         spec.Bind,
		Clock:        a.p.WallClock,
		Logger:       a.base,
		Limiter:      a.logging.Limiter(),
		Heartbeat:    model.NewHeartbeat("accept-"+spec.Bind, a.p.Clock),
		IntervalFunc: a.probeInterval,
		Handle:       a.handler.Handle,
	}
}

// activeLoops returns the accept loops of the binds in force.
func (a *instance) activeLoops() []*proxy.Listener {
	a.loopMu.Lock()
	defer a.loopMu.Unlock()
	return slices.Clone(a.loops)
}

// allLoops returns every accept loop that was started, those of removed binds
// too: the stop closes and joins them all.
func (a *instance) allLoops() []*proxy.Listener {
	a.loopMu.Lock()
	defer a.loopMu.Unlock()
	return append(slices.Clone(a.loops), a.retired...)
}

// heartbeats is what /healthz watches: the round runner, the watchdog and the
// accept loops that are running.
func (a *instance) heartbeats() []model.Heartbeat {
	list := []model.Heartbeat{a.runnerBeat, a.watchdogBeat}
	for _, l := range a.activeLoops() {
		list = append(list, l.Heartbeat())
	}
	return list
}

// markBound is the last stage: every listener is bound and accepting, so
// /readyz can turn ready as soon as the warm-up ends.
func (a *instance) markBound() error {
	a.ready.bound.Store(true)
	return nil
}
