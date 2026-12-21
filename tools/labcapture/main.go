// Command labcapture is the lab capture tool of the lab spike (WO-04,
// docs/plan/lab-spike.md): it records what real brokers answer, so that the
// design's [LAB] items can be settled, and it never touches a broker beyond
// what the proxy itself would do.
//
// Modes (every setting is a flag; `labcapture <mode> -h` lists them):
//
//	capture      -config F -label L -out D [-every T -for T] [-count N]
//	tcp-probe    -config F -label L -out D [-every T -for T]
//	rest-probe   -config F -label L -out D [-every T -for T]
//	sni-listen   -bind A [-reset] [-dump D -label L]
//	forward      -bind A -to HOST:PORT [-transparent [-skip-option]]
//	scrub        -map F -in D -out D
//
// capture asks exactly the two SEMP v1 requests of the proxy (P1 and P2a,
// design 4.1) of every node and follows the paging cookie with the proxy's
// own cookie check; -count is the one variation, for capture C9. Credentials
// come from files, are masked in everything stored and are never printed.
// The tool sends no VPN name to a broker. The captures are written outside
// the repo; scrub turns them into fixtures that may be committed.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/signal"
	"sort"
	"sync"
	"syscall"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/proxy"
	"github.com/hafio/solace-proxy/internal/secret"
)

// output is the stdout of the tool; lines from several goroutines never mix.
type output struct {
	mu sync.Mutex
	w  io.Writer
}

func (o *output) printf(format string, a ...any) {
	o.mu.Lock()
	defer o.mu.Unlock()
	_, _ = fmt.Fprintf(o.w, format, a...)
}

// env holds everything a mode takes from outside, so that the tests need
// neither a capability nor a broker: the clock, the credential loader, the
// resolver and dialer of forward, the listener factory and the platform's
// transparent-socket options. Timings are fields so that tests can shorten
// them.
type env struct {
	clock       model.Clock
	out         *output
	errw        io.Writer
	loadSecret  func(path string) (secret.Secret, error)
	resolver    model.Resolver
	dialer      model.Dialer
	listen      func(network, address string) (net.Listener, error)
	dialTCP     func(ctx context.Context, address string) (net.Conn, error)
	transparent func() (transparentOptions, optionSetter, error)
	scrubFS     func(dir string) fs.FS
	scrubMkdir  func(path string, perm os.FileMode) error
	scrubWrite  func(name string, data []byte, perm os.FileMode) error

	requestWait   time.Duration // one SEMP or REST request, whole
	firstByteWait time.Duration // tcp-probe wait for bytes from the peer
	helloWait     time.Duration // sni-listen wait for a ClientHello
	dialWait      time.Duration // forward upstream dial
}

func defaultEnv(stdout, stderr io.Writer) env {
	return env{
		clock:         model.NewSystemClock(),
		out:           &output{w: stdout},
		errw:          stderr,
		loadSecret:    secret.LoadFile,
		resolver:      net.DefaultResolver,
		dialer:        proxy.NewDialer(),
		listen:        net.Listen,
		dialTCP:       dialWithin(3 * time.Second),
		transparent:   platformTransparent,
		scrubFS:       os.DirFS,
		scrubMkdir:    os.MkdirAll,
		scrubWrite:    os.WriteFile,
		requestWait:   30 * time.Second,
		firstByteWait: 500 * time.Millisecond,
		helloWait:     5 * time.Second,
		dialWait:      10 * time.Second,
	}
}

// dialWithin returns the tcp-probe dial: a plain net.Dialer with a timeout.
func dialWithin(d time.Duration) func(ctx context.Context, address string) (net.Conn, error) {
	return func(ctx context.Context, address string) (net.Conn, error) {
		dialer := net.Dialer{Timeout: d}
		return dialer.DialContext(ctx, "tcp", address)
	}
}

func main() { os.Exit(runMain(os.Args[1:], os.Stdout, os.Stderr)) }

// runMain wires the process: signals, the real env, the exit code.
func runMain(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return run(ctx, args, defaultEnv(stdout, stderr))
}

// usageError is a mistake in the command line: exit code 2.
type usageError struct{ err error }

func (u *usageError) Error() string { return u.err.Error() }
func (u *usageError) Unwrap() error { return u.err }

func usagef(format string, a ...any) error { return &usageError{err: fmt.Errorf(format, a...)} }

var errHelp = errors.New("help requested")

type modeFunc func(ctx context.Context, e env, args []string) error

func modes() map[string]modeFunc {
	return map[string]modeFunc{
		"capture":    runCapture,
		"tcp-probe":  runTCPProbe,
		"rest-probe": runRESTProbe,
		"sni-listen": runSNIListen,
		"forward":    runForward,
		"scrub":      runScrub,
	}
}

// run dispatches to a mode and returns the exit code: 0 after a clean stop,
// 1 when a mode cannot start or fails, 2 for a usage error.
func run(ctx context.Context, args []string, e env) int {
	table := modes()
	if len(args) == 0 || args[0] == "-h" || args[0] == "-help" || args[0] == "--help" {
		usage(e.errw, table)
		if len(args) == 0 {
			return 2
		}
		return 0
	}
	fn, ok := table[args[0]]
	if !ok {
		_, _ = fmt.Fprintf(e.errw, "labcapture: unknown mode %q\n", args[0])
		usage(e.errw, table)
		return 2
	}
	err := fn(ctx, e, args[1:])
	var ue *usageError
	switch {
	case err == nil, errors.Is(err, errHelp):
		return 0
	case errors.As(err, &ue):
		_, _ = fmt.Fprintf(e.errw, "labcapture %s: %v\n", args[0], err)
		return 2
	default:
		_, _ = fmt.Fprintf(e.errw, "labcapture %s: %v\n", args[0], err)
		return 1
	}
}

func usage(w io.Writer, table map[string]modeFunc) {
	names := make([]string, 0, len(table))
	for n := range table {
		names = append(names, n)
	}
	sort.Strings(names)
	_, _ = fmt.Fprintln(w, "usage: labcapture <mode> [flags]; `labcapture <mode> -h` lists the flags of a mode")
	for _, n := range names {
		_, _ = fmt.Fprintf(w, "  %s\n", n)
	}
}

// newFlagSet returns the flag set of a mode, writing its messages to errw.
func newFlagSet(mode string, errw io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet("labcapture "+mode, flag.ContinueOnError)
	fs.SetOutput(errw)
	return fs
}

// parseFlags parses args; a help request is errHelp, any other mistake a
// usageError, and a leftover argument too (every setting is a flag).
func parseFlags(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return errHelp
		}
		return &usageError{err: err}
	}
	if fs.NArg() > 0 {
		return usagef("unexpected argument %q: every setting is a flag", fs.Arg(0))
	}
	return nil
}
