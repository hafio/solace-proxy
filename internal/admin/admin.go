// Package admin is the read-only admin endpoint of design 9: /healthz,
// /readyz, /status, /metrics and, only when enabled, /debug/pprof. It serves
// GET and HEAD, runs under server timeouts, and renders only what the model
// seams hand it, so no secret and no credential file path can reach a
// response. The logging setup (logging.go) lives here too, because design 11
// gives no package of its own to it.
package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/pprof"
	"path"
	"strings"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// staleFactor is how many probe intervals a heartbeat may miss before
// /healthz fails (design 8: stale beyond 10 * interval).
const staleFactor = 10

// logComponent is the `component` attribute of the endpoint's log lines.
const logComponent = "admin"

// statusTries is how often /status reads its sources at most while they change
// under it.
const statusTries = 3

// Server timeouts and limits (design 9). The write timeout does not bound a
// pprof profile or trace: net/http/pprof extends the deadline by the seconds
// the client asks for.
const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 60 * time.Second
	idleTimeout       = 60 * time.Second
	maxHeaderBytes    = 16 << 10
)

// Deps are the seams the endpoint reads. All are required.
type Deps struct {
	// Snapshots, Status, Listeners, Heartbeats and Readiness are the sources
	// of design 11.
	Snapshots  model.SnapshotSource
	Status     model.StatusSource
	Listeners  model.ListenerStatusSource
	Heartbeats model.HeartbeatSource
	Readiness  model.ReadinessSource
	// Metrics serves /metrics (metrics.Recorder.Handler).
	Metrics http.Handler
	Clock   model.Clock
	// Interval returns the probe interval in force; /healthz fails when a
	// heartbeat is older than 10 times it. It is a function because a reload
	// can change the interval.
	Interval func() time.Duration
	// Pprof mounts /debug/pprof; the config allows it on a loopback bind only.
	Pprof  bool
	Logger *slog.Logger
}

// Server is the admin endpoint. pprof is nil unless Deps.Pprof is set.
type Server struct {
	d     Deps
	log   *slog.Logger
	pprof http.Handler
	srv   *http.Server
}

// New checks the dependencies and builds the endpoint. It does not listen:
// Serve takes a listener that app bound.
func New(d Deps) (*Server, error) {
	var missing []string
	for _, c := range []struct {
		name  string
		isNil bool
	}{
		{"Snapshots", d.Snapshots == nil},
		{"Status", d.Status == nil},
		{"Listeners", d.Listeners == nil},
		{"Heartbeats", d.Heartbeats == nil},
		{"Readiness", d.Readiness == nil},
		{"Metrics", d.Metrics == nil},
		{"Clock", d.Clock == nil},
		{"Interval", d.Interval == nil},
		{"Logger", d.Logger == nil},
	} {
		if c.isNil {
			missing = append(missing, c.name)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("admin: missing dependencies %s; pass every field of admin.Deps", strings.Join(missing, ", "))
	}
	s := &Server{d: d, log: d.Logger.With(slog.String("component", logComponent))}
	if d.Pprof {
		s.pprof = pprofHandler()
	}
	s.srv = &http.Server{Handler: http.HandlerFunc(s.serve), MaxHeaderBytes: maxHeaderBytes}
	// Without this net/http answers "OPTIONS *" itself with 200 and serve,
	// with its 405, is never reached.
	s.srv.DisableGeneralOptionsHandler = true
	s.srv.ReadHeaderTimeout = readHeaderTimeout
	s.srv.ReadTimeout = readTimeout
	s.srv.WriteTimeout = writeTimeout
	s.srv.IdleTimeout = idleTimeout
	s.srv.ErrorLog = slog.NewLogLogger(s.log.Handler(), slog.LevelWarn)
	return s, nil
}

// Handler returns the endpoint's handler, for tests and for callers that
// bring their own server.
func (s *Server) Handler() http.Handler { return s.srv.Handler }

// Serve serves ln until ctx is cancelled or ln fails. A cancelled context
// closes the listener and every connection at once (the endpoint is
// read-only and its requests are short), so Serve returns promptly; it then
// returns nil. A listener failure is returned, wrapped.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			_ = s.srv.Close() // only the error of a listener already closed
		case <-done:
		}
	}()
	s.log.Info("admin endpoint serving", slog.String("bind", ln.Addr().String()), slog.Bool("pprof", s.d.Pprof))
	err := s.srv.Serve(ln)
	if errors.Is(err, http.ErrServerClosed) {
		s.log.Info("admin endpoint stopped")
		return nil
	}
	return fmt.Errorf("admin: the listener %s failed: %w; restart the process, and check that the admin address is usable", ln.Addr(), err)
}

