package app

import (
	"context"
	"encoding/hex"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/config"
	"github.com/hafio/solace-proxy/internal/probe"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/secret"
	"github.com/hafio/solace-proxy/internal/testkit"
)

const watchTop = "log:\n  level: debug\nreload:\n  watch_interval: 10s\n"

// watchConfig is baseConfig with the watcher on at 10 s and the DEBUG line of
// the first poll that sees a change, which the tests wait for.
func watchConfig(extra string) string { return withConfig("", "", watchTop+extra) }

const watchPeriod = 10 * time.Second

var errGone = errors.New("gone")

// Design 7 trigger 2: a change that two polls in a row see starts a reload.
// The first poll that sees it only says so (DEBUG); the second starts the
// attempt. A rotated credential file is such a change with the config file
// unchanged, and it is re-read by the reload.
func TestWatcherReloadsAChangedCredentialFileAfterTwoPolls(t *testing.T) {
	l := startReload(t, watchConfig(""))
	hash := l.a.confHash()
	l.r.putFile(passFile, "pass-2")
	l.advance(watchPeriod)
	eventually(t, "the first poll that sees the change", func() bool { return l.debugLines() == 1 })
	if n := l.outcomes(); n != 0 {
		t.Fatalf("%d reloads after one poll, want none", n)
	}
	l.advance(watchPeriod)
	eventually(t, "the reload of the second poll", func() bool { return l.outcomes() == 1 })
	if got := l.r.log.lines(`msg="reload accepted"`, "trigger=watch", "old_hash="+hash, "new_hash="+hash); len(got) != 1 {
		t.Errorf("a credential change leaves the config hash as it was:\n%s", l.r.log.String())
	}
	// Nothing changed since: the next poll is silent.
	l.advance(watchPeriod)
	l.hupWait() // serial after that poll
	if n := l.debugLines(); n != 1 {
		t.Errorf("%d change lines, want the one of the first poll", n)
	}
}

// A file that changes between two polls is not stable: the second poll
// differs from the first and starts nothing; the third, equal to the second,
// does.
func TestWatcherDoesNotReloadAFileThatIsStillChanging(t *testing.T) {
	l := startReload(t, watchConfig(""))
	l.r.putFile(passFile, "pass-2")
	l.advance(watchPeriod)
	eventually(t, "the first change line", func() bool { return l.debugLines() == 1 })
	l.r.putFile(passFile, "pass-3")
	l.advance(watchPeriod)
	eventually(t, "the second change line", func() bool { return l.debugLines() == 2 })
	if n := l.outcomes(); n != 0 {
		t.Fatalf("%d reloads while the file changed between polls", n)
	}
	l.advance(watchPeriod)
	eventually(t, "the reload", func() bool { return l.outcomes() == 1 })
}

// The watcher does not try a rejected file again until it changes, and a
// SIGHUP makes a full attempt whatever the watcher remembers.
func TestWatcherDoesNotRetryARejectedFileButASighupDoes(t *testing.T) {
	var polls *atomic.Int64
	l := startReloadWith(t, watchConfig(""), func(r *rig) { polls = countReads(r, passFile) })
	// A file that parses, so that every poll reads the files it names.
	bad := strings.Replace(watchConfig(""), "group: test-group", "group: other-group", 1)
	l.r.setConfig(bad)
	l.advance(watchPeriod)
	eventually(t, "the change line", func() bool { return l.debugLines() == 1 })
	l.advance(watchPeriod)
	eventually(t, "the rejection", func() bool { return l.outcomes() == 1 })
	for range 2 {
		n := polls.Load()
		l.advance(watchPeriod)
		eventually(t, "a poll of the rejected file", func() bool { return polls.Load() > n })
	}
	l.hupWait() // a full attempt, serial after the two polls that did nothing
	if got := l.r.log.lines(`msg="reload rejected`, "trigger=watch"); len(got) != 1 {
		t.Errorf("the watcher tried the rejected file again:\n%s", l.r.log.String())
	}
	if got := l.r.log.lines(`msg="reload rejected`, "trigger=sighup"); len(got) != 1 {
		t.Errorf("the SIGHUP did not make a full attempt:\n%s", l.r.log.String())
	}
	// The file is fixed: a change again, so two polls reload it.
	l.r.setConfig(watchConfig("limits:\n  max_connections: 901\n"))
	l.advance(watchPeriod)
	// The ticker holds one tick: the first poll must be over before the second.
	eventually(t, "the change line of the fixed file", func() bool { return l.debugLines() == 2 })
	l.advance(watchPeriod)
	eventually(t, "the accepted reload", func() bool { return len(l.r.log.lines(`msg="reload accepted"`, "trigger=watch")) == 1 })
	if got := l.a.tableStore.Load().Settings().Limits.MaxConnections; got != 901 {
		t.Errorf("max_connections = %d, want 901", got)
	}
}

