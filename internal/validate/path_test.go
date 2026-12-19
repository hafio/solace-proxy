package validate

import (
	"strconv"
	"strings"
	"testing"
)

func TestFilePath(t *testing.T) {
	good := []string{
		"/run/secrets/semp-password",
		"/etc/solace-proxy/config.yaml",
		"/a",
		"/run/secrets/with space/x",
		"/run/secrets/p.v2_a+b@c,d=e:f",
		"C:\\run\\secrets\\p",
		"C:/run/secrets/p",
		"c:\\x",
		"/" + strings.Repeat("a", maxPathLen-1),
	}
	for _, v := range good {
		if err := FilePath(testField, v); err != nil {
			t.Errorf("FilePath(%q) = %v, want nil", v, err)
		}
	}
	bad := []struct{ name, value, rule string }{
		{"empty", "", "empty"},
		{"too long", "/" + strings.Repeat("a", maxPathLen), "longer than 4096"},
		{"relative", "relative/path", "not an absolute path"},
		{"dot relative", "./x", "not an absolute path"},
		{"bare name", "x", "not an absolute path"},
		{"UNC", "\\\\server\\share\\x", "not an absolute path"},
		{"drive without separator", "C:x", "not an absolute path"},
		{"dotdot in the middle", "/etc/../passwd", "contains a .. element"},
		{"dotdot at the end", "/run/secrets/..", "contains a .. element"},
		{"dotdot at the start", "/../etc", "contains a .. element"},
		{"dotdot drive", "C:\\run\\..\\x", "contains a .. element"},
		{"doubled slash", "/run//secrets", "not clean"},
		{"dot element", "/run/./secrets", "not clean"},
		{"trailing slash", "/run/secrets/", "not clean"},
		{"doubled backslash", "C:\\run\\\\x", "not clean"},
		{"root", "/", "names the root"},
		{"drive root", "C:\\", "names the root"},
		{"backslash in a rooted path", "/run/secrets\\x", "character a path may not have"},
		{"second colon in a drive path", "C:\\a:b", "character a path may not have"},
		{"percent", "/run/secrets/%2e%2e", "character a path may not have"},
		{"non-ASCII", "/run/secrets/caf\u00e9", "character a path may not have"},
		{"newline", "/run/secrets/a\nb", "character a path may not have"},
		{"NUL", "/run/secrets/a\x00b", "character a path may not have"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			ve := wantErr(t, FilePath(testField, tc.value), testField)
			if !strings.Contains(ve.Rule, tc.rule) {
				t.Errorf("Rule = %q, want it to contain %q", ve.Rule, tc.rule)
			}
		})
	}
}

func TestFilePathEchoesOnlySafeValues(t *testing.T) {
	ve := wantErr(t, FilePath(testField, "/etc/../passwd"), testField)
	if ve.Value != strconv.Quote("/etc/../passwd") {
		t.Errorf("a safe bad path is echoed as %q", ve.Value)
	}
	ve = wantErr(t, FilePath(testField, "/run/secrets/a;b"), testField)
	wantHidden(t, ve, "/run/secrets/a;b")
}
