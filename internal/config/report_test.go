package config

import (
	"strings"
	"testing"
	"time"
)

func TestFiguresAtDefaults(t *testing.T) {
	f := mustParse(t, baseDR).Figures()
	want := Figures{RoundClose: 2 * time.Second, ConfirmMin: 3 * time.Second, ConfirmMax: 6 * time.Second, LeaveActive: 6 * time.Second, EndOfHold: 21 * time.Second, ConflictRefusal: 15 * time.Second, WarmRounds: 2, WarmUpMin: 3 * time.Second, WarmUpMax: 5 * time.Second}
	if f != want {
		t.Fatalf("figures = %+v, want %+v", f, want)
	}
}

func TestFiguresFollowTheValuesInForce(t *testing.T) {
	doc := withProbes(t, baseHA, "interval: 5s", "rise: 3", "fall: 4")
	doc = mut(t, doc, "listeners:\n", "resolution:\n  hold: 30s\nlisteners:\n")
	f := mustParse(t, doc).Figures()
	want := Figures{RoundClose: 4 * time.Second, ConfirmMin: 10 * time.Second, ConfirmMax: 15 * time.Second, LeaveActive: 20 * time.Second, EndOfHold: 50 * time.Second, ConflictRefusal: 30 * time.Second, WarmRounds: 4, WarmUpMin: 15 * time.Second, WarmUpMax: 19 * time.Second}
	if f != want {
		t.Fatalf("figures = %+v, want %+v", f, want)
	}
}

func TestReportForHAAtDefaults(t *testing.T) {
	got := mustParse(t, baseHA).Report()
	want := `config ok: mode ha, group "emea-prod", 1 site, 2 nodes, 0 VPNs, 1 listener
requests asked of every node per round: show redundancy
round close: 2s after the tick (probes.interval - 1s)
a node that turns active is confirmed: 3s to 6s after it turns active (probes.rise 2 answered rounds)
a target that stops answering active leaves ACTIVE: 6s after its last active answer (probes.fall x probes.interval)
the hold and the kept VPN readings end: 21s after its last active answer (probes.fall x probes.interval + resolution.hold)
a conflict is refused: 15s after its declaration (resolution.hold)
warm-up: 3s to 5s (2 rounds, the larger of probes.rise and probes.fall)
named opt-ins in use: none
`
	if got != want {
		t.Fatalf("report:\n%s\nwant:\n%s", got, want)
	}
}

func TestReportForDRAsksForTheVPNList(t *testing.T) {
	got := mustParse(t, baseDR).Report()
	for _, want := range []string{
		"mode dr, group \"emea-prod\", 2 sites, 4 nodes, 3 VPNs, 2 listeners",
		"requests asked of every node per round: show redundancy; show message-vpn *\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("report lacks %q:\n%s", want, got)
		}
	}
}

func TestReportAtChangedValues(t *testing.T) {
	doc := withProbes(t, baseHA, "interval: 5s", "rise: 3", "fall: 4")
	doc = mut(t, doc, "listeners:\n", "resolution:\n  hold: 30s\nlisteners:\n")
	got := mustParse(t, doc).Report()
	for _, want := range []string{
		"round close: 4s after the tick",
		"confirmed: 10s to 15s after it turns active (probes.rise 3 answered rounds)",
		"leaves ACTIVE: 20s after its last active answer",
		"readings end: 50s after its last active answer",
		"a conflict is refused: 30s after its declaration",
		"warm-up: 15s to 19s (4 rounds",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("report lacks %q:\n%s", want, got)
		}
	}
}

func TestReportNoticeForAHoldOfZero(t *testing.T) {
	zero := mut(t, baseHA, "listeners:\n", "resolution:\n  hold: 0s\nlisteners:\n")
	got := mustParse(t, zero).Report()
	if !strings.Contains(got, "notice: resolution.hold is 0s: a silent target is refused from its verdict on, and a conflict from its declaration\n") {
		t.Fatalf("no notice:\n%s", got)
	}
	if strings.Contains(mustParse(t, baseHA).Report(), "notice:") {
		t.Fatal("a notice at the default hold")
	}
}

func TestReportListsOptInsAndWarnings(t *testing.T) {
	doc := withProbes(t, withSemp(t, baseHA, "scheme: http", "allow_plaintext: true"), "tls:", "  insecure_skip_verify: true")
	doc = mut(t, doc, "listeners:\n", "resolution:\n  hold: 10m\nlisteners:\n")
	got := mustParse(t, doc).Report()
	for _, want := range []string{
		"named opt-in in use: probes.tls.insecure_skip_verify (logged as a warning at every load)\n",
		"named opt-in in use: probes.semp.allow_plaintext (logged as a warning at every load)\n",
		"warning: probes.fall x probes.interval + resolution.hold is 10m6s, above 2m0s",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("report lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "opt-ins in use: none") {
		t.Fatal("opt-ins reported as none")
	}
}

func TestFormatting(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{2 * time.Second, "2s"},
		{2 * time.Minute, "2m"},
		{time.Hour, "1h"},
		{90 * time.Minute, "1h30m"},
		{606 * time.Second, "10m6s"},
		{1500 * time.Millisecond, "1.5s"},
	}
	for _, c := range cases {
		if got := fmtDur(c.d); got != c.want {
			t.Errorf("fmtDur(%v) = %q, want %q", c.d, got, c.want)
		}
	}
	if count(1, "node") != "1 node" || count(0, "node") != "0 nodes" || count(2, "site") != "2 sites" {
		t.Fatal("count")
	}
}
