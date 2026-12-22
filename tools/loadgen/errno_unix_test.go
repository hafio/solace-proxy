//go:build unix

package main

import "syscall"

// The errors that internal/proxy's helpers know on this platform.
const (
	errnoReset         = syscall.ECONNRESET
	errnoRefused       = syscall.ECONNREFUSED
	errnoPortExhausted = syscall.EADDRNOTAVAIL
)
