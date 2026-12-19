package fakebroker

import (
	"encoding/xml"
	"io"
	"sort"
	"strconv"
	"strings"
)

// The two constant request bodies of design 4.1 (P1, P2a). The fake keeps
// its own copies, so a prober that builds another body is caught.
const (
	bodyRedundancy = `<rpc><show><redundancy/></show></rpc>`
	bodyMessageVPN = `<rpc><show><message-vpn><vpn-name>*</vpn-name></message-vpn></show></rpc>`
)

const (
	replyOpen  = `<rpc-reply semp-version="soltr/9_0">`
	replyClose = `</rpc-reply>`
)

// esc escapes text for an XML element or attribute value.
func esc(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s)) // a strings.Builder does not fail
	return b.String()
}

func elem(b *strings.Builder, name, text string) {
	b.WriteString("<" + name + ">" + esc(text) + "</" + name + ">")
}

func executeOK() string { return `<execute-result code="ok"/>` }

func executeResult(code, reason string) string {
	s := `<execute-result code="` + esc(code) + `"`
	if reason != "" {
		s += ` reason="` + esc(reason) + `"`
	}
	return s + "/>"
}

// redundancyReply renders P1 (F-H7). Besides the own-role path the reply
// holds other status elements, under the VRRP interfaces, which a prober
// that reads the wrong path would pick up (design 4.1 step 3).
func redundancyReply(r Redundancy, withResult bool) string {
	var b strings.Builder
	b.WriteString(replyOpen + "<rpc><show>")
	if !r.Omit {
		b.WriteString("<redundancy>")
		elem(&b, "config-status", r.ConfigStatus)
		elem(&b, "redundancy-status", r.RedundancyStatus)
		elem(&b, "redundancy-mode", "N/A")
		if !r.OmitRole {
			elem(&b, "active-standby-role", r.Role)
		}
		elem(&b, "mate-router-name", r.MateRouterName)
		b.WriteString("<virtual-routers>")
		router(&b, "primary", r.PrimaryActivity, r.OmitPrimaryActivity)
		router(&b, "backup", r.BackupActivity, r.OmitBackupActivity)
		b.WriteString("</virtual-routers></redundancy>")
	}
	b.WriteString("</show></rpc>")
	if withResult {
		b.WriteString(executeOK())
	}
	b.WriteString(replyClose)
	return b.String()
}

func router(b *strings.Builder, name, activity string, omit bool) {
	b.WriteString("<" + name + ">")
	if !omit {
		b.WriteString("<status>")
		elem(b, "activity", activity)
		b.WriteString("</status>")
	}
	b.WriteString("<vrrp><interface><status>")
	elem(b, "activity", "Shutdown")
	b.WriteString("</status></interface></vrrp></" + name + ">")
}

func boolText(v bool) string { return strconv.FormatBool(v) }

// vpnEntry renders one entry in the order F-M1 measured: name, the
// management flag, enabled, operational, locally-configured, local-status,
// then counters; down-reason only when set.
func vpnEntry(b *strings.Builder, v VPN) {
	b.WriteString("<vpn>")
	if !v.OmitName {
		elem(b, "name", v.Name)
	}
	elem(b, "is-management-message-vpn", "false")
	elem(b, "enabled", boolText(v.Enabled))
	elem(b, "operational", boolText(v.Operational))
	elem(b, "locally-configured", boolText(v.LocallyConfigured))
	if !v.OmitLocalStatus {
		elem(b, "local-status", v.LocalStatus)
	}
	if v.DownReason != "" {
		elem(b, "down-reason", v.DownReason)
	}
	elem(b, "total-ingress-flows", "0")
	b.WriteString("</vpn>")
}

// pageLayout works out which entries page n holds and whether a page follows.
func pageLayout(s Script, n int) (entries []VPN, more bool) {
	p := s.Paging
	if p.PageSize <= 0 && p.Pages <= 0 {
		return s.VPNs, false
	}
	size := p.PageSize
	if size <= 0 {
		size = 1
	}
	total := p.Pages
	if total <= 0 {
		total = (len(s.VPNs) + size - 1) / size
	}
	if total < 1 {
		total = 1
	}
	lo := n * size
	if lo > len(s.VPNs) {
		lo = len(s.VPNs)
	}
	hi := lo + size
	if hi > len(s.VPNs) {
		hi = len(s.VPNs)
	}
	return s.VPNs[lo:hi], n+1 < total
}

// vpnReply renders page n of P2a. issue is called when the page carries a
// cookie: it gets the number of the next page and the cookie's XML, so the
// node can recognise the request that returns it.
func vpnReply(s Script, n int, withResult bool, token string, issue func(next int, cookie string)) string {
	entries, more := pageLayout(s, n)
	var b strings.Builder
	b.WriteString(replyOpen + "<rpc><show>")
	if !s.OmitVPNElement {
		b.WriteString("<message-vpn>")
		for _, v := range entries {
			vpnEntry(&b, v)
		}
		b.WriteString("</message-vpn>")
	}
	b.WriteString("</show></rpc>")
	if more {
		next, shape := n+1, CookieGood
		if s.Paging.RepeatCookie {
			next = 1
		}
		if n == s.Paging.BadAtPage {
			shape = s.Paging.BadCookie
		}
		cookie := cookieXML(shape, next, token)
		issue(next, cookie)
		b.WriteString("<more-cookie>" + cookie + "</more-cookie>")
	}
	if withResult {
		b.WriteString(executeOK())
	}
	b.WriteString(replyClose)
	return b.String()
}

