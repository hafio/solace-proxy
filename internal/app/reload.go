package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/hafio/solace-proxy/internal/admin"
	"github.com/hafio/solace-proxy/internal/config"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/probe"
	"github.com/hafio/solace-proxy/internal/proxy"
)

// The hot reload of design 7. Three steps: validate (loadCandidate), prepare
// (prepareReload) and commit (commitReload). Everything that can fail is in
// the first two; the commit only calls what cannot fail after them, and says
// so at each call.

// watchUnreadableKey is the limiter key of the WARN for a file that the
// watcher cannot read: one line per window however many polls fail.
const watchUnreadableKey = "reload-watch-unreadable"

// digest is the SHA-256 of the watcher (design 7). It is kept in memory only
// and is never logged, shown in /status, put in a metric or an error: it
// covers the content of the credential files, and a digest over those and
// known config bytes could be guessed against offline. The hash that the
// operator sees is config.Hash over the config file alone (E67).
type digest [sha256.Size]byte

// reloader runs the reload triggers and serializes the reloads. One goroutine
// takes every trigger, so reloads are serialized; a trigger that arrives while
// one runs waits in its channel and is one further attempt, however many came
// (coalescing).
type reloader struct {
	a *instance

	// mu is held for a whole attempt. Shutdown step 1 takes it once after it
	// has set draining: a reload in flight ends first, and an attempt that
	// starts later sees draining and does nothing.
	mu sync.Mutex

	stopc chan struct{}
	donec chan struct{}

	// gate decides, between the shutdown and the attempt in flight, who owns
	// its outcome: claim and quiesce test and set committing and abandoned
	// under it, so exactly one wins. giveUp is closed when the shutdown stops
	// waiting for a commit that has begun; gaveUp says that the commit then
	// left the probe rounds behind (written under mu).
	gate       sync.Mutex
	committing bool
	abandoned  bool
	giveUp     chan struct{}
	gaveUp     bool

	// The rest belongs to the goroutine of run (and to start, before it).
	// tick is the watcher's ticker on the control clock, nil while
	// reload.watch_interval is 0; every is the interval it runs at.
	tick  model.Ticker
	every time.Duration
	// applied is the digest of the files the running config was read from;
	// rejected the one of the last file that was rejected, which the watcher
	// does not try again until it changes; last the digest of the last poll.
	applied, rejected, last         digest
	haveApplied, haveRejected, have bool
}

func newReloader(a *instance) *reloader {
	return &reloader{a: a, stopc: make(chan struct{}), donec: make(chan struct{}), giveUp: make(chan struct{})}
}

// start takes the digest of what is running, arms the watcher when
// reload.watch_interval is set and starts the goroutine that takes the
// triggers. The teardown ends it and waits for it.
func (r *reloader) start() error {
	r.applied, r.haveApplied = r.digest(false)
	r.retime()
	r.a.onStop(r.close)
	go r.run()
	return nil
}

func (r *reloader) close() error {
	close(r.stopc)
	// A poll that is reading files on a stalled mount takes no context.
	return r.a.bounded("the reload triggers", func(context.Context) error {
		<-r.donec
		return nil
	})
}

// quiesce waits for a reload in flight, at most stopBound on the control
// clock. Shutdown calls it after draining is set, so no attempt starts after
// it returns (design 7, 8 step 1). When the bound runs out, an attempt that
// has not claimed its outcome is abandoned: it will change nothing. One that
// has begun its commit is waited for; the only step of the commit that can
// last is the hand-over to the round runner, which may be stuck reading a
// credential file, so the commit is told to go on without it. Either case is
// an error of the stop.
func (r *reloader) quiesce() error {
	if r.mu.TryLock() {
		r.mu.Unlock()
		return nil
	}
	quiet := make(chan struct{})
	go func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		close(quiet)
	}()
	timer := r.a.p.Clock.NewTimer(stopBound)
	defer timer.Stop()
	select {
	case <-quiet:
		return nil
	case <-timer.C():
	}
	r.gate.Lock()
	committing := r.committing
	r.abandoned = !committing
	r.gate.Unlock()
	if committing {
		close(r.giveUp)
		<-quiet
		if !r.gaveUp {
			return nil
		}
	}
	return fmt.Errorf("app: the reload in flight did not end within %s; the shutdown goes on without it", stopBound)
}

