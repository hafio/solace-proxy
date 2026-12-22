package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/hafio/solace-proxy/internal/validate"
)

var errHelp = errors.New("help requested")

// Bounds of the repeatable and numeric flags.
const (
	maxTargets     = 64
	maxSources     = 256
	maxEndpoints   = 16
	maxConnections = 1000000
	minMsgSize     = 8 // the send time travels in the first 8 bytes
	maxMsgSize     = 65536
	maxRun         = 720 * time.Hour
)

// What the peer is expected to do, the -expect words.
const (
	expectEcho     = "echo"     // a backend that writes back what it reads
	expectAnnounce = "announce" // a backend that writes its node name and a newline
	expectNone     = "none"     // a backend that writes nothing
)

// The close words of -churn-close and -storm-close.
const (
	closeFIN   = "fin"
	closeReset = "reset"
)

// endpoint is one host and port as given.
type endpoint struct{ host, port string }

func (e endpoint) String() string { return net.JoinHostPort(e.host, e.port) }

// options is the validated command line.
type options struct {
	targets []endpoint
	sources []netip.Addr
	metrics []endpoint

	connections int
	ramp        int // new connections per second; 0 starts all at once

	useTLS   bool
	sni      string
	caFile   string
	insecure bool

	expect      string
	msgSize     int
	msgInterval time.Duration

	churn      int // percent of -connections closed and reopened per minute
	churnClose string

	stormAt     time.Duration
	stormClose  string
	stormSpread time.Duration

	stall      int
	stallAfter time.Duration

	connectTimeout time.Duration
	settle         time.Duration
	retryDelay     time.Duration
	duration       time.Duration
	sampleInterval time.Duration

	out              string // path prefix of the report files
	failOnUnexpected bool
}

// multiFlag collects a repeatable flag.
type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, " ") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

// rawFlags holds the texts that internal/validate checks.
type rawFlags struct {
	targets, sources, metrics multiFlag

	connections, ramp, msgSize, churn, stall string
	msgInterval, stormAt, stormSpread        string
	stallAfter, connectTimeout, settle       string
	retryDelay, duration, sampleInterval     string
}

func parseFlags(args []string, stderr io.Writer) (options, error) {
	var (
		o options
		r rawFlags
	)
	fs := flag.NewFlagSet("loadgen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Var(&r.targets, "target", "HOST:PORT of a proxy listener (repeatable, required)")
	fs.Var(&r.sources, "source-addr", "local IP address to connect from (repeatable)")
	fs.Var(&r.metrics, "metrics", "HOST:PORT of a proxy admin endpoint to sample (repeatable)")
	fs.StringVar(&r.connections, "connections", "100", "connections held open")
	fs.StringVar(&r.ramp, "ramp", "500", "new connections per second at the start; 0 starts all at once")
	fs.BoolVar(&o.useTLS, "tls", false, "speak TLS to the backend behind the proxy")
	fs.StringVar(&o.sni, "sni", "", "server name sent and verified (needs -tls); default: the target host")
	fs.StringVar(&o.caFile, "tls-ca", "", "absolute path of a PEM CA file (needs -tls)")
	fs.BoolVar(&o.insecure, "tls-insecure-skip-verify", false, "do not verify the server certificate (needs -tls)")
	fs.StringVar(&o.expect, "expect", expectEcho, "what the backend does: echo, announce or none")
	fs.StringVar(&r.msgSize, "msg-size", "256", "bytes per message, 8 to 65536")
	fs.StringVar(&r.msgInterval, "msg-interval", "10s", "time between messages of a connection; 0 sends no further ones")
	fs.StringVar(&r.churn, "churn", "0", "percent of -connections closed and reopened per minute, 0 to 6000")
	fs.StringVar(&o.churnClose, "churn-close", closeFIN, "how churn closes: fin or reset")
	fs.StringVar(&r.stormAt, "storm-at", "0", "when to close every connection at once, from the start; 0: no storm")
	fs.StringVar(&o.stormClose, "storm-close", closeReset, "how the storm closes: reset or fin")
	fs.StringVar(&r.stormSpread, "storm-spread", "0", "window over which the reconnects after the storm are spread")
	fs.StringVar(&r.stall, "stall", "0", "connections that stop reading")
	fs.StringVar(&r.stallAfter, "stall-after", "5s", "time after establishment at which a stalled connection stops reading")
	fs.StringVar(&r.connectTimeout, "connect-timeout", "30s", "limit for connect, TLS handshake and confirmation")
	fs.StringVar(&r.settle, "settle", "2s", "with -expect none: a connection open this long counts as established")
	fs.StringVar(&r.retryDelay, "retry-delay", "1s", "pause before a failed or lost connection is opened again")
	fs.StringVar(&r.duration, "duration", "1m", "length of the run, ramp included")
	fs.StringVar(&r.sampleInterval, "sample-interval", "5s", "time between /metrics samples (needs -metrics)")
	fs.StringVar(&o.out, "out", "", "absolute path prefix of the report: PREFIX.json, PREFIX.md, PREFIX.csv (required)")
	fs.BoolVar(&o.failOnUnexpected, "fail-on-unexpected-close", false, "exit 3 when an established connection was closed by the far side")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return options{}, errHelp
		}
		return options{}, err
	}
	if fs.NArg() > 0 {
		return options{}, fmt.Errorf("unexpected argument %q: every setting is a flag", fs.Arg(0))
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if err := o.fill(r); err != nil {
		return options{}, err
	}
	if err := o.check(set); err != nil {
		return options{}, err
	}
	return o, nil
}

