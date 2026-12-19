package validate

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func TestBindAddr(t *testing.T) {
	good := []struct{ value, want string }{
		{"0.0.0.0:55555", "0.0.0.0:55555"},
		{"[::]:55555", "[::]:55555"},
		{"127.0.0.1:1024", "127.0.0.1:1024"},
		{"[::1]:65535", "[::1]:65535"},
		{"10.1.2.3:9900", "10.1.2.3:9900"},
		{"[::]:9900", "[::]:9900"},
	}
	for _, tc := range good {
		got, err := BindAddr(testField, tc.value)
		if err != nil || got.String() != tc.want {
			t.Errorf("BindAddr(%q) = %v, %v, want %s", tc.value, got, err, tc.want)
		}
	}
	bad := []struct{ value, rule, hint string }{
		{"0.0.0.0:443", "port is below 1024", "bind 1024 or higher and publish 443 from the container runtime"},
		{"0.0.0.0:1023", "port is below 1024", "bind 1024 or higher and publish 1023 from the container runtime"},
		{"0.0.0.0:0", "the port is below 1", "set 1 or more"},
		{"0.0.0.0:65536", "the port is above 65535", "set 65535 or less"},
		{"0.0.0.0:055555", "the port is not in canonical form (a leading zero, or -0)", "write it without leading zeros, for example 10 or 0"},
		{"[::]:080", "the port is not in canonical form (a leading zero, or -0)", "write it without leading zeros, for example 10 or 0"},
		{"0.0.0.0:99999999999999999999", "the port is above 65535", "set 65535 or less"},
		{"", "empty", bindHint},
		{"0.0.0.0", "not an IP literal with a port", bindHint},
		{"0.0.0.0:", "the port is empty", "write a whole number from 1 to 65535"},
		{"0.0.0.0:abc", "the port is not a whole decimal number", "write a whole number from 1 to 65535"},
		{"not.an.ip:5555", "not an IP literal with a port", bindHint},
		{"::1:80", "not an IP literal with a port", bindHint},
		{"localhost:5555", "not an IP literal with a port", bindHint},
		{"[fe80::1%eth0]:5555", "not an IP literal with a port", bindHint},
		{"0.0.0.0:5555;ls", "not an IP literal with a port", bindHint},
	}
	for _, tc := range bad {
		t.Run(strconv.Quote(tc.value), func(t *testing.T) {
			got, err := BindAddr(testField, tc.value)
			ve := wantErr(t, err, testField)
			if got.IsValid() {
				t.Errorf("a refused value returned %v", got)
			}
			if ve.Rule != tc.rule || ve.Hint != tc.hint {
				t.Errorf("Rule = %q, Hint = %q, want %q and %q", ve.Rule, ve.Hint, tc.rule, tc.hint)
			}
		})
	}
	// The design's own example.
	_, err := BindAddr("listeners[1].bind", "0.0.0.0:443")
	want := `config: listeners[1].bind "0.0.0.0:443": port is below 1024; bind 1024 or higher and publish 443 from the container runtime`
	if err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
}

func TestAllowSource(t *testing.T) {
	good := []struct{ value, want string }{
		{"10.0.0.0/8", "10.0.0.0/8"},
		{"10.1.2.3", "10.1.2.3/32"},
		{"10.1.2.3/32", "10.1.2.3/32"},
		{"0.0.0.0/0", "0.0.0.0/0"},
		{"2001:db8::/32", "2001:db8::/32"},
		{"2001:db8::1", "2001:db8::1/128"},
		{"::/0", "::/0"},
		{"::1", "::1/128"},
	}
	for _, tc := range good {
		got, err := AllowSource(testField, tc.value)
		if err != nil || got.String() != tc.want {
			t.Errorf("AllowSource(%q) = %v, %v, want %s", tc.value, got, err, tc.want)
		}
	}
	bad := []struct{ value, rule, hint string }{
		{"10.20.1.0/16", "host bits set", "write 10.20.0.0/16"},
		{"10.0.0.1/8", "host bits set", "write 10.0.0.0/8"},
		{"2001:db8::1/32", "host bits set", "write 2001:db8::/32"},
		{"::ffff:0:0/80", "host bits set", "write ::/80"},
		{"::ffff:10.0.0.1", "is an IPv4-mapped IPv6 entry", "write the IPv4 form 10.0.0.1"},
		{"::ffff:10.0.0.0/104", "is an IPv4-mapped IPv6 entry", "write the IPv4 form 10.0.0.0/8"},
		{"::ffff:10.1.0.0/104", "is an IPv4-mapped IPv6 entry", "write the IPv4 form 10.0.0.0/8"},
		{"", "empty", sourceHint},
		{"10.0.0.0/33", "not an IPv4 or IPv6 CIDR prefix or address", sourceHint},
		{"10.0.0.0/", "not an IPv4 or IPv6 CIDR prefix or address", sourceHint},
		{"/8", "not an IPv4 or IPv6 CIDR prefix or address", sourceHint},
		{"1.2.3.4/8/9", "not an IPv4 or IPv6 CIDR prefix or address", sourceHint},
		{"10.0.0.256", "not an IPv4 or IPv6 CIDR prefix or address", sourceHint},
		{"abc", "not an IPv4 or IPv6 CIDR prefix or address", sourceHint},
		{"10.0.0.0/8 ", "not an IPv4 or IPv6 CIDR prefix or address", sourceHint},
		{"example.com", "not an IPv4 or IPv6 CIDR prefix or address", sourceHint},
		{"fe80::1%eth0", "not an IPv4 or IPv6 CIDR prefix or address", sourceHint},
		{"10.0.0.0/-1", "not an IPv4 or IPv6 CIDR prefix or address", sourceHint},
	}
	for _, tc := range bad {
		t.Run(strconv.Quote(tc.value), func(t *testing.T) {
			got, err := AllowSource(testField, tc.value)
			ve := wantErr(t, err, testField)
			if got.IsValid() {
				t.Errorf("a refused value returned %v", got)
			}
			if ve.Rule != tc.rule || ve.Hint != tc.hint {
				t.Errorf("Rule = %q, Hint = %q, want %q and %q", ve.Rule, ve.Hint, tc.rule, tc.hint)
			}
		})
	}
	// The design's own example.
	_, err := AllowSource("listeners[0].allow_sources[2]", "10.20.1.0/16")
	want := `config: listeners[0].allow_sources[2] "10.20.1.0/16": host bits set; write 10.20.0.0/16`
	if err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
}

