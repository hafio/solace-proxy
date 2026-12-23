// Package fakebroker is the fake Solace broker of the tests and of the dev
// stack (design 4.1, 15; WO-09). One Node is the SEMP v1 endpoint of one
// broker: `POST /SEMP` answering the two probe requests (P1, P2a) and
// nothing else, with every reply shape the probers must survive scripted
// through a Script. A Backend is the TCP side the proxy relays to.
//
// The reply shapes follow facts F-H7, F-H8, F-M1, F-M4 and F-M7 to F-M9;
// where a lab capture differs, that is a follow-up item (H33), not a change
// made here. The package imports only internal/model (design 11), keeps no
// package-level state, and waits (delays, hangs) on the injected clock.
package fakebroker

import (
	"time"

	"github.com/hafio/solace-proxy/internal/model"
)

// Script is everything a test or the control endpoint can change about one
// node. The zero value is not useful; start from DefaultScript.
type Script struct {
	Redundancy Redundancy // the P1 reply
	VPNs       []VPN      // the P2a entries, in order, malformed and duplicate ones included
	// OmitVPNElement makes an ok P2a reply carry no message-vpn element at
	// all (design 4.1 step 4: class parse), unlike an empty VPNs list,
	// which gives the element with no entry.
	OmitVPNElement bool
	Paging         Paging
	Failure        Failure
	Auth           Auth
	Sessions       Sessions
}

// The made-up credential DefaultScript requires. H30: a read-only SEMP
// account is mandatory in every mode, so a fake that answers without
// credentials would let a prober that sends none pass its tests.
const (
	DefaultUsername = "admin-ro"
	DefaultPassword = "fake-password-example"
)

// DefaultScript is a standalone Primary broker as measured in F-M4: role
// Primary, its own router Local Active, the other Shutdown, no VPN, no
// paging, no failure, and Basic auth required with DefaultUsername and
// DefaultPassword. A test that wants no authentication turns it off with
// Update(func(s *Script) { s.Auth.Required = false }).
func DefaultScript() Script {
	return Script{
		Redundancy: NewRedundancy("Primary"),
		Auth:       Auth{Required: true, Username: DefaultUsername, Password: DefaultPassword},
	}
}

// clone copies the slices, so a reply is rendered from a snapshot that a
// concurrent Update cannot change.
func (s Script) clone() Script {
	s.VPNs = append([]VPN(nil), s.VPNs...)
	return s
}

// Redundancy scripts the P1 reply (F-H7). Text fields are written as given,
// so padding and another case reach the prober unchanged (design 4.1 step 5).
type Redundancy struct {
	// Omit gives an ok reply without the redundancy element (class parse).
	Omit bool
	// Role is the active-standby-role text: Primary, Backup, Monitor,
	// Undefined or anything else; OmitRole leaves the element out.
	Role     string
	OmitRole bool
	// PrimaryActivity and BackupActivity are the activity texts of the two
	// virtual routers (the five of F-H8, or any other text); the Omit flags
	// leave the router's status out, as a monitor node does.
	PrimaryActivity     string
	BackupActivity      string
	OmitPrimaryActivity bool
	OmitBackupActivity  bool
	MateRouterName      string
	ConfigStatus        string // F-M4: Shutdown
	RedundancyStatus    string // F-M4: Down; the prober never reads it (R18)
}

// NewRedundancy returns the reply of a standalone node with the given role,
// as F-M4 and F-M9 measured it: for Primary the primary router is Local
// Active and the backup one Shutdown, for Backup the other way round. Any
// other role (a monitor node) has no own-role router: both are left out.
func NewRedundancy(role string) Redundancy {
	r := Redundancy{
		Role:             role,
		ConfigStatus:     "Shutdown",
		RedundancyStatus: "Down",
	}
	switch role {
	case "Primary":
		r.PrimaryActivity = string(model.ActivityLocalActive)
		r.BackupActivity = string(model.ActivityShutdown)
	case "Backup":
		r.PrimaryActivity = string(model.ActivityShutdown)
		r.BackupActivity = string(model.ActivityLocalActive)
	default:
		r.OmitPrimaryActivity = true
		r.OmitBackupActivity = true
	}
	return r
}

