package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/probe"
	"github.com/hafio/solace-proxy/internal/secret"
)

// maxReplyBytes bounds one stored reply, as the prober bounds one parsed
// reply (design 4.1).
const maxReplyBytes = 4 << 20

// storedHeaders are the reply headers an exchange keeps; request headers
// (the Authorization header above all) are never stored.
func storedHeaders() []string {
	return []string{"Content-Type", "Content-Length", "Content-Encoding", "Server", "Date", "Www-Authenticate", "Location"}
}

// exchange is one stored request and reply (design 4.1, lab-spike.md 3).
// Masked is the number of replacements the credential mask made in it
// (request body, headers, error and reply body); absent when it changed
// nothing.
type exchange struct {
	Time        string            `json:"time"`
	Run         int               `json:"run"`
	Node        string            `json:"node"`
	Kind        string            `json:"kind"`
	Page        int               `json:"page"`
	RequestLine string            `json:"request_line"`
	RequestBody string            `json:"request_body"`
	Status      int               `json:"status"`
	Headers     map[string]string `json:"headers,omitempty"`
	Body        string            `json:"body"`
	DurationUS  int64             `json:"duration_us"`
	Error       string            `json:"error,omitempty"`
	Masked      int               `json:"masked,omitempty"`
}

// The `count` form of the VPN-list request (capture C9). The path is a
// constant, the VPN name is the constant `*`, and the one number comes from
// the validated -count, put in by marshalling this struct.
type countRequest struct {
	XMLName xml.Name  `xml:"rpc"`
	Show    countShow `xml:"show"`
}

type countShow struct {
	VPN countVPN `xml:"message-vpn"`
}

type countVPN struct {
	Name        string   `xml:"vpn-name"`
	Count       struct{} `xml:"count"`
	NumElements int      `xml:"num-elements"`
}

// countBody is the body of the VPN-list request with n elements per page.
func countBody(n int) (string, error) {
	out, err := xml.Marshal(countRequest{Show: countShow{VPN: countVPN{Name: "*", NumElements: n}}})
	if err != nil { // uncovered: the struct holds only a string and an int, which cannot fail to marshal
		return "", fmt.Errorf("marshal the count request: %w", err)
	}
	return string(out), nil
}

