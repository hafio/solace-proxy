package validate

import (
	"errors"
	"math"
	"sort"
	"strings"
	"time"
)

// Check validates one value of one field. field is the path used in the
// error; value is the scalar as written in the file.
type Check func(field, value string) error

// ListCheck validates a whole list field, for example allow_sources.
type ListCheck func(field string, values []string) error

// Rule is one registered rule: what a config field accepts.
type Rule struct {
	// Key is the registry key: the field path with every bracket pair
	// emptied (see Key).
	Key string
	// Doc is a one-line statement of the grammar, for docs and tests.
	Doc string
	// Check validates one value. For a list field it validates one entry.
	Check Check
	// CheckList is set for list fields only; it validates the whole list
	// (the entries, their number and duplicates).
	CheckList ListCheck
}

// IsList reports whether the field is a list.
func (r Rule) IsList() bool { return r.CheckList != nil }

// Registry holds the rules, keyed by config field path. The config package
// validates a field by looking its rule up here, never with a hand-rolled
// check. Build one with New; it is immutable afterwards.
type Registry struct {
	rules map[string]Rule
}

// New builds the registry of every config field of design section 3.
func New() *Registry {
	return &Registry{rules: buildRules()}
}

// Rule returns the rule for a field path. Indexed paths are mapped through
// Key, so "listeners[3].bind" finds the rule "listeners[].bind". The path of
// one entry of a list field ("listeners[0].allow_sources[2]") finds the
// rule of the list.
func (r *Registry) Rule(field string) (Rule, bool) {
	key := Key(field)
	if rule, ok := r.rules[key]; ok {
		return rule, true
	}
	if list, ok := r.rules[strings.TrimSuffix(key, "[]")]; ok && strings.HasSuffix(key, "[]") && list.IsList() {
		return list, true
	}
	return Rule{}, false
}

