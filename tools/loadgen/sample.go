package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/validate"
)

// Limits of what is taken from a proxy's admin endpoint.
const (
	maxBody     = 8 << 20
	maxReasons  = 64
	maxHashLen  = 128
	maxHashAsks = 3 // requests of /status for the hash, per endpoint
	// restartSlack is how far process_start_time_seconds may move without a
	// restart: the boot time it is computed from can shift by a second.
	restartSlack = 2
)

// The series the tool reads from /metrics.
const (
	mFDs        = "process_open_fds"
	mGoroutines = "go_goroutines"
	mMemory     = "process_resident_memory_bytes"
	mOpen       = "solace_proxy_connections_open"
	mDialErrors = "solace_proxy_dial_errors_total"
	mRejects    = "solace_proxy_connection_rejects_total"
	mStarted    = "process_start_time_seconds"
	mOwnPrefix  = "solace_proxy_"
)

const csvHeader = "time,proxy,open_fds,goroutines,memory_bytes,connections_open,dial_errors,rejects,tool_open\n"

// reading is one scrape.
type reading struct {
	fds, goroutines, memory, open float64
	started                       float64            // of the process, as a Unix time
	dialErrors, rejects           map[string]float64 // by reason

	// Which series the answer held at all.
	hasFDs, hasGoroutines, hasMemory, hasOwn bool
}

// gauge is the first, highest and last value of one figure.
type gauge struct {
	First float64 `json:"first"`
	Peak  float64 `json:"peak"`
	Last  float64 `json:"last"`
}

func (g *gauge) add(v float64, first bool) {
	if first {
		g.First = v
	}
	g.Peak = max(g.Peak, v)
	g.Last = v
}

// proxyReport is what one admin endpoint showed over the run.
type proxyReport struct {
	Endpoint   string `json:"endpoint"`
	ConfigHash string `json:"config_hash"`
	Samples    int    `json:"samples"`
	Failed     int    `json:"failed_samples"`
	LastError  string `json:"last_error,omitempty"`
	Restarts   int    `json:"restarts"`

	FDs        gauge `json:"open_fds"`
	Goroutines gauge `json:"goroutines"`
	Memory     gauge `json:"memory_bytes"`
	Open       gauge `json:"connections_open"`

	// The growth of the counters from the first sample to the last, across
	// restarts of the proxy.
	DialErrors map[string]float64 `json:"dial_errors"`
	Rejects    map[string]float64 `json:"rejects"`

	prevDial, prevRejects map[string]float64
	lastStart             float64
	asked                 int // requests of /status so far
}

// sampler reads the admin endpoints.
type sampler struct {
	clock     model.Clock
	client    *http.Client
	timeout   time.Duration // of one request
	out       *bufio.Writer // the CSV
	errw      io.Writer
	csvFailed bool
	proxies   []*proxyReport
	st        *stats
	taken     atomic.Int64
}

func newSampler(clock model.Clock, client *http.Client, timeout time.Duration, csv, errw io.Writer,
	endpoints []endpoint, st *stats) *sampler {
	s := &sampler{clock: clock, client: client, timeout: timeout, out: bufio.NewWriter(csv), errw: errw, st: st}
	for _, e := range endpoints {
		s.proxies = append(s.proxies, &proxyReport{
			Endpoint: e.String(), DialErrors: map[string]float64{}, Rejects: map[string]float64{},
		})
	}
	_, _ = s.out.WriteString(csvHeader) // bufio keeps the error for flush
	return s
}

// run samples every interval until stop is closed, then once more. Its
// samples are not cut by the end of the run: the last one comes after it.
func (s *sampler) run(ticker model.Ticker, stop <-chan struct{}) {
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			_ = s.sample(context.Background()) // failures are in the report
			return
		case <-ticker.C():
			_ = s.sample(context.Background())
		}
	}
}

func sum(m map[string]float64) float64 {
	var t float64
	for _, v := range m {
		t += v
	}
	return t
}

// grow adds to total what each counter gained since prev. A value below the
// previous one is a counter that started again from zero.
func grow(total, prev, now map[string]float64) {
	for k, v := range now {
		d := v - prev[k]
		if d < 0 {
			d = v
		}
		total[k] += d
	}
}

// add takes a good reading into the report of its proxy.
func (p *proxyReport) add(r reading) {
	first := p.Samples == 0
	p.Samples++
	switch {
	case first:
		p.prevDial, p.prevRejects = r.dialErrors, r.rejects
	case r.started > p.lastStart+restartSlack:
		p.Restarts++
		p.prevDial, p.prevRejects = nil, nil // the new process counts from zero
	}
	grow(p.DialErrors, p.prevDial, r.dialErrors)
	grow(p.Rejects, p.prevRejects, r.rejects)
	p.prevDial, p.prevRejects, p.lastStart = r.dialErrors, r.rejects, r.started
	p.FDs.add(r.fds, first)
	p.Goroutines.add(r.goroutines, first)
	p.Memory.add(r.memory, first)
	p.Open.add(r.open, first)
}

