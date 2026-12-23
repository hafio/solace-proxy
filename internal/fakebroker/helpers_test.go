package fakebroker

import (
	"encoding/xml"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/hafio/solace-proxy/internal/model"
	"github.com/hafio/solace-proxy/internal/testkit"
)

// The two constant bodies of design 4.1, written out here on purpose: a
// change to the fake's own constants must break a test.
const (
	testP1  = `<rpc><show><redundancy/></show></rpc>`
	testP2a = `<rpc><show><message-vpn><vpn-name>*</vpn-name></message-vpn></show></rpc>`
)

// rig is a node on a loopback listener with a fake clock and a client that
// opens a fresh connection per request, so that the tests of the fake count
// every one.
type rig struct {
	t      *testing.T
	node   *Node
	clock  *testkit.FakeClock
	url    string
	client *http.Client
}

func newRig(t *testing.T, mutate func(*Script)) *rig {
	t.Helper()
	clock := testkit.NewFakeClock(time.Time{})
	n := New(clock, nil)
	n.Update(func(s *Script) { s.Auth.Required = false }) // DefaultScript requires auth; most tests do not care
	if mutate != nil {
		n.Update(mutate)
	}
	l := testkit.Listen(t)
	if err := n.Start(l); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = n.Close() })
	tr := &http.Transport{DisableKeepAlives: true}
	t.Cleanup(tr.CloseIdleConnections)
	// A prober never follows a redirect (design 4.1); neither does this client.
	client := &http.Client{
		Transport:     tr,
		Timeout:       testkit.Wait,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return &rig{t: t, node: n, clock: clock, url: "http://" + testkit.Addr(l), client: client}
}

// do sends a request and returns the status, the header and the body.
func (r *rig) do(method, path, body string, creds ...string) (int, http.Header, string) {
	r.t.Helper()
	req, err := http.NewRequest(method, r.url+path, strings.NewReader(body))
	if err != nil {
		r.t.Fatal(err)
	}
	if len(creds) == 2 {
		req.SetBasicAuth(creds[0], creds[1])
	}
	resp, err := r.client.Do(req)
	if err != nil {
		r.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		r.t.Fatalf("read reply: %v", err)
	}
	return resp.StatusCode, resp.Header, string(b)
}

func (r *rig) post(body string) (int, string) {
	r.t.Helper()
	st, _, b := r.do(http.MethodPost, "/SEMP", body)
	return st, b
}

// reply is what the tests read from a SEMP reply: only the fields of
// design 4.1, parsed with encoding/xml like a prober would.
type reply struct {
	XMLName xml.Name `xml:"rpc-reply"`
	Result  *struct {
		Code   string `xml:"code,attr"`
		Reason string `xml:"reason,attr"`
	} `xml:"execute-result"`
	Redundancy *struct {
		Role    *string `xml:"active-standby-role"`
		Mate    string  `xml:"mate-router-name"`
		Primary *struct {
			Activity *string `xml:"status>activity"`
		} `xml:"virtual-routers>primary"`
		Backup *struct {
			Activity *string `xml:"status>activity"`
		} `xml:"virtual-routers>backup"`
	} `xml:"rpc>show>redundancy"`
	VPNs *struct {
		Entries []struct {
			Name        *string `xml:"name"`
			Enabled     string  `xml:"enabled"`
			Operational string  `xml:"operational"`
			Configured  string  `xml:"locally-configured"`
			Status      *string `xml:"local-status"`
			DownReason  *string `xml:"down-reason"`
		} `xml:"vpn"`
	} `xml:"rpc>show>message-vpn"`
	Cookie *struct {
		Inner string `xml:",innerxml"`
	} `xml:"more-cookie"`
}

func parse(t *testing.T, body string) reply {
	t.Helper()
	var rp reply
	if err := xml.Unmarshal([]byte(body), &rp); err != nil {
		t.Fatalf("reply is not well-formed XML: %v\n%s", err, body)
	}
	return rp
}

func str(p *string) string {
	if p == nil {
		return "<absent>"
	}
	return *p
}

func vpn(name string, st model.LocalStatus) VPN { return NewVPN(name, st) }
