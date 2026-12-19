package validate

import (
	"net/netip"
	"strconv"
	"strings"
)

const (
	maxNameLen  = 48
	maxVPNLen   = 32
	maxHostLen  = 253
	maxLabelLen = 63

	nameHint    = "write 1 to 48 characters: lower-case letters, digits and hyphens, starting and ending with a letter or digit"
	vpnHint     = "write 1 to 32 printable ASCII characters (space to ~), not * and not ?, with no space at either end"
	hostHint    = "write the host name or IP address alone: no scheme, port, path, user info or whitespace"
	serverHint  = "write a host name only: no wildcard, no IP address, no scheme, port, path, user info or whitespace"
	sniHostHint = "write a DNS name, optionally with a single leading *. such as *.pay.example.com"
)

// Name validates a group, site, node or listener name (and any reference to
// one): [a-z0-9]([a-z0-9-]*[a-z0-9])?, at most 48 characters. Uniqueness in
// scope is a cross-element rule: see Unique.
func Name(field, value string) error {
	if value == "" {
		return NewError(field, value, "empty", nameHint)
	}
	if len(value) > maxNameLen {
		return NewError(field, value, "longer than 48 characters", nameHint)
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !isLower(c) && !isDigit(c) && c != '-' {
			return NewError(field, value, "contains a character other than a-z, 0-9 and hyphen", nameHint)
		}
	}
	if value[0] == '-' || value[len(value)-1] == '-' {
		return NewError(field, value, "starts or ends with a hyphen", nameHint)
	}
	return nil
}

// SiteName validates a site name: the Name grammar, minus the two words a
// listener target uses as role selectors (design 3: `target.site` is
// active, standby or a declared site), so a target is never read two ways.
func SiteName(field, value string) error {
	if err := Name(field, value); err != nil {
		return err
	}
	if value == "active" || value == "standby" {
		return NewError(field, value, "a reserved word (active and standby select a role in target.site)", "pick another site name, such as dc1")
	}
	return nil
}

// VPNName validates a Message VPN name exactly as design section 3 states:
// 1 to 32 characters, printable ASCII only (0x20 to 0x7E), not * and not ?,
// no leading or trailing space. An inner space is accepted, and so are %,
// angle brackets and quotes: the name is never sent to a broker. The error
// echoes the name quoted with QuoteToASCII, so an unsafe character prints
// escaped.
func VPNName(field, value string) error {
	if value == "" {
		return newNameError(field, value, "empty", vpnHint)
	}
	for i := 0; i < len(value); i++ {
		if c := value[i]; c < 0x20 || c > 0x7e {
			return newNameError(field, value, "contains a character that is not printable ASCII (0x20 to 0x7E)", vpnHint)
		}
	}
	if strings.ContainsAny(value, "*?") {
		return newNameError(field, value, "contains * or ?, which are wildcards", vpnHint)
	}
	if value[0] == ' ' || value[len(value)-1] == ' ' {
		return newNameError(field, value, "has a leading or trailing space", vpnHint)
	}
	if len(value) > maxVPNLen {
		return newNameError(field, value, "longer than 32 characters", vpnHint)
	}
	return nil
}

// Host validates a data-plane or probe address: an RFC 1123 host name or an
// IP literal (IPv6 without brackets). No scheme, port, path, user info or
// whitespace. The empty string is refused; wrap with Optional where it
// means "not set".
func Host(field, value string) error {
	return host(field, value, true, hostHint)
}

// ServerName validates probes.tls.server_name: a host name only, no
// wildcard and no IP literal.
func ServerName(field, value string) error {
	return host(field, value, false, serverHint)
}

func host(field, value string, allowIP bool, hint string) error {
	if value == "" {
		return NewError(field, value, "empty", hint)
	}
	if len(value) > maxHostLen {
		return NewError(field, value, "longer than 253 characters", hint)
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !isLower(c) && !isUpper(c) && !isDigit(c) && c != '.' && c != '-' && c != ':' {
			return NewError(field, value, "contains a character a host name cannot have", hint)
		}
	}
	if strings.IndexByte(value, ':') >= 0 {
		addr, err := netip.ParseAddr(value)
		if err != nil || !addr.Is6() {
			return NewError(field, value, "has a colon but is not an IPv6 literal (a scheme, a port or a malformed address)", hint)
		}
		if !allowIP {
			return NewError(field, value, "is an IP literal where a name is required", hint)
		}
		return nil
	}
	if _, err := netip.ParseAddr(value); err == nil {
		if !allowIP {
			return NewError(field, value, "is an IP literal where a name is required", hint)
		}
		return nil
	}
	if rule := labelRule(value); rule != "" {
		return NewError(field, value, rule, hint)
	}
	return nil
}

// SNIHost validates an SNI route host: a DNS name with an optional single
// leading "*.". It returns the value lower-cased (design section 3: SNI
// hosts are lower-cased at load). Duplicates on one listener are a
// cross-element rule: see Unique.
func SNIHost(field, value string) (string, error) {
	if value == "" {
		return "", NewError(field, value, "empty", sniHostHint)
	}
	if len(value) > maxHostLen {
		return "", NewError(field, value, "longer than 253 characters", sniHostHint)
	}
	name := strings.TrimPrefix(value, "*.")
	for i := 0; i < len(name); i++ {
		c := name[i]
		if !isLower(c) && !isUpper(c) && !isDigit(c) && c != '.' && c != '-' {
			return "", NewError(field, value, "contains a character a DNS name cannot have (a * is allowed only as a leading *.)", sniHostHint)
		}
	}
	if rule := labelRule(name); rule != "" {
		return "", NewError(field, value, rule, sniHostHint)
	}
	return strings.ToLower(value), nil
}

// labelRule checks the dot-separated labels of a name whose characters are
// already known to be letters, digits, hyphen and dot. It returns the rule
// text of the first problem, or "" when the name is well formed.
func labelRule(name string) string {
	labels := strings.Split(name, ".")
	for _, l := range labels {
		switch {
		case l == "":
			return "has an empty label (a leading, trailing or doubled dot)"
		case len(l) > maxLabelLen:
			return "has a label longer than 63 characters"
		case l[0] == '-' || l[len(l)-1] == '-':
			return "has a label that starts or ends with a hyphen"
		}
	}
	if allDigits(labels[len(labels)-1]) {
		return "ends in an all-digit label, which is not a host name"
	}
	if isHexNumber(labels[len(labels)-1]) {
		return "ends in a hex-number label (0x...), which is not a host name"
	}
	return ""
}

// isHexNumber reports whether a label is 0x or 0X followed by hex digits or
// nothing: the form some resolvers read as a number.
func isHexNumber(l string) bool {
	if len(l) < 2 || l[0] != '0' || (l[1] != 'x' && l[1] != 'X') {
		return false
	}
	for i := 2; i < len(l); i++ {
		c := l[i]
		if !isDigit(c) && !(c >= 'a' && c <= 'f') && !(c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return true
}

// Unique checks that no value repeats. pathAt gives the field path of entry
// i; the error is on the first repeated entry and names the entry it
// repeats. The value is echoed under the NewError policy.
func Unique(pathAt func(i int) string, values []string) error {
	seen := make(map[string]int, len(values))
	for i, v := range values {
		if j, ok := seen[v]; ok {
			return NewError(pathAt(i), v, "repeats entry "+strconv.Itoa(j)+", names must be unique in their scope", "rename or remove one of the two")
		}
		seen[v] = i
	}
	return nil
}
