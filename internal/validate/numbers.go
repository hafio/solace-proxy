package validate

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// IntRange bounds a whole number. Max equal to math.MaxInt64 means "no
// upper limit". BelowWhy, when set, is put in parentheses after "below N"
// to say why the floor exists (design section 3 gives one for rise).
type IntRange struct {
	Min, Max int64
	BelowWhy string
}

func (r IntRange) bounded() bool { return r.Max != math.MaxInt64 }

func (r IntRange) hint() string {
	if r.bounded() {
		return "write a whole number from " + strconv.FormatInt(r.Min, 10) + " to " + strconv.FormatInt(r.Max, 10)
	}
	return "write a whole number, " + strconv.FormatInt(r.Min, 10) + " or more"
}

// Int validates a whole decimal number (digits with an optional leading
// minus, no leading zero, no -0) within r and returns it.
func Int(field, value string, r IntRange) (int64, error) {
	n, e := intValue(field, value, r)
	if e != nil {
		return 0, e
	}
	return n, nil
}

// intValue is Int with the concrete error type, for callers that re-issue
// the error on a larger value.
func intValue(field, value string, r IntRange) (int64, *Error) {
	if value == "" {
		return 0, NewError(field, value, "empty", r.hint())
	}
	digits := strings.TrimPrefix(value, "-")
	if !allDigits(digits) {
		return 0, NewError(field, value, "not a whole decimal number", r.hint())
	}
	if value == "-0" || (len(digits) > 1 && digits[0] == '0') {
		return 0, NewError(field, value, "not in canonical form (a leading zero, or -0)", "write it without leading zeros, for example 10 or 0")
	}
	n, err := strconv.ParseInt(value, 10, 64)
	overflow := err != nil
	if overflow {
		// The text is digits with an optional sign, so the only possible
		// error is a range error: clamp to the matching end.
		if value[0] == '-' {
			n = math.MinInt64
		} else {
			n = math.MaxInt64
		}
	}
	if n < r.Min {
		rule := "below " + strconv.FormatInt(r.Min, 10)
		if r.BelowWhy != "" {
			rule += " (" + r.BelowWhy + ")"
		}
		return 0, NewError(field, value, rule, "set "+strconv.FormatInt(r.Min, 10)+" or more")
	}
	if r.bounded() && n > r.Max {
		return 0, NewError(field, value, "above "+strconv.FormatInt(r.Max, 10), "set "+strconv.FormatInt(r.Max, 10)+" or less")
	}
	if overflow {
		return 0, NewError(field, value, "too large to hold", "set a smaller number")
	}
	return n, nil
}

// Port validates a TCP port, 1..65535.
func Port(field, value string) (int, error) {
	n, e := portValue(field, value)
	if e != nil {
		return 0, e
	}
	return n, nil
}

func portValue(field, value string) (int, *Error) {
	n, e := intValue(field, value, IntRange{Min: 1, Max: 65535})
	return int(n), e
}

// DurationRange bounds a duration. A duration of 0 is inside the range when
// Min is 0 or AllowZero is set (the "0 or 1s..10m" keys). Also names one
// extra word the key accepts (user_timeout: auto), used only in hints.
// BelowWhy is as in IntRange.
type DurationRange struct {
	Min, Max  time.Duration
	AllowZero bool
	Also      string
	BelowWhy  string
}

func (r DurationRange) minHint() string {
	var b strings.Builder
	b.WriteString("set ")
	if r.Also != "" {
		b.WriteString(r.Also)
		b.WriteString(", ")
	}
	if r.AllowZero && r.Min > 0 {
		b.WriteString("0, or ")
	}
	b.WriteString(fmtDuration(r.Min))
	b.WriteString(" or more")
	return b.String()
}

func (r DurationRange) formatHint() string {
	h := "write a number with a unit, such as 3s or 2m"
	if r.Also != "" {
		h += ", or " + r.Also
	}
	return h
}

// Duration validates a Go-style duration text (digits, a decimal point and
// the units h, m, s, ms, us, ns; an optional leading minus so a negative
// value gets a range error) within r and returns it.
func Duration(field, value string, r DurationRange) (time.Duration, error) {
	if value == "" {
		return 0, NewError(field, value, "empty", r.formatHint())
	}
	body := strings.TrimPrefix(value, "-")
	if body == "" {
		return 0, NewError(field, value, "not a duration", r.formatHint())
	}
	for i := 0; i < len(body); i++ {
		if strings.IndexByte("0123456789.hmsun", body[i]) < 0 {
			return 0, NewError(field, value, "not a duration", r.formatHint())
		}
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		return 0, NewError(field, value, "not a duration", r.formatHint())
	}
	if d == 0 && r.AllowZero {
		return 0, nil
	}
	if d < r.Min {
		rule := "below " + fmtDuration(r.Min)
		if r.BelowWhy != "" {
			rule += " (" + r.BelowWhy + ")"
		}
		return 0, NewError(field, value, rule, r.minHint())
	}
	if d > r.Max {
		return 0, NewError(field, value, "above "+fmtDuration(r.Max), "set "+fmtDuration(r.Max)+" or less")
	}
	return d, nil
}

// UserTimeout validates keepalive.user_timeout: the word auto, 0 (off) or a
// duration of 1s..1h. auto is true for the word, with a zero duration.
func UserTimeout(field, value string) (d time.Duration, auto bool, err error) {
	if value == "auto" {
		return 0, true, nil
	}
	d, err = Duration(field, value, DurationRange{Min: time.Second, Max: time.Hour, AllowZero: true, Also: "auto"})
	return d, false, err
}

// fmtDuration prints a duration the way the design writes it: 3s, 10m, 2h.
func fmtDuration(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = s[:len(s)-2]
	}
	if strings.HasSuffix(s, "h0m") {
		s = s[:len(s)-2]
	}
	return s
}

// Bool validates the words true and false.
func Bool(field, value string) error {
	return Enum(field, value, "true", "false")
}

// Enum validates a fixed word list: the value must equal one of words.
func Enum(field, value string, words ...string) error {
	for _, w := range words {
		if value == w {
			return nil
		}
	}
	return NewError(field, value, "not one of: "+strings.Join(words, ", "), "use one of those words, written exactly so")
}

// Version validates the config version: only 1 exists.
func Version(field, value string) error {
	if value != "1" {
		return NewError(field, value, "unsupported config version", "set version to 1")
	}
	return nil
}
