package probe

import (
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/fakebroker"
	"github.com/hafio/solace-proxy/internal/model"
)

func vpnNames(entries []model.VPNEntry) map[model.VPNName]model.VPNEntry {
	m := map[model.VPNName]model.VPNEntry{}
	for _, e := range entries {
		m[e.VPN] = e
	}
	return m
}

// TestR4P2aReplyShapes covers the reply shapes of E34 and the readings of R20.
func TestR4P2aReplyShapes(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	nc := e.client(spec, "vpn one", "vpn two", "vpn three")
	// every status text of the lab and of the documentation comes back as read
	node.Update(func(s *fakebroker.Script) {
		s.VPNs = []fakebroker.VPN{
			fakebroker.NewVPN("vpn one", model.LocalStatusUp),
			fakebroker.NewVPN("#config-sync", model.LocalStatusUp), // not configured: dropped
			fakebroker.NewVPN("vpn two", model.LocalStatusStandby),
			fakebroker.NewVPN("other", model.LocalStatusDown),
		}
		s.VPNs[0].DownReason = strings.Repeat("d", 300)
	})
	res := e.run(nc, model.ProbeMessageVPN)
	if res.result != model.ResultOK {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	got := vpnNames(res.p2a.Entries)
	if len(res.p2a.Entries) != 3 || got["vpn one"].LocalStatus != "Up" || got["vpn two"].LocalStatus != "Standby" ||
		got["vpn three"].Kind != model.ReadingAbsent || len(got["vpn one"].DownReason) != 256 {
		t.Errorf("entries %+v", res.p2a.Entries)
	}
	if res.p2a.Entries[0].VPN != "vpn one" || res.p2a.Entries[2].VPN != "vpn three" {
		t.Errorf("not in config order: %+v", res.p2a.Entries)
	}
	for _, st := range []model.LocalStatus{model.LocalStatusDown, model.LocalStatusDisabled, model.LocalStatusUnconfigured, "Something Else", ""} {
		node.Update(func(s *fakebroker.Script) { s.VPNs = []fakebroker.VPN{fakebroker.NewVPN("vpn one", st)} })
		res = e.run(nc, model.ProbeMessageVPN)
		if res.result != model.ResultOK || got1(res).Kind != model.ReadingText || got1(res).LocalStatus != string(st) {
			t.Errorf("status %q: %v %+v", st, res.result, res.p2a.Entries)
		}
	}
	// an empty list is a complete reply: every configured VPN is absent
	node.Update(func(s *fakebroker.Script) { s.VPNs = nil })
	res = e.run(nc, model.ProbeMessageVPN)
	if res.result != model.ResultOK || len(res.p2a.Entries) != 3 || got1(res).Kind != model.ReadingAbsent {
		t.Errorf("empty list: %v %+v", res.result, res.p2a.Entries)
	}
	// no message-vpn element is parse
	node.Update(func(s *fakebroker.Script) { s.OmitVPNElement = true })
	if res = e.run(nc, model.ProbeMessageVPN); res.result != model.ResultParse {
		t.Errorf("no element: %v", res.result)
	}
	node.Update(func(s *fakebroker.Script) { s.OmitVPNElement = false; s.Failure.NoExecuteResult = true })
	if res = e.run(nc, model.ProbeMessageVPN); res.result != model.ResultParse {
		t.Errorf("no execute-result: %v", res.result)
	}
	e.noViolations()
}

func got1(r requestResult) model.VPNEntry { return r.p2a.Entries[0] }

// TestR4MalformedAndDuplicate: malformed entries are skipped and counted
// while the reply stays an answer; a configured VPN with a malformed entry
// reads malformed (not absent); the first duplicate wins and the second is
// counted as malformed, with a WARN when its local-status differs.
func TestR4MalformedAndDuplicate(t *testing.T) {
	e := newEnv(t)
	node, spec := e.startNode("a", "a1")
	nc := e.client(spec, "good", "no status", "dup", "same")
	bad1 := fakebroker.NewVPN("no status", "")
	bad1.OmitLocalStatus = true
	bad2 := fakebroker.NewVPN("", model.LocalStatusUp)
	bad2.OmitName = true
	bad3 := fakebroker.NewVPN("unconfigured", "")
	bad3.OmitLocalStatus = true
	node.Update(func(s *fakebroker.Script) {
		s.VPNs = []fakebroker.VPN{
			fakebroker.NewVPN("good", model.LocalStatusUp), bad1, bad2, bad3,
			fakebroker.NewVPN("dup", model.LocalStatusUp), fakebroker.NewVPN("dup", model.LocalStatusDown),
			fakebroker.NewVPN("same", model.LocalStatusUp), fakebroker.NewVPN("same", model.LocalStatusUp),
		}
	})
	res := e.run(nc, model.ProbeMessageVPN)
	if res.result != model.ResultOK {
		t.Fatalf("%v %v", res.result, res.fail)
	}
	got := vpnNames(res.p2a.Entries)
	if got["good"].LocalStatus != "Up" || got["no status"].Kind != model.ReadingMalformed ||
		got["dup"].LocalStatus != "Up" || got["same"].LocalStatus != "Up" {
		t.Errorf("entries %+v", res.p2a.Entries)
	}
	// bad1, bad2, bad3, the dup and the same
	if res.malformed != 5 || res.p2a.Malformed != 5 {
		t.Errorf("malformed %d / %d, want 5", res.malformed, res.p2a.Malformed)
	}
	if n := len(e.logs.lines("level=WARN", "repeated with another local-status")); n != 1 {
		t.Errorf("%d duplicate warnings, want 1 (only the differing one)", n)
	}
}

// TestR4Paging: a paged reply is followed to its last page under one
// deadline, names are de-duplicated across pages, and a cookie goes back
// only to the node that issued it.
func TestR4Paging(t *testing.T) {
	e := newEnv(t)
	a, specA := e.startNode("a", "a1")
	b, specB := e.startNode("a", "a2")
	vpns := []fakebroker.VPN{
		fakebroker.NewVPN("v1", model.LocalStatusUp), fakebroker.NewVPN("v2", model.LocalStatusStandby),
		fakebroker.NewVPN("v3", model.LocalStatusUp), fakebroker.NewVPN("v1", model.LocalStatusDown),
	}
	for _, n := range []*fakebroker.Node{a, b} {
		n.Update(func(s *fakebroker.Script) { s.VPNs = vpns; s.Paging = fakebroker.Paging{PageSize: 1} })
	}
	for _, spec := range []model.NodeSpec{specA, specB} {
		res := e.run(e.client(spec, "v1", "v2", "v3"), model.ProbeMessageVPN)
		if res.result != model.ResultOK {
			t.Fatalf("%v %v", res.result, res.fail)
		}
		got := vpnNames(res.p2a.Entries)
		if got["v1"].LocalStatus != "Up" || got["v2"].LocalStatus != "Standby" || got["v3"].LocalStatus != "Up" || res.malformed != 1 {
			t.Errorf("entries %+v malformed %d", res.p2a.Entries, res.malformed)
		}
	}
	for name, n := range map[string]*fakebroker.Node{"a1": a, "a2": b} {
		c := n.Counts()
		if c.MessageVPN != 1 || c.Pages != 3 || c.Other != 0 || c.Total != 4 {
			t.Errorf("%s counts %+v: each node must see its own cookies only", name, c)
		}
	}
}

// TestR4CookieShapes: every cookie shape the fake produces; the good ones are
// followed, every other one ends the request with class parse and no further
// request is sent.
func TestR4CookieShapes(t *testing.T) {
	for _, shape := range fakebroker.CookieShapes() {
		t.Run(string(shape), func(t *testing.T) {
			e := newEnv(t)
			node, spec := e.startNode("a", "a1")
			node.Update(func(s *fakebroker.Script) {
				s.VPNs = []fakebroker.VPN{fakebroker.NewVPN("v1", model.LocalStatusUp), fakebroker.NewVPN("v2", model.LocalStatusUp)}
				s.Paging = fakebroker.Paging{PageSize: 1, BadCookie: shape, BadAtPage: 0}
			})
			res := e.run(e.client(spec, "v1", "v2"), model.ProbeMessageVPN)
			c := node.Counts()
			good := shape == fakebroker.CookieGood || shape == fakebroker.CookieLeaf64 || shape == fakebroker.CookieTotal64K
			if good {
				if res.result != model.ResultOK || c.Pages != 1 {
					t.Errorf("%v %v counts %+v", res.result, res.fail, c)
				}
				return
			}
			if res.result != model.ResultParse || c.Pages != 0 || c.Total != 1 {
				t.Errorf("%v %v counts %+v", res.result, res.fail, c)
			}
		})
	}
}

// TestR4PagingFailures: a repeated cookie, more than 100 pages and a failing
// page each end the request as a failure, never an absence.
func TestR4PagingFailures(t *testing.T) {
	t.Run("repeated cookie", func(t *testing.T) {
		e := newEnv(t)
		node, spec := e.startNode("a", "a1")
		node.Update(func(s *fakebroker.Script) { s.Paging = fakebroker.Paging{PageSize: 1, Pages: 5, RepeatCookie: true} })
		res := e.run(e.client(spec, "v1"), model.ProbeMessageVPN)
		if res.result != model.ResultParse || !strings.Contains(res.fail.msg, "repeats") {
			t.Errorf("%v %v", res.result, res.fail)
		}
	})
	t.Run("page cap", func(t *testing.T) {
		e := newEnv(t)
		node, spec := e.startNode("a", "a1")
		node.Update(func(s *fakebroker.Script) { s.Paging = fakebroker.Paging{PageSize: 1, Pages: 100} })
		if res := e.run(e.client(spec, "v1"), model.ProbeMessageVPN); res.result != model.ResultOK {
			t.Errorf("100 pages: %v %v", res.result, res.fail)
		}
		node.Update(func(s *fakebroker.Script) { s.Paging = fakebroker.Paging{PageSize: 1, Pages: 101} })
		node.Reset()
		res := e.run(e.client(spec, "v1"), model.ProbeMessageVPN)
		if res.result != model.ResultParse || node.Counts().Total != 100 {
			t.Errorf("101 pages: %v %v counts %+v", res.result, res.fail, node.Counts())
		}
	})
	t.Run("failing page", func(t *testing.T) {
		e := newEnv(t)
		node, spec := e.startNode("a", "a1")
		node.Update(func(s *fakebroker.Script) {
			s.VPNs = []fakebroker.VPN{fakebroker.NewVPN("v1", model.LocalStatusUp), fakebroker.NewVPN("v2", model.LocalStatusUp)}
			s.Paging = fakebroker.Paging{PageSize: 1}
			s.Failure = fakebroker.Failure{Kind: model.ProbeMessageVPN, FromPage: 1, HTTPStatus: 500}
		})
		res := e.run(e.client(spec, "v1", "v2"), model.ProbeMessageVPN)
		if res.result != model.ResultHTTP {
			t.Errorf("%v %v", res.result, res.fail)
		}
	})
}

// TestCheckCookieUnit exercises the allow-list directly: the re-encoded
// cookie, a namespace, a comment and stray text.
func TestCheckCookieUnit(t *testing.T) {
	good := `<rpc semp-version="x"> <show><message-vpn><vpn-name>*</vpn-name><count/><following-vpn-name>a&amp;b</following-vpn-name></message-vpn></show></rpc>`
	out, f := checkCookie(good)
	want := `<rpc semp-version="x"><show><message-vpn><vpn-name>*</vpn-name><count></count><following-vpn-name>a&amp;b</following-vpn-name></message-vpn></show></rpc>`
	if f != nil || out != want {
		t.Fatalf("out %q, failure %v", out, f)
	}
	bad := map[string]string{
		"namespace":      `<rpc><show xmlns="u"><message-vpn/></show></rpc>`,
		"prefixed":       `<x:rpc xmlns:x="u"><show><message-vpn/></show></x:rpc>`,
		"comment":        `<rpc><!-- c --><show><message-vpn/></show></rpc>`,
		"text":           `<rpc>text<show><message-vpn/></show></rpc>`,
		"no show":        `<rpc/>`,
		"no message-vpn": `<rpc><show/></rpc>`,
		"cut off":        `<rpc><show><message-vpn>`,
		"show attribute": `<rpc><show a="1"><message-vpn/></show></rpc>`,
		"vpn attribute":  `<rpc><show><message-vpn a="1"/></show></rpc>`,
		"two shows":      `<rpc><show><message-vpn/></show><show/></rpc>`,
		"bad entity":     `<rpc><show><message-vpn><count>&nope;</count></message-vpn></show></rpc>`,
	}
	for name, raw := range bad {
		if _, f := checkCookie(raw); f == nil || f.class != model.ResultParse {
			t.Errorf("%s: failure %v", name, f)
		}
	}
	if _, f := checkCookie(strings.Repeat(" ", maxCookieBytes+1)); f == nil {
		t.Error("an over-size cookie was accepted")
	}
}
