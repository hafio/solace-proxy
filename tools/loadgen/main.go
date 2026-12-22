// Command loadgen is the load generator of the capacity gates (WO-18,
// design 14; docs/capacity.md has the commands of L1 to L8). It holds a
// number of TCP or TLS connections open through one or more proxies, sends
// messages on them, can churn them, close all of them at once (a storm) and
// stop reading on some, and it samples the proxies' /metrics. At the end of
// -duration, or on SIGINT or SIGTERM, it writes PREFIX.json and PREFIX.md
// (-out PREFIX); PREFIX.csv holds the samples as they are taken.
//
// `loadgen -h` lists the flags.
//
// Exit codes: 0 the run worked, whatever it measured; 1 it did not (it
// could not start or write its report, or no connection was ever
// established); 2 a usage error; 3 only with -fail-on-unexpected-close,
// when an established connection was closed by the far side.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// The exit codes.
const (
	exitOK         = 0
	exitFailed     = 1
	exitUsage      = 2
	exitUnexpected = 3
)

// env is what a run takes from outside.
type env struct {
	clock          model.Clock
	stdout, stderr io.Writer
	dial           dialFunc
	client         *http.Client
	readFile       func(string) ([]byte, error)
	writeFile      func(name string, data []byte) error
	create         func(name string) (io.WriteCloser, error)
	// notify hears the events of stats.go; it is called from many
	// goroutines and must not block for long.
	notify        func(event string, n int64)
	closeWait     time.Duration // wait for the far side's end after FIN
	scrapeTimeout time.Duration // one request to an admin endpoint
}

func defaultEnv(stdout, stderr io.Writer) env {
	return env{
		clock:  model.NewSystemClock(),
		stdout: stdout,
		stderr: stderr,
		dial:   systemDial,
		// A Transport of its own: no proxy from the environment. A redirect
		// is not followed: it is not the admin endpoint's answer.
		client: &http.Client{
			Transport:     &http.Transport{},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		readFile:      os.ReadFile,
		writeFile:     func(name string, data []byte) error { return os.WriteFile(name, data, 0o644) },
		create:        func(name string) (io.WriteCloser, error) { return os.Create(name) },
		notify:        func(string, int64) {},
		closeWait:     5 * time.Second,
		scrapeTimeout: 5 * time.Second,
	}
}

func main() { os.Exit(runMain(os.Args[1:], os.Stdout, os.Stderr)) }

// runMain wires the process: signals, the real env, the exit code. The first
// signal ends the run and writes the report; a second one kills the process.
func runMain(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)
	return run(ctx, args, defaultEnv(stdout, stderr))
}

// say writes a formatted line; a failing terminal is not worth a second error.
func say(w io.Writer, format string, a ...any) { _, _ = fmt.Fprintf(w, format, a...) }

// run parses the flags, runs the load until -duration or the end of ctx and
// writes the report. It returns the exit code.
func run(ctx context.Context, args []string, e env) int {
	o, err := parseFlags(args, e.stderr)
	if errors.Is(err, errHelp) {
		return exitOK
	}
	if err != nil {
		say(e.stderr, "loadgen: %v\n", err)
		return exitUsage
	}
	r, err := load(ctx, o, e)
	if err != nil {
		say(e.stderr, "loadgen: %v\n", err)
		// The run took place: its figures are not thrown away with the files.
		if b, jsonErr := r.json(); r.Schema != 0 && jsonErr == nil {
			say(e.stderr, "loadgen: the report follows on stdout\n")
			say(e.stdout, "%s", b)
		}
		return exitFailed
	}
	c := r.Connections
	failed := 0
	for _, p := range r.Proxies {
		failed += p.Failed
	}
	say(e.stdout, "loadgen: established %d, open at end %d, unexpected closes %d, failed samples %d; report %s.json and %s.md\n",
		c.Established, c.OpenAtEnd, c.UnexpectedTotal, failed, o.out, o.out)
	switch {
	case c.Established == 0:
		say(e.stderr, "loadgen: no connection was ever established; see the errors in %s.json and check -target; "+
			"first errors: %q\n", o.out, c.FirstErrors)
		return exitFailed
	case o.failOnUnexpected && c.UnexpectedTotal > 0:
		return exitUnexpected
	}
	return exitOK
}

// load runs a parsed command line and writes the report files.
func load(ctx context.Context, o options, e env) (report, error) {
	tlsCfg, err := tlsFor(o, e.readFile)
	if err != nil {
		return report{}, err
	}
	// An address that this host does not have would fail every dial of its
	// connections and read as a lack of ports.
	for _, a := range o.sources {
		l, err := net.ListenTCP("tcp", net.TCPAddrFromAddrPort(netip.AddrPortFrom(a, 0)))
		if err != nil {
			return report{}, fmt.Errorf("-source-addr %s: %w; add the address to an interface of this host "+
				"(ip addr add) or leave the flag out", a, err)
		}
		_ = l.Close()
	}
	// The CSV is created first: a report that cannot be written is better
	// found before the run than after it.
	csv, err := e.create(o.out + ".csv")
	if err != nil {
		return report{}, fmt.Errorf("create the sample file: %w; -out must name a directory that exists and is writable", err)
	}
	st := newStats(e.notify)
	smp := newSampler(e.clock, e.client, e.scrapeTimeout, csv, e.stderr, o.metrics, st)
	// The baseline, before any connection: without it the counters of the
	// run cannot be told from those before it.
	err = smp.sample(ctx)
	if ctx.Err() != nil {
		err = fmt.Errorf("interrupted before the run started: %w", ctx.Err())
	}
	if err != nil {
		_ = csv.Close()
		return report{}, fmt.Errorf("before the first connection: %w", err)
	}
	stopSampling, sampled := make(chan struct{}), make(chan struct{})
	ticker := e.clock.NewTicker(o.sampleInterval)
	go func() {
		defer close(sampled)
		smp.run(ticker, stopSampling)
	}()

	say(e.stdout, "loadgen: %d connections to %d targets for %s\n", o.connections, len(o.targets), o.duration)
	started := e.clock.Now()
	interrupted := newEngine(o, e.clock, e.dial, tlsCfg, st, e.closeWait).run(ctx)
	ended := e.clock.Now()
	close(stopSampling)
	<-sampled

	r := buildReport(o, st, smp.proxies, started, ended, interrupted)
	// A report that cannot be rendered leaves no empty file behind.
	b, jsonErr := r.json()
	if jsonErr == nil {
		jsonErr = e.writeFile(o.out+".json", b)
	}
	err = errors.Join(
		smp.out.Flush(),
		csv.Close(),
		jsonErr,
		e.writeFile(o.out+".md", r.markdown()),
	)
	if err != nil {
		return r, fmt.Errorf("write the report: %w", err)
	}
	return r, nil
}
