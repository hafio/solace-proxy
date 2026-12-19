package model

import (
	"slices"
	"testing"
)

// stringEnum is the shape of every enumeration of enums.go, reasons.go,
// states.go and settings.go.
type stringEnum interface {
	~string
	String() string
}

// checkEnum asserts that all lists exactly the wanted texts, in order, that
// the texts are unique and that String returns each text unchanged. The want
// lists below are copied from the design, character for character, because
// these strings become log fields, /status values and metric label values.
func checkEnum[T stringEnum](t *testing.T, all []T, want []string) {
	t.Helper()
	got := make([]string, len(all))
	for i, v := range all {
		got[i] = v.String()
	}
	if !slices.Equal(got, want) {
		t.Fatalf("members = %q, want %q", got, want)
	}
	seen := map[string]bool{}
	for _, s := range got {
		if s == "" || seen[s] {
			t.Fatalf("member %q is empty or listed twice in %q", s, got)
		}
		seen[s] = true
	}
}

func TestEnumTexts(t *testing.T) {
	t.Run("mode", func(t *testing.T) {
		checkEnum(t, AllModes(), []string{"ha", "dr"})
	})
	t.Run("sample", func(t *testing.T) {
		checkEnum(t, AllSamples(), []string{"A", "N", "U", "X"})
	})
	t.Run("verdict", func(t *testing.T) {
		checkEnum(t, AllVerdicts(), []string{"UNKNOWN", "ACTIVE", "NOT_ACTIVE", "EXCLUDED"})
	})
	t.Run("probe kind", func(t *testing.T) {
		checkEnum(t, AllProbeKinds(), []string{"redundancy", "message-vpn"})
	})
	t.Run("probe result", func(t *testing.T) {
		checkEnum(t, AllProbeResults(), []string{
			"ok", "pending", "backoff",
			"timeout", "connect", "tls", "auth", "redirect", "http", "execute", "parse",
		})
	})
	t.Run("failure classes", func(t *testing.T) {
		checkEnum(t, FailureClasses(), []string{
			"timeout", "connect", "tls", "auth", "redirect", "http", "execute", "parse",
		})
	})
	t.Run("node role", func(t *testing.T) {
		checkEnum(t, AllNodeRoles(), []string{"Primary", "Backup", "other"})
	})
	t.Run("activity", func(t *testing.T) {
		checkEnum(t, AllActivities(), []string{
			"Local Active", "Mate Active", "Local Inactive", "Subscriptions Pending", "Shutdown",
		})
	})
	t.Run("vpn value", func(t *testing.T) {
		checkEnum(t, AllVPNValues(), []string{"Up", "Standby", "not-up", "none"})
	})
	t.Run("reading kind", func(t *testing.T) {
		checkEnum(t, AllReadingKinds(), []string{"text", "absent", "malformed"})
	})
	t.Run("site result kind", func(t *testing.T) {
		checkEnum(t, AllSiteResultKinds(), []string{"Resolved", "Held", "Unresolved"})
	})
	t.Run("outcome kind", func(t *testing.T) {
		checkEnum(t, AllOutcomeKinds(), []string{"Dial", "Refuse"})
	})
	t.Run("cross check", func(t *testing.T) {
		checkEnum(t, AllCrossChecks(), []string{
			"same-role", "active-vpn-not-up", "inactive-vpn-up", "site-two-nodes-up",
		})
	})
	t.Run("source mode", func(t *testing.T) {
		checkEnum(t, AllSourceModes(), []string{"proxy", "client"})
	})
	t.Run("topology", func(t *testing.T) {
		checkEnum(t, AllTopologies(), []string{"active-passive", "multi-active"})
	})
	t.Run("connection result", func(t *testing.T) {
		checkEnum(t, AllConnectionResults(), []string{"relayed", "rejected"})
	})
	t.Run("sni peek result", func(t *testing.T) {
		checkEnum(t, AllSNIPeekResults(), []string{"matched", "no-sni", "unknown-sni", "not-tls", "timeout"})
	})
	t.Run("byte direction", func(t *testing.T) {
		checkEnum(t, AllByteDirections(), []string{"to-upstream", "to-client"})
	})
	t.Run("reload result", func(t *testing.T) {
		checkEnum(t, AllReloadResults(), []string{"ok", "rejected"})
		if ReloadOK != "ok" || ReloadRejected != "rejected" {
			t.Errorf("ReloadOK = %q, ReloadRejected = %q", ReloadOK, ReloadRejected)
		}
	})
	t.Run("local status", func(t *testing.T) {
		checkEnum(t, AllLocalStatuses(), []string{"Up", "Standby", "Down", "Disabled", "Unconfigured"})
	})
	t.Run("selector", func(t *testing.T) {
		checkEnum(t, []Selector{SelectorActive, SelectorStandby}, []string{"active", "standby"})
	})
}