// fill validates every value by itself through internal/validate.
func (o *options) fill(r rawFlags) error {
	var errs []error
	keep := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}
	number := func(name, v string, lo, hi int64) int {
		n, err := validate.Int(name, v, validate.IntRange{Min: lo, Max: hi})
		keep(err)
		return int(n)
	}
	dur := func(name, v string, lo, hi time.Duration, zero bool) time.Duration {
		d, err := validate.Duration(name, v, validate.DurationRange{Min: lo, Max: hi, AllowZero: zero})
		keep(err)
		return d
	}
	list := func(name string, values []string, most int) []endpoint {
		if len(values) > most {
			keep(fmt.Errorf("%s is given %d times: at most %d are allowed", name, len(values), most))
			return nil
		}
		var out []endpoint
		for i, v := range values {
			e, err := parseEndpoint(name+"["+strconv.Itoa(i)+"]", v)
			keep(err)
			out = append(out, e)
		}
		return out
	}
	o.targets = list("-target", r.targets, maxTargets)
	o.metrics = list("-metrics", r.metrics, maxEndpoints)
	if len(r.sources) > maxSources {
		keep(fmt.Errorf("-source-addr is given %d times: at most %d are allowed", len(r.sources), maxSources))
	}
	for i, v := range r.sources {
		a, err := parseSource("-source-addr["+strconv.Itoa(i)+"]", v)
		keep(err)
		o.sources = append(o.sources, a)
	}
	o.connections = number("-connections", r.connections, 1, maxConnections)
	o.ramp = number("-ramp", r.ramp, 0, maxConnections)
	o.msgSize = number("-msg-size", r.msgSize, minMsgSize, maxMsgSize)
	o.churn = number("-churn", r.churn, 0, 6000)
	o.stall = number("-stall", r.stall, 0, maxConnections)
	o.msgInterval = dur("-msg-interval", r.msgInterval, time.Millisecond, time.Hour, true)
	o.stormAt = dur("-storm-at", r.stormAt, time.Millisecond, maxRun, true)
	o.stormSpread = dur("-storm-spread", r.stormSpread, time.Millisecond, time.Hour, true)
	o.stallAfter = dur("-stall-after", r.stallAfter, time.Millisecond, time.Hour, false)
	o.connectTimeout = dur("-connect-timeout", r.connectTimeout, 100*time.Millisecond, 5*time.Minute, false)
	o.settle = dur("-settle", r.settle, time.Millisecond, time.Minute, false)
	o.retryDelay = dur("-retry-delay", r.retryDelay, time.Millisecond, time.Minute, false)
	o.duration = dur("-duration", r.duration, time.Millisecond, maxRun, false)
	o.sampleInterval = dur("-sample-interval", r.sampleInterval, 10*time.Millisecond, time.Hour, false)
	keep(validate.Enum("-expect", o.expect, expectEcho, expectAnnounce, expectNone))
	keep(validate.Enum("-churn-close", o.churnClose, closeFIN, closeReset))
	keep(validate.Enum("-storm-close", o.stormClose, closeReset, closeFIN))
	if o.sni != "" {
		keep(validate.ServerName("-sni", o.sni))
	}
	if o.caFile != "" {
		keep(validate.FilePath("-tls-ca", o.caFile))
	}
	if o.out != "" {
		keep(validate.FilePath("-out", o.out))
	}
	return errors.Join(errs...)
}

