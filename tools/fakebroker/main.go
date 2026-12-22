// Command fakebroker runs several fake Solace brokers for a development
// stack (design 13; WO-09): each node answers SEMP v1 `POST /SEMP` as
// internal/fakebroker scripts it, each backend is a TCP echo, sink or
// announce service, and a control endpoint on a loopback address changes a
// node's role, activity, VPN status and failure mode while it runs, so a
// running stack can fail over.
//
// Flags (every repeatable flag may be given more than once):
//
//	-node NAME=ADDR[,option...]             a fake SEMP node on ADDR; the options
//	                                        are tls, role=ROLE, activity=TEXT (of
//	                                        the own-role virtual router) and, once
//	                                        per VPN, vpn=NAME:STATUS
//	-backend NAME=ADDR[,mode=MODE]          a TCP backend; MODE echo, sink or announce
//	-control ADDR                           the control endpoint; loopback only (required)
//	-user NAME -password-file PATH          Basic auth on every node (both or neither)
//	-tls-cert PATH -tls-key PATH            certificate for nodes with "tls"
//	-tls-self-signed                        a throw-away certificate instead
//
// Control: POST /control with a JSON body, see control.go. The fake keeps
// no real credentials: the password comes from a file, never from argv.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// run parses the flags, starts the stack and serves until SIGINT or SIGTERM.
// It returns the process exit code: 0 after a clean stop, 1 when the stack
// cannot start, 2 for a usage error.
func run(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return runUntil(ctx, args, stdout, stderr)
}

func runUntil(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	cfg, err := parseFlags(args, stderr)
	if err != nil {
		if errors.Is(err, errHelp) {
			return 0
		}
		say(stderr, "fakebroker: %v\n", err)
		return 2
	}
	return serve(ctx, cfg, stdout, stderr)
}

// serve starts the stack of a parsed config and serves until ctx ends.
func serve(ctx context.Context, cfg config, stdout, stderr io.Writer) int {
	s, err := start(cfg, stdout)
	if err != nil {
		say(stderr, "fakebroker: %v\n", err)
		return 1
	}
	defer s.close()
	<-ctx.Done()
	say(stdout, "fakebroker: stopping\n")
	return 0
}

// say writes a formatted line; a failing terminal is not worth a second error.
func say(w io.Writer, format string, a ...any) { _, _ = fmt.Fprintf(w, format, a...) }
