package validate

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestInt(t *testing.T) {
	rise := IntRange{Min: 2, Max: 10, BelowWhy: "a node must be confirmed"}
	good := []struct {
		value string
		want  int64
	}{{"2", 2}, {"10", 10}, {"5", 5}}
	for _, tc := range good {
		got, err := Int(testField, tc.value, rise)
		if err != nil || got != tc.want {
			t.Errorf("Int(%q) = %d, %v, want %d", tc.value, got, err, tc.want)
		}
	}
	const (
		canonical     = "not in canonical form (a leading zero, or -0)"
		canonicalHint = "write it without leading zeros, for example 10 or 0"
	)
	bad := []struct{ value, rule, hint string }{
		{"1", "below 2 (a node must be confirmed)", "set 2 or more"},
		{"0", "below 2 (a node must be confirmed)", "set 2 or more"},
		{"-3", "below 2 (a node must be confirmed)", "set 2 or more"},
		{"11", "above 10", "set 10 or less"},
		{"99999999999999999999", "above 10", "set 10 or less"},
		{"-99999999999999999999", "below 2 (a node must be confirmed)", "set 2 or more"},
		{"", "empty", "write a whole number from 2 to 10"},
		{"-", "not a whole decimal number", "write a whole number from 2 to 10"},
		{"abc", "not a whole decimal number", "write a whole number from 2 to 10"},
		{"1.5", "not a whole decimal number", "write a whole number from 2 to 10"},
		{"+3", "not a whole decimal number", "write a whole number from 2 to 10"},
		{"0x5", "not a whole decimal number", "write a whole number from 2 to 10"},
		{"1e1", "not a whole decimal number", "write a whole number from 2 to 10"},
		{" 3", "not a whole decimal number", "write a whole number from 2 to 10"},
		{"3 ", "not a whole decimal number", "write a whole number from 2 to 10"},
		{"--3", "not a whole decimal number", "write a whole number from 2 to 10"},
		{"\u0663", "not a whole decimal number", "write a whole number from 2 to 10"},
		{"007", canonical, canonicalHint},
		{"00", canonical, canonicalHint},
		{"-0", canonical, canonicalHint},
		{"-07", canonical, canonicalHint},
		{"010", canonical, canonicalHint},
	}
	for _, tc := range bad {
		t.Run(strconv.Quote(tc.value), func(t *testing.T) {
			got, err := Int(testField, tc.value, rise)
			ve := wantErr(t, err, testField)
			if got != 0 {
				t.Errorf("a refused value returned %d", got)
			}
			if ve.Rule != tc.rule || ve.Hint != tc.hint {
				t.Errorf("Rule = %q, Hint = %q, want %q and %q", ve.Rule, ve.Hint, tc.rule, tc.hint)
			}
		})
	}
}

func TestIntUnbounded(t *testing.T) {
	r := IntRange{Min: 0, Max: math.MaxInt64}
	for value, want := range map[string]int64{"0": 0, "10": 10, "5000000000": 5000000000, "9223372036854775807": math.MaxInt64} {
		got, err := Int(testField, value, r)
		if err != nil || got != want {
			t.Errorf("Int(%q) = %d, %v, want %d", value, got, err, want)
		}
	}
	tests := []struct{ value, rule, hint string }{
		{"-1", "below 0", "set 0 or more"},
		{"9223372036854775808", "too large to hold", "set a smaller number"},
		{"99999999999999999999", "too large to hold", "set a smaller number"},
		{"x", "not a whole decimal number", "write a whole number, 0 or more"},
	}
	for _, tc := range tests {
		ve := wantErr(t, errOf(Int(testField, tc.value, r)), testField)
		if ve.Rule != tc.rule || ve.Hint != tc.hint {
			t.Errorf("Int(%q): Rule = %q, Hint = %q, want %q and %q", tc.value, ve.Rule, ve.Hint, tc.rule, tc.hint)
		}
	}
}