// countReads wraps the file seam of r, which the watcher's digest reads
// through, and counts the reads of path that have returned: one per poll.
func countReads(r *rig, path string) *atomic.Int64 {
	n := new(atomic.Int64)
	file := r.proc.Files.File
	r.proc.Files.File = func(p string) ([]byte, error) {
		b, err := file(p)
		if p == path {
			n.Add(1)
		}
		return b, err
	}
	return n
}

// A file that cannot be read during a poll is not a change and not an attempt:
// one WARN under a constant key, however many polls fail, and the poll counts
// as unequal to the last one, so the next two readable polls are needed.
func TestWatcherUnreadableFileIsNotAChangeAndWarnsOnce(t *testing.T) {
	var polls *atomic.Int64
	l := startReloadWith(t, watchConfig(""), func(r *rig) { polls = countReads(r, passFile) })
	poll := func() {
		n := polls.Load()
		l.advance(watchPeriod)
		eventually(t, "a poll", func() bool { return polls.Load() > n })
	}
	l.r.putFile(passFile, "pass-2")
	poll()
	eventually(t, "the change line", func() bool { return l.debugLines() == 1 })
	l.r.removeFile(passFile)
	poll()
	eventually(t, "the WARN", func() bool {
		return len(l.r.log.lines("level=WARN", "reload watcher: a file cannot be read", "probes.semp.password_file", passFile)) == 1
	})
	poll() // the same window: no second line
	// The same content as before the failed polls: a change again all the
	// same, so it takes two polls.
	l.r.putFile(passFile, "pass-2")
	poll()
	eventually(t, "the change line after the file is back", func() bool { return l.debugLines() == 2 })
	if n := l.outcomes(); n != 0 {
		t.Fatalf("%d reloads after one readable poll, want none", n)
	}
	poll()
	eventually(t, "the reload", func() bool { return l.outcomes() == 1 })
	if n := len(l.r.log.lines("level=WARN", "reload watcher: a file cannot be read")); n != 1 {
		t.Errorf("%d WARN lines for the failed polls, want 1", n)
	}
	if n := len(l.r.log.lines(`msg="reload rejected`)); n != 0 {
		t.Errorf("a poll that could not read a file made a reload attempt:\n%s", l.r.log.String())
	}
}

// A rejected file is forgotten once the watcher has seen another one: the same
// bytes that come back are tried again.
func TestWatcherTriesARejectedFileAgainAfterItWasPutBack(t *testing.T) {
	const bind = "127.0.0.1:55557"
	var busy atomic.Bool
	busy.Store(true)
	var polls *atomic.Int64
	l := startReloadWith(t, watchConfig(""), func(r *rig) {
		polls = countReads(r, passFile)
		r.listen = func(b string) (proxy.Socket, error) {
			if b == bind && busy.Load() {
				return nil, errors.New("address already in use")
			}
			s := testkit.Listen(r.t)
			r.socks[b] = s
			return s, nil
		}
	})
	extra := `  - { name: extra, bind: "127.0.0.1:55557", protocol: tcp, backend_port: 55555 }` + "\n"
	next := listenersCfg(watchConfig(""), smfLine, smf2Line, extra)
	l.r.setConfig(next)
	l.advance(watchPeriod)
	eventually(t, "the change line", func() bool { return l.debugLines() == 1 })
	l.advance(watchPeriod)
	eventually(t, "the rejection", func() bool { return l.outcomes() == 1 })

	l.r.setConfig(watchConfig("")) // put back
	n := polls.Load()
	l.advance(watchPeriod)
	eventually(t, "the poll of the running file", func() bool { return polls.Load() > n })

	busy.Store(false)
	l.r.setConfig(next)
	l.advance(watchPeriod)
	eventually(t, "the change line of the file that came back", func() bool { return l.debugLines() == 2 })
	l.advance(watchPeriod)
	eventually(t, "the accepted reload", func() bool {
		return len(l.r.log.lines(`msg="reload accepted"`, "trigger=watch", "listeners_added="+bind)) == 1
	})
}

