package fakebroker

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hafio/solace-proxy/internal/model"
)

func names(n int) []VPN {
	out := make([]VPN, n)
	for i := range out {
		out[i] = vpn(fmt.Sprintf("vpn %d", i), model.LocalStatusUp)
	}
	return out
}

// cookieOf returns the XML inside more-cookie, or "" on the last page.
func cookieOf(t *testing.T, body string) string {
	t.Helper()
	rp := parse(t, body)
	if rp.Cookie == nil {
		return ""
	}
	return rp.Cookie.Inner
}

// walk follows the cookies of a paged reply, sending each cookie back as the
// next request body, and returns the entry names per page. It stops after
// limit pages.
func walk(t *testing.T, rg *rig, limit int) [][]string {
	t.Helper()
	var pages [][]string
	_, body := rg.post(testP2a)
	for len(pages) < limit {
		rp := parse(t, body)
		var page []string
		if rp.VPNs != nil {
			for _, e := range rp.VPNs.Entries {
				page = append(page, str(e.Name))
			}
		}
		pages = append(pages, page)
		c := cookieOf(t, body)
		if c == "" {
			break
		}
		st, b := rg.post(c)
		if st != 200 {
			t.Fatalf("next page: status %d", st)
		}
		body = b
	}
	return pages
}

func TestPaging(t *testing.T) {
	tests := []struct {
		name      string
		vpns      int
		paging    Paging
		wantSizes []int
	}{
		{"no paging", 5, Paging{}, []int{5}},
		{"two pages of three and two", 5, Paging{PageSize: 3}, []int{3, 2}},
		{"exact multiple has no empty page", 4, Paging{PageSize: 2}, []int{2, 2}},
		{"page size one", 3, Paging{PageSize: 1}, []int{1, 1, 1}},
		{"no entries is one empty page", 0, Paging{PageSize: 3}, []int{0}},
		{"pages beyond the list are empty", 2, Paging{PageSize: 2, Pages: 3}, []int{2, 0, 0}},
		{"pages without a size", 2, Paging{Pages: 3}, []int{1, 1, 0}},
		{"chain of more than 100 pages", 0, Paging{Pages: 105}, make([]int, 105)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rg := newRig(t, func(s *Script) { s.VPNs = names(tc.vpns); s.Paging = tc.paging })
			pages := walk(t, rg, 200)
			var sizes []int
			var all []string
			for _, p := range pages {
				sizes = append(sizes, len(p))
				all = append(all, p...)
			}
			if fmt.Sprint(sizes) != fmt.Sprint(tc.wantSizes) {
				t.Fatalf("page sizes %v, want %v", sizes, tc.wantSizes)
			}
			for i, n := range all {
				if want := fmt.Sprintf("vpn %d", i); n != want {
					t.Errorf("entry %d = %q, want %q", i, n, want)
				}
			}
			c := rg.node.Counts()
			if c.MessageVPN != 1 || c.Pages != len(tc.wantSizes)-1 || c.Other != 0 {
				t.Errorf("counts = %+v", c)
			}
			for i, r := range rg.node.Requests() {
				if i > 0 && r.Page != i {
					t.Errorf("request %d asked for page %d", i, r.Page)
				}
			}
		})
	}
}

func TestPagingCookieSurvivesReencoding(t *testing.T) {
	rg := newRig(t, func(s *Script) { s.VPNs = names(4); s.Paging = Paging{PageSize: 2} })
	_, body := rg.post(testP2a)
	c := cookieOf(t, body)
	// A prober decodes the cookie to tokens and encodes it again: self-closing
	// elements become start and end tags, and spacing may change.
	again := strings.Replace(c, "<count/>", "<count></count>", 1)
	again = strings.Replace(again, "<show>", "<show>\n  ", 1)
	if again == c {
		t.Fatal("the test did not change the cookie")
	}
	_, b := rg.post(again)
	if rp := parse(t, b); rp.VPNs == nil || len(rp.VPNs.Entries) != 2 || str(rp.VPNs.Entries[0].Name) != "vpn 2" {
		t.Errorf("second page: %s", b)
	}
	// A body that is not a cookie the node issued gets no page.
	st, b := rg.post(strings.Replace(c, "page-1", "page-7", 1))
	if st != 200 || !strings.Contains(b, `code="fail"`) {
		t.Errorf("unknown cookie: %d %s", st, b)
	}
	if got := rg.node.Counts().Other; got != 1 {
		t.Errorf("Other = %d", got)
	}
}

