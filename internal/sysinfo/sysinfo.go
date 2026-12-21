// Package sysinfo reads what the self-checks of design 8 need from the
// operating system: the file descriptor limit, the ephemeral port range, the
// pipe limits behind splice and somaxconn. The reads are in _linux.go files;
// every other build gets stubs that report "not supported" (design 12), so the
// self-checks log what they could not read and the tests still run there.
// It keeps no package-level state: app takes a Reader, the one value that
// holds every read as a function, so a test injects any answer or failure.
package sysinfo

import (
	"runtime"
	"runtime/debug"
)

// FdLimits are the soft and hard RLIMIT_NOFILE of the process.
type FdLimits struct {
	Soft uint64
	Hard uint64
}

// PortRange is the ephemeral port range of the host, both ends included.
type PortRange struct {
	Low  int
	High int
}

// Size returns the number of ports in the range.
func (r PortRange) Size() int { return r.High - r.Low + 1 }

// Pipe is what the pipe probe found: the per-user pipe page limits that
// bound the memory of the pipes splice uses (`fs.pipe-user-pages-soft` and
// `-hard`). A hard limit of 0 means no limit.
type Pipe struct {
	SoftPages uint64
	HardPages uint64
}

// Runtime is what the Go runtime was told: GOMEMLIMIT in bytes (a very large
// number when none is set) and GOMAXPROCS.
type Runtime struct {
	MemLimit int64
	MaxProcs int
}

// Reader holds every read of the self-checks as a function.
type Reader struct {
	// FdLimit reads RLIMIT_NOFILE.
	FdLimit func() (FdLimits, error)
	// PortRange reads /proc/sys/net/ipv4/ip_local_port_range.
	PortRange func() (PortRange, error)
	// Pipe creates one pipe and reads the pipe page limits (design 8).
	Pipe func() (Pipe, error)
	// Somaxconn reads /proc/sys/net/core/somaxconn.
	Somaxconn func() (int, error)
	// Runtime reads GOMEMLIMIT and GOMAXPROCS.
	Runtime func() Runtime
}

// OS returns the Reader of the real operating system.
func OS() Reader {
	return Reader{
		FdLimit:   osFdLimit,
		PortRange: osPortRange,
		Pipe:      osPipe,
		Somaxconn: osSomaxconn,
		Runtime:   osRuntime,
	}
}

// osRuntime reads the limits without changing them: a negative memory limit
// and a GOMAXPROCS of 0 only report.
func osRuntime() Runtime {
	return Runtime{MemLimit: debug.SetMemoryLimit(-1), MaxProcs: runtime.GOMAXPROCS(0)}
}
