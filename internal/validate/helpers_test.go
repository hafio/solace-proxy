package validate

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// testField is the path every grammar test passes in.
const testField = "t.field"

type hostileCase struct {
	name  string
	value string
}

// hostileValues are the inputs every grammar must refuse. Non-ASCII bytes
// are written as Go escapes.
func hostileValues() []hostileCase {
	return []hostileCase{
		{"newline", "x1\ny2"},
		{"carriage return", "x1\ry2"},
		{"NUL", "x1\x00y2"},
		{"tab", "x1\ty2"},
		{"escape", "x1\x1by2"},
		{"semicolon", "x1;y2"},
		{"pipe", "x1|y2"},
		{"ampersand", "x1&y2"},
		{"dollar", "x1$y2"},
		{"backtick", "x1`y2"},
		{"open paren", "x1(y2"},
		{"close paren", "x1)y2"},
		{"greater than", "x1>y2"},
		{"less than", "x1<y2"},
		{"percent", "x1%y2"},
		{"angle brackets", "<x1y2>"},
		{"double quote", "x1\"y2"},
		{"single quote", "x1'y2"},
		{"backslash", "x1\\y2"},
		{"space", "x1 y2"},
		{"command substitution", "$(x1y2)"},
		{"zero width space", "x1\u200by2"},
		{"RTL override", "x1\u202ey2"},
		{"non-ASCII letter", "x1\u00e9y2"},
		{"invalid UTF-8", "x1\xffy2"},
	}
}

// wantErr asserts that err is a *Error for the field and returns it. It
// also asserts that the whole text is printable ASCII, which holds for
// every error whatever the input was.
func wantErr(t *testing.T, err error, path string) *Error {
	t.Helper()
	if err == nil {
		t.Fatal("value accepted, want an error")
	}
	var ve *Error
	if !errors.As(err, &ve) {
		t.Fatalf("error %T is not *Error: %v", err, err)
	}
	if ve.Path != path {
		t.Errorf("Path = %q, want %q", ve.Path, path)
	}
	if ve.Rule == "" || ve.Hint == "" {
		t.Errorf("error %q lacks a rule or a hint", err)
	}
	if !strings.HasPrefix(err.Error(), "config: "+path+" ") {
		t.Errorf("error %q does not start with the config path format", err)
	}
	for _, r := range err.Error() {
		if r < 0x20 || r > 0x7e {
			t.Errorf("error text holds a non-printable or non-ASCII rune %U: %q", r, err.Error())
			break
		}
	}
	return ve
}

// wantHidden asserts that the unsafe value is not echoed anywhere.
func wantHidden(t *testing.T, ve *Error, value string) {
	t.Helper()
	if ve.Shown() {
		t.Errorf("value was echoed: %q", ve.Error())
	}
	if strings.Contains(ve.Error(), value) {
		t.Errorf("error holds the raw value: %q", ve.Error())
	}
	if !strings.Contains(ve.Error(), notShown) {
		t.Errorf("error %q lacks the withheld marker", ve.Error())
	}
}

// grammar is one validator seen as func(value) error, with a valid prefix
// the hostile text is appended to.
type grammar struct {
	name   string
	prefix string
	check  func(value string) error
}

// errOf keeps only the error of a validator that also returns a value.
func errOf[T any](_ T, err error) error { return err }

func grammars() []grammar {
	return []grammar{
		{"Name", "abc", func(v string) error { return Name(testField, v) }},
		{"SiteName", "abc", func(v string) error { return SiteName(testField, v) }},
		{"Host", "a.example.com", func(v string) error { return Host(testField, v) }},
		{"ServerName", "a.example.com", func(v string) error { return ServerName(testField, v) }},
		{"SNIHost", "a.example.com", func(v string) error { return errOf(SNIHost(testField, v)) }},
		{"FilePath", "/run/secrets/", func(v string) error { return FilePath(testField, v) }},
		{"BindAddr", "0.0.0.0:5555", func(v string) error { return errOf(BindAddr(testField, v)) }},
		{"AllowSource", "10.0.0.0/8", func(v string) error { return errOf(AllowSource(testField, v)) }},
		{"Int", "9", func(v string) error {
			return errOf(Int(testField, v, IntRange{Min: 0, Max: 99999}))
		}},
		{"Port", "9", func(v string) error { return errOf(Port(testField, v)) }},
		{"Duration", "3s", func(v string) error {
			return errOf(Duration(testField, v, DurationRange{Max: 99 * time.Hour}))
		}},
		{"UserTimeout", "3s", func(v string) error {
			_, _, err := UserTimeout(testField, v)
			return err
		}},
		{"Enum", "ha", func(v string) error { return Enum(testField, v, "ha", "dr") }},
		{"Bool", "true", func(v string) error { return Bool(testField, v) }},
		{"Version", "1", func(v string) error { return Version(testField, v) }},
	}
}