// SetActivities sets the activity of the own-role router (the backup one
// for role Backup, else the primary one) and of the other router, and puts
// both back into the reply.
func (r *Redundancy) SetActivities(own, other string) {
	r.OmitPrimaryActivity, r.OmitBackupActivity = false, false
	if r.Role == "Backup" {
		r.BackupActivity, r.PrimaryActivity = own, other
		return
	}
	r.PrimaryActivity, r.BackupActivity = own, other
}

// VPN scripts one entry of the P2a reply (F-M1, F-M7, F-M8).
type VPN struct {
	Name        string
	LocalStatus string // the five texts of model.LocalStatus, or any text; empty is an empty element
	DownReason  string // left out when empty (F-M1)
	Enabled     bool
	Operational bool
	// LocallyConfigured is rendered as the text true or false.
	LocallyConfigured bool
	// OmitName and OmitLocalStatus make a malformed entry (design 4.1 step 4).
	OmitName        bool
	OmitLocalStatus bool
}

// NewVPN returns a configured, enabled, operational entry with the given
// local-status.
func NewVPN(name string, status model.LocalStatus) VPN {
	return VPN{
		Name: name, LocalStatus: string(status),
		Enabled: true, Operational: true, LocallyConfigured: true,
	}
}

// CookieShape is the shape of the more-cookie a page carries. Everything but
// CookieGood is one the prober must refuse (design 4.1 paging rule, E21;
// WO-10): the fake produces each so the prober's checks can be proven.
type CookieShape string

const (
	CookieGood           CookieShape = ""                    // a cookie the checks accept
	CookieLeaf64         CookieShape = "leaf-64"             // good: a leaf text of exactly 64 bytes (the limit)
	CookieTotal64K       CookieShape = "total-64k"           // good: a cookie of exactly 65536 bytes (the limit)
	CookieSecondCommand  CookieShape = "second-command"      // a second element under rpc
	CookieSecondShowItem CookieShape = "second-show-element" // a second element under show
	CookieForeignElement CookieShape = "foreign-element"     // an element outside the allow-list
	CookieAttribute      CookieShape = "attribute"           // an attribute on a leaf
	CookieRPCAttribute   CookieShape = "rpc-attribute"       // an attribute on rpc other than semp-version
	CookieNested         CookieShape = "nested"              // a child element below a leaf
	CookieLongText       CookieShape = "long-text"           // a leaf text over 64 bytes
	CookieOversize       CookieShape = "oversize"            // the whole cookie over 64 KiB
	CookieWrongRoot      CookieShape = "wrong-root"          // the root is not rpc
	CookieWrongShowChild CookieShape = "wrong-show-child"    // show holds something other than message-vpn
	CookieTwoRoots       CookieShape = "two-roots"           // two elements inside more-cookie
	CookieNoElement      CookieShape = "no-element"          // text only inside more-cookie
)

// CookieShapes lists every shape.
func CookieShapes() []CookieShape {
	return []CookieShape{
		CookieGood, CookieLeaf64, CookieTotal64K, CookieSecondCommand, CookieSecondShowItem, CookieForeignElement,
		CookieAttribute, CookieRPCAttribute, CookieNested, CookieLongText,
		CookieOversize, CookieWrongRoot, CookieWrongShowChild, CookieTwoRoots,
		CookieNoElement,
	}
}

// Paging scripts the paging of the P2a reply (F-R4: at most 100 objects per
// page; paging was never seen on a lab broker, U8). With PageSize and Pages
// both zero the reply is one page without a cookie.
type Paging struct {
	// PageSize is the number of VPNs per page; with Pages set and PageSize
	// zero it is 1.
	PageSize int
	// Pages is the number of pages to serve; zero means as many as the VPNs
	// need. Pages beyond the VPN list are empty (a chain of more than 100
	// pages needs no 100 entries).
	Pages int
	// BadCookie is the shape of the cookie the page BadAtPage (0 is the
	// first page) carries; CookieGood leaves every cookie well formed.
	BadCookie CookieShape
	BadAtPage int
	// RepeatCookie makes every page after the first carry the cookie of the
	// second page again (a repeated cookie, E21).
	RepeatCookie bool
}

