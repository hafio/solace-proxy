package validate

import (
	"errors"
	"strings"
	"testing"
)

func TestErrorFormat(t *testing.T) {
	tests := []struct {
		name string
		err  *Error
		want string
	}{
		{"design range example",
			NewError("probes.rise", "1", "below 2 (a node must be confirmed)", "set 2 or more"),
			`config: probes.rise "1": below 2 (a node must be confirmed); set 2 or more`},
		{"withheld value",
			NewError("listeners[0].name", "a;b", "contains a bad character", "rename it"),
			`config: listeners[0].name (value not shown): contains a bad character; rename it`},
		{"no hint",
			NewError("mode", "x", "not one of: ha, dr", ""),
			`config: mode "x": not one of: ha, dr`},
		{"hand-built cross-field value",
			&Error{Path: "listeners[1].allow_sources", Value: "[]", Rule: "required on a transparent listener", Hint: "list the client networks"},
			`config: listeners[1].allow_sources []: required on a transparent listener; list the client networks`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.err.Error(); got != tc.want {
				t.Errorf("Error() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestErrorShown(t *testing.T) {
	if !NewError("a", "x", "r", "h").Shown() {
		t.Error("a safe value is not shown")
	}
	if NewError("a", "x y", "r", "h").Shown() {
		t.Error("an unsafe value is shown")
	}
}

func TestErrorIsTyped(t *testing.T) {
	var err error = NewError("a", "x", "r", "h")
	wrapped := errors.Join(errors.New("other"), err)
	var ve *Error
	if !errors.As(wrapped, &ve) || ve.Path != "a" {
		t.Errorf("errors.As did not find the *Error in %v", wrapped)
	}
}

func TestEchoPolicy(t *testing.T) {
	safe := []string{"", "abc", "a-b_c.d", "10.0.0.0/8", "[::1]:80", "*.example.com", "A1", strings.Repeat("a", maxEcho)}
	for _, v := range safe {
		if echoSafe(v) == "" {
			t.Errorf("echoSafe(%q) withheld a safe value", v)
		}
	}
	unsafe := []string{"a b", "a;b", "a|b", "a&b", "a$b", "a`b", "a(b", "a)b", "a>b", "a<b", "a%b", "a\"b", "a'b", "a\\b", "a\nb", "a\x00b", "a\u00e9b", "a\u200bb", "a\xffb", strings.Repeat("a", maxEcho+1)}
	for _, v := range unsafe {
		if got := echoSafe(v); got != "" {
			t.Errorf("echoSafe(%q) = %q, want withheld", v, got)
		}
	}
	if got := echoName("a b\n\u00e9"); got != `"a b\n\u00e9"` {
		t.Errorf("echoName = %q, want an ASCII-escaped quote", got)
	}
	if got := echoName(strings.Repeat("a", maxEcho+1)); got != "" {
		t.Errorf("echoName of a long value = %q, want withheld", got)
	}
}

func TestCleanField(t *testing.T) {
	tests := []struct{ in, want string }{
		{"probes.rise", "probes.rise"},
		{"listeners[0].sni.routes[12].host", "listeners[0].sni.routes[12].host"},
		{"a[b;c]", "a[b?c]"},
		{"a\u00e9b", "a?b"},
		{"a b\n", "a?b?"},
		{strings.Repeat("a", maxFieldLen+10), strings.Repeat("a", maxFieldLen) + "..."},
	}
	for _, tc := range tests {
		if got := cleanField(tc.in); got != tc.want {
			t.Errorf("cleanField(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestKey(t *testing.T) {
	tests := []struct{ in, want string }{
		{"probes.rise", "probes.rise"},
		{"listeners[1].bind", "listeners[].bind"},
		{"listeners[0].sni.routes[17].host", "listeners[].sni.routes[].host"},
		{"sites[0].nodes[1].name", "sites[].nodes[].name"},
		{"listeners[0].backend_port_overrides[b1]", "listeners[].backend_port_overrides[]"},
		{"listeners[].bind", "listeners[].bind"},
		{"listeners[0", "listeners[0"},
		{"", ""},
	}
	for _, tc := range tests {
		if got := Key(tc.in); got != tc.want {
			t.Errorf("Key(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