func TestPort(t *testing.T) {
	for value, want := range map[string]int{"1": 1, "1943": 1943, "65535": 65535} {
		got, err := Port(testField, value)
		if err != nil || got != want {
			t.Errorf("Port(%q) = %d, %v, want %d", value, got, err, want)
		}
	}
	for _, value := range []string{"0", "65536", "-1", "", "http", "80;ls", "08080", "-0"} {
		got, err := Port(testField, value)
		_ = wantErr(t, err, testField)
		if got != 0 {
			t.Errorf("Port(%q) returned %d with an error", value, got)
		}
	}
}

func TestDuration(t *testing.T) {
	interval := DurationRange{Min: 2 * time.Second, Max: time.Minute, BelowWhy: "a round closes at its tick + interval - 1s"}
	good := []struct {
		value string
		want  time.Duration
	}{
		{"2s", 2 * time.Second}, {"60s", time.Minute}, {"1m", time.Minute}, {"2000ms", 2 * time.Second},
		{"2.5s", 2500 * time.Millisecond}, {"0m30s", 30 * time.Second},
	}
	for _, tc := range good {
		got, err := Duration(testField, tc.value, interval)
		if err != nil || got != tc.want {
			t.Errorf("Duration(%q) = %v, %v, want %v", tc.value, got, err, tc.want)
		}
	}
	bad := []struct{ value, rule, hint string }{
		{"1s", "below 2s (a round closes at its tick + interval - 1s)", "set 2s or more"},
		{"0s", "below 2s (a round closes at its tick + interval - 1s)", "set 2s or more"},
		{"0", "below 2s (a round closes at its tick + interval - 1s)", "set 2s or more"},
		{"-1s", "below 2s (a round closes at its tick + interval - 1s)", "set 2s or more"},
		{"61s", "above 1m", "set 1m or less"},
		{"1h30m", "above 1m", "set 1m or less"},
		{"", "empty", "write a number with a unit, such as 3s or 2m"},
		{"-", "not a duration", "write a number with a unit, such as 3s or 2m"},
		{"--1s", "not a duration", "write a number with a unit, such as 3s or 2m"},
		{"3", "not a duration", "write a number with a unit, such as 3s or 2m"},
		{"abc", "not a duration", "write a number with a unit, such as 3s or 2m"},
		{"1S", "not a duration", "write a number with a unit, such as 3s or 2m"},
		{"+1s", "not a duration", "write a number with a unit, such as 3s or 2m"},
		{"1 s", "not a duration", "write a number with a unit, such as 3s or 2m"},
		{"1\u00b5s", "not a duration", "write a number with a unit, such as 3s or 2m"},
		{"1..5s", "not a duration", "write a number with a unit, such as 3s or 2m"},
		{"9999999999999h", "not a duration", "write a number with a unit, such as 3s or 2m"},
	}
	for _, tc := range bad {
		t.Run(strconv.Quote(tc.value), func(t *testing.T) {
			got, err := Duration(testField, tc.value, interval)
			ve := wantErr(t, err, testField)
			if got != 0 {
				t.Errorf("a refused value returned %v", got)
			}
			if ve.Rule != tc.rule || ve.Hint != tc.hint {
				t.Errorf("Rule = %q, Hint = %q, want %q and %q", ve.Rule, ve.Hint, tc.rule, tc.hint)
			}
		})
	}
}

func TestDurationZeroForms(t *testing.T) {
	watch := DurationRange{Min: time.Second, Max: 10 * time.Minute, AllowZero: true}
	for _, v := range []string{"0", "0s", "0ms", "-0s", "1s", "10m"} {
		if _, err := Duration(testField, v, watch); err != nil {
			t.Errorf("Duration(%q) with AllowZero = %v, want nil", v, err)
		}
	}
	ve := wantErr(t, errOf(Duration(testField, "500ms", watch)), testField)
	if ve.Rule != "below 1s" || ve.Hint != "set 0, or 1s or more" {
		t.Errorf("Rule = %q, Hint = %q", ve.Rule, ve.Hint)
	}
	ve = wantErr(t, errOf(Duration(testField, "11m", watch)), testField)
	if ve.Rule != "above 10m" || ve.Hint != "set 10m or less" {
		t.Errorf("Rule = %q, Hint = %q", ve.Rule, ve.Hint)
	}

	hold := DurationRange{Min: 0, Max: 10 * time.Minute}
	for _, v := range []string{"0", "0s", "15s", "10m"} {
		if _, err := Duration(testField, v, hold); err != nil {
			t.Errorf("Duration(%q) with Min 0 = %v, want nil", v, err)
		}
	}
	ve = wantErr(t, errOf(Duration(testField, "-1s", hold)), testField)
	if ve.Rule != "below 0s" || ve.Hint != "set 0s or more" {
		t.Errorf("Rule = %q, Hint = %q", ve.Rule, ve.Hint)
	}
}

