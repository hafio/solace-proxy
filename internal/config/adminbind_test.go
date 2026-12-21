package config

import (
	"strings"
	"testing"
)

func TestAdminBindReadsOnlyTheAdminKey(t *testing.T) {
	cases := []struct {
		name string
		doc  string
		want string

		// wrong: the file as a whole is refused by Parse.
		wrong bool
	}{
		{"default when the key is absent", baseHA, "0.0.0.0:9900", false},
		{"written IPv4", mut(t, baseHA, "listeners:\n", "admin:\n  bind: \"127.0.0.1:9901\"\nlisteners:\n"), "127.0.0.1:9901", false},
		{"written IPv6", mut(t, baseHA, "listeners:\n", "admin:\n  bind: \"[::1]:9902\"\nlisteners:\n"), "[::1]:9902", false},
		// The point of AdminBind: the rest of the file may be wrong.
		{"an unknown top-level key", baseHA + "colour: red\n", "0.0.0.0:9900", true},
		{"a broken listener", mut(t, baseHA, "protocol: tcp\n", "protocol: smtp\n"), "0.0.0.0:9900", true},
		{"admin block with an unknown key", baseHA + "admin:\n  colour: red\n  bind: \"127.0.0.1:9903\"\n", "127.0.0.1:9903", true},
	}
	for _, c := range cases {
		if _, err := Parse([]byte(c.doc)); (err != nil) != c.wrong {
			t.Fatalf("%s: Parse error = %v, want a refusal: %v", c.name, err, c.wrong)
		}
		got, err := AdminBind([]byte(c.doc))
		if err != nil || got != c.want {
			t.Errorf("%s: AdminBind = %q, %v, want %q", c.name, got, err, c.want)
		}
	}
}

func TestAdminBindRefusesWhatItCannotRead(t *testing.T) {
	cases := []struct {
		name string
		doc  string
		want []string
	}{
		{"an invalid bind", "admin:\n  bind: \"127.0.0.1:80\"\n", []string{"admin.bind"}},
		{"an empty bind", "admin:\n  bind: \"\"\n", []string{"admin.bind", "empty"}},
		{"a list for the bind", "admin:\n  bind: [a, b]\n", []string{"admin.bind", "not a single value"}},
		{"not YAML", "admin: [\n", []string{"not valid YAML"}},
		{"admin is not a block", "admin: 5\n", []string{"not valid YAML"}},
	}
	for _, c := range cases {
		got, err := AdminBind([]byte(c.doc))
		if err == nil || got != "" {
			t.Errorf("%s: AdminBind = %q, %v, want an error", c.name, got, err)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("%s: error lacks %q: %v", c.name, w, err)
			}
		}
	}
}
