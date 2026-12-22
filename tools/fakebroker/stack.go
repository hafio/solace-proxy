package main

import (
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/secret"
)

// stack is the running set: nodes, backends and the control endpoint.
type stack struct {
	nodes    map[string]*fakebroker.Node
	backends []*fakebroker.Backend
	control  *http.Server
	ctlAddr  net.Addr
	// addrs of the nodes and backends, by name, as bound.
	nodeAddrs    map[string]net.Addr
	backendAddrs map[string]net.Addr
}

// start binds every listener first, so a bad address fails the run before
// anything serves, then starts the nodes, backends and control endpoint. It
// prints one line per listener to stdout.
func start(cfg config, stdout io.Writer) (*stack, error) {
	clock := model.NewSystemClock()
	tlsCfg, err := tlsConfig(cfg, clock)
	if err != nil {
		return nil, err
	}
	auth, err := authFrom(cfg)
	if err != nil {
		return nil, err
	}
	s := &stack{
		nodes: map[string]*fakebroker.Node{}, nodeAddrs: map[string]net.Addr{},
		backendAddrs: map[string]net.Addr{},
	}
	var listeners []net.Listener
	listen := func(what, addr string) (net.Listener, error) {
		l, err := net.Listen("tcp", addr)
		if err != nil {
			for _, o := range listeners {
				_ = o.Close()
			}
			return nil, fmt.Errorf("listen for %s on %s: %w (is the port free, and is the address one of this host's?)", what, addr, err)
		}
		listeners = append(listeners, l)
		return l, nil
	}
	nodeL := make([]net.Listener, len(cfg.nodes))
	for i, n := range cfg.nodes {
		if nodeL[i], err = listen("node "+n.name, n.addr.String()); err != nil {
			return nil, err
		}
	}
	backendL := make([]net.Listener, len(cfg.backends))
	for i, b := range cfg.backends {
		if backendL[i], err = listen("backend "+b.name, b.addr.String()); err != nil {
			return nil, err
		}
	}
	ctlL, err := listen("the control endpoint", cfg.control.String())
	if err != nil {
		return nil, err
	}

	for i, n := range cfg.nodes {
		var nc *tls.Config
		if n.tls {
			nc = tlsCfg
		}
		node := fakebroker.New(clock, nc)
		node.Update(func(sc *fakebroker.Script) {
			sc.Redundancy = fakebroker.NewRedundancy(n.role)
			sc.Auth = auth
			if n.activity != "" {
				_, other := ownOther(sc.Redundancy)
				sc.Redundancy.SetActivities(n.activity, other)
			}
			for _, v := range n.vpns {
				sc.VPNs = append(sc.VPNs, fakebroker.NewVPN(v.name, v.status))
			}
		})
		_ = node.Start(nodeL[i]) // fails only on a closed node; this one is new
		s.nodes[n.name] = node
		s.nodeAddrs[n.name] = nodeL[i].Addr()
		scheme := "http"
		if n.tls {
			scheme = "https"
		}
		say(stdout, "node %s %s://%s role %s\n", n.name, scheme, nodeL[i].Addr(), n.role)
	}
	for i, b := range cfg.backends {
		be := fakebroker.NewBackend(b.mode, b.name)
		be.Start(backendL[i])
		s.backends = append(s.backends, be)
		s.backendAddrs[b.name] = backendL[i].Addr()
		say(stdout, "backend %s tcp://%s mode %s\n", b.name, backendL[i].Addr(), b.mode)
	}
	ctlPort := strconv.Itoa(ctlL.Addr().(*net.TCPAddr).Port)
	s.control = &http.Server{
		Handler:           newController(s.nodes, ctlPort),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       10 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          log.New(io.Discard, "", 0),
	}
	s.ctlAddr = ctlL.Addr()
	go func() { _ = s.control.Serve(ctlL) }() // ends with an error on close
	say(stdout, "control http://%s/control\n", ctlL.Addr())
	return s, nil
}

// close stops everything.
func (s *stack) close() {
	if s.control != nil {
		_ = s.control.Close()
	}
	for _, n := range s.nodes {
		_ = n.Close()
	}
	for _, b := range s.backends {
		_ = b.Close()
	}
}

// tlsConfig builds the certificate for nodes that ask for tls: from files,
// or a throw-away one. It returns nil when no node asks for tls.
func tlsConfig(cfg config, clock model.Clock) (*tls.Config, error) {
	asked := false
	var names []string
	for _, n := range cfg.nodes {
		asked = asked || n.tls
		names = append(names, n.addr.Addr().String())
	}
	if !asked {
		return nil, nil
	}
	var cert tls.Certificate
	var err error
	if cfg.selfSigned {
		cert, _, err = fakebroker.SelfSignedCert(clock, append(names, "localhost")...)
	} else {
		cert, err = tls.LoadX509KeyPair(cfg.tlsCert, cfg.tlsKey)
		if err != nil {
			err = fmt.Errorf("load the node certificate from %s and %s: %w", cfg.tlsCert, cfg.tlsKey, err)
		}
	}
	if err != nil {
		return nil, err
	}
	return &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}, nil
}

// authFrom reads the password file (through internal/secret: size, mode and
// content checks) and returns the Basic-auth script every node starts with.
func authFrom(cfg config) (fakebroker.Auth, error) {
	if cfg.user == "" {
		return fakebroker.Auth{}, nil
	}
	pw, err := secret.LoadFile(cfg.passwordFile)
	if err != nil {
		return fakebroker.Auth{}, fmt.Errorf("read -password-file: %w", err)
	}
	return fakebroker.Auth{Required: true, Username: cfg.user, Password: pw.Reveal()}, nil
}
