package probe

// The names below are the one place where tools/labcapture (WO-04) reads
// what the prober asks: the lab tool sends the same two request bodies to
// the same path and checks a paging cookie with the same rule, so that a
// lab capture is a capture of what the proxy would see. Nothing in the
// package uses them; they only re-export constants and the cookie check.
const (
	// RequestRedundancy is the constant body of P1 (design 4.1).
	RequestRedundancy = bodyRedundancy
	// RequestMessageVPN is the constant body of P2a (design 4.1).
	RequestMessageVPN = bodyMessageVPN
	// RequestPath is the one SEMP path (design 4.1).
	RequestPath = semPath
	// MaxPages is the page cap of one P2a request (E21).
	MaxPages = maxPages
)

// CheckMoreCookie decodes the content of a `more-cookie`, checks it against
// the allow-list of design 4.1 (E21) and returns it re-encoded, the body of
// the next-page request. The error text is safe to print: it never holds a
// reply body.
func CheckMoreCookie(raw string) (string, error) {
	next, f := checkCookie(raw)
	if f != nil {
		return "", f
	}
	return next, nil
}
