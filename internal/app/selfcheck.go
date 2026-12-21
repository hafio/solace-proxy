package app

import (
	"fmt"
	"log/slog"
	"math"
	"strconv"

	"github.com/hafio/solace-proxy/internal/admin"
	"github.com/hafio/solace-proxy/internal/model"
)

// The figures of the self-checks of design 8.
const (
	// fdPerConnection and fdSpare make the fd budget: 6 * max_connections +
	// 1024 (F-G2): two sockets and two pipe ends per relayed connection and
	// the cost of a dial or a peek that is under way, plus a margin.
	fdPerConnection = 6
	fdSpare         = 1024
	// portRangePercent is the share of the ephemeral port range above which
	// the connections that can reach standard listeners warn (F-L1).
	portRangePercent = 75
)

// announce writes everything the operator reads first, in one place: the
// instance, the gauges of the build and the named opt-ins with their warnings,
// the other warnings of the load, and the startup summary (design 3, 9).
func (a *instance) announce() error {
	log := a.logging.Logger("startup")
	host, hostErr := a.p.Hostname()
	if hostErr != nil {
		host = "unknown"
	}
	a.host = host

	// The summary comes first, so that `instance` is in the first line of the
	// log. It carries the header facts of /status; readiness is not one of
	// them, and the state that it reads does not exist yet.
	names := make([]model.ListenerName, len(a.cfg.Listeners))
	for i, l := range a.cfg.Listeners {
		names[i] = l.Name
	}
	header := model.StatusHeader{Build: a.p.Build, Instance: host, Mode: a.cfg.Mode, Group: a.cfg.Group, ConfigHash: a.hash}
	a.logging.LogStartup(admin.Startup{Header: header, AdminBind: a.cfg.Admin.Bind, Pprof: a.cfg.Admin.Pprof, Listeners: names})
	if hostErr != nil {
		log.Warn("the host name cannot be read, so the instance shows as unknown; metrics and the startup line do not depend on it", "err", hostErr)
	}

	a.rec.Set(model.GaugeBuildInfo, 1, a.p.Build.Version, a.p.Build.Commit)
	a.rec.Set(model.GaugeConfigLastReloadSuccess, float64(a.p.Clock.Now().Unix()))
	a.rec.Set(model.GaugeTLSVerifyDisabled, boolGauge(a.cfg.Probes.Semp.TLS.InsecureSkipVerify))
	a.rec.Set(model.GaugeSempPlaintext, boolGauge(a.cfg.Probes.Semp.AllowPlaintext))
	for _, name := range a.cfg.OptIns {
		log.Warn("named opt-in in use: the SEMP probe path can be spoofed, which can send clients to the wrong node (design 10); turn it off outside a lab", "opt_in", name)
	}
	for _, w := range a.cfg.Warnings {
		log.Warn("config warning", "warning", w)
	}
	return nil
}

