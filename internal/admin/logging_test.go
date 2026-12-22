package admin

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

func newLogging(t *testing.T, level slog.Level, conns model.LogConnections) (*Logging, *syncBuf, *testkit.FakeClock) {
	t.Helper()
	buf := &syncBuf{}
	clock := testkit.NewFakeClock(time.Time{})
	l, err := NewLogging(buf, clock, LogConfig{Level: level, Connections: conns})
	if err != nil {
		t.Fatalf("NewLogging: %v", err)
	}
	return l, buf, clock
}

func TestNewLoggingRefusesBadInput(t *testing.T) {
	clock := testkit.NewFakeClock(time.Time{})
	good := LogConfig{Level: slog.LevelInfo, Connections: model.LogConnectionsErrors}
	if _, err := NewLogging(nil, clock, good); err == nil {
		t.Error("a nil writer was accepted")
	}
	if _, err := NewLogging(&syncBuf{}, nil, good); err == nil {
		t.Error("a nil clock was accepted")
	}
	_, err := NewLogging(&syncBuf{}, clock, LogConfig{Level: slog.LevelInfo, Connections: "everything"})
	if err == nil || !strings.Contains(err.Error(), "everything") || !strings.Contains(err.Error(), "off, errors or all") {
		t.Errorf("an unknown log.connections gave %v, want the value and the fix", err)
	}
}

func TestEachLogConnectionsModeIsAccepted(t *testing.T) {
	for _, mode := range model.AllLogConnections() {
		l, _, _ := newLogging(t, slog.LevelInfo, mode)
		if got := l.Connections(); got != mode {
			t.Errorf("Connections() = %q, want %q", got, mode)
		}
		for _, next := range model.AllLogConnections() {
			if err := l.Apply(LogConfig{Level: slog.LevelWarn, Connections: next}); err != nil {
				t.Fatalf("Apply(%s): %v", next, err)
			}
			if got := l.Connections(); got != next {
				t.Errorf("after Apply, Connections() = %q, want %q", got, next)
			}
		}
	}
}

func TestApplyChangesLevelAndPolicyAtAReload(t *testing.T) {
	l, buf, _ := newLogging(t, slog.LevelWarn, model.LogConnectionsOff)
	log := l.Logger("probe")
	log.Info("before")
	if strings.Contains(buf.String(), "before") {
		t.Fatal("an INFO line was written at level warn")
	}
	if err := l.Apply(LogConfig{Level: slog.LevelDebug, Connections: model.LogConnectionsAll}); err != nil {
		t.Fatal(err)
	}
	log.Debug("after")
	if !strings.Contains(buf.String(), "msg=after") {
		t.Errorf("the new level did not apply to an existing logger:\n%s", buf.String())
	}
	if err := l.Apply(LogConfig{Level: slog.LevelError, Connections: "bogus"}); err == nil {
		t.Error("Apply accepted an unknown log.connections")
	}
	if l.Connections() != model.LogConnectionsAll {
		t.Error("a refused Apply changed the policy")
	}
	log.Debug("still-debug")
	if !strings.Contains(buf.String(), "msg=still-debug") {
		t.Error("a refused Apply changed the level")
	}
}

func TestLineFormat(t *testing.T) {
	l, buf, clock := newLogging(t, slog.LevelDebug, model.LogConnectionsErrors)
	clock.Advance(2 * time.Hour)
	l.Logger("state").Info("verdict changed", slog.String("vpn", "my vpn"), slog.Int("n", 3))
	out := buf.String()
	if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
		t.Fatalf("want exactly one line, got %q", out)
	}
	for _, want := range []string{
		"time=2026-01-01T02:00:00", "Z level=INFO ", `msg="verdict changed"`, " component=state ", `vpn="my vpn"`, " n=3",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("line lacks %q: %s", want, out)
		}
	}
	if strings.Count(out, "component=") != 1 {
		t.Errorf("want one component attribute: %s", out)
	}
	if strings.Contains(out, "+") {
		t.Errorf("the time is not in UTC: %s", out)
	}
}

func TestTimeComesFromTheInjectedClockInUTC(t *testing.T) {
	buf := &syncBuf{}
	zone := time.FixedZone("x", 2*3600)
	clock := testkit.NewFakeClock(time.Date(2026, 3, 4, 10, 0, 0, 0, zone))
	l, err := NewLogging(buf, clock, LogConfig{Level: slog.LevelInfo, Connections: model.LogConnectionsOff})
	if err != nil {
		t.Fatal(err)
	}
	l.Logger("x").Info("m")
	if !strings.Contains(buf.String(), "time=2026-03-04T08:00:00") || strings.Contains(buf.String(), "+02:00") {
		t.Errorf("want 08:00 UTC from the injected clock: %s", buf.String())
	}
}

