//go:build linux

package sysinfo

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"syscall"
)

const (
	portRangePath = "/proc/sys/net/ipv4/ip_local_port_range"
	somaxconnPath = "/proc/sys/net/core/somaxconn"
	pipeSoftPath  = "/proc/sys/fs/pipe-user-pages-soft"
	pipeHardPath  = "/proc/sys/fs/pipe-user-pages-hard"
)

func osFdLimit() (FdLimits, error) { return fdLimit(syscall.Getrlimit) }

func osPortRange() (PortRange, error) { return portRange(os.ReadFile) }

func osSomaxconn() (int, error) { return somaxconn(os.ReadFile) }

func osPipe() (Pipe, error) { return pipeProbe(openPipe, os.ReadFile) }

// openPipe creates one pipe, the probe of design 8.
func openPipe() (io.Closer, io.Closer, error) { return os.Pipe() }

func fdLimit(get func(resource int, lim *syscall.Rlimit) error) (FdLimits, error) {
	var lim syscall.Rlimit
	if err := get(syscall.RLIMIT_NOFILE, &lim); err != nil {
		return FdLimits{}, fmt.Errorf("sysinfo: cannot read RLIMIT_NOFILE: %w; run in a container or shell that allows getrlimit", err)
	}
	return FdLimits{Soft: lim.Cur, Hard: lim.Max}, nil
}

func portRange(read func(string) ([]byte, error)) (PortRange, error) {
	b, err := read(portRangePath)
	if err != nil {
		return PortRange{}, fmt.Errorf("sysinfo: cannot read %s: %w", portRangePath, err)
	}
	f := strings.Fields(string(b))
	if len(f) != 2 {
		return PortRange{}, fmt.Errorf("sysinfo: %s holds %d fields, want 2 (low and high port)", portRangePath, len(f))
	}
	lo, errLo := strconv.Atoi(f[0])
	hi, errHi := strconv.Atoi(f[1])
	if err := errors.Join(errLo, errHi); err != nil || lo < 1 || hi > 65535 || lo > hi {
		return PortRange{}, fmt.Errorf("sysinfo: %s holds %q, want two ports low <= high in 1..65535", portRangePath, strings.TrimSpace(string(b)))
	}
	return PortRange{Low: lo, High: hi}, nil
}

func somaxconn(read func(string) ([]byte, error)) (int, error) {
	v, err := readUint(read, somaxconnPath)
	if err != nil {
		return 0, err
	}
	if v > 1<<31-1 {
		return 0, fmt.Errorf("sysinfo: %s holds %d, above the largest integer a listen backlog takes", somaxconnPath, v)
	}
	return int(v), nil
}

func pipeProbe(open func() (io.Closer, io.Closer, error), read func(string) ([]byte, error)) (Pipe, error) {
	r, w, err := open()
	if err != nil {
		return Pipe{}, fmt.Errorf("sysinfo: cannot create a pipe: %w", err)
	}
	// Only the creation is the probe; a failed close of an unused pipe end
	// tells nothing more.
	_ = r.Close()
	_ = w.Close()
	soft, err := readUint(read, pipeSoftPath)
	if err != nil {
		return Pipe{}, err
	}
	hard, err := readUint(read, pipeHardPath)
	if err != nil {
		return Pipe{}, err
	}
	return Pipe{SoftPages: soft, HardPages: hard}, nil
}

// readUint reads a /proc file that holds one unsigned number.
func readUint(read func(string) ([]byte, error), path string) (uint64, error) {
	b, err := read(path)
	if err != nil {
		return 0, fmt.Errorf("sysinfo: cannot read %s: %w", path, err)
	}
	v, err := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("sysinfo: %s holds %q, want one unsigned number: %w", path, strings.TrimSpace(string(b)), err)
	}
	return v, nil
}