func TestAllowSources(t *testing.T) {
	const list = "listeners[0].allow_sources"
	got, err := AllowSources(list, []string{"10.0.0.0/8", "192.168.1.5", "2001:db8::/32"})
	if err != nil {
		t.Fatalf("AllowSources: %v", err)
	}
	want := []string{"10.0.0.0/8", "192.168.1.5/32", "2001:db8::/32"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i].String() != want[i] {
			t.Errorf("entry %d = %s, want %s", i, got[i], want[i])
		}
	}

	for _, empty := range [][]string{nil, {}} {
		got, err = AllowSources(list, empty)
		if err != nil || len(got) != 0 {
			t.Errorf("AllowSources(empty) = %v, %v, want an empty list and no error", got, err)
		}
	}

	t.Run("256 entries are allowed", func(t *testing.T) {
		values := make([]string, MaxAllowSources)
		for i := range values {
			values[i] = fmt.Sprintf("10.0.%d.0/24", i)
		}
		if got, err := AllowSources(list, values); err != nil || len(got) != MaxAllowSources {
			t.Errorf("AllowSources(256) = %d entries, %v", len(got), err)
		}
	})

	t.Run("257 entries are refused", func(t *testing.T) {
		values := make([]string, MaxAllowSources+1)
		for i := range values {
			values[i] = fmt.Sprintf("10.%d.%d.0/24", i/256, i%256)
		}
		_, err := AllowSources(list, values)
		ve := wantErr(t, err, list)
		if ve.Value != "[257 entries]" || !strings.Contains(ve.Rule, "256") {
			t.Errorf("error = %q", ve)
		}
	})

	t.Run("duplicates after canonicalization", func(t *testing.T) {
		_, err := AllowSources(list, []string{"10.0.0.1", "10.0.0.0/8", "10.0.0.1/32"})
		ve := wantErr(t, err, list+"[2]")
		if !strings.Contains(ve.Rule, "duplicate of entry 0") {
			t.Errorf("Rule = %q", ve.Rule)
		}
		_, err = AllowSources(list, []string{"10.0.0.0/8", "10.0.0.0/8"})
		_ = wantErr(t, err, list+"[1]")
	})

	t.Run("every entry problem is reported", func(t *testing.T) {
		_, err := AllowSources(list, []string{"10.20.1.0/16", "ok;ls", "10.0.0.0/8", "::ffff:10.0.0.1"})
		if err == nil {
			t.Fatal("accepted a bad list")
		}
		joined, ok := err.(interface{ Unwrap() []error })
		if !ok {
			t.Fatalf("error %T does not join its parts", err)
		}
		parts := joined.Unwrap()
		if len(parts) != 3 {
			t.Fatalf("got %d errors, want 3: %v", len(parts), err)
		}
		for i, idx := range []int{0, 1, 3} {
			var ve *Error
			if !errors.As(parts[i], &ve) || ve.Path != list+"["+strconv.Itoa(idx)+"]" {
				t.Errorf("part %d = %v, want an *Error on entry %d", i, parts[i], idx)
			}
		}
	})
}