func TestVerdictLabel(t *testing.T) {
	want := map[Verdict]string{
		VerdictUnknown:   "unknown",
		VerdictActive:    "active",
		VerdictNotActive: "not-active",
		VerdictExcluded:  "excluded",
	}
	for _, v := range AllVerdicts() {
		if got := v.Label(); got != want[v] {
			t.Errorf("%s.Label() = %q, want %q", v, got, want[v])
		}
	}
}

func TestVPNValueLabel(t *testing.T) {
	want := map[VPNValue]string{
		ValueUp:      "up",
		ValueStandby: "standby",
		ValueNotUp:   "not-up",
		ValueNone:    "none",
	}
	for _, v := range AllVPNValues() {
		if got := v.Label(); got != want[v] {
			t.Errorf("%s.Label() = %q, want %q", v, got, want[v])
		}
	}
}

func TestProbeResultIsFailure(t *testing.T) {
	notFailures := map[ProbeResult]bool{ResultOK: true, ResultPending: true, ResultBackoff: true}
	for _, r := range AllProbeResults() {
		if got, want := r.IsFailure(), !notFailures[r]; got != want {
			t.Errorf("%s.IsFailure() = %v, want %v", r, got, want)
		}
	}
	if ProbeResult("bogus").IsFailure() {
		t.Error("a word that is no class must not be a failure")
	}
}

func TestRoleFromText(t *testing.T) {
	tests := []struct {
		in   string
		want NodeRole
	}{
		{"Primary", RolePrimary},
		{"Backup", RoleBackup},
		{"Monitor", RoleOther},
		{"Undefined", RoleOther},
		{"primary", RoleOther}, // case-sensitive (design 4.1 step 5)
		{" Primary", RoleOther},
		{"", RoleOther},
	}
	for _, tt := range tests {
		if got := RoleFromText(tt.in); got != tt.want {
			t.Errorf("RoleFromText(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestActivityKnown(t *testing.T) {
	for _, a := range AllActivities() {
		if !a.Known() {
			t.Errorf("%q must be known", a)
		}
	}
	for _, s := range []string{"local active", "Standby", "", "Local Active "} {
		if Activity(s).Known() {
			t.Errorf("%q must not be known", s)
		}
	}
}

func TestSlot(t *testing.T) {
	want := []string{"active/active", "active/standby", "standby/active", "standby/standby"}
	all := AllSlots()
	if len(all) != SlotCount {
		t.Fatalf("AllSlots() has %d slots, SlotCount is %d", len(all), SlotCount)
	}
	for i, s := range all {
		if int(s) != i {
			t.Errorf("slot %v has index %d, want %d", s, int(s), i)
		}
		if got := s.String(); got != want[i] {
			t.Errorf("Slot(%d).String() = %q, want %q", i, got, want[i])
		}
	}
	if got := Slot(9).String(); got != "invalid" {
		t.Errorf("Slot(9).String() = %q, want invalid", got)
	}
	var zero Slot
	if zero != SlotActiveActive {
		t.Error("the zero Slot must be the default slot, active/active")
	}
}

func TestTarget(t *testing.T) {
	tests := []struct {
		name      string
		target    Target
		wantSlot  Slot
		wantOK    bool
		wantNamed bool
	}{
		{"default", DefaultTarget(), SlotActiveActive, true, false},
		{"active/standby", Target{Site: "active", Node: SelectorStandby}, SlotActiveStandby, true, false},
		{"standby/active", Target{Site: "standby", Node: SelectorActive}, SlotStandbyActive, true, false},
		{"standby/standby", Target{Site: "standby", Node: SelectorStandby}, SlotStandbyStandby, true, false},
		{"named site active", Target{Site: "site-a", Node: SelectorActive}, 0, false, true},
		{"named site standby", Target{Site: "site-b", Node: SelectorStandby}, 0, false, true},
		{"bad node word", Target{Site: "active", Node: "primary"}, 0, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slot, ok := tt.target.Slot()
			if slot != tt.wantSlot || ok != tt.wantOK {
				t.Errorf("Slot() = %v, %v; want %v, %v", slot, ok, tt.wantSlot, tt.wantOK)
			}
			if got := tt.target.NamesSite(); got != tt.wantNamed {
				t.Errorf("NamesSite() = %v, want %v", got, tt.wantNamed)
			}
		})
	}
	if got := DefaultTarget(); got != (Target{Site: "active", Node: "active"}) {
		t.Errorf("DefaultTarget() = %+v, want {active active}", got)
	}
}
