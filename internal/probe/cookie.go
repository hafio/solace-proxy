package probe

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"

	"github.com/hafio/solace-proxy/internal/model"
)

// The cookie of this file is the paging cookie of P2a, the XML element
// more-cookie. The HTTP cookie of a SEMP session is in session.go.

// cookieLeaf reports whether name is one of the leaf elements the paging
// rule accepts below message-vpn (design 4.1, E21, derived from the schema).
func cookieLeaf(name string) bool {
	switch name {
	case "vpn-name", "following", "following-vpn-name", "count", "num-elements":
		return true
	}
	return false
}

// checkCookie decodes the content of a `more-cookie` as XML tokens, checks
// it against the allow-list of design 4.1 (E21) and returns it re-encoded
// with encoding/xml, so the next-page body is well formed and holds nothing
// that was not inside the cookie. Anything else is class `parse`.
//
// The allow-list, literally: the root is `rpc` (only the attribute
// `semp-version`) with exactly one child element `show`; `show` has exactly
// one child element `message-vpn`; below `message-vpn` only the five leaf
// names, each without attributes or children and with text of at most 64
// bytes; the whole cookie is at most 64 KiB. Reading choices not spelled out
// there, taken as "anything else is parse": a namespace, an attribute on
// `show` or `message-vpn`, a repeated `semp-version` attribute, text outside
// a leaf, a comment, a processing instruction and a directive are refused. A
// leaf may repeat: the 64 KiB cap exists because of it. CDATA and character references reach this check
// as decoded text and are re-encoded escaped, which says the same thing.
func checkCookie(raw string) (string, *failure) {
	if len(raw) > maxCookieBytes {
		return "", parseFailure("more-cookie is over 64 KiB")
	}
	dec := xml.NewDecoder(strings.NewReader(raw))
	var out bytes.Buffer
	enc := xml.NewEncoder(&out)
	var (
		depth        int // open elements
		roots        int
		rpcChildren  int
		showChildren int
		leafLen      int
	)
	// The decoder only hands over well-formed tokens, so the encoder cannot
	// fail on them; the first error is kept and checked once at the end.
	var encErr error
	emit := func(tok xml.Token) {
		if encErr == nil {
			encErr = enc.EncodeToken(tok)
		}
	}
	bad := func(what string) (string, *failure) {
		return "", parseFailure("more-cookie rejected: " + what)
	}
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			// The decoder's text can quote names from the reply: line only.
			return bad("not well-formed XML" + xmlWhere(err))
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := t.Name.Local
			if t.Name.Space != "" {
				return bad("element " + model.BrokerText(name) + " has a namespace")
			}
			switch depth {
			case 0:
				roots++
				if roots > 1 {
					return bad("a second element at the top level")
				}
				if name != "rpc" {
					return bad("the root is " + model.BrokerText(name) + ", not rpc")
				}
				for _, a := range t.Attr {
					if a.Name.Space != "" || a.Name.Local != "semp-version" {
						return bad("rpc has the attribute " + model.BrokerText(a.Name.Local))
					}
				}
				if len(t.Attr) > 1 {
					return bad("rpc repeats the attribute semp-version")
				}
			case 1:
				rpcChildren++
				if rpcChildren > 1 {
					return bad("a second element " + model.BrokerText(name) + " under rpc")
				}
				if name != "show" || len(t.Attr) > 0 {
					return bad("rpc holds " + model.BrokerText(name) + " instead of a plain show")
				}
			case 2:
				showChildren++
				if showChildren > 1 {
					return bad("a second element " + model.BrokerText(name) + " under show")
				}
				if name != "message-vpn" || len(t.Attr) > 0 {
					return bad("show holds " + model.BrokerText(name) + " instead of a plain message-vpn")
				}
			case 3:
				if !cookieLeaf(name) {
					return bad("element " + model.BrokerText(name) + " is not in the allow-list")
				}
				if len(t.Attr) > 0 {
					return bad("element " + model.BrokerText(name) + " has an attribute")
				}
				leafLen = 0
			default:
				return bad("element " + model.BrokerText(name) + " is nested below a leaf")
			}
			depth++
			emit(t.Copy())
		case xml.EndElement:
			depth--
			emit(t)
		case xml.CharData:
			if depth == 4 {
				leafLen += len(t)
				if leafLen > maxLeafText {
					return bad("a leaf text is over 64 bytes")
				}
				emit(t)
			} else if trimXML(string(t)) != "" {
				return bad("text outside a leaf element")
			}
		default: // comment, processing instruction, directive
			return bad("a comment, processing instruction or directive")
		}
	}
	if roots != 1 || rpcChildren != 1 || showChildren != 1 {
		return bad("it is not one rpc with one show with one message-vpn")
	}
	// uncovered: the encoder cannot fail on tokens the decoder has just handed over, and a bytes.Buffer never fails to write
	if err := errors.Join(encErr, enc.Flush()); err != nil {
		return bad("cannot re-encode: " + err.Error())
	}
	return out.String(), nil
}
