package config

import (
	"strconv"
	"strings"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// WarnHold is the figure above which the config warns (E28): how long a
// silent target stays dialled when fall * interval + hold passes it.
const WarnHold = 120 * time.Second

// Figures are the times derived from the values in force (scenarios.md 3.7).
type Figures struct {
	// RoundClose is interval - 1s (R2).
	RoundClose time.Duration
	// ConfirmMin and ConfirmMax bound the time to confirm a node that turns
	// active: rise answered rounds (TM1).
	ConfirmMin, ConfirmMax time.Duration
	// LeaveActive is the time a target that stops answering A leaves ACTIVE,
	// after its last A: fall * interval (TM2).
	LeaveActive time.Duration
	// EndOfHold is the end of the hold and of kept VPN readings, after the
	// last A: fall * interval + hold (TM3, TM11).
	EndOfHold time.Duration
	// ConflictRefusal is the refusal of a conflict after its declaration:
	// hold (TM12).
	ConflictRefusal time.Duration
	// WarmRounds is max(rise, fall); WarmUpMin and WarmUpMax bound the
	// warm-up (TM7).
	WarmRounds           int
	WarmUpMin, WarmUpMax time.Duration
}

// Figures derives the figures from the probe and resolution settings.
func (c *Config) Figures() Figures {
	iv, rise, fall := c.Probes.Interval, time.Duration(c.Probes.Rise), time.Duration(c.Probes.Fall)
	warm := max(rise, fall)
	return Figures{
		RoundClose:      iv - time.Second,
		ConfirmMin:      (rise - 1) * iv,
		ConfirmMax:      rise * iv,
		LeaveActive:     fall * iv,
		EndOfHold:       fall*iv + c.Resolution.Hold,
		ConflictRefusal: c.Resolution.Hold,
		WarmRounds:      int(warm),
		WarmUpMin:       (warm - 1) * iv,
		WarmUpMax:       (warm-1)*iv + iv - time.Second,
	}
}

// Report is the text of check-config for a config that loaded: the requests
// asked of every node per round for the mode, the derived figures, the
// notice for a hold of 0s, the notices of the selectors, the named opt-ins in
// use and the warnings.
func (c *Config) Report() string {
	var b strings.Builder
	line := func(s string) { b.WriteString(s + "\n") }
	f := c.Figures()
	nodes := len(c.Nodes())
	line("config ok: mode " + c.Mode.String() + ", group " + strconv.Quote(c.Group) + ", " +
		count(len(c.Sites), "site") + ", " + count(nodes, "node") + ", " +
		count(len(c.VPNs), "VPN") + ", " + count(len(c.Listeners), "listener"))
	requests := "show redundancy"
	if c.Mode == model.ModeDR {
		requests += "; show message-vpn *"
	}
	line("requests asked of every node per round: " + requests)
	line("round close: " + fmtDur(f.RoundClose) + " after the tick (probes.interval - 1s)")
	line("a node that turns active is confirmed: " + fmtDur(f.ConfirmMin) + " to " + fmtDur(f.ConfirmMax) +
		" after it turns active (probes.rise " + strconv.Itoa(c.Probes.Rise) + " answered rounds)")
	line("a target that stops answering active leaves ACTIVE: " + fmtDur(f.LeaveActive) + " after its last active answer (probes.fall x probes.interval)")
	line("the hold and the kept VPN readings end: " + fmtDur(f.EndOfHold) + " after its last active answer (probes.fall x probes.interval + resolution.hold)")
	line("a conflict is refused: " + fmtDur(f.ConflictRefusal) + " after its declaration (resolution.hold)")
	line("warm-up: " + fmtDur(f.WarmUpMin) + " to " + fmtDur(f.WarmUpMax) + " (" + count(f.WarmRounds, "round") + ", the larger of probes.rise and probes.fall)")
	if c.Resolution.Hold == 0 {
		line("notice: resolution.hold is 0s: a silent target is refused from its verdict on, and a conflict from its declaration")
	}
	for _, n := range c.Notices {
		line("notice: " + n)
	}
	if len(c.OptIns) == 0 {
		line("named opt-ins in use: none")
	}
	for _, o := range c.OptIns {
		line("named opt-in in use: " + o + " (logged as a warning at every load)")
	}
	for _, w := range c.Warnings {
		line("warning: " + w)
	}
	return b.String()
}

func count(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return strconv.Itoa(n) + " " + word + "s"
}

// fmtDur prints a duration as the design writes it: 2s, 10m, 2h.
func fmtDur(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = s[:len(s)-2]
	}
	if strings.HasSuffix(s, "h0m") {
		s = s[:len(s)-2]
	}
	return s
}
