package probe

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/secret"
)

// config is one loaded probe set: the settings and what was read from files
// for them. A reload builds a whole new one before anything changes, so a
// bad CA or credential file rejects the reload and the running set stays.
type config struct {
	s     Settings
	creds *credStore
	pool  *x509.CertPool // nil: system roots
	vpns  *vpnSet
}

// reloadReq hands a loaded config to the runner and says when it is applied.
type reloadReq struct {
	cfg  *config
	done chan struct{}
}

// Prober is the probe subsystem: the round runner, the DNS task and the
// watchdog over one set of settings that Reload replaces. Start, Reload and
// Close are the whole lifecycle; round results go to Deps.Sink.
type Prober struct {
	d   Deps
	log *slog.Logger

	events  chan endEvent
	reloads chan reloadReq
	dnsKick chan struct{}
	// wdKick wakes the watchdog when a reload has been applied: its wait was
	// sized by the interval that was in force.
	wdKick chan struct{}

	mu    sync.Mutex
	cfg   *config      // the probe set in force, read by the DNS task and the watchdog
	nodes []*nodeState // its node states, read by the DNS task
	// sched is the runner's schedule as the ticker was started last, restarts
	// counts the restarts by a reload, and marked is the highest number of a
	// synthetic round. Runner and watchdog number their rounds apart, so both
	// decide under mu: a restart numbers its rounds above every mark, and a
	// mark that was decided before a restart is not made after it (E38).
	sched    schedule
	restarts uint64
	marked   uint64

	started bool
	closed  bool
	root    context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

// New returns a Prober that is not started. It fails when a dependency is
// missing.
func New(d Deps) (*Prober, error) {
	if err := d.validate(); err != nil {
		return nil, err
	}
	if d.LoadSecret == nil {
		d.LoadSecret = secret.LoadFile
	}
	root, cancel := context.WithCancel(context.Background())
	return &Prober{
		d: d, log: d.Logger.With("component", "probe"),
		events:  make(chan endEvent, 64),
		reloads: make(chan reloadReq),
		dnsKick: make(chan struct{}, 1),
		wdKick:  make(chan struct{}, 1),
		root:    root, cancel: cancel,
	}, nil
}

// buildConfig checks the settings and reads the files they name: the
// credential files and the CA file. A systemic problem fails the whole
// operation with an error that says what and what to do (design 4a).
func (p *Prober) buildConfig(s Settings) (*config, error) {
	if s.Mode != model.ModeHA && s.Mode != model.ModeDR {
		return nil, fmt.Errorf("probe: mode %q is neither ha nor dr; pass the group mode of the config", s.Mode)
	}
	if len(s.Nodes) == 0 {
		return nil, errors.New("probe: no nodes to probe; the config must list at least one node")
	}
	pr := s.Probes
	if pr.Interval <= 0 || pr.Semp.Timeout <= 0 || pr.DNSRefresh <= 0 || pr.Fall <= 0 {
		return nil, fmt.Errorf("probe: probes.interval (%v), probes.semp.timeout (%v), probes.dns_refresh (%v) and probes.fall (%d) must be positive",
			pr.Interval, pr.Semp.Timeout, pr.DNSRefresh, pr.Fall)
	}
	for _, n := range s.Nodes {
		switch n.SempScheme {
		case model.SchemeHTTPS:
		case model.SchemeHTTP:
			if !pr.Semp.AllowPlaintext {
				return nil, fmt.Errorf("probe: node %s uses plain-HTTP SEMP but probes.semp.allow_plaintext is not set; use https or set the named opt-in", n.ID())
			}
		default:
			return nil, fmt.Errorf("probe: node %s has SEMP scheme %q, want https or http", n.ID(), n.SempScheme)
		}
	}
	creds, err := newCredStore(p.d.LoadSecret, pr.Semp.UsernameFile, pr.Semp.PasswordFile)
	if err != nil {
		return nil, err
	}
	cfg := &config{s: s, creds: creds, vpns: newVPNSet(s.VPNs)}
	if pr.Semp.TLS.CAFile != "" {
		if cfg.pool, err = p.loadCA(pr.Semp.TLS.CAFile); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

// buildClient makes the client of one node under cfg.
func (p *Prober) buildClient(cfg *config, ns *nodeState) *nodeClient {
	tlsCfg, name := newTLSConfig(p.d.Clock, cfg.s.Probes.Semp.TLS, ns.spec.ProbeAddress(), cfg.pool)
	if ns.spec.SempScheme != model.SchemeHTTPS {
		tlsCfg = nil
	}
	return p.newNodeClient(ns.spec, cfg.s.Probes, tlsCfg, name, ns.addrs, cfg.creds, cfg.vpns, &ns.session)
}

// current returns the probe set in force.
func (p *Prober) current() *config {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cfg
}

// nodeStates returns the node states in force.
func (p *Prober) nodeStates() []*nodeState {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]*nodeState(nil), p.nodes...)
}

// Start loads the settings and starts the round runner (its first tick fires
// at once), the DNS task and the watchdog. An error means nothing started.
func (p *Prober) Start(s Settings) error {
	p.mu.Lock()
	if p.started || p.closed {
		p.mu.Unlock()
		return errors.New("probe: Start called twice or after Close; make a new Prober")
	}
	p.started = true
	p.mu.Unlock()
	cfg, err := p.buildConfig(s)
	if err != nil {
		p.mu.Lock()
		p.started = false
		p.mu.Unlock()
		return err
	}
	r := newRunner(p, cfg)
	p.mu.Lock()
	p.cfg, p.nodes, p.sched = cfg, r.order, r.sched
	p.mu.Unlock()
	p.wg.Add(3)
	go func() { defer p.wg.Done(); r.loop(p.root) }()
	go func() { defer p.wg.Done(); p.dnsLoop(p.root) }()
	go func() { defer p.wg.Done(); p.watchdogLoop(p.root) }()
	return nil
}

// Reload replaces the probe set (design 4.2, 7; R27). Everything is loaded
// first: a bad file returns an error and the running set stays. The new set
// takes over at the next tick; when interval, rise, fall or semp.timeout
// changed the ticker restarts at once, its first tick at the commit, with
// round numbers above every one used before, the watchdog's included (E38).
// Requests of nodes whose identity changed are cancelled and their results
// dropped; every auth backoff ends (R6). It returns when the runner has
// applied the set.
func (p *Prober) Reload(s Settings) error {
	pr, err := p.Prepare(s)
	if err != nil {
		return err
	}
	return p.Apply(pr)
}

// Prepared is a probe set that Prepare has loaded: every file is read and
// every setting checked, so that Apply, the commit of a reload, loads nothing.
type Prepared struct {
	cfg *config
}

// Prepare loads a probe set for Apply (design 7 step 2): it reads the
// credential files and the CA file and checks the settings, and touches
// nothing that is running. A bad file returns an error and the running set
// stays.
func (p *Prober) Prepare(s Settings) (*Prepared, error) {
	p.mu.Lock()
	ok := p.started && !p.closed
	p.mu.Unlock()
	if !ok {
		return nil, errors.New("probe: Reload called before Start or after Close")
	}
	cfg, err := p.buildConfig(s)
	if err != nil {
		return nil, fmt.Errorf("probe: reload rejected, the running probe set stays: %w", err)
	}
	return &Prepared{cfg: cfg}, nil
}

// Apply hands a prepared set to the round runner (design 7 step 3) and
// returns when the runner has applied it. It reads no file, so the only error
// is a prober that is shutting down; the other semantics are those of Reload.
// The watchdog is woken, so that it measures against the interval in force.
func (p *Prober) Apply(pr *Prepared) error {
	rq := reloadReq{cfg: pr.cfg, done: make(chan struct{})}
	select {
	case p.reloads <- rq:
	case <-p.root.Done():
		return errors.New("probe: Reload during shutdown")
	}
	select {
	case <-rq.done:
	case <-p.root.Done(): // uncovered: needs Close to land between the hand-over and the apply
	}
	return nil
}

// Close stops the runner, the DNS task, the watchdog and every request in
// flight, closes the kept connections, and returns when all their goroutines
// have ended. It is safe to call twice and before Start.
func (p *Prober) Close() {
	p.mu.Lock()
	p.closed = true
	p.mu.Unlock()
	p.cancel()
	p.wg.Wait()
	for _, ns := range p.nodeStates() { // the runner has ended: no client changes now
		ns.client.retire()
	}
}