// xmlText escapes text for a comparison with XML element content.
func xmlText(s string) string {
	var b bytes.Buffer
	// uncovered: EscapeText only fails when the writer does, and a buffer does not
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// sessionCookie names the SEMP session of a Basic login, and maxSessionBytes
// bounds the value that is kept.
const (
	sessionCookie   = "Session"
	maxSessionBytes = 4 << 10
)

// nodeClient is the SEMP client of one node. A node is asked by one goroutine,
// so session needs no lock.
type nodeClient struct {
	conf   nodeConf
	url    string
	client *http.Client
	creds  credentials
	// session is the Session cookie of the last login: a broker has a limited
	// number of SEMP sessions, and `-every` would open one per request. It is
	// never stored or printed.
	session secret.Secret
}

// keepAlive makes a client of newHTTPClient reuse its connection, for the
// SEMP requests of a capture.
func keepAlive(c *http.Client) *http.Client {
	c.Transport.(*http.Transport).DisableKeepAlives = false
	return c
}

// newHTTPClient makes a client that opens a fresh connection per request,
// ignores the environment's proxy and never follows a redirect, so
// credentials cannot follow one.
func newHTTPClient(timeout time.Duration, tlsConf *tls.Config) *http.Client {
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy:              nil,
			TLSClientConfig:    tlsConf,
			DisableKeepAlives:  true,
			DisableCompression: true,
			Protocols:          protocols,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func newNodeClients(e env, cfg labConfig, creds credentials) ([]*nodeClient, error) {
	pool, err := loadCAPool(cfg.Semp.CAFile)
	if err != nil {
		return nil, err
	}
	out := make([]*nodeClient, len(cfg.Nodes))
	for i, n := range cfg.Nodes {
		u := url.URL{Scheme: n.SempScheme, Host: net.JoinHostPort(n.Host, strconv.Itoa(n.SempPort)), Path: probe.RequestPath}
		var tc *tls.Config
		if n.SempScheme == "https" {
			tc = &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: pool, ServerName: n.Host}
		}
		out[i] = &nodeClient{conf: n, url: u.String(), client: keepAlive(newHTTPClient(e.requestWait, tc)), creds: creds}
	}
	return out, nil
}

// capturer holds what one capture run needs.
type capturer struct {
	e     env
	s     *session
	mask  *masker
	nodes []*nodeClient
	body2 string // the P2a body: the constant, or the count form
	kind2 string
}

func runCapture(ctx context.Context, e env, args []string) error {
	f, err := parseRunFlags("capture", args, e.errw, true)
	if err != nil {
		return err
	}
	cfg, err := loadConfig(f.config)
	if err != nil {
		return err
	}
	creds, err := loadCredentials(e.loadSecret, cfg.Semp.UserFile, cfg.Semp.PasswordFile)
	if err != nil {
		return fmt.Errorf("semp credentials: %w", err)
	}
	nodes, err := newNodeClients(e, cfg, creds)
	if err != nil {
		return err
	}
	c := &capturer{e: e, mask: newMasker(creds), nodes: nodes, body2: probe.RequestMessageVPN, kind2: "p2a"}
	if f.count > 0 {
		c.body2, c.kind2 = f.countBody, "p2a-count"
	}
	if c.s, err = newSession(e, "capture", f, cfg); err != nil {
		return err
	}
	atNodes(cfg, func(i int, n nodeConf) {
		repeat(ctx, e, f.every, f.forDur, func(run int) {
			c.s.noteRun(n.Name, run)
			c.node(ctx, run, nodes[i])
		})
	})
	return c.s.finish()
}

// node makes the two requests of one node in one run: P1, then P2a with
// every page its cookie leads to.
func (c *capturer) node(ctx context.Context, run int, nc *nodeClient) {
	c.post(ctx, run, nc, "p1", 0, probe.RequestRedundancy)
	body, prev := c.body2, ""
	for page := 1; ; page++ {
		ex, raw := c.post(ctx, run, nc, c.kind2, page, body)
		if ex.Error != "" || ex.Status != http.StatusOK {
			return
		}
		inner, err := cookieOf(raw)
		if err != nil {
			c.s.stop(stopEntry{Run: run, Node: nc.conf.Name, Page: page, Reason: err.Error()})
			return
		}
		if strings.Trim(inner, " \t\r\n") == "" {
			return
		}
		if page >= probe.MaxPages {
			c.s.stop(stopEntry{Run: run, Node: nc.conf.Name, Page: page, Reason: "the reply has more than 100 pages"})
			return
		}
		next, err := probe.CheckMoreCookie(inner)
		if err != nil {
			c.s.stop(stopEntry{Run: run, Node: nc.conf.Name, Page: page, Reason: c.mask.mask(err.Error())})
			return
		}
		if next == prev {
			c.s.stop(stopEntry{Run: run, Node: nc.conf.Name, Page: page, Reason: "more-cookie repeats the previous cookie"})
			return
		}
		body, prev = next, next
	}
}

// pageDoc is the part of a P2a reply the paging reads.
type pageDoc struct {
	XMLName xml.Name `xml:"rpc-reply"`
	Cookie  *struct {
		Inner string `xml:",innerxml"`
	} `xml:"more-cookie"`
}

// cookieOf returns the raw content of the more-cookie of a reply, empty for
// the last page.
func cookieOf(raw []byte) (string, error) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Strict = true
	var doc pageDoc
	if err := dec.Decode(&doc); err != nil {
		return "", errors.New("the reply is not well-formed XML; the paging cannot go on")
	}
	if doc.Cookie == nil {
		return "", nil
	}
	return doc.Cookie.Inner, nil
}

// post sends one body and stores the exchange. It returns the exchange (its
// Error set when no reply came) and the raw, unmasked reply body for the
// paging.
func (c *capturer) post(ctx context.Context, run int, nc *nodeClient, kind string, page int, body string) (exchange, []byte) {
	start := c.e.clock.Now()
	ex := exchange{
		Time: start.UTC().Format(timeLayout), Run: run, Node: nc.conf.Name, Kind: kind, Page: page,
		RequestLine: "POST " + probe.RequestPath + " HTTP/1.1",
	}
	ex.RequestBody = c.maskInto(&ex, body)
	raw, err := c.send(ctx, nc, body, &ex)
	ex.DurationUS = c.e.clock.Now().Sub(start).Microseconds()
	if err != nil {
		ex.Error = model.BrokerText(c.maskInto(&ex, err.Error()))
	}
	ex.Body = c.maskInto(&ex, string(raw))
	c.s.noteVPNs(nc.conf.Name, string(raw))
	c.s.write(start, fileEntry{Run: run, Node: nc.conf.Name, Kind: kind, Page: page, Status: ex.Status, Error: ex.Error}, ex)
	c.e.out.printf("capture: %s %s page %d status %d %v %s\n", nc.conf.Name, kind, page, ex.Status,
		time.Duration(ex.DurationUS)*time.Microsecond, ex.Error)
	return ex, raw
}