// goodCookie builds the well-formed cookie for the page next, from the
// allow-list of design 4.1: leaf elements below rpc/show/message-vpn only.
func goodCookie(leaf, root, vpnNameAttr, extraBelow, extraShow, tail string) string {
	return `<` + root + `>` + `<show><message-vpn>` +
		`<vpn-name` + vpnNameAttr + `>*</vpn-name>` +
		`<following-vpn-name>` + esc(leaf) + `</following-vpn-name>` +
		`<count/><num-elements>100</num-elements>` + extraBelow +
		`</message-vpn>` + extraShow + `</show>` + tail
}

// cookieXML renders the cookie of the given shape for page next. Every
// shape but CookieGood breaks exactly one check of the paging rule.
//
// The following-vpn-name text is "page-N-TOKEN", the token being the issuing
// node's own, so a cookie issued by one node is not one another node
// recognises (design 4.1: a cookie goes only to the node that issued it).
func cookieXML(shape CookieShape, next int, token string) string {
	const rpcOpen = `rpc semp-version="soltr/9_0"`
	leaf := "page-" + strconv.Itoa(next) + "-" + token
	good := func(extraBelow, extraShow, tail string) string {
		return goodCookie(leaf, rpcOpen, "", extraBelow, extraShow, tail+`</rpc>`)
	}
	switch shape {
	case CookieLeaf64:
		return goodCookie(leaf+strings.Repeat("p", 64-len(leaf)), rpcOpen, "", "", "", `</rpc>`)
	case CookieTotal64K:
		return good(totalFiller(len(good("", "", ""))), "", "")
	case CookieSecondCommand:
		return good("", "", `<reload/>`)
	case CookieSecondShowItem:
		return good("", `<redundancy/>`, "")
	case CookieForeignElement:
		return good(`<detail/>`, "", "")
	case CookieAttribute:
		return goodCookie(leaf, rpcOpen, ` scope="all"`, "", "", `</rpc>`)
	case CookieRPCAttribute:
		return goodCookie(leaf, rpcOpen+` extra="1"`, "", "", "", `</rpc>`)
	case CookieNested:
		return good(`<count><num-elements>1</num-elements></count>`, "", "")
	case CookieLongText:
		return good(`<following>`+strings.Repeat("x", 65)+`</following>`, "", "")
	case CookieOversize:
		return good(strings.Repeat(`<num-elements>1</num-elements>`, 3000), "", "")
	case CookieWrongRoot:
		return strings.Replace(good("", "", ""), "rpc", "rpc-reply", 2)
	case CookieWrongShowChild:
		return `<rpc semp-version="soltr/9_0"><show><redundancy/></show></rpc>`
	case CookieTwoRoots:
		return good("", "", "") + good("", "", "")
	case CookieNoElement:
		return leaf
	}
	return good("", "", "")
}

// cookieLimit is the whole-cookie limit of design 4.1 (64 KiB).
const cookieLimit = 64 << 10

// totalFiller returns allow-listed leaf elements (num-elements, text of at
// most 64 bytes each) that bring a cookie of baseLen bytes to exactly
// cookieLimit bytes.
func totalFiller(baseLen int) string {
	const overhead = len("<num-elements></num-elements>")
	need := cookieLimit - baseLen
	k := (need + 64 + overhead - 1) / (64 + overhead)
	text := need - k*overhead
	var b strings.Builder
	for i := 0; i < k; i++ {
		t := min(text, 64)
		text -= t
		b.WriteString("<num-elements>" + strings.Repeat("1", t) + "</num-elements>")
	}
	return b.String()
}

// canonical reduces an XML fragment to a string that ignores the encoding
// differences a re-encoding prober introduces (self-closing or not, spacing
// between elements, attribute order). It returns "" for a fragment that is
// not well formed.
func canonical(frag string) string {
	d := xml.NewDecoder(strings.NewReader(frag))
	var b strings.Builder
	for {
		tok, err := d.Token()
		if err != nil {
			if err == io.EOF {
				return b.String()
			}
			return ""
		}
		switch t := tok.(type) {
		case xml.StartElement:
			attrs := make([]string, 0, len(t.Attr))
			for _, a := range t.Attr {
				attrs = append(attrs, a.Name.Local+"="+strconv.Quote(a.Value))
			}
			sort.Strings(attrs)
			b.WriteString("<" + t.Name.Local + " " + strings.Join(attrs, " ") + ">")
		case xml.EndElement:
			b.WriteString("</>")
		case xml.CharData:
			if s := strings.TrimSpace(string(t)); s != "" {
				b.WriteString(strconv.Quote(s))
			}
		}
	}
}