// A changed config that names a file which cannot be read is rejected through
// the watcher as through SIGHUP: the error, the counter and /status show it.
func TestWatcherRejectsAChangedConfigThatNamesAnUnreadableFile(t *testing.T) {
	const missing = "/run/secrets/missing"
	var polls *atomic.Int64
	l := startReloadWith(t, watchConfig(""), func(r *rig) {
		secrets := r.proc.Files.Secret
		r.proc.Files.Secret = func(path string) (secret.Secret, error) {
			if _, ok := r.file(path); path == missing && !ok {
				return secret.Secret{}, errGone
			}
			return secrets(path)
		}
		polls = countReads(r, missing)
	})
	poll := func() {
		n := polls.Load()
		l.advance(watchPeriod)
		eventually(t, "a poll", func() bool { return polls.Load() > n })
	}
	next := strings.Replace(watchConfig(""), "password_file: "+passFile, "password_file: "+missing, 1)
	l.r.setConfig(next)
	poll()
	eventually(t, "the change line", func() bool { return l.debugLines() == 1 })
	poll()
	eventually(t, "the rejection", func() bool { return l.outcomes() == 1 })
	if got := l.r.log.lines(`msg="reload rejected`, "trigger=watch", "probes.semp.password_file"); len(got) != 1 {
		t.Errorf("rejection:\n%s", l.r.log.String())
	}
	if s := l.status(); s.Reload.Result != "rejected" || s.Reload.ConfigHash != config.Hash([]byte(next)) {
		t.Errorf("/status = %+v, want rejected with the hash of the new file", s)
	}
	if n := reloadCount(t, l.a, "rejected"); n != 1 {
		t.Errorf("reload_total rejected = %v, want 1", n)
	}
	poll()
	poll()
	l.hupWait() // serial after those polls
	if got := l.r.log.lines(`msg="reload rejected`, "trigger=watch"); len(got) != 1 {
		t.Errorf("the watcher tried the rejected file again:\n%s", l.r.log.String())
	}
	if got := l.r.log.lines("level=WARN", "reload watcher: a file cannot be read", "differs from the one in force", missing); len(got) != 1 {
		t.Errorf("WARN:\n%s", l.r.log.String())
	}
	// The file appears: a change, so two polls reload it.
	l.r.putFile(missing, "pass-9")
	poll()
	eventually(t, "the change line of the file that appeared", func() bool { return l.debugLines() == 2 })
	poll()
	eventually(t, "the accepted reload", func() bool { return len(l.r.log.lines(`msg="reload accepted"`, "trigger=watch")) == 1 })
}

// The digest of the start is taken before the files are read, so a change
// during the start is seen by the watcher.
func TestWatcherSeesAChangeMadeDuringTheStart(t *testing.T) {
	var once sync.Once
	l := startReloadWith(t, watchConfig(""), func(r *rig) {
		r.listen = func(bind string) (proxy.Socket, error) {
			// The first bind comes after the config was read.
			once.Do(func() { r.setConfig(watchConfig("limits:\n  max_connections: 901\n")) })
			s := testkit.Listen(r.t)
			r.socks[bind] = s
			return s, nil
		}
	})
	l.advance(watchPeriod)
	eventually(t, "the change line", func() bool { return l.debugLines() == 1 })
	l.advance(watchPeriod)
	eventually(t, "the reload", func() bool { return len(l.r.log.lines(`msg="reload accepted"`, "trigger=watch")) == 1 })
	if got := l.a.tableStore.Load().Settings().Limits.MaxConnections; got != 901 {
		t.Errorf("max_connections = %d, want 901", got)
	}
}

// Design 8 step 1 disables the triggers: once shutdown has started the watcher
// reads nothing and logs nothing.
func TestWatcherStopsPollingOnceTheShutdownHasStarted(t *testing.T) {
	var polls *atomic.Int64
	cfg := watchConfig("shutdown:\n  pre_stop_delay: 61s\n  drain_timeout: 0s\n  close_spread: 0s\n")
	l := startReloadWith(t, cfg, func(r *rig) { polls = countReads(r, passFile) })
	l.r.putFile(passFile, "pass-2")
	done := stopAsync(l.a)
	l.r.clock.awaitTimer(t, 61*time.Second) // step 2: draining is set
	n := polls.Load()
	for i := 1; i <= 3; i++ {
		l.advance(watchPeriod)
		l.hup()
		eventually(t, "the logged no-op", func() bool {
			return len(l.r.log.lines("reload trigger ignored: shutdown has started", "trigger=sighup")) == i
		})
	}
	if got := polls.Load() - n; got != 0 || l.debugLines() != 0 {
		t.Errorf("%d polls and %d change lines after the start of the shutdown, want none", got, l.debugLines())
	}
	if got := l.r.log.lines("reload trigger ignored", "trigger=watch"); len(got) != 0 {
		t.Errorf("the watcher triggered during the shutdown:\n%s", l.r.log.String())
	}
	l.advance(61 * time.Second)
	if err := await(t, done); err != nil {
		t.Fatalf("stop = %v", err)
	}
}

