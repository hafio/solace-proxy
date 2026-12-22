//go:build !linux

package main

import "syscall"

// bindNoPort does nothing where the option does not exist: the port is then
// chosen at bind time, and one source address has one port range for all
// targets together.
func bindNoPort(_, _ string, _ syscall.RawConn) error { return nil }