// check holds the rules that span flags; set names the flags that were given.
func (o *options) check(set map[string]bool) error {
	needs := func(flagName, other string, ok bool) error {
		if set[flagName] && !ok {
			return fmt.Errorf("-%s needs %s", flagName, other)
		}
		return nil
	}
	var errs []error
	if len(o.targets) == 0 {
		errs = append(errs, errors.New("at least one -target is required, for example -target 192.0.2.10:55555"))
	}
	if o.out == "" {
		errs = append(errs, errors.New("-out is required: the absolute path prefix of the report files"))
	}
	errs = append(errs,
		needs("sni", "-tls", o.useTLS),
		needs("tls-ca", "-tls", o.useTLS),
		needs("tls-insecure-skip-verify", "-tls", o.useTLS),
		needs("churn-close", "-churn above 0", o.churn > 0),
		needs("storm-close", "-storm-at", o.stormAt > 0),
		needs("storm-spread", "-storm-at", o.stormAt > 0),
		needs("stall-after", "-stall above 0", o.stall > 0),
		needs("settle", "-expect none", o.expect == expectNone),
		needs("sample-interval", "-metrics", len(o.metrics) > 0),
	)
	if o.insecure && o.caFile != "" {
		errs = append(errs, errors.New("-tls-ca and -tls-insecure-skip-verify are alternatives: give one"))
	}
	if o.stall > o.connections {
		errs = append(errs, fmt.Errorf("-stall %d is above -connections %d", o.stall, o.connections))
	}
	if o.stall > 0 && o.stallAfter >= o.duration {
		errs = append(errs, fmt.Errorf("-stall-after %s is not before the end of the run, -duration %s", o.stallAfter, o.duration))
	}
	if o.stall > 0 && (o.expect != expectEcho || o.msgInterval == 0) {
		errs = append(errs, errors.New("-stall needs -expect echo and -msg-interval above 0: a connection that "+
			"receives nothing cannot stall"))
	}
	if o.stormAt >= o.duration && o.stormAt > 0 {
		errs = append(errs, fmt.Errorf("-storm-at %s is not before the end of the run, -duration %s", o.stormAt, o.duration))
	}
	return errors.Join(errs...)
}

// parseEndpoint splits HOST:PORT and checks both parts.
func parseEndpoint(field, v string) (endpoint, error) {
	host, port, err := net.SplitHostPort(v)
	if err != nil {
		return endpoint{}, validate.NewError(field, v, "not HOST:PORT", "write a host or IP address and a port, IPv6 in brackets")
	}
	if err := validate.Host(field, host); err != nil {
		return endpoint{}, err
	}
	if _, err := validate.Port(field, port); err != nil {
		return endpoint{}, err
	}
	return endpoint{host: host, port: port}, nil
}

// parseSource checks a source address: an IP literal.
func parseSource(field, v string) (netip.Addr, error) {
	if err := validate.Host(field, v); err != nil {
		return netip.Addr{}, err
	}
	a, err := netip.ParseAddr(v)
	if err != nil {
		return netip.Addr{}, validate.NewError(field, v, "not an IP address", "write an address of this host")
	}
	return a, nil
}