// The config file itself unreadable during a poll is the same.
func TestWatcherUnreadableConfigFileWarnsAndTriesNothing(t *testing.T) {
	l := startReload(t, watchConfig(""))
	l.a.p.ReadFile = func(string) ([]byte, error) { return nil, errGone }
	l.advance(watchPeriod)
	eventually(t, "the WARN", func() bool {
		return len(l.r.log.lines("level=WARN", "reload watcher: a file cannot be read", "file=\"config file\"")) == 1
	})
	if l.outcomes() != 0 {
		t.Error("a poll that could not read the config file made a reload attempt")
	}
}

// The watcher's digest covers the credential files, so it stays in memory: no
// log line, /status, metric or error holds it or a credential, however many
// polls and rejected reloads there are.
func TestWatcherDigestAndCredentialsNeverLeak(t *testing.T) {
	const secret = "S3cr3t-Pass-Phrase-9x"
	l := startReloadWith(t, watchConfig(""), func(r *rig) { r.putFile(passFile, secret) })
	// A file that parses, so that the digest and the rejected reload read the
	// credential files it names.
	bad := strings.Replace(watchConfig(""), "group: test-group", "group: other-group", 1)
	l.r.setConfig(bad)
	l.advance(watchPeriod)
	eventually(t, "the change line", func() bool { return l.debugLines() == 1 })
	l.advance(watchPeriod)
	eventually(t, "the rejection", func() bool { return l.outcomes() == 1 })
	l.r.removeFile(passFile)
	l.advance(watchPeriod)
	eventually(t, "the WARN of the unreadable file", func() bool {
		return len(l.r.log.lines("reload watcher: a file cannot be read")) == 1
	})
	l.r.putFile(passFile, secret)
	l.hupWait()

	taken, _ := takeDigest(l.a.p, l.a.confHash())
	if !taken.ok {
		t.Fatal("the digest cannot be taken")
	}
	hexDigest := hex.EncodeToString(taken.d[:])
	if hexDigest == config.Hash([]byte(bad)) || hexDigest == l.a.confHash() {
		t.Fatal("the watcher digest equals a config hash")
	}
	everything := l.r.log.String()
	for _, p := range []string{"/status", "/metrics", "/healthz", "/readyz"} {
		_, body := get(t, l.a, p)
		everything += "\n" + body
	}
	for what, needle := range map[string]string{"the credential": secret, "the watcher digest": hexDigest} {
		if strings.Contains(everything, needle) {
			t.Errorf("%s appears in a log line or a response", what)
		}
	}
}

// reload.watch_interval is reloadable: a reload turns the watcher off, on and
// to another period. The absences are checked after a SIGHUP, which the one
// goroutine takes after any poll that was due.
func TestReloadFollowsTheWatchIntervalOfTheNewConfig(t *testing.T) {
	l := startReload(t, watchConfig(""))
	// The ticker is set after the outcome line: the SIGHUP that follows each
	// reload is taken only after that.
	l.reload(withConfig("", "", "log:\n  level: debug\n")) // off
	l.hupWait()
	l.r.putFile(passFile, "pass-2")
	l.advance(watchPeriod)
	l.advance(watchPeriod)
	l.hupWait()
	if n := l.debugLines(); n != 0 {
		t.Errorf("the watcher polled after it was turned off (%d change lines)", n)
	}
	l.reload(withConfig("", "", "log:\n  level: debug\nreload:\n  watch_interval: 5s\n")) // on
	l.hupWait()
	l.r.putFile(passFile, "pass-3")
	l.advance(5 * time.Second)
	eventually(t, "a poll at the new period", func() bool { return l.debugLines() == 1 })
	l.reload(withConfig("", "", "log:\n  level: debug\nreload:\n  watch_interval: 8s\n")) // 5 s to 8 s
	l.hupWait()
	l.r.putFile(passFile, "pass-4")
	l.advance(5 * time.Second)
	l.hupWait()
	if n := l.debugLines(); n != 1 {
		t.Errorf("a poll ran at 5 s with watch_interval 8s (%d change lines, want the 1 of before)", n)
	}
	l.r.putFile(passFile, "pass-5")
	l.advance(3 * time.Second) // 8 s after the reload
	eventually(t, "a poll at 8 s", func() bool { return l.debugLines() == 2 })
}

