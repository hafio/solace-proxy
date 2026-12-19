package validate

import (
	"strconv"
	"strings"
	"testing"
)

func TestName(t *testing.T) {
	good := []string{"a", "0", "site-a", "emea-prod", "a1", "a-b-c", "9lives", strings.Repeat("a", maxNameLen)}
	for _, v := range good {
		if err := Name(testField, v); err != nil {
			t.Errorf("Name(%q) = %v, want nil", v, err)
		}
	}
	bad := []struct{ value, rule string }{
		{"", "empty"},
		{strings.Repeat("a", maxNameLen+1), "longer than 48"},
		{"Site-A", "other than a-z, 0-9 and hyphen"},
		{"a_b", "other than a-z, 0-9 and hyphen"},
		{"a.b", "other than a-z, 0-9 and hyphen"},
		{"a b", "other than a-z, 0-9 and hyphen"},
		{"caf\u00e9", "other than a-z, 0-9 and hyphen"},
		{"-a", "starts or ends with a hyphen"},
		{"a-", "starts or ends with a hyphen"},
		{"-", "starts or ends with a hyphen"},
	}
	for _, tc := range bad {
		t.Run(strconv.Quote(tc.value), func(t *testing.T) {
			ve := wantErr(t, Name(testField, tc.value), testField)
			if !strings.Contains(ve.Rule, tc.rule) {
				t.Errorf("Rule = %q, want it to contain %q", ve.Rule, tc.rule)
			}
		})
	}
	ve := wantErr(t, Name(testField, "Site-A"), testField)
	if ve.Value != `"Site-A"` {
		t.Errorf("a safe bad name is echoed as %q, want it quoted", ve.Value)
	}
}

func TestSiteName(t *testing.T) {
	for _, v := range []string{"dc1", "site-a", "active-1", "standby2", "actives"} {
		if err := SiteName(testField, v); err != nil {
			t.Errorf("SiteName(%q) = %v, want nil", v, err)
		}
	}
	// The role words of target.site can never name a site.
	for _, v := range []string{"active", "standby"} {
		ve := wantErr(t, SiteName(testField, v), testField)
		if !strings.Contains(ve.Rule, "reserved word") {
			t.Errorf("SiteName(%q) rule = %q, want the reserved-word rule", v, ve.Rule)
		}
	}
	// Everything the Name grammar refuses is refused here too.
	ve := wantErr(t, SiteName(testField, "Site A"), testField)
	if !strings.Contains(ve.Rule, "other than a-z, 0-9 and hyphen") {
		t.Errorf("SiteName(%q) rule = %q, want the Name rule", "Site A", ve.Rule)
	}
}

func TestVPNName(t *testing.T) {
	const path = "vpns[0].name"
	accepted := []struct{ name, value string }{
		{"plain", "orders"},
		{"one character", "x"},
		{"inner space", "my vpn"},
		{"several inner spaces", "a b  c d"},
		{"percent", "a%b"},
		{"angle brackets", "<vpn>"},
		{"double quote", `a"b`},
		{"single quote", "a'b"},
		{"semicolon", "a;b"},
		{"upper case", "ORDERS"},
		{"tilde", "~"},
		{"32 characters", strings.Repeat("a", 32)},
	}
	for _, tc := range accepted {
		t.Run("accept "+tc.name, func(t *testing.T) {
			if err := VPNName(path, tc.value); err != nil {
				t.Errorf("VPNName(%q) = %v, want nil", tc.value, err)
			}
		})
	}

	refused := []struct{ name, value, rule string }{
		{"star", "*", "wildcards"},
		{"star inside", "a*b", "wildcards"},
		{"question mark", "?", "wildcards"},
		{"question mark inside", "a?b", "wildcards"},
		{"NUL", "a\x00b", "not printable ASCII"},
		{"newline", "a\nb", "not printable ASCII"},
		{"tab", "a\tb", "not printable ASCII"},
		{"DEL", "a\x7fb", "not printable ASCII"},
		{"non-ASCII letter", "caf\u00e9", "not printable ASCII"},
		{"zero width space", "a\u200bb", "not printable ASCII"},
		{"RTL override", "a\u202eb", "not printable ASCII"},
		{"invalid UTF-8", "a\xffb", "not printable ASCII"},
		{"leading space", " abc", "leading or trailing space"},
		{"trailing space", "abc ", "leading or trailing space"},
		{"only a space", " ", "leading or trailing space"},
		{"empty", "", "empty"},
		{"33 characters", strings.Repeat("a", 33), "longer than 32"},
	}
	for _, tc := range refused {
		t.Run("refuse "+tc.name, func(t *testing.T) {
			err := VPNName(path, tc.value)
			ve := wantErr(t, err, path)
			if !strings.Contains(ve.Rule, tc.rule) {
				t.Errorf("Rule = %q, want it to contain %q", ve.Rule, tc.rule)
			}
			// The error names the key and the quoted value (design 3).
			quoted := strconv.QuoteToASCII(tc.value)
			if !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), quoted) {
				t.Errorf("error %q does not name %q and the quoted value %s", err, path, quoted)
			}
			if ve.Value != quoted {
				t.Errorf("Value = %q, want %q", ve.Value, quoted)
			}
		})
	}

	t.Run("refuse a long hostile value without echoing it", func(t *testing.T) {
		value := strings.Repeat("a", 100) + "*"
		ve := wantErr(t, VPNName(path, value), path)
		wantHidden(t, ve, value)
	})
}

