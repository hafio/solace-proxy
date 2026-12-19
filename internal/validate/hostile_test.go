package validate

import "testing"

// TestHostileInputIsRefusedByEveryGrammar runs each hostile value, alone and
// appended to a valid value, through every grammar that takes free text. The
// error must be typed, name the path, and echo nothing of the value. The VPN
// name grammar is excluded: it accepts printable ASCII by design and has its
// own table in TestVPNName.
func TestHostileInputIsRefusedByEveryGrammar(t *testing.T) {
	for _, g := range grammars() {
		for _, h := range hostileValues() {
			inputs := map[string]string{"alone": h.value, "appended": g.prefix + h.value}
			for form, value := range inputs {
				if g.name == "FilePath" && form == "appended" && h.name == "space" {
					continue // a space is allowed inside a path
				}
				t.Run(g.name+"/"+h.name+"/"+form, func(t *testing.T) {
					err := g.check(value)
					ve := wantErr(t, err, testField)
					wantHidden(t, ve, value)
				})
			}
		}
	}
}

func TestHostileInputInLists(t *testing.T) {
	for _, h := range hostileValues() {
		t.Run(h.name, func(t *testing.T) {
			_, err := AllowSources("l.allow_sources", []string{"10.0.0.0/8", h.value})
			ve := wantErr(t, err, "l.allow_sources[1]")
			wantHidden(t, ve, h.value)
		})
	}
}

func TestHostileInputInFieldPath(t *testing.T) {
	// A map key taken from the file can reach the path of an error.
	e := NewError("listeners[0].backend_port_overrides[x1;y2\n\u202e]", "70000", "above 65535", "set 65535 or less")
	want := `config: listeners[0].backend_port_overrides[x1?y2??] "70000": above 65535; set 65535 or less`
	if got := e.Error(); got != want {
		t.Errorf("path was not reduced to the safe alphabet:\n got %q\nwant %q", got, want)
	}
}