// holdFirstRead makes the next read of the config file wait: entered is
// closed when a read has begun, and release, which the cleanup calls too, lets
// it go.
func holdFirstRead(t *testing.T, r *rig) (entered <-chan struct{}, release func()) {
	t.Helper()
	in, out := make(chan struct{}), make(chan struct{})
	var first atomic.Bool
	var once sync.Once
	release = func() { once.Do(func() { close(out) }) }
	r.setReadHook(func() {
		if first.CompareAndSwap(false, true) {
			close(in)
			<-out
		}
	})
	t.Cleanup(release)
	return in, release
}

// waitFor fails the test when c is not closed within testkit.Wait.
func waitFor(t *testing.T, c <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-c:
	case <-time.After(testkit.Wait):
		t.Fatalf("%s did not happen within %v", what, testkit.Wait)
	}
}

// Reloads are serialized, and the triggers that arrive while one runs are one
// further attempt, however many there are.
func TestReloadsAreSerializedAndWaitingTriggersAreOneFurtherAttempt(t *testing.T) {
	l := startReload(t, baseConfig)
	entered, release := holdFirstRead(t, l.r)
	l.hup()
	waitFor(t, entered, "the reload")
	for i := 0; i < 3; i++ {
		l.hup()
	}
	release()
	eventually(t, "two outcomes and the waiting signals taken", func() bool { return l.outcomes() == 2 && len(l.r.hup) == 0 })
	// A sentinel with its own config: when it is in force every attempt before
	// it has ended, and the count says how many there were.
	sentinel := withConfig("", "", "limits:\n  max_connections: 902\n")
	l.r.setConfig(sentinel)
	l.hup()
	// The line is the end of a commit; the config is published before it.
	eventually(t, "the sentinel", func() bool {
		return len(l.r.log.lines(`msg="reload accepted"`, "new_hash="+config.Hash([]byte(sentinel)))) == 1
	})
	if n := l.outcomes(); n != 3 {
		t.Errorf("%d reloads in all, want 3: the first, one for the three that waited, the sentinel", n)
	}
}

// Shutdown step 1: a reload in flight is waited for before pre_stop_delay, the
// shutdown then runs on the settings that the reload brought, and every
// trigger after its start is a logged no-op.
func TestShutdownWaitsForAReloadInFlightAndLaterTriggersDoNothing(t *testing.T) {
	l := startReload(t, defaultShutdown)
	entered, release := holdFirstRead(t, l.r)
	l.r.setConfig(shutdownConfig("9s", "41s", "6s"))
	l.hup()
	waitFor(t, entered, "the reload")
	done := stopAsync(l.a)
	eventually(t, "the draining flag", func() bool { return l.a.ready.draining.Load() })
	notDone(t, done, "a reload is in flight")
	if got := l.r.log.lines(`msg="shutdown: not ready"`); len(got) != 0 {
		t.Fatal("the shutdown went on while a reload was in flight")
	}
	release()
	l.r.clock.awaitTimer(t, 9*time.Second) // step 2, on the new pre_stop_delay
	if got := l.r.log.lines(`msg="shutdown: not ready"`, "pre_stop_delay=9s", "drain_timeout=41s"); len(got) != 1 {
		t.Errorf("not-ready line with the new settings:\n%s", l.r.log.String())
	}
	if n := len(l.r.log.lines(`msg="reload accepted"`)); n != 1 {
		t.Fatalf("%d accepted reloads, want the one in flight", n)
	}
	l.hup()
	eventually(t, "the logged no-op", func() bool {
		return len(l.r.log.lines("level=INFO", "reload trigger ignored: shutdown has started", "trigger=sighup")) == 1
	})
	if l.outcomes() != 1 {
		t.Error("a trigger after the start of the shutdown made a reload")
	}
	l.r.clock.Advance(9 * time.Second)
	l.r.clock.awaitTimer(t, 41*time.Second)
	if err := await(t, done); err != nil {
		t.Fatalf("stop = %v", err)
	}
}

