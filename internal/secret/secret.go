// Package secret holds the credential type of the proxy. A Secret prints,
// formats, logs and marshals as a fixed mask, whatever verb or encoder is
// used; the one way to get the content out is the explicit Reveal method,
// which only the SEMP request builder calls. Files are the only source
// (LoadFile): never argv, never the environment.
//
// The package imports no other package of this module (design section 11).
package secret

import (
	"fmt"
	"io"
	"log/slog"
)

// Mask is what a Secret shows in place of its content.
const Mask = "[masked]"

// Secret is a credential. The zero value is an empty secret.
//
// The content sits inside a closure, never in a field. Package fmt cannot
// call methods on a value it reaches through an unexported struct field, so
// there it prints the fields by reflection: a string or a pointer to one
// would be printed as content (a pointer too, on a verb it does not accept,
// such as %s). A function value prints as an address under every verb, and
// reflection cannot look inside it. A Secret is therefore not comparable
// with ==, which also rules out a comparison that is not constant-time.
type Secret struct {
	reveal func() string
}

// New wraps a value. Production code gets its secrets from LoadFile; New is
// for tests and for callers that already hold the value.
func New(value string) Secret {
	return Secret{reveal: func() string { return value }}
}

// Reveal returns the content. It is the single, greppable way out of the
// type: the only legitimate caller is the SEMP request builder that sets
// the Basic authorization header. Never pass the result to a logger, an
// error or a format verb.
func (s Secret) Reveal() string {
	if s.reveal == nil {
		return ""
	}
	return s.reveal()
}

// IsZero reports whether the secret holds no content.
func (s Secret) IsZero() bool { return s.Reveal() == "" }

// String returns the mask (fmt.Stringer).
func (Secret) String() string { return Mask }

// GoString returns the quoted mask (fmt.GoStringer).
func (Secret) GoString() string { return `"` + Mask + `"` }

// LogValue returns the mask as a log value (slog.LogValuer).
func (Secret) LogValue() slog.Value { return slog.StringValue(Mask) }

// Format implements fmt.Formatter so that every verb (%v, %+v, %s, %q, %x,
// %d and the rest) prints the mask and nothing else; %#v prints GoString.
func (s Secret) Format(f fmt.State, verb rune) {
	if verb == 'v' && f.Flag('#') {
		_, _ = io.WriteString(f, s.GoString())
		return
	}
	_, _ = io.WriteString(f, Mask)
}

// MarshalText returns the mask, so text encoders (and YAML encoders that
// honour encoding.TextMarshaler) never see the content.
func (Secret) MarshalText() ([]byte, error) { return []byte(Mask), nil }

// MarshalJSON returns the quoted mask.
func (Secret) MarshalJSON() ([]byte, error) { return []byte(`"` + Mask + `"`), nil }
