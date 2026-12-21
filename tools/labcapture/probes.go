package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"sync"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/proxy"
)

// The tcp-probe outcomes (lab-spike.md section 3).
const (
	outcomeRefused  = "refused"
	outcomeAccepted = "accepted"
	outcomeClosed   = "closed-after-accept"
	outcomeTimeout  = "timeout"
	outcomeError    = "error"
)

// restProbePath and restProbeBody are the constant publish of rest-probe: a
// topic and a payload that nothing supplied by a user reaches.
const (
	restProbePath = "/labcapture/probe"
	restProbeBody = "labcapture probe"
	maxRESTBody   = 4096
)

// target is one client port of one VPN on one node.
type target struct {
	vpn  vpnConf
	port portConf
}

func targets(cfg labConfig, keep func(portConf) bool) []target {
	var out []target
	for _, v := range cfg.VPNs {
		for _, p := range v.Ports {
			if keep(p) {
				out = append(out, target{vpn: v, port: p})
			}
		}
	}
	return out
}

type tcpRecord struct {
	Time           string `json:"time"`
	Run            int    `json:"run"`
	Node           string `json:"node"`
	VPN            string `json:"vpn"`
	Service        string `json:"service"`
	Port           int    `json:"port"`
	Outcome        string `json:"outcome"`
	PeerSendsFirst bool   `json:"peer_sends_first"`
	FirstBytes     int    `json:"first_bytes,omitempty"`
	DurationUS     int64  `json:"duration_us"`
	Error          string `json:"error,omitempty"`
}

func runTCPProbe(ctx context.Context, e env, args []string) error {
	f, err := parseRunFlags("tcp-probe", args, e.errw, false)
	if err != nil {
		return err
	}
	cfg, err := loadConfig(f.config)
	if err != nil {
		return err
	}
	list := targets(cfg, func(portConf) bool { return true })
	if len(list) == 0 {
		return errors.New("no client port is listed in lab.json (vpns[].ports); list the client ports to probe")
	}
	s, err := newSession(e, "tcp-probe", f, cfg)
	if err != nil {
		return err
	}
	atNodes(cfg, func(_ int, n nodeConf) {
		repeat(ctx, e, f.every, f.forDur, func(run int) {
			s.noteRun(n.Name, run)
			recs := make([]tcpRecord, len(list))
			var wg sync.WaitGroup
			for i, t := range list {
				wg.Add(1)
				go func() {
					defer wg.Done()
					recs[i] = probeTCP(ctx, e, run, n, t)
				}()
			}
			wg.Wait()
			at := e.clock.Now()
			s.write(at, fileEntry{Run: run, Node: n.Name, Kind: "tcp"}, recs)
			for _, r := range recs {
				e.out.printf("tcp-probe: %s %s %s port %d %s\n", r.Node, r.VPN, r.Service, r.Port, r.Outcome)
			}
		})
	})
	return s.finish()
}

// probeTCP connects to one client port and reads what the peer does next.
func probeTCP(ctx context.Context, e env, run int, n nodeConf, t target) tcpRecord {
	start := e.clock.Now()
	rec := tcpRecord{
		Time: start.UTC().Format(timeLayout), Run: run, Node: n.Name, VPN: t.vpn.Name,
		Service: t.port.Service, Port: t.port.Port,
	}
	conn, err := e.dialTCP(ctx, net.JoinHostPort(n.Host, strconv.Itoa(t.port.Port)))
	var ne net.Error
	switch {
	case err == nil:
		rec.Outcome = outcomeAccepted
		readFirst(e, conn, &rec)
	case proxy.IsRefused(err):
		rec.Outcome = outcomeRefused
	case errors.As(err, &ne) && ne.Timeout():
		rec.Outcome = outcomeTimeout
	default:
		rec.Outcome = outcomeError
		rec.Error = model.BrokerText(dropURL(err).Error())
	}
	rec.DurationUS = e.clock.Now().Sub(start).Microseconds()
	return rec
}

// readFirst waits a short while for bytes from an accepted connection and
// closes it: bytes mean the peer sends first (a banner), an end or a reset
// means it closed after the accept, silence means it waits for the client.
func readFirst(e env, conn net.Conn, rec *tcpRecord) {
	defer func() { _ = conn.Close() }()
	_ = conn.SetReadDeadline(e.clock.Now().Add(e.firstByteWait))
	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	var ne net.Error
	switch {
	case n > 0:
		rec.PeerSendsFirst, rec.FirstBytes = true, n
	case errors.Is(err, io.EOF) || proxy.IsReset(err):
		rec.Outcome = outcomeClosed
	case errors.As(err, &ne) && ne.Timeout():
		// silent: the peer waits for the client
	default:
		rec.Outcome = outcomeClosed
		rec.Error = model.BrokerText(err.Error())
	}
}

