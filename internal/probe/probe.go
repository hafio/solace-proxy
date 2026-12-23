// Package probe asks every node of the group what it is (design 4.1, 4.2):
// the HTTP client factory, the two SEMP v1 probers (P1 `show redundancy`
// and, in dr mode, P2a `show message-vpn *`), the paging loop with its
// cookie checks, the failure classes of R5, the auth backoff of R6, the DNS
// task, the round runner with its one model.RoundResult per round, and the
// watchdog of R28.
//
// The package imports only internal/model and internal/secret (design 11).
// It keeps no package-level state; the clock, recorder, logger, log limiter,
// resolver and credential loader are injected through Deps.
package probe

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/secret"
)

// The two request bodies of design 4.1 are constants: nothing from the
// config, a client or a broker reply is ever put into them, and the proxy
// never sends a VPN name (P2a asks for `*`, R4).
const (
	bodyRedundancy = `<rpc><show><redundancy/></show></rpc>`
	bodyMessageVPN = `<rpc><show><message-vpn><vpn-name>*</vpn-name></message-vpn></show></rpc>`
)

const (
	semPath = "/SEMP"
	// maxBodyBytes is the limit on each HTTP reply as it is parsed (R5, 4.1).
	maxBodyBytes = 4 << 20
	// maxHeaderBytes bounds the response header (E40).
	maxHeaderBytes = 64 << 10
	// maxPages is the page cap of one P2a request (E21).
	maxPages = 100
	// maxCookieBytes is the whole-cookie limit (E21).
	maxCookieBytes = 64 << 10
	// maxLeafText is the limit on the text of one cookie leaf (E21).
	maxLeafText = 64
	// maxBackoff is the cap of the auth backoff (R6, 4.1).
	maxBackoff = 60 * time.Second
	// maxCAFileBytes bounds the CA file read at load.
	maxCAFileBytes = 1 << 20
	// maxIdleConns is the number of connections a node keeps between polls,
	// one per request kind (E20).
	maxIdleConns = 2
	// idleConnTimeout closes a kept connection that is not used; it is above
	// the largest probes.interval.
	idleConnTimeout = 3 * time.Minute
	// sessionCookie is the cookie that names a SEMP session (F-T9).
	sessionCookie = "Session"
	// maxSessionBytes is the longest session cookie that is kept.
	maxSessionBytes = 4 << 10
	// maxRefusals is the number of session cookies that never worked which a
	// node may refuse in a row before the prober stops using them.
	maxRefusals = 3
	// maxFailureDrops bounds, per request kind of a node, the session cookies
	// that are dropped for a failing reply: at most this many in any
	// failureDropWindow. In dr mode both kinds can log in after a drop, so one
	// drop can be followed by two logins.
	maxFailureDrops = 3
	// failureDropWindow is the window of maxFailureDrops: the broker's idle
	// limit for a session (F-T9), the time a dropped one still takes a slot.
	failureDropWindow = 15 * time.Minute
	// statusNoSession is the status of a broker with no free SEMP session.
	statusNoSession = 529
)

// Settings are the probe settings that app maps from the validated config
// (design 11). A reload gives a whole new value to Prober.Reload.
type Settings struct {
	Mode   model.Mode
	Nodes  []model.NodeSpec
	VPNs   []model.VPNSpec // dr mode; never sent to a broker
	Probes model.ProbeSpec
}

// Deps are the dependencies of a Prober (design 11). Every field is required
// except LoadSecret, which defaults to secret.LoadFile.
type Deps struct {
	Clock    model.Clock
	Recorder model.Recorder
	Logger   *slog.Logger
	Limiter  model.LogLimiter
	Resolver model.Resolver
	// Snapshots is read for the last published round: by the watchdog (R28),
	// and by the runner at a reload that restarts the ticker (E38).
	Snapshots model.SnapshotSource
	// RunnerBeat and WatchdogBeat are beaten from the loops of the round
	// runner and the watchdog (design 8).
	RunnerBeat   model.Heartbeat
	WatchdogBeat model.Heartbeat
	// Sink receives one RoundResult per round, and the synthetic results of
	// the watchdog (design 4.2). It is called from the runner goroutine and
	// from the watchdog goroutine, so it must be safe for concurrent use;
	// app makes it a send on the state store's channel that gives up when
	// the store stops. The sink must never block past the prober's Close:
	// a blocked sink stalls the runner and with it Close.
	Sink func(model.RoundResult)
	// LoadSecret reads a credential file; nil means secret.LoadFile.
	LoadSecret func(path string) (secret.Secret, error)
	// LoadCA reads the CA file of probes.tls.ca_file; nil means a read from
	// the file system (at most 1 MiB). app passes its bounded file reader, so
	// that one seam reads every file the config names.
	LoadCA func(path string) ([]byte, error)
}

// validate reports the first missing dependency by name.
func (d Deps) validate() error {
	missing := ""
	switch {
	case d.Clock == nil:
		missing = "Clock"
	case d.Recorder == nil:
		missing = "Recorder"
	case d.Logger == nil:
		missing = "Logger"
	case d.Limiter == nil:
		missing = "Limiter"
	case d.Resolver == nil:
		missing = "Resolver"
	case d.Snapshots == nil:
		missing = "Snapshots"
	case d.RunnerBeat == nil:
		missing = "RunnerBeat"
	case d.WatchdogBeat == nil:
		missing = "WatchdogBeat"
	case d.Sink == nil:
		missing = "Sink"
	}
	if missing != "" {
		return fmt.Errorf("probe: dependency %s is missing: pass it in probe.Deps", missing)
	}
	return nil
}

// kindIndex maps a request kind to its slot index.
func kindIndex(k model.ProbeKind) int {
	if k == model.ProbeMessageVPN {
		return 1
	}
	return 0
}

// deadlineError is the cancel cause of a request or lookup whose
// probes.semp.timeout passed (R3). It is a type, not a variable, so that the
// package keeps no package-level state.
type deadlineError struct{}

func (deadlineError) Error() string { return "probes.semp.timeout passed" }
