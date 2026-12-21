package config

import (
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/validate"
)

// fieldKeys walks the raw config type by reflection and returns the registry
// key of every leaf: a text, a list of texts, a map of texts, or the self
// field of a struct that stands for its own key.
func fieldKeys(t *testing.T, prefix string, typ reflect.Type) []string {
	t.Helper()
	textType := reflect.TypeOf(text{})
	switch {
	case typ == textType:
		return []string{prefix}
	case typ.Kind() == reflect.Slice && typ.Elem() == textType:
		return []string{prefix}
	case typ.Kind() == reflect.Map && typ.Key().Kind() == reflect.String && typ.Elem() == textType:
		return []string{prefix + "[]"}
	case typ.Kind() == reflect.Slice:
		return fieldKeys(t, prefix+"[]", typ.Elem())
	case typ.Kind() == reflect.Pointer:
		return fieldKeys(t, prefix, typ.Elem())
	case typ.Kind() != reflect.Struct:
		t.Fatalf("%s: a field of type %s has no rule (only text, lists and maps of text, and blocks are known)", prefix, typ)
	}
	var keys []string
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
		if name == "-" {
			if f.Tag.Get("cfg") != "self" {
				t.Fatalf("%s.%s: yaml:\"-\" without cfg:\"self\"", prefix, f.Name)
			}
			keys = append(keys, prefix)
			continue
		}
		if name == "" {
			t.Fatalf("%s.%s: no yaml tag", prefix, f.Name)
		}
		child := name
		if prefix != "" {
			child = prefix + "." + name
		}
		keys = append(keys, fieldKeys(t, child, f.Type)...)
	}
	return keys
}

func TestEveryFieldHasARuleAndEveryRuleAField(t *testing.T) {
	fields := fieldKeys(t, "", reflect.TypeOf(rawConfig{}))
	sort.Strings(fields)
	rules := validate.New().Keys()
	if !reflect.DeepEqual(fields, rules) {
		inFields, inRules := diffKeys(fields, rules), diffKeys(rules, fields)
		t.Fatalf("config fields without a rule: %v; rules without a config field: %v", inFields, inRules)
	}
}

func diffKeys(a, b []string) []string {
	set := map[string]bool{}
	for _, k := range b {
		set[k] = true
	}
	var out []string
	for _, k := range a {
		if !set[k] {
			out = append(out, k)
		}
	}
	return out
}

func TestEveryFieldIsDocumented(t *testing.T) {
	doc, err := os.ReadFile("../../docs/configuration.md")
	if err != nil {
		t.Fatalf("docs/configuration.md: %v", err)
	}
	for _, key := range validate.New().Keys() {
		if !strings.Contains(string(doc), "`"+key+"`") {
			t.Errorf("docs/configuration.md does not document `%s`", key)
		}
	}
}

func TestEveryRemovedKeyIsDocumented(t *testing.T) {
	doc, err := os.ReadFile("../../docs/configuration.md")
	if err != nil {
		t.Fatalf("docs/configuration.md: %v", err)
	}
	for _, key := range []string{"probes.timeout", "probes.ha_signal", "probes.health_check", "probes.semp.enabled",
		"resolution.dr_role_hold", "resolution.require_vpn_up"} {
		if !strings.Contains(string(doc), "`"+key+"`") {
			t.Errorf("docs/configuration.md does not list the removed key `%s`", key)
		}
	}
}