type restRecord struct {
	Time        string `json:"time"`
	Run         int    `json:"run"`
	Node        string `json:"node"`
	VPN         string `json:"vpn"`
	Service     string `json:"service"`
	Port        int    `json:"port"`
	RequestLine string `json:"request_line"`
	Status      int    `json:"status"`
	Body        string `json:"body"`
	DurationUS  int64  `json:"duration_us"`
	Error       string `json:"error,omitempty"`
}

func runRESTProbe(ctx context.Context, e env, args []string) error {
	f, err := parseRunFlags("rest-probe", args, e.errw, false)
	if err != nil {
		return err
	}
	cfg, err := loadConfig(f.config)
	if err != nil {
		return err
	}
	list := targets(cfg, func(p portConf) bool { return isRESTService(p.Service) })
	if len(list) == 0 {
		return errors.New("no REST client port is listed in lab.json (vpns[].ports with service rest or rest-tls); list one, or run a client in a reconnect loop instead")
	}
	creds := map[string]credentials{}
	var all []credentials
	for _, t := range list {
		if _, done := creds[t.vpn.Name]; done {
			continue
		}
		c, err := loadCredentials(e.loadSecret, t.vpn.RestUserFile, t.vpn.RestPasswordFile)
		if err != nil {
			return fmt.Errorf("REST client credentials of VPN %q: %w", t.vpn.Name, err)
		}
		creds[t.vpn.Name] = c
		all = append(all, c)
	}
	pool, err := loadCAPool(cfg.Semp.CAFile)
	if err != nil {
		return err
	}
	mask := newMasker(all...)
	plain := newHTTPClient(e.requestWait, nil)
	secure := newHTTPClient(e.requestWait, &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: pool})
	s, err := newSession(e, "rest-probe", f, cfg)
	if err != nil {
		return err
	}
	atNodes(cfg, func(_ int, n nodeConf) {
		repeat(ctx, e, f.every, f.forDur, func(run int) {
			s.noteRun(n.Name, run)
			recs := make([]restRecord, len(list))
			var wg sync.WaitGroup
			for i, t := range list {
				wg.Add(1)
				go func() {
					defer wg.Done()
					client := plain
					if t.port.Service == "rest-tls" {
						client = secure
					}
					recs[i] = publishREST(ctx, e, client, mask, creds[t.vpn.Name], run, n, t)
				}()
			}
			wg.Wait()
			s.write(e.clock.Now(), fileEntry{Run: run, Node: n.Name, Kind: "rest"}, recs)
			for _, r := range recs {
				e.out.printf("rest-probe: %s %s port %d status %d %s\n", r.Node, r.VPN, r.Port, r.Status, r.Error)
			}
		})
	})
	return s.finish()
}

// publishREST sends the constant REST publish to one port.
func publishREST(ctx context.Context, e env, client *http.Client, mask *masker, creds credentials, run int, n nodeConf, t target) restRecord {
	start := e.clock.Now()
	scheme := "http"
	if t.port.Service == "rest-tls" {
		scheme = "https"
	}
	u := url.URL{Scheme: scheme, Host: net.JoinHostPort(n.Host, strconv.Itoa(t.port.Port)), Path: restProbePath}
	rec := restRecord{
		Time: start.UTC().Format(timeLayout), Run: run, Node: n.Name, VPN: t.vpn.Name,
		Service: t.port.Service, Port: t.port.Port, RequestLine: "POST " + restProbePath + " HTTP/1.1",
	}
	err := doREST(ctx, client, u.String(), creds, &rec)
	rec.DurationUS = e.clock.Now().Sub(start).Microseconds()
	if err != nil {
		rec.Error = model.BrokerText(mask.mask(err.Error()))
	}
	rec.Body = mask.mask(rec.Body)
	return rec
}

func doREST(ctx context.Context, client *http.Client, reqURL string, creds credentials, rec *restRecord) error {
	resp, err := doPost(ctx, client, reqURL, "text/plain", restProbeBody, creds)
	if err != nil {
		return fmt.Errorf("REST publish failed: %w; check the REST port and its scheme in lab.json", err)
	}
	defer func() { _ = resp.Body.Close() }()
	rec.Status = resp.StatusCode
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxRESTBody))
	rec.Body = string(data)
	if err != nil {
		return fmt.Errorf("reading the REST reply failed: %w", err)
	}
	return nil
}