// Keys returns every registered key, sorted. The config reflection test
// uses it to prove that no field lacks a rule and no rule lacks a field.
func (r *Registry) Keys() []string {
	keys := make([]string, 0, len(r.rules))
	for k := range r.rules {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Check validates one scalar value (or one entry of a list field) of the
// field at the given path. A path without a registered rule is itself an
// error: the field was added without a rule.
func (r *Registry) Check(field, value string) error {
	rule, ok := r.Rule(field)
	if !ok {
		return noRule(field, value)
	}
	return rule.Check(field, value)
}

// CheckList validates a whole list field. A path without a registered list
// rule is an error.
func (r *Registry) CheckList(field string, values []string) error {
	rule, ok := r.Rule(field)
	if !ok || !rule.IsList() {
		return noRule(field, "")
	}
	return rule.CheckList(field, values)
}

func noRule(field, value string) error {
	return NewError(field, value, "no validation rule is registered for this field",
		"register a rule for it in internal/validate/registry.go before using the field")
}

// Optional wraps a Check so that the empty string means "not set" and is
// accepted (design section 3: probe_host, probes.tls.ca_file and
// probes.tls.server_name).
func Optional(c Check) Check {
	return func(field, value string) error {
		if value == "" {
			return nil
		}
		return c(field, value)
	}
}

func intCheck(r IntRange) Check {
	return func(field, value string) error {
		_, err := Int(field, value, r)
		return err
	}
}

func durationCheck(r DurationRange) Check {
	return func(field, value string) error {
		_, err := Duration(field, value, r)
		return err
	}
}

func enumCheck(words ...string) Check {
	return func(field, value string) error { return Enum(field, value, words...) }
}

func portCheck(field, value string) error {
	_, err := Port(field, value)
	return err
}

func bindCheck(field, value string) error {
	_, err := BindAddr(field, value)
	return err
}

func sniHostCheck(field, value string) error {
	_, err := SNIHost(field, value)
	return err
}

func userTimeoutCheck(field, value string) error {
	_, _, err := UserTimeout(field, value)
	return err
}

func allowSourceCheck(field, value string) error {
	_, err := AllowSource(field, value)
	return err
}

func allowSourcesCheck(field string, values []string) error {
	_, err := AllowSources(field, values)
	return err
}

// sempFile is the rule of probes.semp.username_file and password_file:
// required in every mode (H30), else an absolute clean path. These two keys
// never echo their value, in any error: an operator may have pasted the
// secret itself where the path goes.
func sempFile(what string) Check {
	return func(field, value string) error {
		if value == "" {
			return &Error{Path: cleanField(field), Rule: "required in every mode, SEMP v1 is the only signal",
				Hint: "mount the " + what + " of the read-only SEMP user as a file and name its path here"}
		}
		err := FilePath(field, value)
		var ve *Error
		if errors.As(err, &ve) {
			ve.Value = ""
		}
		return err
	}
}

// buildRules returns a fresh table. It is a function, not a variable, so
// the package holds no global state.
func buildRules() map[string]Rule {
	rules := make(map[string]Rule)
	add := func(key, doc string, c Check) {
		rules[key] = Rule{Key: key, Doc: doc, Check: c}
	}
	const (
		docName  = "[a-z0-9]([a-z0-9-]*[a-z0-9])?, at most 48 characters"
		docVPN   = "1 to 32 printable ASCII characters, not * or ?, no leading or trailing space"
		docHost  = "RFC 1123 host name or IP literal"
		docPath  = "absolute, clean, no .."
		docBool  = "true or false"
		docPort  = "1..65535"
		docBind  = "IP literal and port, port 1024..65535"
		docCount = "0 or more"
	)
	minute := time.Minute
	hour := time.Hour
	sec := time.Second
	max64 := int64(math.MaxInt64)
	targetNode := enumCheck("active", "standby")
	policy := enumCheck("reject", "default")

	add("version", "1", Version)
	add("mode", "ha | dr", enumCheck("ha", "dr"))
	add("group", docName, Name)

	add("sites[].name", docName+", not active or standby", SiteName)
	add("sites[].nodes[].name", docName, Name)
	add("sites[].nodes[].host", docHost, Host)
	add("sites[].nodes[].probe_host", docHost+"; empty means not set", Optional(Host))

	add("probes.interval", "2s..60s", durationCheck(DurationRange{
		Min:      2 * sec,
		Max:      minute,
		BelowWhy: "a round closes at its tick + interval - 1s",
	}))
	add("probes.rise", "2..10", intCheck(IntRange{
		Min:      2,
		Max:      10,
		BelowWhy: "a node must be confirmed in a round after its first active answer, scenarios.md 3.9",
	}))
	add("probes.fall", "1..10", intCheck(IntRange{Min: 1, Max: 10}))
	add("probes.dns_refresh", "5s..1h", durationCheck(DurationRange{Min: 5 * sec, Max: hour}))

	add("probes.semp.scheme", "https | http", enumCheck("https", "http"))
	add("probes.semp.port", docPort, portCheck)
	add("probes.semp.allow_plaintext", docBool, Bool)
	add("probes.semp.timeout", "1s..30s", durationCheck(DurationRange{Min: sec, Max: 30 * sec}))
	add("probes.semp.username_file", "required; "+docPath, sempFile("user name"))
	add("probes.semp.password_file", "required; "+docPath, sempFile("password"))

	add("probes.tls.ca_file", docPath+"; empty means system roots", Optional(FilePath))
	add("probes.tls.server_name", "host name only, no wildcard; empty means not set", Optional(ServerName))
	add("probes.tls.insecure_skip_verify", docBool, Bool)

	add("resolution.hold", "0..10m", durationCheck(DurationRange{Min: 0, Max: 10 * minute}))

	add("transparent.topology", "active-passive | multi-active", enumCheck("active-passive", "multi-active"))

	add("vpns[].name", docVPN, VPNName)
	add("vpns[].pinned_site", docName+"; names a declared site", Name)

	add("listeners[].name", docName, Name)
	add("listeners[].bind", docBind, bindCheck)
	add("listeners[].protocol", "tcp | tcps | ws | wss | http | https", enumCheck("tcp", "tcps", "ws", "wss", "http", "https"))
	add("listeners[].backend_port", docPort, portCheck)
	add("listeners[].backend_port_overrides[]", docPort+"; the key names a declared node", portCheck)
	add("listeners[].vpn", docVPN+"; names a declared VPN", VPNName)
	add("listeners[].target.site", "active | standby | "+docName, Name)
	add("listeners[].target.node", "active | standby", targetNode)
	add("listeners[].max_connections", docCount, intCheck(IntRange{Min: 0, Max: max64}))
	rules["listeners[].allow_sources"] = Rule{
		Key:       "listeners[].allow_sources",
		Doc:       "CIDR prefix or address, canonical, at most 256 entries, no duplicates",
		Check:     allowSourceCheck,
		CheckList: allowSourcesCheck,
	}
	add("listeners[].upstream_source", "proxy | client", enumCheck("proxy", "client"))

	add("listeners[].sni.peek_timeout", "1s..30s", durationCheck(DurationRange{Min: sec, Max: 30 * sec}))
	add("listeners[].sni.no_sni", "reject | default", policy)
	add("listeners[].sni.unknown_sni", "reject | default", policy)
	add("listeners[].sni.default", "a named site: "+docName, Name)
	add("listeners[].sni.default.vpn", docVPN+"; names a declared VPN", VPNName)
	add("listeners[].sni.default.target.site", "active | standby | "+docName, Name)
	add("listeners[].sni.default.target.node", "active | standby", targetNode)
	add("listeners[].sni.routes[].host", "DNS name, optional leading *., lower-cased", sniHostCheck)
	add("listeners[].sni.routes[].vpn", docVPN+"; names a declared VPN", VPNName)
	add("listeners[].sni.routes[].target.site", "active | standby | "+docName, Name)
	add("listeners[].sni.routes[].target.node", "active | standby", targetNode)

	add("limits.max_connections", "1..1000000", intCheck(IntRange{Min: 1, Max: 1000000}))
	add("limits.max_peeks", "1..65536", intCheck(IntRange{Min: 1, Max: 65536}))
	add("limits.max_dials_per_node", "1..65536", intCheck(IntRange{Min: 1, Max: 65536}))
	add("limits.max_per_source", docCount, intCheck(IntRange{Min: 0, Max: max64}))
	add("limits.handshake_timeout", "1s..60s", durationCheck(DurationRange{Min: sec, Max: minute}))
	add("limits.dial_timeout", "1s..30s", durationCheck(DurationRange{Min: sec, Max: 30 * sec}))
	add("limits.half_close_timeout", "1s..10m", durationCheck(DurationRange{Min: sec, Max: 10 * minute}))
	add("limits.fd_check", "enforce | warn", enumCheck("enforce", "warn"))

	for _, side := range []string{"client", "upstream"} {
		add("keepalive."+side+".idle", "1s..2h", durationCheck(DurationRange{Min: sec, Max: 2 * hour}))
		add("keepalive."+side+".interval", "1s..5m", durationCheck(DurationRange{Min: sec, Max: 5 * minute}))
		add("keepalive."+side+".count", "1..20", intCheck(IntRange{Min: 1, Max: 20}))
	}
	add("keepalive.user_timeout", "auto, 0 or 1s..1h", userTimeoutCheck)

	add("admin.bind", docBind, bindCheck)
	add("admin.pprof", docBool, Bool)

	add("log.level", "debug | info | warn | error", enumCheck("debug", "info", "warn", "error"))
	add("log.connections", "off | errors | all", enumCheck("off", "errors", "all"))

	add("reload.watch_interval", "0 or 1s..10m", durationCheck(DurationRange{Min: sec, Max: 10 * minute, AllowZero: true}))

	add("shutdown.pre_stop_delay", "0..5m", durationCheck(DurationRange{Min: 0, Max: 5 * minute}))
	add("shutdown.drain_timeout", "0..1h", durationCheck(DurationRange{Min: 0, Max: hour}))
	add("shutdown.close_spread", "0..5m", durationCheck(DurationRange{Min: 0, Max: 5 * minute}))

	return rules
}