// serve is the whole router: GET and HEAD only, an exact path switch (no
// ServeMux, so no redirect that could echo a request's path or query), fixed
// JSON for every error.
func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		h.Set("Allow", "GET, HEAD")
		writeJSON(w, http.StatusMethodNotAllowed, errorDoc{Error: "method-not-allowed", Allowed: "GET, HEAD"}, false)
		return
	}
	switch r.URL.Path {
	case "/healthz":
		s.healthz(w)
	case "/readyz":
		s.readyz(w)
	case "/status":
		s.status(w)
	case "/metrics":
		s.d.Metrics.ServeHTTP(w, r)
	default:
		// Only a clean path reaches the pprof ServeMux: for any other it
		// would answer with a redirect that repeats the path and the query.
		if s.pprof != nil && strings.HasPrefix(r.URL.Path, "/debug/pprof/") &&
			path.Clean(r.URL.Path) == strings.TrimSuffix(r.URL.Path, "/") {
			s.pprof.ServeHTTP(w, r)
			return
		}
		writeJSON(w, http.StatusNotFound, errorDoc{Error: "not-found"}, false)
	}
}

func pprofHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	return mux
}

type errorDoc struct {
	Error   string `json:"error"`
	Allowed string `json:"allowed,omitempty"`
}

type healthDoc struct {
	Status string   `json:"status"`
	Stale  []string `json:"stale,omitempty"`
}

type readyDoc struct {
	Status  string   `json:"status"`
	Reasons []string `json:"reasons,omitempty"`
}

// writeJSON writes one JSON document. A failed write means the client left;
// the encoder itself cannot fail on these types (no floats, no channels).
func writeJSON(w http.ResponseWriter, code int, v any, indent bool) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	if indent {
		enc.SetIndent("", "  ")
	}
	_ = enc.Encode(v)
}

// healthz answers 503 while any heartbeat is older than 10 intervals. It
// never depends on a broker (design 8).
func (s *Server) healthz(w http.ResponseWriter) {
	limit := staleFactor * s.d.Interval()
	now := s.d.Clock.Now()
	var stale []string
	for _, hb := range s.d.Heartbeats.Heartbeats() {
		if now.Sub(hb.Last()) > limit {
			stale = append(stale, hb.Name())
		}
	}
	if len(stale) > 0 {
		writeJSON(w, http.StatusServiceUnavailable, healthDoc{Status: "stale", Stale: stale}, false)
		return
	}
	writeJSON(w, http.StatusOK, healthDoc{Status: "ok"}, false)
}

// readyz answers 200 when the listeners are bound, warm-up is over and the
// process is not draining (design 8); it does not depend on any route.
func (s *Server) readyz(w http.ResponseWriter) {
	rd := s.d.Readiness.Readiness()
	rd.WarmingUp = s.d.Snapshots.Snapshot().WarmingUp()
	if rd.Ready() {
		writeJSON(w, http.StatusOK, readyDoc{Status: "ready"}, false)
		return
	}
	var reasons []string
	if !rd.ListenersBound {
		reasons = append(reasons, "listeners-not-bound")
	}
	if rd.WarmingUp {
		reasons = append(reasons, "warming-up")
	}
	if rd.Draining {
		reasons = append(reasons, "draining")
	}
	writeJSON(w, http.StatusServiceUnavailable, readyDoc{Status: "not-ready", Reasons: reasons}, false)
}

func (s *Server) status(w http.ResponseWriter) {
	now := s.d.Clock.Now()
	header := s.d.Status.StatusHeader()
	var snap *model.Snapshot
	var ls []model.ListenerStatus
	for try := 1; ; try++ {
		snap = s.d.Snapshots.Snapshot()
		ls = s.d.Listeners.ListenerStatuses()
		// A round or a reload can be published while the listener statuses
		// (which read the snapshot themselves) are taken: read all three
		// again, so that the answer does not mix two rounds or two
		// configurations. The tries are bounded, so that a run of reloads
		// cannot hold a request.
		again := s.d.Status.StatusHeader()
		if try == statusTries || (again.ConfigHash == header.ConfigHash && s.d.Snapshots.Snapshot() == snap) {
			break
		}
		header = again
	}
	doc := buildStatus(header, snap, ls, now)
	writeJSON(w, http.StatusOK, doc, true)
}