func boolGauge(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// selfChecks runs the self-checks of design 8 and logs each result. Only the
// file descriptor limit with fd_check enforce can stop the start; the rest
// warn. A check that cannot read its figure warns and goes on.
func (a *instance) selfChecks() error {
	log := a.logging.Logger("selfcheck")
	if err := a.checkFds(log); err != nil {
		return err
	}
	a.checkPortRange(log)
	a.checkPipe(log)
	a.logRuntime(log)
	return nil
}

// fdNeed is the descriptor budget for max_connections.
func fdNeed(maxConnections int) uint64 {
	return uint64(maxConnections)*fdPerConnection + fdSpare
}

func (a *instance) checkFds(log *slog.Logger) error {
	need := fdNeed(a.cfg.Limits.MaxConnections)
	lim, err := a.p.Sys.FdLimit()
	if err != nil {
		log.Warn("the file descriptor limit cannot be read, so it is not checked; make sure the hard limit is at least 6 * limits.max_connections + 1024", "err", err, "need", need)
		return nil
	}
	if lim.Hard >= need {
		log.Info("file descriptor limit ok", "hard", lim.Hard, "soft", lim.Soft, "need", need)
		return nil
	}
	msg := fmt.Sprintf("the hard file descriptor limit (RLIMIT_NOFILE) is %d, below 6 * limits.max_connections + 1024 = %d for max_connections %d; "+
		"raise it: Compose `ulimits: nofile`, quadlet `Ulimit=nofile=`, or the node runtime's limit for Kubernetes; "+
		"or lower limits.max_connections", lim.Hard, need, a.cfg.Limits.MaxConnections)
	if a.cfg.Limits.FdCheck == model.FdCheckEnforce {
		return fmt.Errorf("app: limits.fd_check is enforce and %s; or set limits.fd_check to warn to start anyway", msg)
	}
	log.Warn(msg, "hard", lim.Hard, "soft", lim.Soft, "need", need)
	return nil
}

// reachable is the number of connections that can reach standard listeners
// at once, which is what the ephemeral port range must hold (design 8, F-L1).
// With only standard listeners it is the global cap. In a mixed config it is
// the sum of the caps of the standard listeners, or the global cap when one
// of them has no cap of its own, and never more than the global cap. With
// only transparent listeners it is 0: those connections use the client's
// address, so the range does not bind the instance for them (design 14).
func reachable(limits model.LimitsSpec, listeners []model.ListenerSpec) int {
	standard, transparent := 0, 0
	sum, uncapped := 0, false
	for _, l := range listeners {
		if l.SourceMode == model.SourceClient {
			transparent++
			continue
		}
		standard++
		sum += l.MaxConnections
		uncapped = uncapped || l.MaxConnections == 0
	}
	switch {
	case standard == 0 && transparent > 0:
		return 0
	case transparent == 0 || uncapped || sum > limits.MaxConnections:
		return limits.MaxConnections
	default:
		return sum
	}
}

func (a *instance) checkPortRange(log *slog.Logger) {
	r, err := a.p.Sys.PortRange()
	if err != nil {
		log.Warn("the ephemeral port range cannot be read, so it is not checked; make sure net.ipv4.ip_local_port_range holds more than max_connections / 0.75 ports", "err", err)
		return
	}
	conns := reachable(a.cfg.Limits, a.cfg.Listeners)
	if conns*100 > r.Size()*portRangePercent {
		log.Warn(fmt.Sprintf("the connections that can reach standard listeners (%d) are more than %d percent of the ephemeral port range (%d ports, %d to %d); "+
			"dials to one node can run out of local ports (port-exhausted) and TIME_WAIT sockets count against the range; "+
			"widen net.ipv4.ip_local_port_range or lower limits.max_connections", conns, portRangePercent, r.Size(), r.Low, r.High),
			"connections", conns, "ports", r.Size())
		return
	}
	log.Info("ephemeral port range ok", "connections", conns, "ports", r.Size(), "low", r.Low, "high", r.High)
}

// bufferedCopyBytes is the memory a connection costs when splice is not used:
// each direction copies through a 32 KiB buffer.
const bufferedCopyBytes = 64 << 10

func (a *instance) checkPipe(log *slog.Logger) {
	p, err := a.p.Sys.Pipe()
	extra := uint64(a.cfg.Limits.MaxConnections) * bufferedCopyBytes / (1 << 20)
	switch {
	case err != nil:
		log.Warn(fmt.Sprintf("the pipe probe failed: splice may fall back to buffered copy, which holds 64 KiB per connection "+
			"(%d MiB more at limits.max_connections %d); check the pipe limits of the host", extra, a.cfg.Limits.MaxConnections), "err", err)
	case p.HardPages != 0:
		log.Warn(fmt.Sprintf("fs.pipe-user-pages-hard is set: splice may fall back to buffered copy once this user's pipes pass the limit, "+
			"which holds 64 KiB per connection (%d MiB more at limits.max_connections %d); set it to 0 or raise it", extra, a.cfg.Limits.MaxConnections),
			"soft_pages", p.SoftPages, "hard_pages", p.HardPages)
	default:
		log.Info("pipe probe ok", "soft_pages", p.SoftPages, "hard_pages", p.HardPages)
	}
}

// logRuntime logs somaxconn, GOMEMLIMIT and GOMAXPROCS (design 8).
func (a *instance) logRuntime(log *slog.Logger) {
	if n, err := a.p.Sys.Somaxconn(); err != nil {
		log.Warn("somaxconn cannot be read; the listen backlog is the namespace's value", "err", err)
	} else {
		log.Info("somaxconn", "value", n)
	}
	rt := a.p.Sys.Runtime()
	limit := "unset"
	if rt.MemLimit != math.MaxInt64 {
		limit = strconv.FormatInt(rt.MemLimit, 10)
	}
	log.Info("go runtime", "gomemlimit_bytes", limit, "gomaxprocs", rt.MaxProcs)
}
