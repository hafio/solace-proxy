package main

import "syscall"

// The Winsock numbers that internal/proxy's helpers know; package syscall
// has a constant for the reset only.
const (
	errnoReset         = syscall.WSAECONNRESET
	errnoRefused       = syscall.Errno(10061)
	errnoPortExhausted = syscall.Errno(10049)
)