func TestHost(t *testing.T) {
	good := []string{
		"broker-a1.dc1.example.internal", "localhost", "A1.Example.COM", "a", "xn--bcher-kva.example",
		"10.0.0.1", "::1", "2001:db8::1", "::ffff:1.2.3.4", "0x7f.example", "host.0xg", "host.x0x1", "0.example",
		strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 61),
	}
	for _, v := range good {
		if err := Host(testField, v); err != nil {
			t.Errorf("Host(%q) = %v, want nil", v, err)
		}
	}
	bad := []struct{ value, rule string }{
		{"", "empty"},
		{strings.Repeat("a", 62) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 63), "longer than 253"},
		{"https://a.example.com", "character a host name cannot have"},
		{"https:a.example.com", "has a colon"},
		{"a.example.com:1943", "has a colon"},
		{"1.2.3.4:80", "has a colon"},
		{":::", "has a colon"},
		{"user@a.example.com", "character a host name cannot have"},
		{"a.example.com/path", "character a host name cannot have"},
		{"a b", "character a host name cannot have"},
		{"a_b.example.com", "character a host name cannot have"},
		{"[::1]", "character a host name cannot have"},
		{"fe80::1%eth0", "character a host name cannot have"},
		{"-a.example.com", "starts or ends with a hyphen"},
		{"a-.example.com", "starts or ends with a hyphen"},
		{"a..example.com", "empty label"},
		{".a.example.com", "empty label"},
		{"a.example.com.", "empty label"},
		{strings.Repeat("a", 64) + ".example.com", "label longer than 63"},
		{"1.2.3", "all-digit label"},
		{"256.1.1.1", "all-digit label"},
		{"01.2.3.4", "all-digit label"},
		{"0x7f000001", "hex-number label"},
		{"0x7f.0x1", "hex-number label"},
		{"host.0X1F", "hex-number label"},
		{"host.0x", "hex-number label"},
	}
	for _, tc := range bad {
		t.Run(strconv.Quote(tc.value), func(t *testing.T) {
			ve := wantErr(t, Host(testField, tc.value), testField)
			if !strings.Contains(ve.Rule, tc.rule) {
				t.Errorf("Rule = %q, want it to contain %q", ve.Rule, tc.rule)
			}
		})
	}
}

func TestServerName(t *testing.T) {
	for _, v := range []string{"broker.example.com", "a", "A.Example.com"} {
		if err := ServerName(testField, v); err != nil {
			t.Errorf("ServerName(%q) = %v, want nil", v, err)
		}
	}
	bad := []struct{ value, rule string }{
		{"", "empty"},
		{"*.example.com", "character a host name cannot have"},
		{"10.0.0.1", "IP literal where a name is required"},
		{"::1", "IP literal where a name is required"},
		{"a.example.com:443", "has a colon"},
		{"a..b", "empty label"},
	}
	for _, tc := range bad {
		t.Run(strconv.Quote(tc.value), func(t *testing.T) {
			ve := wantErr(t, ServerName(testField, tc.value), testField)
			if !strings.Contains(ve.Rule, tc.rule) {
				t.Errorf("Rule = %q, want it to contain %q", ve.Rule, tc.rule)
			}
			if !strings.Contains(ve.Hint, "no wildcard") {
				t.Errorf("Hint = %q, want the server-name hint", ve.Hint)
			}
		})
	}
}

func TestSNIHost(t *testing.T) {
	good := []struct{ in, want string }{
		{"orders.msg.example.com", "orders.msg.example.com"},
		{"*.pay.example.com", "*.pay.example.com"},
		{"Orders.MSG.Example.COM", "orders.msg.example.com"},
		{"*.Example.com", "*.example.com"},
		{"a", "a"},
	}
	for _, tc := range good {
		got, err := SNIHost(testField, tc.in)
		if err != nil || got != tc.want {
			t.Errorf("SNIHost(%q) = %q, %v, want %q", tc.in, got, err, tc.want)
		}
	}
	long := strings.Repeat("a.", 127) + "com"
	bad := []struct{ value, rule string }{
		{"", "empty"},
		{long, "longer than 253"},
		{"*", "character a DNS name cannot have"},
		{"*.", "empty label"},
		{"**.example.com", "character a DNS name cannot have"},
		{"a.*.example.com", "character a DNS name cannot have"},
		{"*.*.example.com", "character a DNS name cannot have"},
		{"example.com:443", "character a DNS name cannot have"},
		{"a b.example.com", "character a DNS name cannot have"},
		{"-a.example.com", "starts or ends with a hyphen"},
		{"a..example.com", "empty label"},
		{"1.2.3.4", "all-digit label"},
	}
	for _, tc := range bad {
		t.Run(strconv.Quote(tc.value), func(t *testing.T) {
			got, err := SNIHost(testField, tc.value)
			ve := wantErr(t, err, testField)
			if got != "" {
				t.Errorf("a refused host returned %q", got)
			}
			if !strings.Contains(ve.Rule, tc.rule) {
				t.Errorf("Rule = %q, want it to contain %q", ve.Rule, tc.rule)
			}
		})
	}
}

func TestUnique(t *testing.T) {
	at := func(i int) string { return "sites[" + strconv.Itoa(i) + "].name" }
	if err := Unique(at, []string{"a", "b", "c"}); err != nil {
		t.Errorf("Unique(distinct) = %v", err)
	}
	if err := Unique(at, nil); err != nil {
		t.Errorf("Unique(nil) = %v", err)
	}
	ve := wantErr(t, Unique(at, []string{"a", "b", "a"}), "sites[2].name")
	if !strings.Contains(ve.Rule, "repeats entry 0") || ve.Value != `"a"` {
		t.Errorf("error = %q, want it to name entry 0 and echo the safe value", ve)
	}
	ve = wantErr(t, Unique(at, []string{"x1;y2", "x1;y2"}), "sites[1].name")
	wantHidden(t, ve, "x1;y2")
}
