package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/validate"
)

const (
	// maxHello bounds the bytes kept of one ClientHello: a TLS record is at
	// most 16 KiB plus its 5-byte header.
	maxHello   = 16384 + 5 + 512
	dumpSuffix = ".test"
)

// errStopHandshake ends the handshake once the ClientHello has been read.
var errStopHandshake = errors.New("labcapture: ClientHello read, handshake stopped")

// recConn keeps the first bytes read from a connection.
type recConn struct {
	net.Conn
	buf bytes.Buffer
}

func (r *recConn) Read(p []byte) (int, error) {
	n, err := r.Conn.Read(p)
	if room := maxHello - r.buf.Len(); n > 0 && room > 0 {
		r.buf.Write(p[:min(n, room)])
	}
	return n, err
}

type sniServer struct {
	e     env
	reset bool
	dump  string
	label string
	seq   atomic.Int64
}

func runSNIListen(ctx context.Context, e env, args []string) error {
	var bind, dump, label string
	var reset bool
	fs := newFlagSet("sni-listen", e.errw)
	fs.StringVar(&bind, "bind", "", "IP:PORT to listen on (required)")
	fs.BoolVar(&reset, "reset", false, "reset every connection right after the accept")
	fs.StringVar(&dump, "dump", "", "absolute path of a directory for the raw ClientHello bytes (with -label)")
	fs.StringVar(&label, "label", "", "the client API the fixture is for, such as jcsmp (with -dump)")
	if err := parseFlags(fs, args); err != nil {
		return err
	}
	if bind == "" {
		return usagef("-bind is required, for example -bind 0.0.0.0:55443")
	}
	ap, err := validate.BindAddr("-bind", bind)
	if err != nil {
		return &usageError{err: err}
	}
	if (dump == "") != (label == "") {
		return usagef("-dump and -label go together: give both to write fixtures, or neither")
	}
	if dump != "" {
		if err := firstError(validate.FilePath("-dump", dump), validate.Name("-label", label)); err != nil {
			return &usageError{err: err}
		}
		if err := os.MkdirAll(dump, 0o700); err != nil {
			return fmt.Errorf("create the dump directory %q: %w; check its parent and the permissions", dump, err)
		}
	}
	ln, err := e.listen("tcp", ap.String())
	if err != nil {
		return fmt.Errorf("listen on %s: %w; check that the address is free and belongs to this host", ap, err)
	}
	s := &sniServer{e: e, reset: reset, dump: dump, label: label}
	e.out.printf("sni-listen: listening on %s\n", ln.Addr())
	return serve(ctx, ln, func(_ context.Context, c net.Conn) { s.handle(c) })
}

// serve accepts connections until ctx ends, runs handle for each in its own
// goroutine and, at the end, closes the listener and every open connection
// and waits for the handlers. The handlers get a context of serve's own,
// cancelled before the wait, so that a failed Accept also ends the work
// that waits on a broker (an upstream leg held open).
func serve(ctx context.Context, ln net.Listener, handle func(context.Context, net.Conn)) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var (
		mu     sync.Mutex
		open   = map[net.Conn]struct{}{}
		wg     sync.WaitGroup
		closed bool
	)
	shutdown := func() {
		mu.Lock()
		closed = true
		_ = ln.Close()
		for c := range open {
			_ = c.Close()
		}
		mu.Unlock()
	}
	stop := context.AfterFunc(ctx, shutdown)
	defer stop()
	for {
		c, err := ln.Accept()
		if err != nil {
			mu.Lock()
			done := closed
			mu.Unlock()
			shutdown()
			cancel()
			wg.Wait()
			if done {
				return nil
			}
			return fmt.Errorf("accept failed: %w; the listener is closed, start the mode again", err)
		}
		mu.Lock()
		if closed {
			mu.Unlock()
			_ = c.Close()
			continue
		}
		open[c] = struct{}{}
		mu.Unlock()
		wg.Add(1)
		go func() {
			defer wg.Done()
			handle(ctx, c)
			mu.Lock()
			delete(open, c)
			mu.Unlock()
		}()
	}
}

// abort closes c with a reset where the connection is TCP.
func abort(c net.Conn) {
	if tc, ok := c.(*net.TCPConn); ok {
		_ = tc.SetLinger(0)
	}
	_ = c.Close()
}

func (s *sniServer) handle(c net.Conn) {
	peer := c.RemoteAddr()
	if s.reset {
		abort(c)
		s.e.out.printf("sni-listen: %s reset\n", peer)
		return
	}
	defer func() { _ = c.Close() }()
	_ = c.SetDeadline(s.e.clock.Now().Add(s.e.helloWait))
	rc := &recConn{Conn: c}
	var (
		called bool
		name   string
		alpn   []string
	)
	conf := &tls.Config{
		GetConfigForClient: func(h *tls.ClientHelloInfo) (*tls.Config, error) {
			called, name, alpn = true, h.ServerName, slices.Clone(h.SupportedProtos)
			return nil, errStopHandshake
		},
	}
	err := tls.Server(rc, conf).Handshake()
	var rhe tls.RecordHeaderError
	switch {
	case called:
		s.report(peer, rc, name, alpn)
	case errors.As(err, &rhe):
		s.e.out.printf("sni-listen: %s not TLS\n", peer)
	default:
		s.e.out.printf("sni-listen: %s no ClientHello: %s\n", peer, model.BrokerText(fmt.Sprint(err)))
	}
}

func (s *sniServer) report(peer net.Addr, rc *recConn, name string, alpn []string) {
	protos := make([]string, len(alpn))
	for i, p := range alpn {
		protos[i] = strconv.QuoteToASCII(model.SNIText(p))
	}
	shown := "no SNI"
	if name != "" {
		shown = "sni=" + strconv.QuoteToASCII(model.SNIText(name))
	}
	s.e.out.printf("sni-listen: %s %s alpn=[%s]\n", peer, shown, strings.Join(protos, ","))
	if s.dump == "" {
		return
	}
	if name != "" && !strings.HasSuffix(strings.ToLower(name), dumpSuffix) {
		s.e.out.printf("sni-listen: %s dump refused: the SNI name does not end in %s, so the fixture would hold a real host name; "+
			"point the client at a %s name through its hosts file\n", peer, dumpSuffix, dumpSuffix)
		return
	}
	path, err := s.dumpFile(firstRecord(rc.buf.Bytes()))
	if err != nil {
		s.e.out.printf("sni-listen: %s dump failed: %v; check the free space and the permissions of the dump directory\n", peer, err)
		return
	}
	s.e.out.printf("sni-listen: %s dumped %s\n", peer, path)
}

// dumpFile writes data to the next free <label>-<n>.clienthello: a fixture of
// an earlier run, or of an earlier client setting, is never overwritten.
func (s *sniServer) dumpFile(data []byte) (string, error) {
	for {
		path := filepath.Join(s.dump, fmt.Sprintf("%s-%d.clienthello", s.label, s.seq.Add(1)))
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(data)
		return path, errors.Join(err, f.Close())
	}
}

// firstRecord cuts b to the first TLS record: its 5-byte header says how
// long it is. A buffer too short for that is returned whole.
func firstRecord(b []byte) []byte {
	if len(b) >= 5 {
		if n := 5 + int(binary.BigEndian.Uint16(b[3:5])); n <= len(b) {
			return b[:n]
		}
	}
	return b
}
