// Package validate is the central validation gate. Everything an operator
// writes that later reaches a shell, a CLI call, an interpreter, a file
// path, a log line or a metric label goes through one of its functions.
// The gate rejects and never repairs: a value is accepted exactly as
// written or refused with an *Error.
//
// The package imports no other package of this module (design section 11).
package validate

import (
	"strconv"
	"strings"
)

const (
	// maxEcho is the longest value an error will repeat back.
	maxEcho = 64
	// maxFieldLen caps the field path printed in an error.
	maxFieldLen = 128
	// notShown stands where the value would be when it is not safe to echo.
	notShown = "(value not shown)"
)

// Error is the typed validation error. Its text follows design section 3:
//
//	config: <path> <quoted value>: <rule>; <hint>
//
// Value is the display form, already quoted and plain ASCII, or empty when
// the value was withheld because it is not safe to echo. Rule and Hint are
// fixed text or text derived from the grammar (limits, canonical forms),
// never a copy of the offending value. Code that builds an Error by hand
// for a cross-field rule uses NewError so the same echo policy applies.
type Error struct {
	// Path is the config field path, for example "listeners[1].bind".
	Path string
	// Value is the quoted display form of the value, or "" when withheld.
	Value string
	// Rule says what is wrong, for example "below 2".
	Rule string
	// Hint says what to do next, for example "set 2 or more".
	Hint string
}

// Error returns the design's one-line format.
func (e *Error) Error() string {
	var b strings.Builder
	b.WriteString("config: ")
	b.WriteString(e.Path)
	b.WriteByte(' ')
	if e.Value == "" {
		b.WriteString(notShown)
	} else {
		b.WriteString(e.Value)
	}
	b.WriteString(": ")
	b.WriteString(e.Rule)
	if e.Hint != "" {
		b.WriteString("; ")
		b.WriteString(e.Hint)
	}
	return b.String()
}

// Shown reports whether the error repeats the offending value.
func (e *Error) Shown() bool { return e.Value != "" }

// NewError builds an Error. The value is echoed, quoted, only when it is
// safe: at most 64 bytes of letters, digits and . _ - : / * [ ]. Anything
// else (a space, a shell metacharacter, a control or non-ASCII character,
// a percent sign, an angle bracket, a long value) is withheld. The field
// path is reduced to the same safe alphabet.
func NewError(field, value, rule, hint string) *Error {
	return &Error{Path: cleanField(field), Value: echoSafe(value), Rule: rule, Hint: hint}
}

// newNameError is NewError for a value that is a name by grammar (a VPN
// name): it is echoed whenever it is at most 64 bytes, quoted with
// strconv.QuoteToASCII so a space, a control character or a non-ASCII
// character prints visible and escaped (design section 3).
func newNameError(field, value, rule, hint string) *Error {
	return &Error{Path: cleanField(field), Value: echoName(value), Rule: rule, Hint: hint}
}

func echoSafe(v string) string {
	if len(v) > maxEcho {
		return ""
	}
	for i := 0; i < len(v); i++ {
		if !safeByte(v[i]) {
			return ""
		}
	}
	return strconv.Quote(v)
}

func echoName(v string) string {
	if len(v) > maxEcho {
		return ""
	}
	return strconv.QuoteToASCII(v)
}

func safeByte(c byte) bool {
	switch {
	case isLower(c), isUpper(c), isDigit(c):
		return true
	}
	return strings.IndexByte("._-:/*[]", c) >= 0
}

func isLower(c byte) bool { return c >= 'a' && c <= 'z' }
func isUpper(c byte) bool { return c >= 'A' && c <= 'Z' }
func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// cleanField reduces a field path to letters, digits and . _ - [ ], and
// cuts it at 128 bytes, so a map key taken from the file cannot smuggle
// text into an error.
func cleanField(field string) string {
	s := strings.Map(func(r rune) rune {
		if r < 0x80 {
			c := byte(r)
			if isLower(c) || isUpper(c) || isDigit(c) || strings.IndexByte("._-[]", c) >= 0 {
				return r
			}
		}
		return '?'
	}, field)
	if len(s) > maxFieldLen {
		s = s[:maxFieldLen] + "..."
	}
	return s
}

// Key maps a field path to its registry key by emptying every bracket
// pair: "listeners[1].sni.routes[0].host" becomes
// "listeners[].sni.routes[].host", and a map entry such as
// "listeners[0].backend_port_overrides[b1]" becomes
// "listeners[].backend_port_overrides[]".
func Key(field string) string {
	var b strings.Builder
	for i := 0; i < len(field); i++ {
		c := field[i]
		if c == '[' {
			if j := strings.IndexByte(field[i:], ']'); j >= 0 {
				b.WriteString("[]")
				i += j
				continue
			}
		}
		b.WriteByte(c)
	}
	return b.String()
}