// claim takes the outcome of the attempt in flight for the attempt itself. It
// fails when the shutdown has abandoned it.
func (r *reloader) claim() bool {
	r.gate.Lock()
	defer r.gate.Unlock()
	if r.abandoned {
		return false
	}
	r.committing = true
	return true
}

func (r *reloader) run() {
	defer close(r.donec)
	for {
		var tick <-chan time.Time
		if r.tick != nil {
			tick = r.tick.C()
		}
		select {
		case <-r.stopc:
			if r.tick != nil {
				r.tick.Stop()
			}
			return
		case <-r.a.p.Reload:
			r.coalesce()
			r.attempt("sighup")
		case <-tick:
			r.poll()
		}
		r.retime()
	}
}

// coalesce takes the triggers that are waiting: they are the attempt that is
// about to run.
func (r *reloader) coalesce() {
	for {
		select {
		case <-r.a.p.Reload:
		default:
			return
		}
	}
}

// retime makes the watcher follow reload.watch_interval of the config in
// force: a reload can turn it on, off or change it.
func (r *reloader) retime() {
	want := r.a.conf().Reload.WatchInterval
	switch {
	case want == r.every:
		return
	case want <= 0:
		r.tick.Stop()
		r.tick = nil
	case r.tick == nil:
		r.tick = r.a.p.Clock.NewTicker(want)
	default:
		r.tick.Reset(want)
	}
	r.every = want
}

// digest hashes the config file and every file it names. It is not ok when a
// file cannot be read; warn says whether that is a line of its own (a poll)
// or not (an attempt, which reads the same files and says what it finds).
func (r *reloader) digest(warn bool) (d digest, ok bool) {
	a := r.a
	raw, err := a.p.ReadFile(a.p.ConfigPath)
	if err != nil {
		r.unreadable(warn, "config file", a.p.ConfigPath, err)
		return d, false
	}
	h := sha256.New()
	section(h, "config", raw)
	// A file that does not parse names nothing; its bytes are the digest, so
	// that fixing it is a change.
	if cfg, err := config.Parse(raw); err == nil {
		for _, f := range config.ReferencedFiles(cfg) {
			b, err := a.p.Files.File(f.Path)
			if err != nil {
				r.unreadable(warn, f.Key, f.Path, err)
				return d, false
			}
			section(h, f.Key, b)
		}
	}
	copy(d[:], h.Sum(nil))
	return d, true
}

// section writes one named part of the digest, with its length so that the
// bounds of the parts count.
func section(h hash.Hash, name string, b []byte) {
	_, _ = fmt.Fprintf(h, "%s\x00%d\x00", name, len(b))
	_, _ = h.Write(b)
}

func (r *reloader) unreadable(warn bool, what, path string, err error) {
	if warn && r.a.logging.Limiter().Allow(watchUnreadableKey) {
		r.a.log.Warn("reload watcher: a file cannot be read, so this poll is not a change and no reload is tried; "+
			"check that the file exists and is readable by the proxy user",
			"file", what, "path", path, "err", err)
	}
}

// poll is one tick of the watcher: a change of the digest that two polls in a
// row have seen starts an attempt, unless it is the digest that is running or
// the one that was rejected (design 7).
func (r *reloader) poll() {
	d, ok := r.digest(true)
	prev, hadPrev := r.last, r.have
	r.last, r.have = d, ok
	switch {
	case !ok,
		r.haveApplied && d == r.applied,
		r.haveRejected && d == r.rejected:
		return
	case !hadPrev || d != prev:
		r.a.log.Debug("reload watcher: the files changed; a reload follows when the next poll finds them unchanged")
		return
	}
	r.attempt("watch")
}