func TestUserTimeout(t *testing.T) {
	good := []struct {
		value string
		d     time.Duration
		auto  bool
	}{{"auto", 0, true}, {"0", 0, false}, {"0s", 0, false}, {"10s", 10 * time.Second, false}, {"1s", time.Second, false}, {"1h", time.Hour, false}}
	for _, tc := range good {
		d, auto, err := UserTimeout(testField, tc.value)
		if err != nil || d != tc.d || auto != tc.auto {
			t.Errorf("UserTimeout(%q) = %v, %v, %v, want %v, %v, nil", tc.value, d, auto, err, tc.d, tc.auto)
		}
	}
	bad := []struct{ value, rule, hint string }{
		{"500ms", "below 1s", "set auto, 0, or 1s or more"},
		{"2h", "above 1h", "set 1h or less"},
		{"AUTO", "not a duration", "write a number with a unit, such as 3s or 2m, or auto"},
		{"", "empty", "write a number with a unit, such as 3s or 2m, or auto"},
		{"on", "not a duration", "write a number with a unit, such as 3s or 2m, or auto"},
	}
	for _, tc := range bad {
		_, auto, err := UserTimeout(testField, tc.value)
		ve := wantErr(t, err, testField)
		if auto || ve.Rule != tc.rule || ve.Hint != tc.hint {
			t.Errorf("UserTimeout(%q): auto %v, Rule %q, Hint %q, want %q and %q", tc.value, auto, ve.Rule, ve.Hint, tc.rule, tc.hint)
		}
	}
}

func TestFmtDuration(t *testing.T) {
	tests := []struct {
		in   time.Duration
		want string
	}{
		{0, "0s"}, {3 * time.Second, "3s"}, {10 * time.Minute, "10m"}, {2 * time.Hour, "2h"},
		{90 * time.Second, "1m30s"}, {90 * time.Minute, "1h30m"}, {time.Hour + 5*time.Second, "1h0m5s"},
		{1500 * time.Millisecond, "1.5s"},
	}
	for _, tc := range tests {
		if got := fmtDuration(tc.in); got != tc.want {
			t.Errorf("fmtDuration(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestEnumBoolVersion(t *testing.T) {
	if err := Enum(testField, "dr", "ha", "dr"); err != nil {
		t.Errorf("Enum(dr) = %v", err)
	}
	for _, v := range []string{"", "HA", "ha ", "mixed", "x1;y2"} {
		ve := wantErr(t, Enum(testField, v, "ha", "dr"), testField)
		if ve.Rule != "not one of: ha, dr" {
			t.Errorf("Enum(%q) Rule = %q", v, ve.Rule)
		}
	}
	for _, v := range []string{"true", "false"} {
		if err := Bool(testField, v); err != nil {
			t.Errorf("Bool(%q) = %v", v, err)
		}
	}
	for _, v := range []string{"", "True", "yes", "1", "no", "false "} {
		ve := wantErr(t, Bool(testField, v), testField)
		if !strings.Contains(ve.Rule, "true, false") {
			t.Errorf("Bool(%q) Rule = %q", v, ve.Rule)
		}
	}
	if err := Version(testField, "1"); err != nil {
		t.Errorf("Version(1) = %v", err)
	}
	for _, v := range []string{"", "0", "2", "01", "1 ", "1.0", "x1;y2"} {
		ve := wantErr(t, Version(testField, v), testField)
		if ve.Hint != "set version to 1" {
			t.Errorf("Version(%q) Hint = %q", v, ve.Hint)
		}
	}
}