// sample reads every proxy once, all at the same time, and appends one CSV
// line per answer. It returns the failures, which are also counted.
func (s *sampler) sample(ctx context.Context) error {
	type answer struct {
		r        reading
		at       time.Time // of this scrape
		toolOpen int64
		hash     string
		err      error
	}
	got := make([]answer, len(s.proxies))
	var wg sync.WaitGroup
	for i, p := range s.proxies {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a := &got[i]
			a.r, a.err = s.scrape(ctx, p.Endpoint)
			a.at, a.toolOpen = s.clock.Now(), s.st.open.Load()
			if a.err == nil && p.ConfigHash == "" && p.asked < maxHashAsks {
				p.asked++
				a.hash = s.configHash(ctx, p.Endpoint)
			}
		}()
	}
	wg.Wait()
	var errs []error
	for i, p := range s.proxies {
		a := got[i]
		if a.err != nil {
			p.Failed++
			p.LastError = model.BrokerText(a.err.Error())
			errs = append(errs, a.err)
			continue
		}
		if a.hash != "" {
			p.ConfigHash = a.hash
		}
		p.add(a.r)
		_, _ = fmt.Fprintf(s.out, "%s,%s,%.0f,%.0f,%.0f,%.0f,%.0f,%.0f,%d\n",
			a.at.UTC().Format(time.RFC3339Nano), p.Endpoint, a.r.fds, a.r.goroutines, a.r.memory, a.r.open,
			sum(a.r.dialErrors), sum(a.r.rejects), a.toolOpen)
	}
	// The file holds every sample as it is taken.
	if err := s.out.Flush(); err != nil && !s.csvFailed {
		s.csvFailed = true
		say(s.errw, "loadgen: write the sample file: %v; the samples from here on are lost\n", err)
	}
	s.st.notify(eventSample, s.taken.Add(1))
	return errors.Join(errs...)
}

// get asks one path of an endpoint and hands the body to read.
func (s *sampler) get(ctx context.Context, endpoint, path string, read func(io.Reader) error) error {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	// The endpoint passed parseEndpoint, so the URL is well formed.
	req := (&http.Request{Method: http.MethodGet, URL: adminURL(endpoint, path), Header: http.Header{}}).WithContext(ctx)
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("get %s from %s: %w", path, endpoint, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("get %s from %s: status %d", path, endpoint, resp.StatusCode)
	}
	if err := read(io.LimitReader(resp.Body, maxBody)); err != nil {
		return fmt.Errorf("read %s of %s: %w", path, endpoint, err)
	}
	return nil
}

// scrape reads /metrics. An answer without the series that every
// solace-proxy exports is a failure and not a reading of zeros.
func (s *sampler) scrape(ctx context.Context, endpoint string) (reading, error) {
	r := reading{dialErrors: map[string]float64{}, rejects: map[string]float64{}}
	err := s.get(ctx, endpoint, "/metrics", func(body io.Reader) error {
		lines := bufio.NewScanner(body)
		for lines.Scan() {
			r.add(lines.Text())
		}
		return lines.Err()
	})
	if err != nil {
		return r, err
	}
	// connections_open and the counters by reason appear with their first
	// connection only, so they are not asked for.
	for _, want := range []struct {
		seen bool
		name string
	}{{r.hasFDs, mFDs}, {r.hasGoroutines, mGoroutines}, {r.hasMemory, mMemory}, {r.hasOwn, mOwnPrefix + " series"}} {
		if !want.seen {
			return r, fmt.Errorf("the answer of %s holds no %s: is this the admin endpoint of a solace-proxy?",
				endpoint, want.name)
		}
	}
	return r, nil
}

// configHash returns the config_hash of /status, or "" when it cannot be
// read or is not a short hex string.
func (s *sampler) configHash(ctx context.Context, endpoint string) string {
	var doc struct {
		ConfigHash string `json:"config_hash"`
	}
	err := s.get(ctx, endpoint, "/status", func(body io.Reader) error { return json.NewDecoder(body).Decode(&doc) })
	if err != nil || len(doc.ConfigHash) > maxHashLen || strings.Trim(doc.ConfigHash, "0123456789abcdefABCDEF") != "" {
		return ""
	}
	return doc.ConfigHash
}

// add takes one line of the Prometheus text format into the reading.
func (r *reading) add(line string) {
	space := strings.LastIndexByte(line, ' ')
	if space < 0 || strings.HasPrefix(line, "#") {
		return
	}
	v, err := strconv.ParseFloat(line[space+1:], 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return
	}
	name, labels, _ := strings.Cut(line[:space], "{")
	r.hasOwn = r.hasOwn || strings.HasPrefix(name, mOwnPrefix)
	switch name {
	case mFDs:
		r.fds, r.hasFDs = v, true
	case mGoroutines:
		r.goroutines, r.hasGoroutines = v, true
	case mMemory:
		r.memory, r.hasMemory = v, true
	case mStarted:
		r.started = v
	case mOpen:
		r.open += v // one series per listener
	case mDialErrors:
		addReason(r.dialErrors, labels, v)
	case mRejects:
		addReason(r.rejects, labels, v)
	}
}

// addReason adds v under the reason label; reasons are the proxy's fixed
// words, so anything else is left out.
func addReason(m map[string]float64, labels string, v float64) {
	_, rest, ok := strings.Cut(labels, `reason="`)
	if !ok {
		return
	}
	reason, _, _ := strings.Cut(rest, `"`)
	if validate.Name("reason", reason) != nil {
		return
	}
	if _, known := m[reason]; !known && len(m) == maxReasons {
		return
	}
	m[reason] += v
}

// adminURL is the URL of a path on an admin endpoint: plain HTTP (design 9).
func adminURL(endpoint, path string) *url.URL {
	return &url.URL{Scheme: "http", Host: endpoint, Path: path}
}