func TestPagingRepeatedCookie(t *testing.T) {
	rg := newRig(t, func(s *Script) {
		s.VPNs = names(6)
		s.Paging = Paging{PageSize: 2, RepeatCookie: true}
	})
	_, b0 := rg.post(testP2a)
	c0 := cookieOf(t, b0)
	_, b1 := rg.post(c0)
	c1 := cookieOf(t, b1)
	_, b2 := rg.post(c1)
	c2 := cookieOf(t, b2)
	if c0 == "" || canonical(c0) != canonical(c1) || canonical(c1) != canonical(c2) {
		t.Errorf("cookies differ:\n%s\n%s\n%s", c0, c1, c2)
	}
}

func TestPagingBadCookies(t *testing.T) {
	// What each shape must contain; the prober's own checks are WO-10's.
	marks := map[CookieShape]string{
		CookieSecondCommand:  "</show><reload/></rpc>",
		CookieSecondShowItem: "</message-vpn><redundancy/></show>",
		CookieForeignElement: "<detail/>",
		CookieAttribute:      `<vpn-name scope="all">`,
		CookieRPCAttribute:   `extra="1"`,
		CookieNested:         "<count><num-elements>1</num-elements></count>",
		CookieLongText:       "<following>" + strings.Repeat("x", 65) + "</following>",
		CookieWrongRoot:      "<rpc-reply semp-version",
		CookieWrongShowChild: "<show><redundancy/></show>",
		CookieTwoRoots:       "</rpc><rpc ",
		CookieNoElement:      "page-1-tok",
	}
	for _, shape := range CookieShapes() {
		t.Run(string(shape), func(t *testing.T) {
			c := cookieXML(shape, 1, "tok")
			switch shape {
			case CookieLeaf64, CookieTotal64K:
				// Good cookies at the limits: see TestPagingLimitCookies.
			case CookieGood:
				for _, bad := range []string{"<reload/>", "<detail/>", "extra=", "scope=", "<following>"} {
					if strings.Contains(c, bad) {
						t.Errorf("the good cookie contains %q", bad)
					}
				}
				if !strings.HasPrefix(c, `<rpc semp-version="soltr/9_0"><show><message-vpn>`) {
					t.Errorf("good cookie = %s", c)
				}
			case CookieOversize:
				if len(c) <= 64<<10 {
					t.Errorf("oversize cookie is %d bytes", len(c))
				}
			default:
				if m, ok := marks[shape]; !ok || !strings.Contains(c, m) {
					t.Errorf("cookie lacks %q:\n%s", m, c)
				}
			}
			// Served through the node, on the chosen page only.
			rg := newRig(t, func(s *Script) {
				s.VPNs = names(6)
				s.Paging = Paging{PageSize: 2, BadCookie: shape, BadAtPage: 1}
			})
			_, b0 := rg.post(testP2a)
			if cookieOf(t, b0) != cookieXML(CookieGood, 1, rg.node.token) {
				t.Errorf("page 0 carries a changed cookie")
			}
			_, b1 := rg.post(cookieOf(t, b0))
			if got := cookieOf(t, b1); got != cookieXML(shape, 2, rg.node.token) {
				t.Errorf("page 1 cookie = %s", got)
			}
		})
	}
}

func TestPagingFailingPage(t *testing.T) {
	rg := newRig(t, func(s *Script) {
		s.VPNs = names(6)
		s.Paging = Paging{PageSize: 2}
		s.Failure = Failure{Kind: model.ProbeMessageVPN, FromPage: 2, HTTPStatus: 500}
	})
	_, b0 := rg.post(testP2a)
	_, b1 := rg.post(cookieOf(t, b0))
	if st, _ := rg.post(cookieOf(t, b1)); st != 500 {
		t.Errorf("page 2 status %d, want 500", st)
	}
}

func TestCanonical(t *testing.T) {
	a := canonical(`<a x="1" y="2"><b/>text</a>`)
	b := canonical(`<a y="2" x="1"> <b></b> text </a>`)
	if a == "" || a != b {
		t.Errorf("canonical forms differ: %q vs %q", a, b)
	}
	if canonical(`<a><b></a>`) != "" {
		t.Error("a malformed fragment has a canonical form")
	}
	if canonical(`<a/>`) == canonical(`<b/>`) {
		t.Error("different elements share a form")
	}
}