func TestGroupsKeepTheComponent(t *testing.T) {
	l, buf, _ := newLogging(t, slog.LevelInfo, model.LogConnectionsOff)
	l.Logger("proxy").WithGroup("conn").Info("m", "k", "v")
	if out := buf.String(); !strings.Contains(out, "component=proxy") || !strings.Contains(out, "conn.k=v") {
		t.Errorf("component or group lost: %s", out)
	}
}

func TestBrokerTextAndVPNNamesStayInsideTheirAttribute(t *testing.T) {
	l, buf, _ := newLogging(t, slog.LevelInfo, model.LogConnectionsErrors)
	hostile := "Primary\"\nlevel=ERROR msg=forged \xff" + strings.Repeat("z", 300)
	l.Logger("probe").Warn("activity outside F-H8",
		slog.String("vpn", "my \"vpn\" \\ x"), slog.String("role", model.BrokerText(hostile)))
	out := buf.String()
	if strings.Count(out, "\n") != 1 {
		t.Fatalf("broker text made a second line: %q", out)
	}
	if strings.Contains(out, "\nlevel=ERROR") || strings.Index(out, "level=ERROR") < strings.Index(out, `role="`) {
		t.Errorf("a forged attribute escaped its quotes: %q", out)
	}
	if !strings.Contains(out, `vpn="my \"vpn\" \\ x"`) {
		t.Errorf("VPN name not quoted and escaped: %q", out)
	}
	if n := strings.Count(out, "z"); n > model.BrokerTextMax {
		t.Errorf("%d bytes of broker text in the line, want at most %d", n, model.BrokerTextMax)
	}
	if strings.Contains(out, "\xff") {
		t.Errorf("invalid UTF-8 reached the line: %q", out)
	}
}

func TestLimiterAllowsOneLinePerKeyAndWindow(t *testing.T) {
	l, _, clock := newLogging(t, slog.LevelInfo, model.LogConnectionsErrors)
	lim := l.Limiter()
	if !lim.Allow("reject|main|cap-global") {
		t.Fatal("the first line of a key must be allowed")
	}
	if lim.Allow("reject|main|cap-global") {
		t.Error("a second line inside the window was allowed")
	}
	if !lim.Allow("reject|main|cap-source") {
		t.Error("another key shares the window of the first")
	}
	clock.Advance(LimitWindow - time.Second)
	if lim.Allow("reject|main|cap-global") {
		t.Error("allowed before the window ended")
	}
	clock.Advance(time.Second)
	if !lim.Allow("reject|main|cap-global") {
		t.Error("not allowed after the window ended")
	}
	if LimitWindow != time.Minute {
		t.Errorf("LimitWindow = %v, design E65 says one minute", LimitWindow)
	}
}

func TestStartupSummaryShowsAtEveryLevelWithInstance(t *testing.T) {
	l, buf, _ := newLogging(t, slog.LevelError, model.LogConnectionsAll)
	l.Logger("state").Info("filtered out at level error")
	var s Startup
	s.Header.Build = model.BuildInfo{Version: "1.2.3", Commit: "abc"}
	s.Header.Instance, s.Header.Mode, s.Header.Group, s.Header.ConfigHash = "host-1", model.ModeDR, "grp", "ff00"
	s.AdminBind, s.Pprof = "127.0.0.1:9900", true
	s.Listeners = []model.ListenerName{"main", "plain"}
	s.OptIns = []string{"probes.tls.insecure_skip_verify", "probes.semp.allow_plaintext"}
	s.Checks = SelfChecks{FdHard: "100", FdNeed: "7024", PortRange: "32768-60999", Pipe: "hard-limit-set", Somaxconn: "unreadable", MemLimit: "unset", MaxProcs: "4"}
	l.LogStartup(s)
	out := buf.String()
	if strings.Contains(out, "filtered out") {
		t.Errorf("level error let an INFO line through: %s", out)
	}
	if strings.Count(out, "\n") != 1 {
		t.Fatalf("want exactly the summary line: %q", out)
	}
	for _, want := range []string{
		"level=INFO", `msg="solace-proxy starting"`, "component=startup", "version=1.2.3", "commit=abc", "instance=host-1",
		"mode=dr", "group=grp", "config_hash=ff00", "admin_bind=127.0.0.1:9900", "pprof=true", "listeners=main,plain",
		"log_level=ERROR", "log_connections=all",
		"opt_ins=probes.tls.insecure_skip_verify,probes.semp.allow_plaintext",
		"fd_hard=100", "fd_need=7024", "port_range=32768-60999", "pipe=hard-limit-set", "somaxconn=unreadable",
		"gomemlimit_bytes=unset", "gomaxprocs=4",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("summary lacks %q: %s", want, out)
		}
	}
}