// A reload that does not end within stopBound is abandoned: the shutdown goes
// on, the run fails, and what the reload does afterwards changes nothing.
func TestShutdownAbandonsAReloadThatDoesNotEnd(t *testing.T) {
	l := startReload(t, defaultShutdown)
	l.r.stopFails = true
	entered, release := holdFirstRead(t, l.r)
	extra := `  - { name: extra, bind: "127.0.0.1:55557", protocol: tcp, backend_port: 55555 }` + "\n"
	l.r.setConfig(listenersCfg(defaultShutdown, smfLine, smf2Line, extra))
	l.hup()
	waitFor(t, entered, "the reload")
	done := stopAsync(l.a)
	l.r.clock.awaitTimer(t, stopBound)
	l.r.clock.Advance(stopBound)
	l.r.clock.awaitTimer(t, testPreStop) // the sequence goes on
	release()
	eventually(t, "the abandoned reload", func() bool {
		return len(l.r.log.lines("level=WARN", "reload abandoned")) == 1
	})
	socketClosed(t, l.r.sock("127.0.0.1:55557")) // bound, then released
	if n := len(l.a.activeLoops()); n != 2 || l.outcomes() != 0 {
		t.Errorf("%d accept loops and %d outcomes after an abandoned reload, want 2 and 0", n, l.outcomes())
	}
	l.r.clock.Advance(testPreStop)
	if err := await(t, done); err == nil || !strings.Contains(err.Error(), "the reload in flight did not end within 10s") {
		t.Fatalf("stop = %v, want the error that names the reload", err)
	}
}

// A commit that has begun is not abandoned; the one step of it that can last,
// the hand-over to a round runner that is stuck, is left behind.
func TestShutdownLeavesAStuckHandOverToTheProbeRoundsBehind(t *testing.T) {
	l := startReload(t, defaultShutdown)
	l.r.stopFails = true
	held, unblock := make(chan struct{}), make(chan struct{})
	t.Cleanup(func() { close(unblock) })
	apply := l.a.applyProbes
	l.a.applyProbes = func(p *probe.Prepared) error {
		close(held)
		<-unblock
		return apply(p)
	}
	l.hup()
	waitFor(t, held, "the commit")
	done := stopAsync(l.a)
	l.r.clock.awaitTimer(t, stopBound) // the hand-over's own
	l.r.clock.awaitTimer(t, stopBound) // quiesce
	l.r.clock.Advance(stopBound)
	l.r.clock.awaitTimer(t, testPreStop)
	if got := l.r.log.lines("level=WARN", "the probe rounds have not taken the new probe set"); len(got) != 1 {
		t.Errorf("WARN:\n%s", l.r.log.String())
	}
	if n := len(l.r.log.lines(`msg="reload accepted"`)); n != 1 {
		t.Errorf("%d accepted reloads, want the one that had begun its commit", n)
	}
	l.r.clock.Advance(testPreStop)
	if err := await(t, done); err == nil || !strings.Contains(err.Error(), "the reload in flight did not end within 10s") {
		t.Fatalf("stop = %v", err)
	}
}

// A hand-over that lasts longer than stopBound is one ERROR and the wait goes
// on. Everything of the commit that cannot block is done by then; the outcome
// is counted when the round runner comes back.
func TestReloadWithAStuckHandOverSaysSoAndFinishesLater(t *testing.T) {
	l := startReload(t, baseConfig)
	held, unblock := make(chan struct{}), make(chan struct{})
	var once sync.Once
	free := func() { once.Do(func() { close(unblock) }) }
	t.Cleanup(free)
	apply := l.a.applyProbes
	l.a.applyProbes = func(p *probe.Prepared) error {
		close(held)
		<-unblock
		return apply(p)
	}
	const loadGauge = "solace_proxy_config_last_reload_success_timestamp_seconds"
	l.advance(100 * time.Second) // the reload is not at the time of the start
	before, ok := scrape(t, l.a, loadGauge)
	if !ok {
		t.Fatalf("%s is not exported", loadGauge)
	}
	l.r.setConfig(listenersCfg(withConfig("", "", "log:\n  level: debug\n"), smfLine))
	l.hup()
	waitFor(t, held, "the commit")
	l.r.clock.awaitTimer(t, stopBound) // the removed accept loop
	l.r.clock.awaitTimer(t, stopBound) // the hand-over
	l.r.clock.Advance(stopBound)
	eventually(t, "the ERROR", func() bool {
		return len(l.r.log.lines("level=ERROR", "the probe rounds have not taken the new probe set", "restart the process")) == 1
	})
	if !l.a.logging.Logger("x").Enabled(context.Background(), slog.LevelDebug) {
		t.Error("log.level waits for the round runner")
	}
	if n := len(l.a.beats.Heartbeats()); n != 3 {
		t.Errorf("%d heartbeats, want the runner, the watchdog and the one loop that is left", n)
	}
	if n := l.outcomes(); n != 0 {
		t.Errorf("%d outcomes while the probe set is not taken", n)
	}
	if v, _ := scrape(t, l.a, loadGauge); v != before {
		t.Errorf("last reload success moved from %v to %v while the probe set is not taken", before, v)
	}
	free()
	eventually(t, "the outcome", func() bool { return len(l.r.log.lines(`msg="reload accepted"`)) == 1 })
	if v, _ := scrape(t, l.a, loadGauge); v != float64(l.r.clock.Now().Unix()) || v == before {
		t.Errorf("last reload success = %v after the reload, want %v", v, l.r.clock.Now().Unix())
	}
	if n := reloadCount(t, l.a, "ok"); n != 1 {
		t.Errorf("reload_total ok = %v, want 1", n)
	}
}

