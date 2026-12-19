package model

import (
	"strings"
	"unicode/utf8"
)

// BrokerTextMax is the longest broker text, in bytes (design 4.1 step 6, 10).
const BrokerTextMax = 256

// SNITextMax is the longest SNI value in a log line, in bytes (design 6.3).
const SNITextMax = 255

// brokerTextReplacement is what replaces invalid UTF-8: U+FFFD, the Unicode
// replacement character, as strings.ToValidUTF8 is asked to (design 4.1 step
// 6). It is written as an escape so that the source stays ASCII.
const brokerTextReplacement = "\uFFFD"

// BrokerText makes a string that came from a broker reply or from a broker
// side failure (a role, an activity or status text, a down-reason, a router
// name, the reason attribute, a Location value, the certificate names in a
// TLS error, the element path of a parse failure) safe to put in a log line,
// an error, /status or a metric help text (design 4.1 step 6, 10).
//
// Invalid UTF-8 is replaced first, each run of invalid bytes by one U+FFFD,
// and the result is then cut to at most BrokerTextMax bytes, backing off to
// the start of the character that does not fit, so a multi-byte character is
// never cut in the middle and the result is always valid UTF-8. Callers
// compare the text before they call this (design 4.1 step 5).
func BrokerText(s string) string {
	return cutText(s, BrokerTextMax)
}

// SNIText makes an SNI value, which is client input, safe to log as a quoted
// attribute: invalid UTF-8 replaced and the result cut to SNITextMax bytes
// (design 6.3), by the same rules as BrokerText.
func SNIText(s string) string {
	return cutText(s, SNITextMax)
}

// cutText replaces invalid UTF-8 and cuts to at most limit bytes at a character
// boundary; BrokerText and SNIText share it.
func cutText(s string, limit int) string {
	s = strings.ToValidUTF8(s, brokerTextReplacement)
	if len(s) <= limit {
		return s
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}
