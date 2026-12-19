package model

import "testing"

func TestReadinessReady(t *testing.T) {
	tests := []struct {
		name string
		r    Readiness
		want bool
	}{
		{"all three facts good", Readiness{ListenersBound: true}, true},
		{"listeners not bound", Readiness{}, false},
		{"warming up", Readiness{ListenersBound: true, WarmingUp: true}, false},
		{"draining", Readiness{ListenersBound: true, Draining: true}, false},
		{"nothing good", Readiness{WarmingUp: true, Draining: true}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.Ready(); got != tt.want {
				t.Errorf("Ready() = %v, want %v", got, tt.want)
			}
		})
	}
}