// heldReload is an instance on cfg whose smf listener has a heldSocket, so
// that its accept loop does not end when a reload removes it, and the function
// that releases it.
func heldReload(t *testing.T, cfg string) (*reloadLive, func()) {
	t.Helper()
	entered, release := make(chan struct{}), make(chan struct{})
	var first, once sync.Once
	free := func() { once.Do(func() { close(release) }) }
	l := startReloadWith(t, cfg, func(r *rig) {
		r.listen = func(bind string) (proxy.Socket, error) {
			s := testkit.Listen(r.t)
			r.socks[bind] = s
			if bind == "127.0.0.1:55555" {
				return heldSocket{TCPListener: s, entered: entered, once: &first, release: release}, nil
			}
			return s, nil
		}
	})
	t.Cleanup(free) // before the stop of the rig, which joins the loop
	waitFor(t, entered, "the accept loop")
	return l, free
}

// The wait for a removed accept loop is bounded: the reload says which binds
// were removed and is accepted.
func TestReloadGoesOnWhenARemovedAcceptLoopDoesNotEnd(t *testing.T) {
	l, _ := heldReload(t, baseConfig)
	l.r.setConfig(listenersCfg(baseConfig, smf2Line))
	l.hup()
	l.r.clock.awaitTimer(t, stopBound)
	l.r.clock.Advance(stopBound)
	eventually(t, "the accepted reload", func() bool { return len(l.r.log.lines(`msg="reload accepted"`)) == 1 })
	if got := l.r.log.lines("level=WARN", "did not end in time; the reload goes on", "removed_binds=127.0.0.1:55555"); len(got) != 1 {
		t.Errorf("WARN:\n%s", l.r.log.String())
	}
}

// A shutdown while a commit waits for such a loop does not wait for ever.
func TestShutdownGoesOnWhenAReloadWaitsForAnAcceptLoopThatDoesNotEnd(t *testing.T) {
	l, _ := heldReload(t, defaultShutdown)
	l.r.stopFails = true
	l.r.setConfig(listenersCfg(defaultShutdown, smf2Line))
	l.hup()
	l.r.clock.awaitTimer(t, stopBound) // the removed accept loop
	done := stopAsync(l.a)
	l.r.clock.awaitTimer(t, stopBound) // quiesce
	l.r.clock.Advance(stopBound)
	l.r.clock.awaitTimer(t, testPreStop)
	l.r.clock.Advance(testPreStop)
	l.r.clock.awaitTimer(t, stopBound) // step 3
	l.r.clock.Advance(stopBound)
	l.r.clock.awaitTimer(t, stopBound) // the reload triggers, which end
	l.r.clock.awaitTimer(t, stopBound) // the teardown of the accept loops
	l.r.clock.Advance(stopBound)
	if err := await(t, done); err == nil || !strings.Contains(err.Error(), "the end of the accept loops did not end within 10s") {
		t.Fatalf("stop = %v, want the error that names the accept loops", err)
	}
}

// A commit that only takes long ends within quiesce, which then reports
// nothing: it has seen the commit and waits for it.
func TestQuiesceWaitsForACommitThatHasBegun(t *testing.T) {
	r := newRig(t, baseConfig)
	a := r.up()
	rl := newReloader(a)
	rl.mu.Lock() // the attempt in flight
	if !rl.claim() {
		t.Fatal("claim refused with no shutdown")
	}
	errc := make(chan error, 1)
	go func() { errc <- rl.quiesce() }()
	r.clock.awaitTimer(t, stopBound)
	r.clock.Advance(stopBound)
	waitFor(t, rl.giveUp, "quiesce seeing the commit")
	notDone(t, errc, "the commit had not ended")
	rl.mu.Unlock()
	if err := await(t, errc); err != nil {
		t.Fatalf("quiesce = %v, want nil", err)
	}
}