// Failure scripts a failing or slow answer. A request it applies to is
// answered in this order: wait Delay; hang (no answer, the connection is
// dropped after HangFor); malformed XML; a fixed HTTP status (with Location
// for a 3xx); an execute-result other than ok; else the normal reply, with
// Delay and OversizeBytes still in effect.
type Failure struct {
	// Kind limits the failure to one request kind; empty means all, and
	// then it also applies to requests that match neither constant body.
	Kind model.ProbeKind
	// FromPage, for P2a, is the first page (0 is the first request) the
	// failure applies to; a failure with FromPage above zero never touches
	// P1 and the first page.
	FromPage int

	Delay   time.Duration // answer delay, waited on the injected clock (2.5 s, 4 s for the pending rules)
	Hang    bool          // never answer; the connection is dropped after HangFor
	HangFor time.Duration // zero means MaxWait

	Malformed  bool   // 200 with a document that is cut off
	HTTPStatus int    // a fixed status with an empty body; outside 200..599 it is answered 500
	Location   string // sent with the status; with Location and no status the status is 302

	ExecuteCode string // an execute-result code other than ok, for example fail
	Reason      string // its reason attribute

	NoExecuteResult bool // the normal reply, without the execute-result element
	OversizeBytes   int  // pad the reply with an XML comment of this many bytes

	// Gzip sends the reply gzip-compressed with Content-Encoding: gzip,
	// whatever the request asked for (a prober with compression off must not
	// decompress it, design 4.1).
	Gzip bool
	// HeaderBytes adds one padding response header (X-Fakebroker-Padding)
	// of this many bytes, for an over-size header (64 KiB limit, design
	// 4.1). It is bounded at MaxHeaderPad (1 MiB): a larger value is cut.
	HeaderBytes int
	// RawBody, when not empty, is the reply body verbatim with HTTP 200 and
	// no XML rendering, so a test can send invalid UTF-8 or any other shape
	// (xml.EscapeText would replace invalid bytes). Delay, Hang and a fixed
	// status or execute failure still take precedence; Gzip and HeaderBytes
	// apply to it.
	RawBody []byte
}

// MaxHeaderPad bounds Failure.HeaderBytes.
const MaxHeaderPad = 1 << 20

// MaxWait caps a scripted Delay and HangFor, so a stuck test or a stack
// left running is bounded; it is below the server's write timeout.
const MaxWait = time.Minute

func (f Failure) active() bool {
	return f.Delay > 0 || f.Hang || f.Malformed || f.HTTPStatus != 0 || f.Location != "" ||
		f.ExecuteCode != "" || f.NoExecuteResult || f.OversizeBytes > 0 ||
		f.Gzip || f.HeaderBytes > 0 || len(f.RawBody) > 0
}

// applies reports whether f touches a request of the kind (empty when the
// request matched neither body) and page.
func (f Failure) applies(kind model.ProbeKind, page int) bool {
	if !f.active() || (f.Kind != "" && f.Kind != kind) {
		return false
	}
	return f.FromPage == 0 || (kind == model.ProbeMessageVPN && page >= f.FromPage)
}

// Sessions scripts the SEMP sessions (F-T9): every accepted Basic login opens
// one and sets the cookies Session and ProxySession, and a request with the
// Session cookie of an open one is accepted without an Authorization header.
// The zero value is such a broker without a cap.
type Sessions struct {
	NoCookie bool // no cookie is set
	Refuse   bool // the cookies it sets are refused
	// RefusalStatus is the status of a refused or unknown cookie; zero means
	// 401.
	RefusalStatus int
	// Max is the number of sessions that may be open; a login beyond it is
	// answered 529. Zero means no cap.
	Max int
}

// Auth scripts Basic authentication. With Required false every request is
// accepted; otherwise only the credential below. Changing it models the
// credential files changing (R6).
type Auth struct {
	Required bool
	Username string
	Password string
}