// attempt runs one reload for a trigger. After shutdown has started it only
// says that it did nothing.
func (r *reloader) attempt(trigger string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a := r.a
	if a.ready.draining.Load() {
		a.log.Info("reload trigger ignored: shutdown has started", "trigger", trigger)
		return
	}
	r.gate.Lock()
	r.committing = false
	r.gate.Unlock()
	// The digest is taken before the files are read: a file that changes
	// between them is a change at the next poll, never a missed one.
	pre, ok := r.digest(false)
	if a.reload(trigger) {
		r.applied, r.haveApplied, r.haveRejected = pre, ok, false
		return
	}
	r.rejected, r.haveRejected = pre, ok
}

// candidate is a config that passed validation.
type candidate struct {
	cfg   *config.Config
	hash  string
	delta config.Delta
	// queued are the lines of the self-checks against the new limits.
	queued *queue
}

// reload is one attempt: validate, prepare, commit. It reports whether the
// new config is in force. A rejected attempt changes nothing.
func (a *instance) reload(trigger string) bool {
	old := a.cur.Load()
	c, hash, err := a.loadCandidate(old)
	var p *prepared
	if err == nil {
		p, err = a.prepareReload(old, c)
	}
	if !a.rl.claim() {
		if p != nil {
			p.release()
		}
		a.log.Warn("reload abandoned: the shutdown no longer waits for it; nothing was changed", "trigger", trigger)
		return false
	}
	if err != nil {
		// The line comes last: whoever reads it finds the metric and /status
		// already updated.
		a.rec.Inc(model.CounterReload, model.ReloadRejected)
		a.lastReload.Store(&model.ReloadStatus{Result: model.ReloadResultRejected, At: a.p.Clock.Now(), ConfigHash: hash})
		a.log.Error("reload rejected: the running configuration stays in force; fix every problem below and send SIGHUP again",
			"trigger", trigger, "config_hash", hash, "err", err)
		return false
	}
	a.commitReload(trigger, old, p)
	return true
}

// loadCandidate is step 1 of design 7: read and parse the file, read the
// files it names, refuse what a reload cannot apply, and run the self-checks
// against the new limits. It returns the hash of the file that it read, also
// when it refuses it, once the file was read.
func (a *instance) loadCandidate(old *loaded) (*candidate, string, error) {
	path := a.p.ConfigPath
	raw, err := a.p.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("cannot read the config file %q: %w; check the path and that the file is still mounted", path, err)
	}
	hash := config.Hash(raw)
	cfg, err := config.Parse(raw)
	if err != nil {
		return nil, hash, fmt.Errorf("%w\nthe config file %q has problems; fix every line above", err, path)
	}
	if _, err := config.ResolveFiles(cfg, a.p.Files); err != nil {
		return nil, hash, fmt.Errorf("%w\na file that the config file %q names cannot be read; fix every line above", err, path)
	}
	delta := config.Diff(old.cfg, cfg)
	if delta.RestartRequired() {
		return nil, hash, fmt.Errorf("%s changed, and a reload cannot apply it; restart the process to apply it, or put the running value back",
			strings.Join(delta.Restart, ", "))
	}
	if err := bindConflicts(delta); err != nil {
		return nil, hash, err
	}
	_, q, err := a.runChecks(cfg)
	if err != nil {
		return nil, hash, err
	}
	return &candidate{cfg: cfg, hash: hash, delta: delta, queued: q}, hash, nil
}

