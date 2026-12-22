package probe

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
)

// tickRound advances the clock to the next tick and returns the round, after
// the runner and the node are in step: the round closes early when the
// request has ended, or at once when there is no attempt.
func (e *env) tickRound(d time.Duration) model.RoundResult {
	e.t.Helper()
	beats := e.runner.count()
	e.clock.Advance(d)
	e.waitBeat(beats + 1)
	return e.sink.next(e.t)
}

// TestR6AuthBackoffSchedule: rejected credentials give one ERROR naming both
// paths and no content, the files re-read, the next attempt at the next
// tick, then waits of 6, 12, 24, 48 and 60 s; the cap is reached 93 s after
// the first rejection; a round without an attempt is `backoff` with no WARN.
func TestR6AuthBackoffSchedule(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Auth.Password = "the-right-one" })
	e.start(model.ModeHA, nil, spec)
	r := e.sink.next(t) // t = 0: the first rejection
	if r.Nodes[0].P1.Result != model.ResultAuth {
		t.Fatalf("%+v", r.Nodes[0].P1)
	}
	if lines := e.logs.lines("level=ERROR", "semp credentials rejected"); len(lines) != 1 ||
		!contains(lines[0], e.userF) || !contains(lines[0], e.passF) {
		t.Fatalf("ERROR lines %q", lines)
	}
	e.assertNoSecrets(r)
	if v, ok := e.rec.Gauge(model.GaugeProbeAuthBackoff, "a", "a1"); !ok || v != 1 {
		t.Errorf("gauge %v %v", v, ok)
	}
	// attempts at t = 3, 9, 21, 45, 93, 153; rounds in between have no attempt
	attempts := map[int]bool{3: true, 9: true, 21: true, 45: true, 93: true, 153: true}
	for sec := 3; sec <= 153; sec += 3 {
		e.settle(3)
		r = e.tickRound(3 * time.Second)
		got := r.Nodes[0].P1.Result
		if attempts[sec] {
			if got != model.ResultAuth {
				t.Fatalf("t=%d: %v, want an attempt", sec, got)
			}
			if r.Nodes[0].BackoffUntil.IsZero() {
				t.Errorf("t=%d: no backoff deadline in the round result", sec)
			}
		} else if got != model.ResultBackoff {
			t.Fatalf("t=%d: %v, want backoff", sec, got)
		}
	}
	if c := node.Counts().Redundancy; c != 6+1 {
		t.Errorf("requests %d, want 7 (t=0 and the six attempts)", c)
	}
	// no WARN for the rounds without an attempt, and one ERROR in all
	if n := len(e.logs.lines("level=ERROR")); n != 1 {
		t.Errorf("%d ERROR lines, want 1", n)
	}
	if n := len(e.logs.lines("class=backoff")); n != 0 {
		t.Errorf("a WARN for a round without an attempt: %d", n)
	}
	// the wait after the 93 s attempt is the 60 s cap: the next attempt is at 153 (done above), not later
	e.noViolations()
}

func contains(s, sub string) bool { return len(sub) > 0 && indexOf(s, sub) >= 0 }

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// TestR6BackoffEnds: a changed credential file ends the backoff at once (the
// files are hashed at each tick), a success ends it, and a reload ends it
// whether or not a file changed.
func TestR6BackoffEnds(t *testing.T) {
	run := func(t *testing.T, end func(e *env, node *fakebroker.Node, spec model.NodeSpec)) {
		e := newEnv(t)
		node, spec := e.startNode("a", "a1")
		node.Update(func(s *fakebroker.Script) { s.Auth.Password = "the-right-one" })
		e.start(model.ModeHA, nil, spec)
		if r := e.sink.next(t); r.Nodes[0].P1.Result != model.ResultAuth {
			t.Fatal("no rejection")
		}
		e.settle(3)
		if r := e.tickRound(3 * time.Second); r.Nodes[0].P1.Result != model.ResultAuth { // the attempt at t=3
			t.Fatalf("t=3 %+v", r.Nodes[0].P1)
		}
		e.settle(3)
		if r := e.tickRound(3 * time.Second); r.Nodes[0].P1.Result != model.ResultBackoff { // t=6: waiting for 9
			t.Fatalf("t=6 %+v", r.Nodes[0].P1)
		}
		end(e, node, spec)
		if n := len(e.logs.lines("semp auth backoff ended")); n != 1 {
			t.Errorf("%d end lines", n)
		}
		if v, _ := e.rec.Gauge(model.GaugeProbeAuthBackoff, "a", "a1"); v != 0 {
			t.Errorf("gauge %v", v)
		}
	}
	t.Run("changed file", func(t *testing.T) {
		run(t, func(e *env, node *fakebroker.Node, _ model.NodeSpec) {
			node.Update(func(s *fakebroker.Script) { s.Auth.Password = "new-password" })
			e.writeCreds(fakebroker.DefaultUsername, "new-password")
			e.settle(3)
			r := e.tickRound(3 * time.Second) // t=9 would be the attempt anyway; the hash ends it at the tick
			if r.Nodes[0].P1.Result != model.ResultOK {
				t.Errorf("%+v", r.Nodes[0].P1)
			}
		})
	})
	t.Run("reload", func(t *testing.T) {
		run(t, func(e *env, node *fakebroker.Node, spec model.NodeSpec) {
			node.Update(func(s *fakebroker.Script) { s.Auth.Password = fakebroker.DefaultPassword })
			e.settle(3)
			if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()}); err != nil {
				t.Fatal(err)
			}
			// The reload itself ends the backoff, before any tick: the attempt
			// at t=9 would be made, and succeed, without it.
			if n := len(e.logs.lines("semp auth backoff ended", "node=a1", "the configuration was reloaded")); n != 1 {
				t.Errorf("%d lines say that the reload ended the backoff, want 1", n)
			}
			if v, ok := e.rec.Gauge(model.GaugeProbeAuthBackoff, "a", "a1"); !ok || v != 0 {
				t.Errorf("backoff gauge after the reload %v %v, want 0", v, ok)
			}
			r := e.tickRound(3 * time.Second)
			if r.Nodes[0].P1.Result != model.ResultOK {
				t.Errorf("%+v", r.Nodes[0].P1)
			}
		})
	})
	t.Run("success", func(t *testing.T) {
		run(t, func(e *env, node *fakebroker.Node, spec model.NodeSpec) {
			// the broker accepts again; the attempt at t=9 succeeds
			node.Update(func(s *fakebroker.Script) { s.Auth.Password = fakebroker.DefaultPassword })
			e.settle(3)
			r := e.tickRound(3 * time.Second)
			if r.Nodes[0].P1.Result != model.ResultOK {
				t.Errorf("%+v", r.Nodes[0].P1)
			}
		})
	})
}

