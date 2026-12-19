package model

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestBrokerText(t *testing.T) {
	const repl = "\uFFFD"
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"plain", "Local Active", "Local Active"},
		{"exactly 256 bytes", strings.Repeat("a", 256), strings.Repeat("a", 256)},
		{"257 bytes are cut", strings.Repeat("a", 257), strings.Repeat("a", 256)},
		{"300 bytes are cut", strings.Repeat("b", 300), strings.Repeat("b", 256)},
		{"invalid byte is replaced", "ab\xffcd", "ab" + repl + "cd"},
		{"a run of invalid bytes gives one replacement", "a\xff\xfe\xfdb", "a" + repl + "b"},
		{"truncated multi-byte character is replaced", "ab\xe2\x82", "ab" + repl},
		{"valid multi-byte text is kept", "caf\u00e9 \u4e2d\u6587", "caf\u00e9 \u4e2d\u6587"},
		{
			// 255 ASCII bytes, then a 3-byte character that would end at byte
			// 258: it is dropped whole, not cut in the middle.
			name: "multi-byte character at the cut",
			in:   strings.Repeat("a", 255) + "\u4e2d" + "tail",
			want: strings.Repeat("a", 255),
		},
		{
			name: "multi-byte character that ends exactly at the cut",
			in:   strings.Repeat("a", 253) + "\u4e2d" + "tail",
			want: strings.Repeat("a", 253) + "\u4e2d",
		},
		{
			// A run of invalid bytes collapses to one replacement, and the
			// replacement is made before the cut.
			name: "many invalid bytes",
			in:   strings.Repeat("\xff", 400),
			want: repl,
		},
		{"control characters are left to the sink", "a\nb", "a\nb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BrokerText(tt.in)
			if got != tt.want {
				t.Errorf("BrokerText() = %q, want %q", got, tt.want)
			}
			if len(got) > BrokerTextMax {
				t.Errorf("result has %d bytes, more than %d", len(got), BrokerTextMax)
			}
			if !utf8.ValidString(got) {
				t.Errorf("result %q is not valid UTF-8", got)
			}
		})
	}
}

// The design asks for plain ASCII source; the replacement is written as an
// escape, and is U+FFFD.
func TestBrokerTextReplacementIsU_FFFD(t *testing.T) {
	r, size := utf8.DecodeRuneInString(brokerTextReplacement)
	if r != 0xFFFD || size != len(brokerTextReplacement) {
		t.Errorf("replacement = %q, want U+FFFD alone", brokerTextReplacement)
	}
}

func TestSNIText(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "orders.msg.example.com", "orders.msg.example.com"},
		{"exactly 255 bytes", strings.Repeat("a", 255), strings.Repeat("a", 255)},
		{"256 bytes are cut", strings.Repeat("a", 256), strings.Repeat("a", 255)},
		{"invalid byte is replaced", "a\xffb", "a\uFFFDb"},
		{"multi-byte character at the cut is dropped whole", strings.Repeat("a", 254) + "\u4e2d", strings.Repeat("a", 254)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SNIText(tt.in)
			if got != tt.want {
				t.Errorf("SNIText() = %q, want %q", got, tt.want)
			}
			if len(got) > SNITextMax || !utf8.ValidString(got) {
				t.Errorf("result %q is longer than %d bytes or not valid UTF-8", got, SNITextMax)
			}
		})
	}
}