// bindConflicts refuses a bind that is added while a bind that opens the same
// socket is removed: the new socket cannot be bound while the old one is
// open, and the reload closes the old one only at its commit. The OS error
// would say only that the address is in use, so the error says what changed.
func bindConflicts(d config.Delta) error {
	var errs []error
	for _, add := range d.Added {
		for _, gone := range d.Removed {
			if config.SocketsConflict(add, gone) {
				errs = append(errs, fmt.Errorf("listener bind %q is added while %q is removed, and both need the same socket; "+
					"a reload cannot move a listener to an address that overlaps the one it leaves (a respelled wildcard such as 0.0.0.0 and [::] is the same socket); "+
					"restart the process to apply it, or change one at a time", add, gone))
			}
		}
	}
	return errors.Join(errs...)
}

// prepared is what step 2 built: nothing of it is running yet.
type prepared struct {
	c      *candidate
	tables *proxy.RouteTables
	probe  *probe.Prepared
	// socks are the sockets bound for the added binds and fresh the accept
	// loops built over them, not started, in the order of delta.Added.
	socks []proxy.Socket
	fresh []*proxy.Listener
}

// release closes what step 2 bound, for a reload that is rejected after it.
func (p *prepared) release() {
	for _, s := range p.socks {
		// Nothing was accepted on it; a failed close of a fresh socket has
		// nothing to add to the rejection.
		_ = s.Close()
	}
}

// prepareReload is step 2: build the route tables and the probe set, check
// what the commit will call, bind the added addresses and build their accept
// loops. An error closes what was bound. The commit calls three things that
// return an error, the state store, the probe runner and the logging; each
// input is checked here, so that none of them can refuse at the commit.
func (a *instance) prepareReload(old *loaded, c *candidate) (*prepared, error) {
	tables, err := proxy.NewRouteTables(c.cfg.Listeners)
	if err != nil {
		return nil, fmt.Errorf("route tables: %w", err)
	}
	if c.cfg.Mode != old.cfg.Mode {
		return nil, fmt.Errorf("mode changed from %q to %q, and a reload cannot apply it; restart the process", old.cfg.Mode, c.cfg.Mode)
	}
	if err := stateSettings(c.cfg).Validate(); err != nil {
		return nil, fmt.Errorf("state settings: %w", err)
	}
	if err := logConfig(c.cfg).Validate(); err != nil {
		return nil, err
	}
	pp, err := a.prober.Prepare(probeSettings(c.cfg))
	if err != nil {
		return nil, err
	}
	p := &prepared{c: c, tables: tables.WithSettings(proxySettings(c.cfg)), probe: pp}
	for _, bind := range c.delta.Added {
		sock, err := a.p.Listen(a.ctx, bind, c.cfg.Keepalive.Client)
		if err != nil {
			p.release()
			return nil, fmt.Errorf("listener bind %q: %w; the running sockets stay", bind, err)
		}
		p.socks = append(p.socks, sock)
	}
	specs := make(map[string]model.ListenerSpec, len(c.cfg.Listeners))
	for _, l := range c.cfg.Listeners {
		specs[l.Bind] = l
	}
	for i, bind := range c.delta.Added {
		l, err := proxy.NewListener(a.listenerOptions(specs[bind], p.socks[i]))
		if err != nil {
			p.release()
			return nil, fmt.Errorf("listener bind %q: %w", bind, err)
		}
		p.fresh = append(p.fresh, l)
	}
	return p, nil
}

func logConfig(c *config.Config) admin.LogConfig {
	return admin.LogConfig{Level: logLevel(c.Log.Level), Connections: c.Log.Connections}
}