// maskInto masks s and adds the replacements made to ex.Masked.
func (c *capturer) maskInto(ex *exchange, s string) string {
	out, n := c.mask.maskN(s)
	ex.Masked += n
	return out
}

// send makes the request and fills the status and headers of ex.
func (c *capturer) send(ctx context.Context, nc *nodeClient, body string, ex *exchange) ([]byte, error) {
	resp, err := nc.post(ctx, body)
	if err != nil {
		return nil, fmt.Errorf("request to node %s failed: %w; check the node, its SEMP port and scheme in lab.json", nc.conf.Name, err)
	}
	defer func() { _ = resp.Body.Close() }()
	ex.Status = resp.StatusCode
	ex.Headers = map[string]string{}
	for _, h := range storedHeaders() {
		if v := resp.Header.Get(h); v != "" {
			ex.Headers[h] = model.BrokerText(c.maskInto(ex, v))
		}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxReplyBytes+1))
	if err != nil {
		return data, fmt.Errorf("reading the reply of node %s failed: %w", nc.conf.Name, err)
	}
	if len(data) > maxReplyBytes {
		return data[:maxReplyBytes], fmt.Errorf("the reply of node %s is over 4 MiB and was cut; the capture of the node stops here", nc.conf.Name)
	}
	return data, nil
}

// dropURL drops the request URL that net/http puts in its errors, so
// that a host name is not repeated in every error line.
func dropURL(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}

// post sends one SEMP body with the node's session cookie when it has one,
// else with Basic auth, and once more with Basic auth when the cookie is
// refused. The exchange stored is that of the last reply.
func (nc *nodeClient) post(ctx context.Context, body string) (*http.Response, error) {
	send := func() (*http.Response, error) {
		return sendPost(ctx, nc.client, nc.url, "application/xml", body, func(req *http.Request) {
			// The bodies are read-only `show` commands: a key that is present
			// and empty, and sends no header, lets net/http send the request
			// again when the broker has closed the kept connection.
			req.Header["Idempotency-Key"] = []string{}
			if nc.session.IsZero() {
				req.SetBasicAuth(nc.creds.user.Reveal(), nc.creds.pass.Reveal())
				return
			}
			req.Header.Set("Cookie", sessionCookie+"="+nc.session.Reveal())
		})
	}
	carried := !nc.session.IsZero()
	resp, err := send()
	if err == nil && carried && (resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden) {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxReplyBytes))
		_ = resp.Body.Close()
		nc.session = secret.Secret{}
		resp, err = send()
	}
	if err != nil || resp.StatusCode != http.StatusOK {
		return resp, err
	}
	for _, c := range resp.Cookies() {
		if c.Name == sessionCookie && c.Value != "" && len(c.Value) <= maxSessionBytes {
			nc.session = secret.New(c.Value)
			break
		}
	}
	return resp, nil
}

// doPost makes one POST with Basic auth and returns the reply.
func doPost(ctx context.Context, client *http.Client, target, contentType, body string, creds credentials) (*http.Response, error) {
	return sendPost(ctx, client, target, contentType, body, func(req *http.Request) {
		req.SetBasicAuth(creds.user.Reveal(), creds.pass.Reveal())
	})
}

// sendPost makes one POST, with the headers that authorize adds, and returns
// the reply. The target is built by the caller from validated parts; an error
// never holds a credential, and the request URL that net/http puts in its
// errors is dropped.
func sendPost(ctx context.Context, client *http.Client, target, contentType, body string, authorize func(*http.Request)) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("cannot build the request: %w", dropURL(err))
	}
	authorize(req)
	req.Header.Set("Content-Type", contentType)
	resp, err := client.Do(req)
	if err != nil {
		return nil, dropURL(err)
	}
	return resp, nil
}
