package model

import (
	"testing"
	"time"
)

// t0 is the fixed instant that the tests of this package build times from.
func t0() time.Time { return time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC) }

func TestRouteOutcomeConstructors(t *testing.T) {
	node := NodeID{Site: "site-a", Name: "a1"}
	d := DialOutcome(node, t0().Add(time.Minute), ReasonHAConflict)
	if !d.IsDial() || d.Kind != OutcomeDial || d.Node != node || !d.Deadline.Equal(t0().Add(time.Minute)) || d.Cause != ReasonHAConflict {
		t.Errorf("DialOutcome = %+v", d)
	}
	r := RefuseOutcome(ReasonVPNNotUp)
	if r.IsDial() || r.Kind != OutcomeRefuse || r.Reason != ReasonVPNNotUp {
		t.Errorf("RefuseOutcome = %+v", r)
	}
	if got := d.WithDetail("why").Detail; got != "why" || d.Detail != "" {
		t.Errorf("WithDetail must return a copy; got %q, original %q", got, d.Detail)
	}
	if !d.WithHold().OnHold || d.OnHold {
		t.Error("WithHold must return a marked copy")
	}
}

func TestRouteOutcomeDeadlineCause(t *testing.T) {
	if got := (RouteOutcome{}).DeadlineCause(); got != ReasonSignalLost {
		t.Errorf("empty cause = %q, want signal-lost", got)
	}
	o := DialOutcome(NodeID{}, t0(), ReasonDRConflict)
	if got := o.DeadlineCause(); got != ReasonDRConflict {
		t.Errorf("cause = %q, want dr-conflict", got)
	}
}

// R24 and E42: past a deadline a Dial is a Refuse with the deadline's cause,
// from the deadline itself.
func TestRouteOutcomeAt(t *testing.T) {
	node := NodeID{Site: "site-a", Name: "a1"}
	deadline := t0().Add(15 * time.Second)
	tests := []struct {
		name string
		o    RouteOutcome
		now  time.Time
		want RouteOutcome
	}{
		{
			name: "before the deadline",
			o:    DialOutcome(node, deadline, ReasonSignalLost),
			now:  deadline.Add(-time.Nanosecond),
			want: DialOutcome(node, deadline, ReasonSignalLost),
		},
		{
			name: "at the deadline",
			o:    DialOutcome(node, deadline, ReasonSignalLost),
			now:  deadline,
			want: RefuseOutcome(ReasonSignalLost),
		},
		{
			name: "past a conflict hold keeps its cause",
			o:    DialOutcome(node, deadline, ReasonDRConflict).WithDetail("held"),
			now:  deadline.Add(time.Second),
			want: RefuseOutcome(ReasonDRConflict).WithDetail("held"),
		},
		{
			name: "past a deadline with no cause",
			o:    DialOutcome(node, deadline, ""),
			now:  deadline.Add(time.Second),
			want: RefuseOutcome(ReasonSignalLost),
		},
		{
			name: "no deadline",
			o:    DialOutcome(node, time.Time{}, ""),
			now:  deadline.Add(24 * time.Hour),
			want: DialOutcome(node, time.Time{}, ""),
		},
		{
			name: "a refusal is unchanged",
			o:    RefuseOutcome(ReasonNoneActive),
			now:  deadline.Add(time.Hour),
			want: RefuseOutcome(ReasonNoneActive),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.o.At(tt.now); got != tt.want {
				t.Errorf("At() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestRouteOutcomeState(t *testing.T) {
	node := NodeID{Site: "s", Name: "n"}
	tests := []struct {
		name string
		o    RouteOutcome
		want RouteState
	}{
		{"dial", DialOutcome(node, time.Time{}, ""), RouteStateDial},
		{"dial on a hold", DialOutcome(node, t0(), ReasonSignalLost).WithHold(), RouteStateHeld},
		{"refusal", RefuseOutcome(ReasonStandbyUnavailable), RouteState("standby-unavailable")},
		{"starting", RefuseOutcome(ReasonStarting), RouteState("starting")},
		// No invalid label value can come out (design 9 fixes the list).
		{"zero outcome", RouteOutcome{}, RouteState("signal-lost")},
		{"reason outside the list", RefuseOutcome("made-up"), RouteState("signal-lost")},
		{"reject-only reason", RefuseOutcome("cap-global"), RouteState("signal-lost")},
		{"refusal without a reason", RouteOutcome{Kind: OutcomeRefuse}, RouteState("signal-lost")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.o.State(); got != tt.want {
				t.Errorf("State() = %q, want %q", got, tt.want)
			}
		})
	}
}