// commitReload is step 3 and cannot fail. The route tables with their settings
// and the config are published first, so every connection that is accepted
// from now on sees the new ones. The route tables are one atomic pointer that
// carries the limits, keepalive, log.connections and topology with them, so a
// connection sees one configuration. Then the state store, the accept loops,
// the probe set and the rest follow, as in design 7.
func (a *instance) commitReload(trigger string, old *loaded, p *prepared) {
	c := p.c
	a.tableStore.Swap(p.tables)
	a.cur.Store(&loaded{cfg: c.cfg, hash: c.hash})
	// Prepare validated these settings and the mode is the running one, the
	// store's only two reasons to refuse.
	_ = a.store.Reload(stateSettings(c.cfg))

	a.swapLoops(p)

	a.handOver(p.probe)
	// Prepare validated the value.
	_ = a.logging.Apply(logConfig(c.cfg))

	a.beats.set(a.heartbeats())
	names := make([]model.ListenerName, len(c.cfg.Listeners))
	for i, l := range c.cfg.Listeners {
		names[i] = l.Name
	}
	a.registry.SetListeners(names)
	// A loop sleeps for the interval that was in force: wake each to take the
	// new one (the watchdog is woken by Apply).
	for _, l := range a.activeLoops() {
		l.Wake()
	}

	c.queued.replay(a.logging.Logger("selfcheck"))
	a.loadWarnings(c.cfg)
	a.rec.Inc(model.CounterReload, model.ReloadOK)
	a.lastReload.Store(&model.ReloadStatus{Result: model.ReloadResultOK, At: a.p.Clock.Now(), ConfigHash: c.hash})
	a.log.Info("reload accepted", append([]any{"trigger", trigger}, summary(old, c)...)...)
}

// handOver gives the probe set to the round runner and waits until it has
// taken it. It reads no file, but the runner does (the credential files during
// an auth backoff) and can be stuck on a stalled mount: a shutdown that has
// waited its bound then goes on without the runner. The prober refuses only
// while it is closing.
func (a *instance) handOver(pr *probe.Prepared) {
	applied := make(chan struct{})
	apply := a.applyProbes
	go func() {
		defer close(applied)
		_ = apply(pr)
	}()
	select {
	case <-applied:
	case <-a.rl.giveUp:
		a.rl.gaveUp = true
		a.log.Warn("reload: the probe rounds have not taken the new probe set, and the shutdown does not wait for them")
	}
}

// swapLoops starts the accept loops of the new sockets and closes those of the
// binds that are gone; their connections go on until they end.
func (a *instance) swapLoops(p *prepared) {
	for _, l := range p.fresh {
		l.Start()
	}
	gone := map[string]bool{}
	for _, b := range p.c.delta.Removed {
		gone[b] = true
	}
	a.loopMu.Lock()
	var keep, drop []*proxy.Listener
	for _, l := range a.loops {
		if gone[l.Bind()] {
			drop = append(drop, l)
		} else {
			keep = append(keep, l)
		}
	}
	a.loops = append(keep, p.fresh...)
	a.retired = append(a.retired, drop...)
	a.loopMu.Unlock()
	for _, l := range drop {
		if err := l.Close(); err != nil {
			a.log.Warn("the socket of a removed listener did not close cleanly; its connections go on until they end",
				"bind", l.Bind(), "err", err)
		}
	}
}

// summary is the fields of the INFO line of an accepted reload: what changed
// in the listeners, which nodes changed identity (a changed node starts
// UNKNOWN, E29) and the hashes of the old and the new file. The startup
// summary is not written again.
func summary(old *loaded, c *candidate) []any {
	oldNodes := map[model.NodeID]model.NodeSpec{}
	for _, n := range old.cfg.Nodes() {
		oldNodes[n.ID()] = n
	}
	var changed []string
	for _, n := range c.cfg.Nodes() {
		if prev, ok := oldNodes[n.ID()]; ok && prev != n {
			changed = append(changed, string(n.Site)+"/"+string(n.Name))
		}
	}
	slices.Sort(changed)
	return []any{
		"listeners_added", strings.Join(c.delta.Added, ","),
		"listeners_removed", strings.Join(c.delta.Removed, ","),
		"listeners_changed", strings.Join(c.delta.Changed, ","),
		"topology_changed", c.delta.TopologyChanged,
		"nodes_identity_changed", strings.Join(changed, ","),
		"old_hash", old.hash,
		"new_hash", c.hash,
	}
}