// The claim of the attempt and the bound of quiesce race: exactly one wins, so
// an attempt that won is no error and one that lost is.
func TestQuiesceAndClaimExactlyOneWins(t *testing.T) {
	r := newRig(t, baseConfig)
	a := r.up()
	for i := 0; i < 50; i++ {
		rl := newReloader(a)
		rl.mu.Lock()
		errc := make(chan error, 1)
		go func() { errc <- rl.quiesce() }()
		r.clock.awaitTimer(t, stopBound)
		won, advanced := make(chan bool, 1), make(chan struct{})
		go func() {
			w := rl.claim()
			won <- w
			rl.mu.Unlock()
		}()
		go func() {
			r.clock.Advance(stopBound)
			close(advanced)
		}()
		err := await(t, errc)
		w := <-won
		<-advanced
		if w != (err == nil) {
			t.Fatalf("round %d: claim = %v, quiesce = %v, want exactly one winner", i, w, err)
		}
	}
}

// A poll that is stuck reading a file does not hold up the sequence, and the
// reload triggers that do not end are an error of the stop.
func TestShutdownAStuckWatcherPollIsAnError(t *testing.T) {
	l := startReload(t, watchConfig(""))
	l.r.stopFails = true
	entered, release := holdFirstRead(t, l.r)
	l.advance(watchPeriod)
	waitFor(t, entered, "the poll")
	done := stopAsync(l.a)
	l.r.clock.awaitTimer(t, stopBound) // step 3
	l.r.clock.awaitTimer(t, stopBound) // the reload triggers
	l.r.clock.Advance(stopBound)
	if err := await(t, done); err == nil || !strings.Contains(err.Error(), "the reload triggers did not end within 10s") {
		t.Fatalf("stop = %v", err)
	}
	release()
}

// A read of a credential file that does not return keeps the round runner, and
// the stop gives it up at its bound.
func TestShutdownAStuckCredentialReadInTheProbeRoundsIsAnError(t *testing.T) {
	semp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(semp.Close)
	_, port, err := net.SplitHostPort(semp.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	cfg := withConfig("    scheme: http\n    allow_plaintext: true\n    port: "+port+"\n", "", "")
	cfg = strings.Replace(cfg, "a1.example.test", "127.0.0.1", 1)
	cfg = strings.Replace(cfg, "a2.example.test", "127.0.0.2", 1)
	var hold, first atomic.Bool
	held, unblock := make(chan struct{}), make(chan struct{})
	t.Cleanup(func() { close(unblock) })
	l := startReloadWith(t, cfg, func(r *rig) {
		r.secretFail = func(int64) error {
			if hold.Load() && first.CompareAndSwap(false, true) {
				close(held)
				<-unblock
			}
			return nil
		}
	})
	l.r.stopFails = true
	eventually(t, "the auth backoff", func() bool {
		return len(l.r.log.lines("semp credentials rejected")) > 0
	})
	hold.Store(true)
	l.advance(3 * time.Second) // the next tick reads the files again
	waitFor(t, held, "the read on the round runner")
	done := stopAsync(l.a)
	// Step 3, the reload triggers, the accept loops and the admin endpoint end;
	// the probe rounds do not.
	for i := 0; i < 5; i++ {
		l.r.clock.awaitTimer(t, stopBound)
	}
	l.r.clock.Advance(stopBound)
	if err := await(t, done); err == nil || !strings.Contains(err.Error(), "the probe rounds did not end within 10s") {
		t.Fatalf("stop = %v", err)
	}
}

// design 7 step 3: a connection takes the route tables and their settings in
// one load, so it never sees the tables of one config with the limits of the
// other. The readers run on real goroutines under -race while reloads alternate
// two configs that differ in both.
func TestRouteTablesAndTheirSettingsSwapAsOneUnderRace(t *testing.T) {
	cfgA := withConfig("", "", "limits:\n  max_connections: 1000\n")
	cfgB := listenersCfg(withConfig("", "", "limits:\n  max_connections: 2000\n"), smfLine)
	l := startReload(t, cfgA)
	stop := make(chan struct{})
	var wg sync.WaitGroup
	var torn, seen atomic.Int64
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				ts := l.a.tableStore.Load()
				n, max := len(ts.Tables()), ts.Settings().Limits.MaxConnections
				seen.Add(1)
				if !(n == 2 && max == 1000) && !(n == 1 && max == 2000) {
					torn.Add(1)
				}
			}
		}()
	}
	for i := 0; i < 20; i++ {
		if i%2 == 0 {
			l.reload(cfgB)
		} else {
			l.reload(cfgA)
		}
	}
	close(stop)
	wg.Wait()
	if torn.Load() != 0 {
		t.Errorf("%d of %d loads saw tables and settings of two configs", torn.Load(), seen.Load())
	}
	if n := reloadCount(t, l.a, "ok"); n != 20 {
		t.Errorf("reload_total ok = %v, want 20", n)
	}
}
