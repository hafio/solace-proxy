package sysinfo

import "testing"

func TestPortRangeSize(t *testing.T) {
	if got := (PortRange{Low: 32768, High: 60999}).Size(); got != 28232 {
		t.Fatalf("Size = %d, want 28232", got)
	}
}

func TestOSHasEveryRead(t *testing.T) {
	r := OS()
	if r.FdLimit == nil || r.PortRange == nil || r.Pipe == nil || r.Somaxconn == nil || r.Runtime == nil {
		t.Fatalf("OS() = %+v, want every read set", r)
	}
}

func TestOSRuntimeReportsWithoutChanging(t *testing.T) {
	r := OS().Runtime
	first, second := r(), r()
	if first.MaxProcs < 1 || first != second {
		t.Fatalf("Runtime = %+v then %+v, want the same, with at least one proc", first, second)
	}
}
