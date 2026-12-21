//go:build !linux

package sysinfo

import (
	"errors"
	"fmt"
)

// errUnsupported builds the error of a read that this build cannot make: the
// product ships on Linux only and the other systems run the tests (design 12).
func errUnsupported(what string) error {
	return fmt.Errorf("sysinfo: %s is not supported on this operating system: %w; the self-check is skipped", what, errors.ErrUnsupported)
}

func osFdLimit() (FdLimits, error) {
	return FdLimits{}, errUnsupported("the file descriptor limit")
}

func osPortRange() (PortRange, error) {
	return PortRange{}, errUnsupported("the ephemeral port range")
}

func osSomaxconn() (int, error) {
	return 0, errUnsupported("somaxconn")
}

func osPipe() (Pipe, error) {
	return Pipe{}, errUnsupported("the pipe probe")
}