func TestStartupSummaryNamesNoOptInAndLeavesOutUnsetChecks(t *testing.T) {
	l, buf, _ := newLogging(t, slog.LevelInfo, model.LogConnectionsOff)
	l.LogStartup(Startup{})
	out := buf.String()
	if !strings.Contains(out, "opt_ins=none") {
		t.Errorf("no opt-in must read opt_ins=none: %s", out)
	}
	for _, key := range []string{"fd_hard", "fd_need", "port_range", "pipe=", "somaxconn", "gomemlimit_bytes", "gomaxprocs"} {
		if strings.Contains(out, key) {
			t.Errorf("an unset check left %q in the line: %s", key, out)
		}
	}
}

func TestStartupSummaryCutsHostileInstance(t *testing.T) {
	l, buf, _ := newLogging(t, slog.LevelInfo, model.LogConnectionsOff)
	var s Startup
	s.Header.Instance = "h\nlevel=ERROR " + strings.Repeat("i", 400)
	l.LogStartup(s)
	out := buf.String()
	if strings.Count(out, "\n") != 1 || strings.Count(out, "i") > model.BrokerTextMax+40 {
		t.Errorf("hostile instance name shaped the line: %q", out)
	}
}

func TestBaseLoggerCarriesNoComponentAndFollowsTheSameLevelAndLimiter(t *testing.T) {
	l, buf, _ := newLogging(t, slog.LevelWarn, model.LogConnectionsOff)
	base := l.Base()
	base.Info("quiet-base")
	if strings.Contains(buf.String(), "quiet-base") {
		t.Fatal("an INFO line passed the warn level through Base")
	}
	base.Warn("loud-base")
	l.Logger("probe").Warn("loud-component")
	var baseLine, compLine string
	for _, line := range strings.Split(buf.String(), "\n") {
		switch {
		case strings.Contains(line, "msg=loud-base"):
			baseLine = line
		case strings.Contains(line, "msg=loud-component"):
			compLine = line
		}
	}
	if baseLine == "" || compLine == "" {
		t.Fatalf("lines missing from the log:\n%s", buf.String())
	}
	if strings.Contains(baseLine, "component=") {
		t.Errorf("a Base line carries a component attribute: %s", baseLine)
	}
	if strings.Count(compLine, "component=probe") != 1 {
		t.Errorf("a Logger line must carry component once: %s", compLine)
	}
	// An Apply moves the level of Base as it moves that of Logger.
	if err := l.Apply(LogConfig{Level: slog.LevelDebug, Connections: model.LogConnectionsOff}); err != nil {
		t.Fatal(err)
	}
	base.Debug("now-visible")
	if !strings.Contains(buf.String(), "msg=now-visible") {
		t.Errorf("Base did not follow the new level:\n%s", buf.String())
	}
	// The limiter is the one of the Logging value, shared by every logger.
	lim := l.Limiter()
	if !lim.Allow("base|key") || lim.Allow("base|key") {
		t.Error("the shared limiter does not rate-limit a repeated key")
	}
}

// A package that adds its own component (admin.New does, as probe, state and
// proxy do) must get the logger without one, or every line carries two.
func TestPackagesThatAddTheirOwnComponentGetOneAttributePerLine(t *testing.T) {
	buf := &syncBuf{}
	clock := testkit.NewFakeClock(time.Time{})
	l, err := NewLogging(buf, clock, LogConfig{Level: slog.LevelDebug, Connections: model.LogConnectionsOff})
	if err != nil {
		t.Fatal(err)
	}
	r := newRig(t, func(d *Deps) { d.Logger = l.Base() })
	_, cancel, done := startServing(t, r)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Serve: %v", err)
		}
	case <-time.After(testkit.Wait):
		t.Fatal("Serve did not return")
	}
	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) < 2 {
		t.Fatalf("want the serving and stopped lines, got %q", buf.String())
	}
	for _, line := range lines {
		if strings.Count(line, "component=") != 1 || !strings.Contains(line, "component=admin") {
			t.Errorf("want exactly one component=admin: %s", line)
		}
	}
}

func TestLogConfigValidateIsWhatApplyChecks(t *testing.T) {
	if err := (LogConfig{Connections: model.LogConnectionsErrors}).Validate(); err != nil {
		t.Errorf("Validate of a known policy = %v", err)
	}
	if err := (LogConfig{Connections: "sometimes"}).Validate(); err == nil || !strings.Contains(err.Error(), "off, errors or all") {
		t.Errorf("Validate of an unknown policy = %v, want the list of policies", err)
	}
}