// TestR6ReloadSendsTheRotatedCredential: the broker's password and the file
// are changed and the configuration is reloaded, all between two ticks. The
// next request carries the new password: it is accepted, and no request was
// rejected on the way.
func TestR6ReloadSendsTheRotatedCredential(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	e.start(model.ModeHA, nil, spec)
	if r := e.sink.next(t); r.Nodes[0].P1.Result != model.ResultOK {
		t.Fatalf("before the rotation: %+v", r.Nodes[0].P1)
	}
	e.settle(3)
	node.Update(func(s *fakebroker.Script) { s.Auth.Password = "rotated-password" })
	e.writeCreds(fakebroker.DefaultUsername, "rotated-password")
	if err := e.p.Reload(Settings{Mode: model.ModeHA, Nodes: []model.NodeSpec{spec}, Probes: e.probes()}); err != nil {
		t.Fatal(err)
	}
	if r := e.tickRound(3 * time.Second); r.Nodes[0].P1.Result != model.ResultOK {
		t.Errorf("after the rotation: %+v", r.Nodes[0].P1)
	}
	if lines := e.logs.lines("semp credentials rejected"); len(lines) != 0 {
		t.Errorf("a request was rejected: %q", lines)
	}
}

// TestR6EitherKindBacksOffBoth: a rejection on either request kind backs off
// both kinds of that node, and the two rejections of one tick count once.
func TestR6EitherKindBacksOffBoth(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	node.Update(func(s *fakebroker.Script) { s.Auth.Password = "the-right-one" })
	e.start(model.ModeDR, []string{"v"}, spec)
	r := e.sink.next(t)
	if r.Nodes[0].P1.Result != model.ResultAuth || r.Nodes[0].P2a.Result != model.ResultAuth {
		t.Fatalf("%+v", r.Nodes[0])
	}
	e.settle(3)
	r = e.tickRound(3 * time.Second) // the next attempt, at t=3: both kinds again
	if r.Nodes[0].P1.Result != model.ResultAuth || r.Nodes[0].P2a.Result != model.ResultAuth {
		t.Fatalf("t=3 %+v", r.Nodes[0])
	}
	e.settle(3)
	r = e.tickRound(3 * time.Second) // t=6: a wait of 6 s since t=3 (not 12): both without attempt
	if r.Nodes[0].P1.Result != model.ResultBackoff || r.Nodes[0].P2a.Result != model.ResultBackoff {
		t.Fatalf("t=6 %+v", r.Nodes[0])
	}
	e.settle(3)
	e.tickRound(3 * time.Second) // t=9
	if c := node.Counts(); c.Redundancy != 3 || c.MessageVPN != 3 {
		t.Errorf("counts %+v: want attempts at t=0, 3 and 9 for both kinds", c)
	}
}

func TestCredStoreErrors(t *testing.T) {
	e := newEnv(t)
	if err := os.Remove(e.passF); err != nil {
		t.Fatal(err)
	}
	// The secret error quotes the path with %+q, which doubles the backslashes
	// of a Windows path, so the test looks for the quoted form.
	if _, err := newCredStore(e.p.d.LoadSecret, e.userF, e.passF); err == nil || !contains(err.Error(), "password_file") || !contains(err.Error(), fmt.Sprintf("%+q", e.passF)) {
		t.Errorf("error %v", err)
	}
	if _, err := newCredStore(e.p.d.LoadSecret, e.userF+".none", e.passF); err == nil || !contains(err.Error(), "username_file") {
		t.Errorf("error %v", err)
	}
}
