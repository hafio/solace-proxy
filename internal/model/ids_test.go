package model

import "testing"

func TestNodeID(t *testing.T) {
	tests := []struct {
		name     string
		id       NodeID
		wantStr  string
		wantZero bool
	}{
		{"zero", NodeID{}, "/", true},
		{"set", NodeID{Site: "site-a", Name: "a1"}, "site-a/a1", false},
		{"name only", NodeID{Name: "a1"}, "/a1", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.id.String(); got != tt.wantStr {
				t.Errorf("String() = %q, want %q", got, tt.wantStr)
			}
			if got := tt.id.IsZero(); got != tt.wantZero {
				t.Errorf("IsZero() = %v, want %v", got, tt.wantZero)
			}
		})
	}
}

func TestNodeIDKeysAMap(t *testing.T) {
	m := map[NodeID]int{{Site: "s", Name: "n"}: 1}
	if m[NodeID{Site: "s", Name: "n"}] != 1 {
		t.Fatal("equal NodeID values must find the same map entry")
	}
}

func TestRouteIDString(t *testing.T) {
	id := RouteID{Listener: "orders-smf", Route: "default"}
	if got, want := id.String(), "orders-smf/default"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}
