# Design

Target design for v1 (revision 2, after the plan review). Fact references
(`F-xx`) point to `facts.md`. Items a lab result may change are marked
`[LAB]`; WO-05 folds the results back into this file. Signal items carry no
`[LAB]` mark: under H33 the human's statements and the measurements F-M1 to
F-M11 are the design basis, and the signal captures (`scenarios.md` 6.2)
are confirmations that block no work order.

The signal logic was rewritten on 2026-12-17 from `scenarios.md` (H30 to
H33), which is normative for it (section 4); the lines that carry it in
sections 2, 3, 4, 5, 7, 9, 10 and 13 to 16 have had one independent review,
whose decisions are applied (2026-12-17). The conflict hold (H34,
2026-12-18; `scenarios.md` R30) is applied in sections 1, 3, 4, 5, 7, 9 and
14 to 16; it has had one independent review, whose decisions are applied
(2026-12-18). The limit of H41 on that hold (2026-12-20; E64) is applied
in sections 1, 4, 7, 9 and 15 and has had no review pass.

Transparent mode and the source allow-list (H15, added 2026-12-17: 6.2,
6.7 and the lines that point there) have had one verification pass, not
the two full review passes (README section 9).

The answers H25 to H29 (instance-agnostic config and replicas in 3 and 14,
the Compose transparent set in 13 and 10, the library and reload answers
in 7 and 9) were added later the same day and have had no review pass.

## 1. Principles

1. The proxy routes; the broker enforces. A wrong or stale route must end in
   a broker-side rejection, never in data reaching the wrong place.
2. One target per route at any time. Ambiguity (two actives) keeps the
   originally active target for `hold`, then refuses new connections
   (H34, R30), and refuses at once when the proxy has not seen the pair
   as active and standby (H41, E64); it never splits traffic.
3. The data path carries bytes only. The single exception is reading the TLS
   ClientHello to get the SNI name, done by `crypto/tls`.
4. Established connections are never closed by a routing change (H6).
5. Every operator value passes the validation gate before use. Nothing an
   operator or a client supplies is interpolated into a URL, a command or a
   structured format.
6. A systemic misconfiguration stops startup (or rejects a reload) with an
   actionable error. A single bad runtime item (one probe, one connection) is
   skipped and counted.
7. No global state. Packages export factory functions; state lives in the
   returned value; clock, dialer, logger and metrics are injected.
8. A problem with one VPN, one listener or one node must not take capacity
   from the others.

## 2. Topology and modes

- A group is 1 or 2 sites. A site is 1 or 2 nodes. A group names at least
  two brokers in total (H24). The monitor node is never configured (it
  carries no traffic, F-H10); one configured by mistake is excluded by the
  role guard (4.3, R11, SC14).
- `mode: ha` requires exactly 1 site with exactly 2 nodes. `mode: dr`
  requires exactly 2 sites, of 1 or 2 nodes each, and at least one VPN. A
  mismatch is a load error. A one-node site exists only in `dr` mode.
- Four named deployment shapes (H16); they are the complete list of valid
  topologies (H24):

  | Shape | Mode | Sites and nodes |
  | --- | --- | --- |
  | HA only | `ha` | 1 site, 2 nodes |
  | DR only | `dr` | 2 sites, 1 node each (a replicated pair of brokers without HA redundancy) |
  | HA with DR | `dr` | 2 sites, 2 nodes each |
  | HA with DR on one site only | `dr` | 2 sites, one with 2 nodes and one with 1 node |

  A group that names a single broker is refused at load (H24): the proxy
  needs at least two brokers to choose between. A `mode: ha` group of one
  node is a load error whose message names the fix (3).
- A one-node site has no HA election to follow. Its single node is read
  like any node (R12): a standalone broker reports `Primary` with the
  primary virtual router `Local Active` (F-M4, F-M9), so it is the site's
  active node while it answers so, and its VPNs are read with
  `show message-vpn *` like those of any resolved node (R19). No `standby`
  node exists on it: a slot that needs one there resets with
  `standby-unavailable` (R23 row 6), and a `standby` node
  selector that can never find one is a load error (5). Each site is
  judged by its own node count. In the asymmetric shape the two-node site
  follows its HA election and the one-node site has none, so of the two
  `standby` node slots only the one that falls on the two-node site
  resolves: `active/standby` while that site is the active site,
  `standby/standby` while it is the standby site.
- In `ha` mode the question is "which node is HA-active". No VPN is involved.
- In `dr` mode the question is asked per VPN: "at which site does the
  HA-active node read this VPN `Up`" (the active site, R19 to R21; no
  configured replication role is read), "and which node is HA-active
  there" (R13).
- The four roles for a VPN: `active/active` (active site, active node),
  `active/standby`, `standby/active`, `standby/standby`. They are called
  slots. Every route selects one slot; the default is `active/active` (H4).

## 3. Configuration

One YAML file, strict: unknown keys, duplicate keys and wrong types are
errors. No environment expansion inside the file. Secrets are referenced by
file path only.

```yaml
version: 1
mode: dr                         # ha | dr
group: emea-prod                 # label for logs and metrics

sites:                           # ha: 1 site of 2 nodes; dr: 2 sites
  - name: site-a
    nodes:                       # dr: 1 or 2 per site; ha: exactly 2
      - name: a1
        host: broker-a1.dc1.example.internal   # data-plane address
        probe_host: ""           # optional address for probes; default: host
      - name: a2
        host: broker-a2.dc1.example.internal
  - name: site-b
    nodes:
      - { name: b1, host: broker-b1.dc2.example.internal }
      - { name: b2, host: broker-b2.dc2.example.internal }

probes:
  interval: 3s                   # 2s..60s; a round closes at tick + interval - 1s
  rise: 2                        # 2..10; a floor (scenarios.md 3.9)
  fall: 2                        # 1..10
  dns_refresh: 30s
  semp:                          # required in every mode: SEMP v1 is the only signal
    scheme: https                # https; http needs allow_plaintext
    port: 1943                   # default: 1943 with https, 8080 with http
    allow_plaintext: false       # named opt-in for scheme http
    timeout: 3s                  # 1s..30s and at most 2 x interval - 1s
    username_file: /run/secrets/semp-username
    password_file: /run/secrets/semp-password
  tls:                           # for https SEMP
    ca_file: ""                  # PEM bundle; empty means system roots
    server_name: ""              # optional name to verify instead of the host
    insecure_skip_verify: false  # named opt-in, warned at every load

resolution:
  hold: 15s                      # 0..10m; for a silent target (R14) and a conflict (R30)

transparent:                     # instance-wide, used only with upstream_source: client
  topology: active-passive       # active-passive | multi-active (6.7, E47)

vpns:                            # dr only
  - name: orders                 # replicated VPN (default)
  - name: payments               # replicated VPN (the SNI route below)
  - name: audit
    pinned_site: site-a          # not replicated: always this site

listeners:
  - name: orders-smf
    bind: "0.0.0.0:55555"        # port 1024..65535
    protocol: tcp                # tcp | tcps | ws | wss | http | https
    backend_port: 55555
    backend_port_overrides: {}   # node name -> port
    vpn: orders
    target: { site: active, node: active }
    max_connections: 0           # 0 means no listener cap
    allow_sources: []            # CIDR prefixes or addresses; [] = all
    upstream_source: proxy       # proxy | client (transparent, 6.7)
  - name: tls-shared
    bind: "0.0.0.0:55443"
    protocol: tcps
    backend_port: 55443
    sni:
      peek_timeout: 5s
      no_sni: reject             # reject | default
      unknown_sni: reject        # reject | default
      default: null              # optional: { vpn, target } or a named site
      routes:
        - host: orders.msg.example.com
          vpn: orders
        - host: "*.pay.example.com"
          vpn: payments

limits:
  max_connections: 20000         # global
  max_peeks: 1024                # per listener, connections in SNI peek
  max_dials_per_node: 512        # connections dialling one node
  max_per_source: 0              # per client address; 0 disables
  handshake_timeout: 10s         # accept to relay start, absolute
  dial_timeout: 5s               # per address, inside handshake_timeout
  half_close_timeout: 60s        # after one direction ends
  fd_check: enforce              # enforce | warn

keepalive:
  client:   { idle: 15s, interval: 5s, count: 3 }
  upstream: { idle: 15s, interval: 5s, count: 3 }
  user_timeout: 10s              # Linux TCP_USER_TIMEOUT per leg: a
                                 # duration (default 10s), auto (idle +
                                 # interval * count), or 0 (off)

admin:
  bind: "0.0.0.0:9900"
  pprof: false                   # allowed only on a loopback bind

log:
  level: info                    # debug | info | warn | error
  connections: errors            # off | errors | all

reload:
  watch_interval: 0s             # 0: SIGHUP only

shutdown:
  pre_stop_delay: 0s
  drain_timeout: 20s
  close_spread: 5s
```

The sample shows every key of the probe and resolution blocks; `interval`,
`rise`, `fall`, `semp.timeout` and `hold` carry their defaults
(`scenarios.md` 3.7, 3.9). Removed 2026-12-17 (`scenarios.md` 3.9):
`probes.timeout`, `probes.ha_signal`, the `probes.health_check` block with
the health-check port and its paths, `probes.semp.enabled`,
`resolution.dr_role_hold` and `resolution.require_vpn_up`; the strict
parse refuses each as an unknown key. The VPN `audit` is pinned here; the
scenarios of `scenarios.md` 4.2 use a replicated `audit` instead, as that
section notes.

Validation (all problems are collected and reported together). Every field
has a registered rule; a test walks the config struct by reflection and
fails when a field has none.

| Field | Rule |
| --- | --- |
| `group`, site, node, listener names | `[a-z0-9]([a-z0-9-]*[a-z0-9])?`, at most 48 characters, unique in scope -- a node name is unique in the whole group, across both sites, as a Solace router name is (H42) --; a site is not named `active` or `standby`, the role words of `target.site` (E49) |
| `host`, `probe_host`, `probes.tls.server_name` | RFC 1123 host name or IP literal (`server_name`: name only, no wildcard); no scheme, port, path, user info, whitespace |
| VPN name | 1 to 32 characters, printable ASCII only (0x20 to 0x7E), not `*` and not `?`, no leading or trailing space; inner spaces allowed (F-X1, F-M1, U13, E31); unique among `vpns`. Anything else is a load error naming the key and the quoted value. It is never put into a request (P2a asks for `*`, 4.1). It is compared with reply text after that text is trimmed (4.1 step 5, E26), so a name with outer spaces could never match; invisible and non-ASCII characters are refused here, at the boundary. It is written to logs, metrics and `/status` encoded for each (9) |
| SNI host | DNS name, lower-cased at load, optional single leading `*.`; duplicates on one listener refused |
| Ports | 1..65535; bind ports 1024..65535 (A7), with the hint to publish the low port from the runtime (on host networking, the transparent set: a host nft redirect, 13) |
| `bind`, `admin.bind` | IP literal and port; unique across listeners and admin |
| `allow_sources` entries | IPv4 or IPv6 CIDR prefix or single address (taken as /32 or /128); canonical prefix (host bits set is a load error that prints the canonical form); an IPv4-mapped IPv6 entry is refused with its IPv4 form as the hint; no duplicates on one listener after canonicalization; at most 256 entries per listener |
| File paths | absolute, clean, no `..`; only letters, digits, `. _ - + @ , = :`, space and the separators, at most 4096 bytes (E49) |
| Enums | `mode`, `protocol`, `probes.semp.scheme`, policies, `upstream_source`, `transparent.topology`, `fd_check`, `log.*`: fixed word lists |
| References | listener and route `vpn`, `sni.default.vpn` name a declared VPN; `target.site` is `active`, `standby` or a declared site; `pinned_site` is a declared site; `backend_port_overrides` keys are declared nodes |
| Durations | `interval` 2s..60s (R2); `semp.timeout` 1s..30s and at most `2 * interval - 1s` (R3; cross-field rule below); `dns_refresh` 5s..1h; `hold` 0..10m; `peek_timeout` 1s..30s; `handshake_timeout` 1s..60s; `dial_timeout` 1s..30s and at most `handshake_timeout`; `half_close_timeout` 1s..10m; keepalive `idle` 1s..2h and `interval` 1s..5m; `user_timeout` `auto`, 0 or 1s..1h; `watch_interval` 0 or 1s..10m; `pre_stop_delay` 0..5m; `drain_timeout` 0..1h; `close_spread` 0..5m |
| Counts | `version` is 1; `rise` 2..10 (a floor: a node that turns active is confirmed only in a round after its first `A`, `scenarios.md` 3.9); `fall` 1..10; keepalive `count` 1..20; `limits.max_connections` 1..1000000; `max_peeks`, `max_dials_per_node` 1..65536; listener `max_connections` and `max_per_source` 0 or more (0 = off) |

Optional keys: for `probe_host`, `probes.tls.ca_file` and
`probes.tls.server_name` an empty string means not set (then `host`, the
system roots and the probe host apply). `probes.semp.port` defaults to 1943
with `scheme: https` and to 8080 with `scheme: http` (F-H7).

Cross-field rules: `mode: ha` needs exactly one site of exactly two nodes
(H24); a one-node `ha` group is refused with: `group "<name>" in mode ha
names one broker; the proxy needs at least two brokers to choose between;
add the second node of the HA pair, or use mode dr with two sites`. A `dr`
group has two sites of one or two nodes each, so it always has at least two
brokers. `sni` only on `tcps`, `wss`, `https`. In `dr` mode a
listener has exactly one of `vpn`, `sni`, or a `target.site` that names a
site. An SNI route and the SNI default each have exactly one of `vpn` or a
`target.site` that names a site. So a `vpn` together with a named site is
always a load error. A listener with `sni` has no `target` of its own, not
even the default one: the error says to write `target` on each route and on
`sni.default` (E72). The other rules of a selector are in 5. In `ha` mode
`vpns`, `vpn` and `sni` are errors.
The `probes.semp` block with `username_file` and `password_file` is
required in every mode, `ha` included (H30); a config without it, or
without either file key, is refused by load and by `check-config`, for
example `config: probes.semp.password_file (value not shown): required in
every mode, SEMP v1 is the only signal; mount the password of the read-only
SEMP user as a file and name its path here` (the two credential file keys
never echo their value, E49). `check-config` always checks that the
block and both file keys are present; it checks that the files exist and
are readable only with `--files`, since it may run where the secrets are
not mounted.
`probes.semp.timeout` is at most `2 * probes.interval - 1s` (R3); a larger
value is refused with an error that names both keys and both values, for
example `config: probes.semp.timeout "5s": above 2 x probes.interval - 1s
= 3s (probes.interval "2s"); set probes.semp.timeout to 3s or less, or
probes.interval to 3s or more`. An `interval` below 2 s is refused by its
range: `config: probes.interval "1s": below 2s (a round closes at its tick
+ interval - 1s); set 2s or more`. A `rise` of 1 is refused by its range
too: `config: probes.rise "1": below 2 (a node must be confirmed in a
round after its first active answer, scenarios.md 3.9); set 2 or more`. A
policy value `default` (`no_sni`, `unknown_sni`) needs `sni.default`.
`semp.scheme: http` is refused unless `allow_plaintext` is true.
`admin.pprof` is refused unless `admin.bind` is a loopback address. Until WO-22,
`upstream_source` accepts only `proxy`; from then on `client` is accepted
on every protocol, and a non-Linux build refuses it at `run` while
`check-config` parses it on any OS (6.7). A config with any listener on
`upstream_source: client` refuses a wildcard `admin.bind` (the unspecified
address of either family: `0.0.0.0`, `::` or `::ffff:0.0.0.0`), because
the transparent sets run on host networking (13); the error names the
fix: a loopback or a specific address. With `transparent.topology:
multi-active` (E47) every listener with `upstream_source: client` needs a
non-empty `allow_sources`, the client networks of this instance (one
address is allowed); otherwise the load is refused, for example `config:
listeners[1].allow_sources []: required on a transparent listener when
transparent.topology is multi-active; list the client networks of this
instance, or set transparent.topology to active-passive`. With
`active-passive` (the default) nothing is required. With `multi-active`
and no listener on `upstream_source: client`, each successful load (start
or reload) logs one WARN; an explicit `active-passive`, or the key absent,
never warns. Bounds: at most
64 listeners, 64 VPNs, 256 SNI routes per listener (they bound metric label
sets). `mode`, `group`, `admin.bind` and `admin.pprof` are not reloadable.
`allow_sources`, `upstream_source` and `transparent.topology` are
reloadable; the first two apply to new connections only, and the topology
only validates (E47); a reload that breaks the rule above is rejected like
any load error and the running config stays.

The config is instance-agnostic (H25): every replica of a standard-mode
group reads the same file unchanged, on any host. Nothing in it names the
instance or the host it runs on. `bind` and `admin.bind` take addresses
that are valid on every host: the shipped standard examples bind the
wildcard address for the listeners and for the admin endpoint, and the
transparent sets bind the admin endpoint to loopback, which is the same on
every host. There is no local source address (6.4: on a standard listener
the kernel picks it). Credential, CA and config paths are the fixed
absolute paths of the examples (`/run/secrets/...`,
`/etc/solace-proxy/config.yaml`), the same in every container, and `group`
is the name of the group, shared by all replicas. What identifies one
instance in logs and metrics comes from the runtime, never from the file:
`/status` and the startup summary carry `instance`, the host name that the
process reads from its runtime at start (9), and metrics carry no instance
label, because the scraper adds one per target. No key may be added whose
value must differ between replicas; the posture test of section 13 checks
the example configs for this.

Named opt-ins (`insecure_skip_verify`, `allow_plaintext`) log a warning at
every load and set a gauge.

`check-config` prints, for the mode of the file, the requests asked of every
node per round (`ha`: `show redundancy`; `dr`: `show redundancy` and
`show message-vpn *`; 4.1) and the figures derived from the values in force
(`scenarios.md` 3.7): the round close (`interval` - 1 s; 2 s at defaults,
R2); the time to confirm a node (`rise` answered rounds: 3 to 6 s, TM1); the
time a target that stops answering `A` leaves `ACTIVE` (`fall * interval`
after its last `A`: 6 s, TM2); the end of the hold and of kept VPN readings
(`fall * interval + hold` after its last `A`: 21 s, TM3, TM11); and the
warm-up (`max(rise, fall)` rounds, TM7); the refusal of a conflict
(`hold` after its declaration, TM12). With `hold: 0s` it states that a
silent target is refused from its verdict on and a conflict from its
declaration (4.5, R30). It prints the notice of every selector other than the
default (5). It also lists the named opt-ins in use. It warns
when `fall * interval + hold` exceeds 120 s (E28), and `run` and reload log
the same warning: that figure is how long a silent target stays dialled
and how long a kept `Up` still counts toward `dr-conflict` after the other
site is promoted (R29, SC34), so above 120 s a promotion is refused for
minutes, and an unread node of a conflict keeps the conflict refused as
long (its claim, R30 point 5). The conflict hold itself lasts `hold`
(TM12).

Error format: `config: <path> <quoted value>: <rule>; <what to do>`, for
example `config: listeners[1].bind "0.0.0.0:443": port is below 1024; bind
1024 or higher and publish 443 from the container runtime`, or
`config: listeners[0].allow_sources[2] "10.20.1.0/16": host bits set; write
10.20.0.0/16`. The value is quoted with Go's `%q`, so a space or a control
character in it (a VPN name, for example) prints visible and escaped.
A value is echoed only when it is safe to print: at most 64 bytes, and
either a VPN name (escaped to ASCII) or text of letters, digits and
`. _ - : / * [ ]` only; any other value prints as `(value not shown)`, and
the path is reduced to the same characters (E49). Whole numbers are written
in canonical decimal form (no `+`, no leading zero, no `-0`).
Secrets are never echoed; a secret file error names the path only, never
the content, its length or a position in it (E50).

Loading is two steps. `config.Parse(bytes)` does the strict decode, defaults
and every rule above without touching the file system. `config.ResolveFiles`
reads the credential and CA files. `run` and reload do both.
`solace-proxy check-config --config <file>` does the first; with `--files`
it also does the second. Tests of the example configs use `Parse`.

## 4. Control plane

`scenarios.md` section 3 is normative for the decision logic: the rules R1
to R30 (R7, R9 and R16 removed), the timing figures TM1 to TM12 (TM4
removed), the terms of its 3.1 (sample, verdict, site result, reading,
value, slot, refusal reasons, conflict episode) and the config keys of its
3.9. Its scenarios SC1 to SC71 (section 4; SC25 and SC26 removed) are the
behaviour the resolver must show, and the 39 agent defaults of its 6.1 (O5) are
built as written (README A11). This section does not restate the rules; it
cites them by id and covers what they leave to the design: how the
requests are made and read (4.1), how rounds are scheduled (4.2), what the
state store keeps per node, site, VPN and route (4.3 to 4.6, 4.10), how the
result reaches the connection path (4.9), the consistency checks (4.11) and
which package implements which rule (4.12). Where this file and
`scenarios.md` disagree on the decision logic, `scenarios.md` wins and the
difference is a defect of this file.

In one line: SEMP v1 on every node every round, `show redundancy` in every
mode and `show message-vpn *` in `dr` mode as well (R1), credentials
mandatory in every mode (H30); one key, `resolution.hold`, 15 s, for the
hold of a silent target (R14) and the conflict hold (R30, H34). Not asked,
on any path: the broker's health-check service (readiness included),
SEMP v2 and the `replication` form of `show message-vpn` (H31, H32; their
measured values stay in `facts.md` 5a for reference).

### 4.1 Probes

Two requests per node (`scenarios.md` 2.1), made by one HTTP client
factory:

| Id | `probe` label | Asked of | Body (a constant) | Fields read |
| --- | --- | --- | --- | --- |
| P1 | `redundancy` | every node, every round, every mode (R1) | `<rpc><show><redundancy/></show></rpc>` | `active-standby-role`; the activity of both virtual routers; `mate-router-name` |
| P2a | `message-vpn` | every node, every round, `dr` mode only (R1) | `<rpc><show><message-vpn><vpn-name>*</vpn-name></message-vpn></show></rpc>` | per entry: `name`, `local-status`, `down-reason`, `enabled`, `operational`, `locally-configured` |

Both are `POST <scheme>://<probe_host>:<port>/SEMP` with
`probes.semp.scheme` and `probes.semp.port` (the management port: 8080
plain, 1943 TLS, F-H7) and Basic auth. Access: a read-only SEMP account,
mandatory in every mode (H30, README A3). Whether a non-admin read-only
account sees every Message VPN in `show message-vpn *` is a confirmation
(U4, U8); a configured VPN missing from the reply reads `not-up` (SC60).

Client rules:

- URLs are built with `net/url` and `net.JoinHostPort` from validated
  parts; the path `/SEMP` is a constant. The first request of each kind
  sends one of the two constant bodies above. A next-page request sends the
  broker's own `more-cookie` back after the checks of the paging rule
  below. Nothing from the config, from a client or from a broker reply is
  interpolated into a URL or a body; the proxy never sends a VPN name (P2a
  asks for `*`, R4).
- One `http.Transport` per node: `Proxy: nil` (no proxy from the
  environment), no cookie jar, TLS 1.2 or later, HTTP/1.1, keep-alive on
  with at most two idle connections (one per request kind), closed after 3
  minutes without use (E20). A dial, a handshake or a lookup ends with the
  request that started it; a kept connection outlives it. Every request
  carries an `Idempotency-Key` entry without a value (both bodies are
  read-only `show` commands), so `net/http` sends it again on a new
  connection when the broker has closed the kept one; no header goes out. A
  kept connection never outlives the node's address: the remote address of
  every connection is recorded, and before a request a transport with an
  address that the cached probe addresses no longer hold is replaced, its
  connections closed, and the session below dropped. The order of the
  addresses does not matter. A reload, a dropped node and `Close` close the
  kept connections. Compression is off
  (`DisableCompression`), so the 4 MiB cap below applies to the body as it
  is parsed, and the response header is bounded (`MaxResponseHeaderBytes`,
  64 KiB; E40). The runner, not the transport, keeps one request per kind
  per node in flight (4.2).
- Redirects are refused (`CheckRedirect` returns `http.ErrUseLastResponse`),
  so credentials never follow a redirect; the 3xx is the class `redirect`.
- Deadline: `probes.semp.timeout` (3 s) is the context deadline of one
  whole request: name resolution when the node has no cached address,
  connect, TLS handshake, send and reply, and for P2a every page (R3, R4).
  There is no other probe timeout. Its bound, at most `2 * interval - 1 s`,
  is a load rule (3). The limit is counted from the tick of the round that
  started the request, not from the moment it is sent, and the round runner
  ends a request whose limit is at or before a tick or a round close before
  it decides whether one still runs (R3: "a request that ends exactly at a
  tick has ended"; E63). So at the defaults, where the timeout equals
  `interval`, a request is started at every tick. A result is judged by
  the request's own times: an answer or a failure that ended after the
  limit is the `timeout`, ended at the limit. A request whose limit has
  passed when it is to start is not sent and counts as a `timeout` of
  duration zero; that needs a timeout below `interval` and a tick handled
  more than the timeout late (E36, E63).
- Reply size: each HTTP reply (each page) is read through a 4 MiB limit
  (R5); a longer reply is the class `parse`. The broker's own limit is
  32 MiB and a page holds at most 100 objects (F-R4).
- TLS: verification on, against `ca_file` or the system roots, with
  `server_name`, or else the probe host, as the verified name;
  `insecure_skip_verify` is a named opt-in (3).
- A request logs in with Basic auth, set from the `secret` type, or carries
  the node's session cookie (next bullet). Username and password come from
  `username_file` and `password_file`, read at load and reload by
  `config.ResolveFiles`; they are never logged and are masked in every error
  (10).
- SEMP session (E20, H44; `facts.md` F-T9). The broker opens a session for
  every Basic login without a session cookie and has a limited number of
  them. Each node keeps one, shared by both request kinds, and keeps it
  across a reload that leaves the node's identity unchanged:
  - a 200 reply with a non-empty `Session` cookie of at most 4 KiB that
    differs from the stored one is stored, with the hash of the credentials
    of that request; other cookies are ignored. Without a cookie every
    request logs in with Basic auth, which is no error;
  - a request carries the cookie, and then no `Authorization` header, only
    when that hash is the one of the credentials in force;
  - what the stored cookie has done is kept per request kind. A kind has
    worked with it when the broker accepted every post of a request of that
    kind (status 200 and `execute-result` `ok`, for every page), at least one
    of which carried the cookie and none another one; a first page that logged
    in with Basic auth and later pages that carried the new cookie count. What
    is found afterwards (a decoded reply that cannot be used, a paging check,
    the limit passed) does not take that back; a request with a failed post
    proves nothing;
  - 401 or 403 to a cookie sends the same body once more with Basic auth
    under the same deadline. That reply is judged as any other; the refused
    cookie alone is no failure (no WARN, backoff or counter). What the
    refusal means is decided after it: only when the Basic login is accepted
    (status 200, whatever the body says) was the cookie the cause, and it is
    dropped. When that login is refused too (class `auth`), or gets another
    status (such as 529) or no reply, the cookie is kept and no refusal is
    counted; a dead session is then met again by the next request. A lab
    broker (10.26) answers a wrong password, no login and an unknown cookie
    with 401, and a query above the account's access level with 200 and
    `execute-result` `fail`, reason `unauthorized` (class `execute`);
  - a failure that the broker answers to a cookie (`http`, `redirect`,
    `execute`, or a `parse` of the reply itself) drops the cookie only when
    the failing kind had worked with it. A kind that has not is taken to have
    a failure of its own, so the cookie is kept and a standing failure does
    not log in at every poll, also while the other kind works with it. So one
    form of an ended session is not healed by itself: one that the broker
    answers with something other than 401 or 403, met by a kind that has not
    worked with that cookie. It ends with a reload, a changed address or
    changed credentials. A lab broker (10.26) answers an unknown cookie with
    401, which is healed inside the request in every state;
  - these keep the cookie: `timeout`, `connect`, `tls`; a reply whose body or
    header could not be read (a connection cut inside it, a header over 64
    KiB; both class `parse`); a `parse` found after decoding, for P1 and for
    P2a;
  - for each request kind a node makes at most three drops for a failing
    reply in any 15 minutes, the broker's idle limit for a session (agent
    default), so that a kind that works and fails in turn does not log in
    every few polls. A drop that this withholds is said by one WARN, at most
    once in 15 minutes per node: `semp session kept although a reply failed:
    the node has logged in again three times in 15 minutes for this request
    kind; a reload logs in again` (`site`, `node`, `probe`). At worst a dead
    session that is not answered with 401 or 403 then stays for up to 15
    minutes;
  - after three cookies in a row that were refused before they ever worked
    for a kind, while the Basic login that followed was accepted, the node
    uses no cookie until a reload or a change of its identity, and one WARN
    says that every poll now opens a session;
  - a reload that keeps the session tries cookies again, starts the bounds on
    the drops and their WARN anew, and drops a cookie whose latest request of
    a kind got a failing reply or was refused without its Basic login being
    accepted, so that the next request logs in; it keeps the cookie after
    `timeout`, `connect` or `tls`;
  - the two kinds of a node may both log in in the first round; neither
    waits for the other (R19);
  - status 529 (no free session) is the class `http` with a text that says so
    and what to do.

Reply parsing: `encoding/xml` in strict mode into typed structs that name
only the fields read; other elements are skipped; no DTD is processed.

1. HTTP status: 200 goes on; 401 and 403 are `auth`; 3xx is `redirect`;
   any other status is `http`.
2. `/rpc-reply/execute-result/@code` must read `ok` (F-H7): a missing
   element is `parse`, another code is `execute`.
3. P1, under `/rpc-reply/rpc/show/redundancy/`: a reply without the
   `redundancy` element is `parse`. `active-standby-role` must be present
   and non-empty, else `parse`. When it reads `Primary` or `Backup`, the
   activity of the own-role virtual router
   (`virtual-routers/primary/status/activity` for `Primary`,
   `virtual-routers/backup/status/activity` for `Backup`; F-H7, F-H8) must
   be present and non-empty, else `parse`. Only that exact path is read: the
   reply holds other `status` elements, for example under the VRRP
   interfaces. With any other role the reply is still an answer and gives
   `X` (R8, R11). The other virtual router's activity and `mate-router-name`
   are read for display (R17) when present; their absence is not a failure.
   `redundancy-status` is never read (R18, F-M4).
4. P2a: a reply without the `/rpc-reply/rpc/show/message-vpn` element is
   `parse`. With the element and no `vpn` entry it is a complete reply in
   which every configured VPN is absent (E34). Each
   `/rpc-reply/rpc/show/message-vpn/vpn` entry: `name` and `local-status`
   are needed. An entry without either is a malformed item: it is skipped
   and counted (`solace_proxy_probe_malformed_items_total`, 9), the reply
   stays an answer, and a configured VPN whose entry was malformed reads
   `not-up` with the detail "malformed entry" (E24); it is not absent
   (4.11). An empty `local-status` is a reading and reads `not-up` (R20). A
   second entry of the same name, in one page or across pages, is skipped
   and counted as malformed without changing the reading: the first entry
   wins (E27). `down-reason` is kept as text for logs and `/status`, never
   parsed; `enabled`, `operational` and `locally-configured` are kept for
   `/status` and never used (R20, F-M8). Names that are not configured, such
   as `#config-sync` (F-M8), are dropped (R4).
5. Comparisons (E26): role, activity, `local-status` and VPN name text is
   trimmed of leading and trailing XML whitespace, then compared exactly
   and case-sensitively, byte for byte, with the expected word or the
   configured name (names may contain inner spaces, F-M1; a configured
   name has no outer space, 3). An activity text outside the five of
   F-H8 is still another activity (`N`, R8) and logs a rate-limited WARN
   with the text quoted.
6. Broker text: every string taken from a reply or from a broker-side
   failure (role, activity and status text, `down-reason`, router names,
   the `reason` attribute, the `Location` value, the certificate names in
   a `tls` error, the element path of a `parse` failure) is cut to 256
   bytes and its invalid UTF-8 replaced (`strings.ToValidUTF8`) after the
   comparisons of step 5 and before it reaches a log line, an error,
   `/status` or a metric help text (10).

Paging (P2a; R4, F-R4, F-X5): a reply that carries a non-empty
`/rpc-reply/more-cookie` is not the last page. The cookie's single child
element is the next request: the prober decodes it as XML tokens, checks
it, and re-encodes it with `encoding/xml`, so the body sent is well-formed
and holds nothing that was not inside the cookie. The check (E21):

- the root is `rpc` (the attribute `semp-version` allowed, no other) with
  exactly one child element, `show`; `show` has exactly one child element,
  `message-vpn`;
- below `message-vpn` only these element names of the summary branch of
  the request schema are accepted: `vpn-name`, `following`,
  `following-vpn-name`, `count`, `num-elements`; each without attributes,
  without child elements, and with text of at most 64 bytes;
- the whole cookie is at most 64 KiB.

Anything else is class `parse` and ends the request. The allow-list is
derived from the schema (F-X1, F-X2, F-X5 and the request schema): paging
was never observed on the lab brokers (one reply, no cookie, up to five
VPNs; F-M1, U8). Capture C9 (`scenarios.md` 6.2) confirms the real cookie's
shape; widening the list is a one-line change. The checked cookie goes to
the same node, scheme, port and path, with the same client and credentials,
under the same deadline. Entries are de-duplicated by name across pages; the
first entry wins, a later duplicate is counted as malformed (step 4, E27),
and one with another `local-status` also logs a rate-limited WARN. At most
100 pages per request (E21). A cookie that fails a check, the page cap, a
cookie equal to the previous one, or a page that fails in any class ends the
request: the reply stopped before its last page, which is a failure for
every VPN of that node (R4; class `parse`, or the class of the failing
page), never an absence. A configured VPN missing from a complete reply is
absent and reads `not-up` (R20).

Failure classes (R5). Every failure gives the node `U` for that request
kind (R8 for P1; for P2a the readings follow R29) and one count in
`solace_proxy_probe_total` with the class as `result`. The WARN line is
rate-limited per node, request kind and class, carries `site`, `node`,
`probe` and `class`, and never a credential or a reply body:

| Class | Cause | Logged with it |
| --- | --- | --- |
| `timeout` | `probes.semp.timeout` passed | the step reached (resolve, connect, TLS, reply, page number) and the time spent |
| `connect` | refused, unreachable, no address | the address tried and the error text |
| `tls` | handshake or verification failed | the verified name, the CA file path (never its content) and the verification error; certificate names in it are broker text (step 6) |
| `auth` | HTTP 401 or 403 | the status; the first per node is an ERROR that names both credential file paths (R6) |
| `redirect` | HTTP 3xx (never followed) | the status and the `Location` value, quoted, cut to 256 bytes |
| `http` | any other non-200 status | the status |
| `execute` | HTTP 200, `execute-result` code other than `ok` | the code and its `reason` attribute when present, quoted, cut to 256 bytes |
| `parse` | malformed XML, a reply over 4 MiB, a needed field missing, a cookie check failed, the page cap, a repeated cookie | what failed and the element path, as broker text (step 6); never the body |

The round runner books every request exactly once, and it alone observes
the duration and writes the WARN, so the sample, the histogram, the log
and the backoff agree (E63). A `timeout` carries no reading and no
malformed count. A request that was not sent because its limit had passed
(Deadline, above) has its own WARN, `semp request not sent`, with how late
its tick was handled, and its own rate-limit key.

`pending` (R3) and `backoff` (R6: no attempt this round) are not failure
classes: they give `U` without a WARN and are counted in the same metric.

Rejected credentials (R6): on the first `auth` failure of a node, on
either request kind, the prober logs one ERROR naming `username_file` and
`password_file` (paths only, never content), re-reads both files at once
through `internal/secret`, and starts the backoff for both request kinds
of that node (the account is per node). The backoff starts at that first
rejection: the next attempt is at the next tick (the first step,
`interval`); each further rejection doubles the wait, up to a cap of 60 s
(3, 6, 12, 24, 48, 60 s at defaults; the cap is reached 93 s after the
first rejection, SC23). An attempt starts at the first tick at or after
the backoff deadline. A round without an attempt gives the node `U` with
result `backoff`. The backoff ends on the first success, when the SHA-256
of either credential file changes (the prober hashes both once per tick
while it backs off, E22; each file is at most 4 KiB, WO-03), or on any
reload (SIGHUP or a changed config file), whether or not a file changed
(R27). Why 60 s: while SEMP is rejected the routes are already refused
(after 18 to 21 s), so a longer cap would keep the outage going after the
operator has fixed the account on the broker; with 60 s it lasts at most
60 s plus the confirmation, and a reload ends it at once. One failed login
a minute does not lock an account or flood a log. `/status` shows the
backoff deadline, and `solace_proxy_probe_auth_backoff` is 1 meanwhile.

Node role guard: 4.3 (R11).

DNS: `host` and `probe_host` are resolved every `dns_refresh` by a
resolver task outside the round's critical path; each lookup runs under
`probes.semp.timeout` as its deadline (no key of its own). A request
uses the node's last good addresses, tried in order within its deadline. A
failed lookup keeps the last good addresses and logs a WARN (SC30). A node
whose name never resolved has no cached address: its request resolves the
name inside its own deadline and fails with `connect` (no address) when
that fails, an ERROR at start (SC30). The data plane dials the cached
addresses and never resolves on the connection path (E6).

### 4.2 Probe rounds

The round runner (`internal/probe`) is one goroutine on the injected clock.
Per node and request kind it owns at most one request in flight (R3) and
the result of the latest request that ended and was not counted yet.

- Tick: every `interval` (R2); the first tick fires at start, t = 0
  (E32). The tick time is the scheduled tick, start + n x `interval` on
  the monotonic clock (after a restart of the ticker on reload, commit +
  n x `interval`); every round carries a round number that only grows,
  across reloads too, and a skipped tick uses up its number. A runner
  that is late by more than one interval skips the missed ticks and does
  not replay them; the watchdog covers the gap (E36). At a tick, for
  every node and kind with no request in flight and no backoff in force
  (R6), it starts a request in a goroutine of its own; a request that
  ended exactly at the tick has ended (R3).
- Close (R2): the round closes when every request started at the tick, or
  found in flight at it, has ended, or at tick + (`interval` - 1 s), 2 s at
  defaults, whichever comes first. The bound is derived and has no key. A
  request that ends at or before the close counts in the round.
- Result per node and kind (R3): the uncounted result (an answer or a
  failure class) of the latest request of that node and kind that ended at
  or before the close; else `pending` while a request is still in flight;
  else `backoff`. A request that ends after the close keeps its result for
  the next round. With the bound on `semp.timeout` no node has two
  `pending` rounds in a row, except across a ticker restart on reload
  (E38), where a request in flight can stay `pending` until its timeout
  (R3; O5 item 25).
- Hand-over: one `model.RoundResult` per round to the state store, holding
  the round number, the tick time and, per node, the identity that was
  asked, the P1 outcome and in `dr` mode the P2a outcome (4.10). The store
  applies it and publishes a snapshot at once (4.9). An entry whose
  identity is not the node's present one counts as a missing entry, a
  failed `U`: the store takes a reload before the runner does (7), and a
  round closed in between carries what the old address answered.
  Publication lags the tick by at most `interval` - 1 s (TM8).
- In `ha` mode no P2a is sent. In `dr` mode the two kinds of one node run
  in parallel and are judged apart: a failing P2a never changes the node's
  sample (SC61), a failing P1 never makes a current VPN reading usable
  (R19, the mirror of SC61).
- Reload (R27, 7): the new probe set takes over at the next tick. When
  `interval`, `rise`, `fall` or `semp.timeout` changed, the ticker
  restarts at the commit, its first tick at the commit as at start (E38).
  The first round of the restarted schedule is numbered above the last
  tick, the round of the snapshot and every round the watchdog has marked,
  so that the store applies it. A request in flight for a node whose
  identity changed is cancelled and its result dropped; for an unchanged
  node it runs on and counts. A changed `semp.timeout` applies to the next
  request (SC3).

Watchdog (R28): an independent ticker. When no round result was published
for `(fall + 1) * interval` (9 s at defaults), measured from the last
publication of a round (a reload's re-evaluation, 7, does not count) or
from the last start of the ticker, whichever is later, it marks the
overdue round: the store applies a synthetic round result in which every
node's sample is a failed `U` (O5 item 28), and the watchdog repeats that
every `interval` until real rounds resume. A restart of the ticker on
reload begins the count again with the full wait, also when the rounds
before it were marked, and a mark that was decided before the restart is
not made after it (E38). A synthetic round carries the round number and
the scheduled tick time of the round it marks, and each repeat the next
ones; its deadlines, claims and the close of a conflict episode are judged
at that tick (E46). A synthetic `U` counts like a failure in the debounce
(it resets a rise run and extends a fall run, R10). VPN readings are not
touched: they stay kept and R29 applies to them. A stalled runner
therefore degrades through the normal rules instead of freezing the
routes.

One writer (E37): the state store is the only writer of routing state.
Results of the runner and marks of the watchdog reach it through one
serialised path (a channel), each carrying its round number; a real result
for a round the watchdog has already marked is dropped, and so is any
result for a round older than the last one applied.

Every routing decision is reproducible from the sequence of round results
and the clock; nothing else changes routing state.

### 4.3 Node sample (R8, R11, R12)

The state store maps a node's P1 outcome to its sample by R8 (first match:
`X`, `A`, `N`, `U`); the P2a outcome never changes the sample. For a `U`
the detail is the failure class, `pending` or `backoff`.

- Role guard (R11): an `X` marks the node `EXCLUDED` until a P1 answer
  shows `Primary` or `Backup`. The first `X` logs an ERROR "not a
  messaging node; remove it from the config" with the role string quoted
  (SC14). Which role string a monitor node reports is a confirmation (U9,
  F-H7); every value other than `Primary` and `Backup` is excluded.
- One-node site (R12): read like any node, without a special case. A
  standalone broker reports `Primary` with the primary virtual router
  `Local Active` (F-M4, F-M9) and samples `A`. Its P1 reply after
  `release-activity` is a confirmation (U3).
- removed 2026-12-17: the primary and secondary signal table, the source
  of a sample and the `spool-down` reason (H12, A1 and A9 are superseded
  by H30 to H32).

### 4.4 Debounce (R10)

Per node the state store keeps the verdict (`UNKNOWN` at start, `ACTIVE`,
`NOT_ACTIVE`, `EXCLUDED`), the rise count, the fall run (its length and
whether it holds an `N`), the latest sample that is not `pending` (it
decides "latest `A`", `scenarios.md` 3.1 and R13), the tick of the last
`A`, and the tick of the round whose verdict left `ACTIVE` (the hold start,
R14). R10 defines every transition, including how `pending` counts (it
extends a fall run and does not break a rise run) and that the answer that
ends an exclusion is the first sample. Defaults: `rise` 2, `fall` 2. An
`ACTIVE` node without a latest `A` is a suspect (`ACTIVE*`).

### 4.5 Site HA resolution (R13 to R15, R17, R26)

Per site and round, after the debounce, the store computes the site result
by R13 (first match over its five rules): `Resolved(n)`, `Held(n, until)` or
`Unresolved(reason)`. It keeps the previous target for rules 3 to 5 (E33,
E62):
the node of the site's last `Resolved` or `Held` result. It is kept through
`Unresolved` results of any reason except `ha-conflict`, which clears it
until the next `Resolved` (R30 point 5; conservative and intended: a refused
conflict never hands its old node out again), and replaced only by the next
`Resolved`; it is cleared when that node is removed or its identity changes
on reload (7). Rule 3 resolves a lone suspect only when it is that node;
any other lone suspect is passed over, and rule 5 decides (E62).

- Hold (R14): started when the target's verdict goes from `ACTIVE` to
  `UNKNOWN`, for the target only: a node that is not the previous target
  when it leaves `ACTIVE` for `UNKNOWN` starts none (E62). The store keeps
  the start tick, so a changed `hold` applies as
  start plus the new value (R27), and `until` = start tick +
  `resolution.hold`. It ends early on the events R14 lists; of the other
  node, only its being `ACTIVE` with a latest `A` ends it, a suspect
  does not (E62). "The hold runs"
  (R13 rule 5) and every deadline are judged against the tick time of the
  round being applied, not the time it is published: a `Held` whose `until`
  is at or before that tick is published as `Unresolved` with the reason of
  its cause, `signal-lost` for R14 and `ha-conflict` for R30 (E35). From
  `until` the route refuses with that reason, also between rounds (R24,
  4.7). `hold: 0s` means no hold: rule 5 of R13 finds no running hold, so a
  target that went silent gives `Unresolved(signal-lost)` in the round of
  its verdict, `fall * interval` after its last `A`, and its kept VPN
  readings end with it (R29); a conflict is refused in the round that
  declares it (R30).
- Conflict hold (R30, H34): R13 rule 1 gives `Held(n, until)` with the cause
  `ha-conflict` while the site's conflict episode has a held target and its
  deadline is after the round's tick, else `Unresolved(ha-conflict)`;
  `until` is the deadline, never bounded by the hold of R14 (R13 rule 1,
  R14: during a run of conflict rounds another node's being `ACTIVE` does
  not end that hold, and it bounds nothing; E35). The store keeps per site
  the episode of 4.10 (E41): its opening tick and deadline; the held node,
  taken from the site result published last before the conflict when that
  was `Resolved` or `Held` and the pair was seen settled (next item),
  replaced on the same two conditions by the result published last before
  a conflict that returns within the episode, and cleared when a reload's
  re-evaluation computes the site again and refuses the conflict, but not
  when it publishes a kept hold past its lowered deadline as `Unresolved`
  (7); and the tick of the last conflict round with the count of rounds
  since, which close the episode (R30 point 1). A conflict starts and
  returns only by the standard test of rule 1 (two nodes `ACTIVE`, each
  with a latest `A`, on fresh answers: both samples of the round `A`, or
  the out-of-step case of `scenarios.md` 3.1; H38, E48). Two such nodes
  outside a run without fresh answers (an answer still `pending`) give an
  inconclusive round: when exactly one of them gave a fresh `A` in the
  round (its sample is `A`, the other is `pending`), the site result is
  `Resolved` of that node, at once (H40, E62); when neither did, the site
  result published last stands, deadlines
  included. Either way the round is not a conflict round and counts as one
  without
  the conflict, but never closes an episode (the close waits for the next
  round); for the out-of-step case the store keeps per site whether the
  last published round was inconclusive and the node or nodes whose answer
  was then running (4.10, E48). In an unbroken run of conflict rounds (the
  site's last published round was one; a reload's re-evaluation is not a
  round) rule 1 also matches two nodes that claim activity: per node the
  store keeps its latest answer (`A`, `N` or `X`), that answer's tick,
  which failures, `pending` and rounds without an attempt do not change,
  and the claim end of its last `A` (4.10, E45), and a node claims while
  that answer is `A` and its claim end is after the round's tick (R30
  point 5). An HA conflict round, held or refused, has no standby node
  (R15, R30 point 7).
- Seen settled (R30 point 2, H41, E64): the store keeps one mark per site
  and one per VPN (4.6), outside the snapshot. For a site it is set by a
  round whose site result is a dial (`Resolved` or `Held`) while another
  node of the site has the sample `N` in that round, and cleared by every
  `Unresolved` result, whatever its reason, and when a reload computes
  the site again (7). It is kept through `Held` results, an H40 switch
  and any other change of the target. A watchdog round and a reload's
  re-evaluation have no samples, so they never set it. A conflict that
  opens or returns with the mark unset has no held target: it is
  `Unresolved(ha-conflict)` at once, and the outcome of the rule says so
  for the log line (9). So a conflict round with the mark unset is never
  a dial: at a start with two active nodes confirmed one round apart the
  first is served for one round and the conflict is then refused (SC65).
- Standby node (R15): the other node of the site while it is `NOT_ACTIVE`
  and the site has a `Resolved` or `Held` node; `UNKNOWN` and `EXCLUDED`
  nodes are not standby. A one-node site has none, nor has a site in an HA
  conflict round (R30 point 7).
- The mate's view (R17): per node the store keeps what its P1 says about
  its mate: `mate_active` (true when the own-role virtual router reads
  `Mate Active`, false when it reads `Local Active`, empty otherwise) and
  `mate-router-name` as read. `/status` shows both and a change is logged
  at INFO. Neither is used for routing in v0.1.0.
- An `ha-conflict`, during its hold and after it, refuses new connections
  only; established connections are not closed (R25, H6, H34).

Warm-up (R26): for the first `max(rise, fall)` rounds (two at defaults)
a route whose outcome is not a dial resets with `starting`; a route whose
slot resolves is served at once. `/readyz` turns ready when warm-up ends
(8). At defaults `starting` lasts 3 to 5 s after start (TM7). Warm-up
counts published rounds, whatever they hold: watchdog rounds and rounds
in which every node is `U` count (E32). A reload never re-enters it (7).
Before the first round is published every route is `Refuse(starting)`
and `valid_until` is not checked; the validity backstop (R28) applies from
the first publication on (4.9).

### 4.6 VPN value and slots (dr mode)

Readings (R19, R20, R29): every P2a answer gives the node one reading per
configured VPN: the `local-status` text (or absent, or malformed),
`down-reason`, and the value `Up`, `Standby` or `not-up` (R20). The store
keeps per node the readings of its last answer and the tick of the round in
which they were current. In a round in which the node's P2a did not answer
they stay, marked kept. A site's value for a VPN is the reading of the
site's resolved node, current or kept; it is `none` when the site has no
resolved node, when that node never answered P2a, or when its kept readings
ended: at their end, stored in each round in which they are current as its
tick + `fall * interval + hold` with the values in force then (21 s, TM11;
a reload lowers it, never raises it, 7), or when the node stops being the
resolved node (R29); that end becomes the round's tick, deferred while the
site is in an HA conflict (E61). The end of a kept reading is a deadline in the
snapshot, like the hold (R24). The readings of the other nodes are kept for
`/status`, the cross-checks of 4.11 and one routing use: while a site is in
an HA conflict, a reading of either node of its conflict, current or kept
until its end, can count the site `Up` in R21 rule 1 (R29, R30 point 9).

VPN result (R21): first match over the two site values. `Up` at both,
current or kept, is a conflict (R21 rule 1, R30); a site in an HA conflict
(`Unresolved(ha-conflict)` or `Held` by R30, its episode open) counts as
`Up` there when a node of its conflict reads the VPN `Up`, current or kept,
so an HA conflict never hides a DR conflict (R30 point 9). While the VPN's
episode has a held picture (the active and standby site of the VPN result
published last before the conflict, when it named an active site, E41) and
its deadline is after the round's tick, the result is that picture, marked
conflict-held, with the deadline; else `dr-conflict`. A held picture is
set, at an opening and at a return, only when the VPN was seen settled in
its present run of dial results (R21 rule 1, R30 point 2, H41, E64): the
VPN's mark is set by a round whose result names an active site while the
other site's value is current (not kept, not `none`) and not `Up`, and
cleared by every result without an active site and when a reload
computes the VPN again (7); with the mark unset, `Up` at both sites is
`dr-conflict` at once. The detail is the
fixed one of R21 rule 1, naming any kept value and, while held, the held
site and the deadline. The store keeps the VPN's episode as it keeps a
site's (4.5, 4.10). `Up` at exactly one site makes it the active site, and
the other the standby site while its value is `Standby`; else the reason of
R21 rules 3 and 4, at once, without a hold. When the kept `Standby` of the
standby site ends (R29), the active site stays served and the standby-site
slots give `standby-unavailable` (R23 row 4, SC57).

Pinned VPN (R22, `vpns[].pinned_site`, 3): the pinned site is the active
site; there is no standby site and no conflict. Its value at the pinned
site must be `Up`, else `vpn-not-up` (`none` -> R21 rule 3). The other
site's readings of it are still read (P2a lists every VPN) and shown in
`/status`, but they are not used for routing, and the cross-checks of
4.11 apply to the pinned site only. A standby slot that the pinned site
can never provide is a load error (E30, WO-16, 5): `standby/*` always,
and `active/standby` when the pinned site has one node; otherwise a
missing standby node gives `standby-unavailable` at run time (R23 row 6).
A selector that names the site carries no `vpn` (3), so it is not a slot
of the pinned VPN and no VPN reason applies to it.

Slots (`scenarios.md` 3.1):

| Slot | Node dialled | Its own VPN reading |
| --- | --- | --- |
| `active/active` (default) | the resolved node of the active site | must read `Up` (R19); true by construction, since the active site is the site whose value is `Up`, also during a DR conflict hold; when the held active site counts `Up` only through the other node of its HA conflict, the route resets with `ha-conflict` (R23) |
| `active/standby` | the standby node (R15) of the active site; none in an HA conflict round (R30 point 7) | not checked (R23) |
| `standby/active` | the resolved node of the standby site | not checked beyond the site value `Standby` (R21 rule 2, R23); during a DR conflict hold the held standby site reads `Up` (R30) |
| `standby/standby` | the standby node (R15) of the standby site; none in an HA conflict round (R30 point 7) | not checked (R23) |
| `<site>/active`, `<site>/standby` | the named site's resolved or standby node | no VPN is involved |

Route outcome (R23): the store evaluates rows 1 to 8 of R23, first match,
for every route and publishes `Dial(node, deadline, cause)` or
`Refuse(reason)`. The deadline is the earliest of the site hold's `until`
(row 8, R14 or R30), the deadline of a conflict-held VPN result (R30) and
the end of any kept reading the outcome rests on (rows 7 and 8); the cause
is the reason a connection past it gets (R24, E42); the data plane checks it
per connection. During a conflict-held VPN result rows 2 and 3 do not apply
and every slot follows the held picture; a held site that is
`Unresolved(ha-conflict)` gives row 5, `ha-conflict` (R23, R30 point 9). Every slot of a VPN rests
on the active site: a standby-site slot also carries the `until` of a
`Held` active site, and no slot dials while a kept result's active site has
a value other than `Up`; the exception is a conflict-held result whose held
active site is in an HA conflict (E61). A
standby-site slot does not dial either once the kept reading of the standby
site has ended: `signal-lost` until the next round, then
`standby-unavailable`; the exception is a conflict-held result whose standby
site is in an HA conflict. In
`ha` mode and for a route that names a site, rows 1 and 5 to 8 apply. In
`ha` mode there is one site and no VPN; the slots are `active` and `standby`
of that site. The routes of a VPN added by a reload reset with `starting`
until the first round after the reload is published (R27, 7).

Refusal reasons (`scenarios.md` 3.1): `starting`, `signal-lost`,
`none-active`, `ha-conflict`, `dr-conflict`, `vpn-not-up`,
`standby-unavailable`. Removed 2026-12-17: `vpn-absent` (now
`vpn-not-up`) and `vpn-not-replicated` (it needed the `replication`
form, H31). A failed dial is `dial-failed`, not a refusal (6.4, 9).

### 4.7 Hold and refusal (H7, A2)

- A `Dial` outcome accepts the connection and dials the node. The data
  plane compares the outcome's deadline and the snapshot's `valid_until`
  with the clock for every connection; past the deadline the route is
  treated as `Refuse` with the deadline's cause (R24, E42: `signal-lost`,
  or `ha-conflict` / `dr-conflict` for a conflict hold), past
  `valid_until` as `Refuse(signal-lost)` (R28; from the first published
  round on, 4.5), before the next snapshot arrives.
- A `Refuse` outcome accepts the connection and resets it at once (H23,
  R25), counted per reason. The listening socket is never closed for that
  reason; closing it was considered and not chosen (`OPT-6`).
- Of the readings that take a target away, only silence is held (R14); a
  conflict is held by R30. A definite reading refuses at once: a target that
  reads `N` stays the target as a suspect for up to `fall` - 1 rounds (one
  at defaults) and
  then gives `none-active` if every node of the site is `NOT_ACTIVE` or
  `EXCLUDED`, else `signal-lost` (R13 rules 3 and 5); a VPN result without
  an active site refuses at once (R21). A conflict is held first: the
  originally active target keeps new connections for `hold`, then they are
  refused (R30, H34); after the deadline a conflict that ends on an answer
  is served at once (no hysteresis, O5 item 36).
- Established connections are never closed by a routing change or a
  conflict (R25, H6, H22, H34).
- Nothing is persisted. After a restart see warm-up (4.5).

Stated deviations from H7 (also in README section 3):

- The time from a silent target's last `A` to refusal is
  `fall * interval + hold`: 21 s at defaults, so new connections are
  refused from 18 to 21 s after the event (TM3), because the debounce runs
  before the hold. Kept VPN readings end with the same 21 s (R29, TM11).
- An HA conflict is declared on fresh answers of two `ACTIVE` nodes (R13
  rule 1): at the second node's confirmation, or at its first `A` if it is
  still `ACTIVE`; one round later when the other's answer is still running
  (the node that answered `A` is served at once meanwhile, H40, E62),
  and not at all while that answer ends in a failure (`scenarios.md` 5.2);
  a DR conflict from one round (TM6). It is refused `hold` later (TM12: 18
  to 21 s and 15 to 18 s after the event with fast SEMP), or at once with
  nothing to hold (H34, R30).
- One key for both holds (H31, H34). The cost of the hold of a silent target
  (`scenarios.md` 5.2): SEMP unreadable on healthy brokers refuses new
  connections from 18 to 21 s after the fault until SEMP is readable and the
  node is confirmed again; in a crash failover the hold changes only how a
  new connection fails, not for how long (TM10).
- removed 2026-12-17: the case for a second grace for VPN roles and its
  default (D11 is closed by H31).

### 4.8 Worked timelines

removed 2026-12-17: the timelines are the scenarios of `scenarios.md`
section 4, with the figures of its 3.7; the tests replay them (15). Where
the earlier timelines went:

| Earlier timeline | Now |
| --- | --- |
| Startup with healthy brokers | SC2; TM7 |
| HA, active node crashes | SC6; TM2, TM3, TM10 |
| HA, active node releases activity | SC4, SC5 |
| HA, `N`, `N`, then silent | R10: a fall run with an `N` ends in `NOT_ACTIVE`; no hold (R14) |
| Probe path lost to every node | SC29 |
| DR, controlled failover of one VPN | SC32, SC33 |
| DR, VPN shut down at A, then B promoted | SC37 |
| DR, site A lost, B promoted, A returns active | SC34, SC35 |
| DR, SEMP credentials rejected on all nodes | SC23 with SC16 and SC43 |
| Mixed roles | SC31 |

### 4.9 Snapshot

After each round result the state store builds one immutable
`model.Snapshot` and publishes it through an `atomic.Pointer`. It applies
a round in this order (E35): the samples, the debounce of every node, the
site results, the VPN values, the VPN results, the routes; every deadline
is judged against the round's tick time (4.5). The snapshot holds the
records of 4.10: per node the cached addresses, verdict, sample and the
latest outcomes; per site the result and the standby node; per VPN the site
values (current or kept, with the end of a kept reading), the VPN result
and the four slots; per route the outcome with its deadline; the round's
number and tick time; and `valid_until` = publish time +
`(fall + 2) * interval` (12 s at defaults, R28).

Before the first round the store publishes an initial snapshot in which
every route is `Refuse(starting)` and `valid_until` is not set, so it is
not checked; the backstop applies from the first published round on (4.5,
R26). A reload publishes a re-evaluated snapshot at its commit (7); that
snapshot keeps the round number, tick time and publish time of the round
it rests on, since it carries no new reading. Its `valid_until` is that
publish time + `(fall + 2) * interval` with the new values when this is
later, else the kept one: the first round of the new schedule can take as
long as the new `interval` and `semp.timeout` allow, and the state it
follows must not run out before. A reload never shortens it and never
revives a state that has run out (E38; the human, 2026-12-23).

The connection path takes no lock: it loads the pointer once per connection,
at decision time, after the SNI peek and just before the dial (6.1, E39),
looks its route's outcome up by an index that the route table carries (built
at load and reload, 7), and compares the outcome's deadline and
`valid_until` with the clock at that moment (R24, R28). The route table and
the snapshot also carry what each route selects, its VPN and its target; when
the two differ the route has no result in that snapshot and the connection
gets `Refuse(starting)` (E52). The route table carries the configured nodes
too, and a `Dial` whose node the snapshot describes otherwise is refused the
same way, so the backend port and the addresses are never of two
configurations. A published snapshot is never changed; the
next one replaces it whole. The deadlines are absolute times computed from
tick times (the hold, R14; the conflict hold, R30; the kept readings, R29),
so a late publication does not stretch them (TM8). The admin endpoint
renders the same snapshot. A target change is logged once with old node,
new node and reason.

Past `valid_until` the data plane treats every route as
`Refuse(signal-lost)`. This is the backstop for a state store that stopped
publishing; the watchdog of 4.2 keeps snapshots fresh in every other case.

### 4.10 Data model

Types in `internal/model` (the seam of section 11), kept and built by
`internal/state`. All are values: the store builds new ones each round and
never changes a published one.

| Record | Content |
| --- | --- |
| Round | round number, tick time, synthetic (watchdog) or real, publish time, `valid_until` (4.2, 4.9) |
| Addresses | per node: the cached addresses of `host` and of `probe_host` when set, the time of the last good lookup, the last lookup error (4.1, E6) |
| P1 outcome | result (`ok`, `pending`, `backoff` or a class of R5), duration, end time; with `ok`: role string, primary and backup activity strings, `mate-router-name` |
| P2a outcome | result, duration and end time as P1; with `ok`: per configured VPN the reading (`local-status` text or absent or malformed, `down-reason`, `enabled`, `operational`, `locally-configured`); the count of malformed items |
| Node sample | `A`, `N`, `U` or `X`, with the detail of a `U` (R8) |
| Node state | verdict, rise count, fall run, latest sample that is not `pending`, tick of the last `A`, latest answer (`A`, `N` or `X`) and its tick for the claim, and the claim end (set at each `A` to its tick + `fall * interval + hold` with the values in force at that tick; a reload that changes `fall`, `interval` or `hold` lowers it to the new formula when that is earlier, never raises it; R30, E45), tick of the verdict that left `ACTIVE`, backoff deadline, mate's view (R17), last P1 and P2a outcomes |
| Readings | per node and configured VPN: the reading and its value (R20); the tick of the round in which they were last current, and the end of a kept reading (set in each current round to its tick + `fall * interval + hold` with the values in force at that tick; a reload that changes `fall`, `interval` or `hold` lowers it to the new formula when that is earlier, never raises it; when the node stops being its site's resolved node the end is set to that round's tick, deferred while the site is in an HA conflict; R29, E38, E61) |
| Site result | `Resolved(n)`, `Held(n, until, cause)` (cause `signal-lost` for R14, `ha-conflict` for R30) or `Unresolved(reason)`; previous target (E33); standby node (R15); hold start tick; whether the last published round was inconclusive and the node or nodes whose answer was then running (R13 rule 1, E48) |
| VPN value | per VPN and site: `Up`, `Standby`, `not-up` or `none`; the node it comes from; current or kept; the end of a kept reading (R29) |
| VPN result | the active site and the standby site, or a refusal reason; while conflict-held, the held picture with the flag and the deadline (R30); the detail (R21, R22) |
| Slots | per VPN the four slots of 4.6: the node each dials with its deadline, or its refusal reason (R23) |
| Route outcome | `Dial(node, deadline, cause)` or `Refuse(reason)`; the detail (R23, R24, E42) |
| Cross-check state | per site and `check` of 4.11, and per VPN for the checks on a VPN: in force or not, the count of rounds in a row, whether its ERROR was logged |
| Absent-VPN condition | per VPN: in force or not, kept from the previous round when a round does not judge it (E23) |
| SEMP outage | in force or not; the failure class per node at its start (4.11) |
| Conflict episode, site | open or not; opening tick; deadline (opening tick + `hold`, shortened by a reload, never lengthened); held node or none, replaced when the conflict returns within the episode, cleared when a reload's re-evaluation computes the site again and refuses the conflict, not when it publishes a kept hold past its lowered deadline as `Unresolved` (7); tick of the last conflict round and the count of rounds since (R30, E41) |
| Conflict episode, VPN | as for a site, with the held picture (active site and standby site) in place of the held node (R30, E41) |
| Seen settled | per site and per VPN: whether the pair was seen settled in the present run of dial results (4.5, 4.6; R30 point 2, E64). Kept by the store only: not a type of `internal/model` and not in a snapshot |

### 4.11 Consistency checks (R4, R18)

Logs and metrics only; none of them changes a route.

- SEMP outage (R18): when the latest P1 result that is not `pending` is a
  failure or `backoff` on every node, one ERROR `semp-outage` with the
  class per node, and the gauge `solace_proxy_semp_outage` is 1; an INFO
  ends it when a node answers again (SC16, SC43, SC55). A node without a
  result yet (new, or its identity changed by a reload) neither starts nor
  ends it.
- Two nodes of a site report the same `active-standby-role` (`same-role`):
  ERROR "two configured nodes answer as one broker" (R18, SC27), counted
  in `solace_proxy_crosscheck_total`.
- The cross-checks of `scenarios.md` 2.4, `dr` mode, counted in
  `solace_proxy_crosscheck_total` (O5 item 15); for a pinned VPN they
  apply to the pinned site only (4.6):
  - `active-vpn-not-up`: the site's resolved node reads `Local Active` and
    the VPN reads `not-up` (`Standby` does not count, E25): one WARN when
    the state begins and one INFO when it ends, a metric, and never an
    ERROR, because the route's reason `vpn-not-up` already reports the
    condition (a VPN deliberately disabled or absent at one site, SC37,
    SC38, is not a lasting ERROR);
  - the real contradictions, `inactive-vpn-up` (a node that does not read
    `Local Active` reads the VPN `Up` or `Standby`) and
    `site-two-nodes-up` (two nodes of one site read the VPN `Up`): a WARN,
    rate-limited, and an ERROR after `fall` rounds in a row.
  `Up` at both sites is not a cross-check but a conflict (R21, R30). The
  four `check` values are `same-role`, `active-vpn-not-up`,
  `inactive-vpn-up` and `site-two-nodes-up`.
- A configured VPN absent from every reply (R4, SC60): in a round in which
  the resolved node of every site the VPN is read at (both sites, or the
  pinned site) gave a complete P2a reply, and none of those replies lists
  the VPN (E23); in any other round the condition keeps its previous state.
  Only resolved nodes enter it: an excluded node, a node that is not its
  site's resolved node and a node that never answered are not counted, and a
  malformed entry of the VPN is not an absence (4.1 step 4). While it holds:
  an ERROR, rate-limited, "VPN <name> is not in the reply of any node; check
  the SEMP user's access (U4, U8) and the VPN name", with the name quoted,
  from the first such round, at start as later, and
  `solace_proxy_vpn_absent` is 1. The proxy keeps running.

### 4.12 Rule map

| Rule | Design | Package |
| --- | --- | --- |
| R1 Requests | 4.1, 4.2 | `probe` |
| R2 Round timing | 4.2; the `interval` range in 3 | `probe`; `config` |
| R3 SEMP in flight | 4.2; the `semp.timeout` bound in 3 | `probe`; `config` |
| R4 VPN replies | 4.1 (paging, absence); 4.11 (absent from every reply) | `probe`; `state` |
| R5 Answered or failed | 4.1 | `probe` |
| R6 Rejected credentials | 4.1 | `probe`, `secret` |
| R7 | removed (readiness) | - |
| R8 Sample | 4.3 | `state` |
| R9 | removed (readiness) | - |
| R10 Debounce | 4.4 | `state` |
| R11 Role guard | 4.3 | `state` |
| R12 One-node site | 4.3, 2 | `state` |
| R13 Site result | 4.5 | `state` |
| R14 The hold | 4.5, 4.7 | `state`; `proxy` (deadline) |
| R15 Standby node | 4.5 | `state` |
| R16 | removed (role grace) | - |
| R17 The mate's view | 4.1 (read), 4.5 (kept), 9 (shown) | `probe`; `state`; `admin` |
| R18 Consistency checks | 4.11 | `state`; `metrics` |
| R19 Where values come from | 4.6 | `state` |
| R20 Value of one reading | 4.1 (parse), 4.6 (value) | `probe`; `state` |
| R21 VPN result | 4.6 | `state` |
| R22 Pinned VPN | 4.6; `pinned_site` in 3 | `state`; `config` |
| R23 Route outcome | 4.6 | `state` |
| R24 Deadlines | 4.7, 4.9 | `proxy` |
| R25 Refusal, established connections | 4.7, 6 | `proxy` |
| R26 Warm-up | 4.5, 8 | `state`; `app` (`/readyz`) |
| R27 Reload | 7, 4.2 | `app`; `probe`; `state` |
| R28 Backstops | 4.2 (watchdog), 4.9 (`valid_until`) | `probe`; `state`; `proxy` |
| R29 Kept readings | 4.6 | `state` |
| R30 The conflict hold | 4.5 (site), 4.6 (VPN, route), 4.7, 4.9, 7, 9 | `state`; `proxy` (deadline); `admin`, `metrics` |

The text of R10, R13, R21 and R23 lives in `scenarios.md` only; this file
cites them and does not restate them. The timing figures TM1 to TM12 (TM4
removed) follow from these rules and the defaults; `check-config` prints
the derived ones (3). The config keys of `scenarios.md` 3.9 are the probe
and resolution blocks of section 3.

## 5. Role-targeted listeners (H4)

Built in WO-16.

- Selector: `target: { site: active | standby | <site name>, node: active |
  standby }` on a listener, an SNI route or the SNI default. The default is
  `{site: active, node: active}`.
- The resolver always computes all four slots per VPN (they are also the
  four-way classification shown in `/status` and metrics) and the HA result
  of every site, so a selector is only an index into existing state: a role
  selector picks a slot of its VPN, a named site picks that site's HA
  result. No second code path.
- Use cases and what the broker does there:

| Slot | Use | Broker behaviour |
| --- | --- | --- |
| `standby/active` | Clients whose client profile allows connecting while standby; monitoring and SEMP pass-through to the DR site | Such clients have limited rights: Direct publish and subscribe, no Guaranteed publish, no endpoint create or modify, consume only from endpoints with ack propagation disabled (F-D5). Other clients are rejected at login |
| `active/standby`, `standby/standby` | Management pass-through (SEMP, monitoring) to an HA-standby node | Messaging connections are rejected (F-H10) |
| `<site>/active` | Fixed-site consumers; management; a pinned VPN when no VPN gate is wanted (the selector carries no `vpn`) | Normal while the VPN is active at that site; for a VPN that is standby there as `standby/active`; a login to a VPN that is down fails (F-D5, U12) |

- Rules added in WO-16: a `standby` node selector is a load error where it
  can never find a second node: on a named one-node site (a one-node site
  exists only in `dr` mode, H24), and as a role selector (`site: active` or
  `site: standby`) in a `dr` group whose sites both have one node. In the
  asymmetric shape (section 2) a role selector with `node: standby` loads
  with a notice and refuses with `standby-unavailable` while the site it
  selects is the one-node site (R23 row 6). A `standby` site selector
  needs a replicated VPN, so it is a load error in `ha` mode (E72) and on a
  pinned VPN; on a pinned VPN, `active/standby` is a load
  error when the pinned site has one node (R22, E30, 4.6). A `vpn`
  together with a named site is a load error on a listener, an SNI route and
  the SNI default (section 3); a selector that names a site carries no
  `vpn`. A selector other than the default logs a notice at load that states
  the broker behaviour above (one INFO line per selector at every load, E72).
- Hold: the same rules as 4.7, applied to the slot's own site and node (R23
  rows 7 and 8). During a DR conflict hold the slots follow the held
  picture; an HA conflict round has no standby node, so during its hold a
  `node: standby` slot there gives `standby-unavailable` (R30).
- The standby slots dial the node that P1 picks (R15, R23) and do not
  check its own VPN reading; `dr-conflict` and "no active site" still
  apply to them (R23 rows 2 and 3; O5 item 16). removed 2026-12-17: the U1
  remedy, a group-wide signal order (no other signal exists, H30).

## 6. Data plane

### 6.1 Connection path

```
accept
  -> source allow-list on the peer address       (denied: reset, no dial)
  -> transparent listener: peer routable?        (loopback, link-local:
                                                  reset, no dial)
  -> caps: global, listener, per source          (over: reset)
  -> start handshake deadline (handshake_timeout, absolute)
  -> SNI listener: peek slot, peek ClientHello   (no slot, timeout,
                                                  malformed, no route: reset)
  -> route -> slot from the current snapshot     (Refuse, or a deadline
                                                  passed: reset; 4.7)
  -> dial slot of the node, dial address:port    (no slot, failure: reset)
     from the proxy's address (standard) or from
     the client IP, port 0 (transparent, 6.7)
  -> replay peeked bytes to upstream             (write deadline)
  -> clear all deadlines, release slots
  -> relay both directions
  -> close, count, log
```

One goroutine per accepted connection runs the path and then one copy
direction; a second goroutine runs the other direction.

### 6.2 Listeners and accept

- `net.ListenConfig` with the client keepalive config and
  `SetMultipathTCP(false)` (F-G9).
- The accept loop ends only on `net.ErrClosed`. Every other error
  (`EMFILE`, `ENFILE`, `ENOMEM`, `ENOBUFS`, anything else) backs off from
  5 ms doubling to 1 s, resets on success and is logged rate-limited
  (F-G10). The listener deadline that drives the liveness heartbeat
  (section 8) is not an error.
- The listen backlog is the namespace's `somaxconn` (F-L5); no sysctl is
  set.
- Source allow-list (`allow_sources`), the first step after accept (E19):
  the TCP peer address, unmapped (an IPv4-mapped IPv6 address becomes
  IPv4) and without an IPv6 zone, is matched against the listener's
  prefixes; an absent or empty list allows every source. A denied source
  is reset at once, before the connection caps and before the SNI peek, so
  it takes no cap, peek or dial slot and nothing is dialled. It increments
  only `connection_rejects_total{reason="source-denied"}`, not
  `connections_total`, and logs through the rate limiter. The same holds
  for the `source-not-routable` reset of a transparent listener (6.7),
  which follows as the second step. The list is per listener, not per SNI
  route (`OPT-7`); there is no deny list (`OPT-8`). Behind a NAT or a load
  balancer the list sees the forwarder's address. It complements broker
  ACLs by client address, and in standard mode, where the broker sees only
  the proxy address, it can stand in for them. A reload that changes the
  list applies to new connections; established ones are left alone.

### 6.3 SNI peek

- `tls.Server` over a recording connection with `GetConfigForClient`
  returning a sentinel error (F-G6). The recorder's `Write` fails and its
  `Close` does nothing, so no alert reaches the client. No certificate and
  no key exist in the proxy.
- Limits: `peek_timeout` as one absolute read deadline for the whole peek;
  at most 66 KiB recorded; one peek slot of the listener held.
- Outcomes: SNI present -> route lookup; TLS without SNI -> `no_sni` policy;
  not TLS (`tls.RecordHeaderError`) or a malformed hello -> reset; unknown
  name -> `unknown_sni` policy. A client that closes during the peek, or
  sends more than 66 KiB without a complete hello, counts as not TLS
  (reject reason `not-tls`, E51).
- Lookup: exact match on the lower-cased name, then the wildcard table
  (`*.example.com` matches exactly one extra label).
- After the peek the read deadline is cleared on every path. All recorded
  bytes are written to the upstream under a write deadline, which is then
  cleared (F-G5). The recorder is dropped; the relay runs on the raw
  connections.
- The SNI value is client input: it is logged as a quoted attribute, cut to
  255 bytes, and never used as a metric label.

### 6.4 Dial and relay

- `net.Dialer` with `dial_timeout` and the upstream keepalive config. On a
  standard listener no local address is set, so the kernel picks the source
  port at connect time; a transparent listener dials from the client IP
  (6.7). Addresses come from the snapshot; a node with several addresses
  is tried in order, last good first, all inside `handshake_timeout`. The
  port is the listener's `backend_port`, or the node's entry in
  `backend_port_overrides`.
- Dial slots are per node (`max_dials_per_node`), so a blackholed node
  cannot take handshake capacity from other nodes (principle 8). A full
  pool resets the connection.
- Dial error reasons: `refused`, `timeout`, `port-exhausted`
  (`EADDRNOTAVAIL`; a Windows helper compares the Winsock value), `other`.
  On a transparent listener also `transparent-denied` (`EPERM` from the
  socket option) and `no-address-family`; how the errnos of a transparent
  bind or connect map to reasons is `[LAB]` (6.7, U16).
- Relay: `io.Copy` on two raw `*net.TCPConn`, each direction in its own
  goroutine. On Linux that is splice (F-G1); in the normal case no data is
  buffered in user space. If the kernel refuses a pipe, Go falls back to a
  32 KiB buffer per direction without an error (F-G2); see section 8 and
  14.
- Close semantics: a copy that returns nil (clean end) half-closes the
  other leg (`CloseWrite`) and starts `half_close_timeout`; any copy error
  closes both legs abortively; both sockets close when both directions
  ended, or abortively when the timeout fires. Reset classification for
  logs goes through a portable helper (the errno differs on Windows).
- Keepalive on both legs (defaults 15 s / 5 s / 3) and `TCP_USER_TIMEOUT`
  on both legs (Linux, value 18, set through `SyscallConn().Control` in a
  `_linux.go` file). The default of `user_timeout` is `10s` (D12); `auto`
  means `idle + interval * count` of that leg (30 s at the defaults); `0`
  sets no user timeout. Per F-L14 the user timeout bounds how long
  transmitted data may stay unacknowledged and how long buffered data may
  stay untransmitted because of a zero window; with keepalive on it
  overrides keepalive in deciding when to close after a keepalive failure,
  and it does not change when probes are sent. At 10 s a peer that does
  not acknowledge data for 10 s, or keeps its receive window closed for
  10 s while data waits, is cut. The second is a cost: a live consumer that
  stops reading for 10 s with data pending is cut. For an idle dead peer
  the keepalive probes still start at the idle time (15 s), and the user
  timeout (10 s) is below the keepalive's own limit of `idle + interval *
  count` (30 s); F-L14 gives only the bounds, so the detection time is
  between the first probe at 15 s and 30 s, exact figure `[LAB]` (U21). A
  longer `user_timeout` spares a stalling peer and delays the cut of a
  peer that stops acknowledging by the same amount; `0` leaves a dead peer
  with unacknowledged data to the kernel retransmission limit (13 to 30
  minutes). The broker depends on the proxy here: its own TCP keepalive now
  ends at the proxy.
- No idle timeout. No PROXY header: the broker rejects it (F-T3, measured).
- Byte counts come from the `io.Copy` return values when a connection
  closes.

### 6.5 Registry and limits

- Counters are atomic. The connection table is sharded (64 shards, one mutex
  each) and holds id, listener, route, node, client address, upstream local
  address, start time and a close function.
- Caps: `limits.max_connections` (global), `max_connections` per listener,
  `max_per_source` per client address (off by default; clients behind one
  NAT address share it; keyed by the same unmapped, zone-free peer address
  as the allow-list, 6.2). At a cap the connection is reset and counted.
- Rejection log lines are rate-limited per listener and reason; counters
  carry the totals.
- The registry is the handle for shutdown and for a later "close on target
  change" option. Routing changes never close through it in v1.

### 6.6 What the operator must know

- The port or SNI name a client uses is a promise about the VPN it logs
  into. The proxy cannot check it. If a client breaks the promise the broker
  still rejects a login to a standby VPN.
- On a standard listener the broker sees the proxy as the client address
  (F-T3); on a transparent listener it sees the client IP with a port the
  proxy's kernel picked (6.7). The connection log
  carries client address and upstream local address for correlation.
- Plain `ws` and `http` for several VPNs need one port per VPN (H5).
- A load balancer in front of the proxy must not add a PROXY header.
- The source allow-list, and transparent mode too, see the address of the
  last hop: behind a NAT or a load balancer that is the forwarder (6.2).
- A transparent listener works only while the brokers route their replies
  to the client networks through the proxy host (6.7).

### 6.7 Transparent mode (H15)

Opt-in per listener with `upstream_source: client`. The default, `proxy`,
is the standard mode of 6.4: two connections, and the broker sees the
proxy address. Linux only. Reloadable; a change applies to new
connections. `upstream_source` applies to the dial after any route
resolution (VPN, SNI route, SNI default, role or named-site target) and
never changes routing; it works the same in `ha` and `dr` mode.

On a transparent listener the proxy opens the broker-side connection with
the client's IP address as source address, so the broker shows the client
address and applies its client-connect ACLs to it `[LAB]` (U18). Everything
after the dial is unchanged: relay (`io.Copy`, splice, F-G18), keepalive,
user timeout, close semantics, limits and drain. Probes are never
transparent.

Dial (`internal/proxy`, `transparent_linux.go`; a stub elsewhere):

- `LocalAddr` is the client IP with port 0. The dialer's `Control` hook,
  which runs before connect (F-G17), sets `IP_TRANSPARENT` (IPv4) or
  `IPV6_TRANSPARENT` (IPv6), plus `IP_BIND_ADDRESS_NO_PORT`, so the kernel
  picks the port at connect time (F-L18). The constants come from
  `golang.org/x/sys/unix` (F-G16), pinned like every dependency; package
  `syscall` lacks the last two. `IP_FREEBIND` or `ip_nonlocal_bind` would
  allow the bind but not the connect (F-L17). That the transparent option
  and `IP_BIND_ADDRESS_NO_PORT` work together is not stated by any source
  `[LAB]` (U16).
- The client's port is not kept: the kernel picks a spare port (what
  HAProxy calls `usesrc clientip`, F-L20; E18). A port-keeping variant is
  `OPT-9`, not built: HAProxy warns that it can upset connection tracking.
- Address family: an IPv4-mapped IPv6 client address is unmapped first.
  The node addresses of the snapshot are filtered to the client's family
  before the dial (Go otherwise fails with "no suitable address found",
  F-G17). No address of that family, or a family the self-check of
  section 8 found unusable: reset, dial error `no-address-family`.
- Loopback (`127.0.0.0/8`, `::1`) and link-local (`169.254.0.0/16`,
  `fe80::/10`) client addresses cannot be used off-host, and under host
  networking every local process arrives as a loopback client, which would
  bypass broker ACLs that rely on the client address. Such a connection is
  reset before any dial (the second step of 6.1) with reject reason
  `source-not-routable`; the rate-limited log line says that a standard
  listener serves local clients. An IPv6 zone is ignored for matching. A
  client address that the host itself owns (not loopback) takes the normal
  transparent path; there is no special case for it.
- No silent fallback (E16). A transparent dial that cannot be made resets
  the connection (fail closed), because broker ACLs may rely on the client
  address. `EPERM` from setting the option (capability missing at dial
  time, F-L16): dial error `transparent-denied`, error log, rate-limited.
  How the errnos of the transparent bind and connect map to reasons is
  `[LAB]` (U16): the working mapping is `EADDRNOTAVAIL` or `EADDRINUSE` ->
  `port-exhausted`, and an errno outside the mapping becomes the generic
  dial error `other` with the errno in the log. Which errno comes back
  without the option or without the capability is `[LAB]` (U16) too.
- A dial timeout on a transparent listener logs a rate-limited hint: the
  return route from the broker to the client network must pass through
  this host (prerequisites below).

Capability: setting the option needs `CAP_NET_RAW` or `CAP_NET_ADMIN` in
the user namespace that owns the socket's network namespace (F-L16,
F-L21). The design uses `CAP_NET_RAW` only (E17), the narrower of the two
capabilities the kernel accepts (F-L16): interface configuration, routing
tables and firewall administration belong to `CAP_NET_ADMIN` (F-L21).
`CAP_NET_RAW` does allow raw and packet sockets, and whether it also
allows setting a socket mark (`SO_MARK`) on the lab kernel is `[LAB]`
(U17); the proxy opens no raw or packet socket, sets no socket mark, and
never changes host routing or firewall state. The capability self-check of
section 8 runs at start and on every reload while at least one listener is
transparent; `EPERM` refuses the start or rejects the reload, and there is
no warn mode. On a non-Linux build `run` fails with a clear error;
`check-config` still parses such a file on any OS.

Host prerequisites (operator-owned; shipped as static example files in
`deploy/quadlet-transparent/` and `deploy/compose-transparent/`, section
13; never applied by the proxy):

- In the proxy's network namespace (the host namespace), the recipe of the
  kernel TPROXY document that delivers replies addressed to a non-local
  address to a local transparent socket (F-L19), in an nft table of its
  own so that firewalld does not flush it, plus a policy rule and a local
  route per family:

  ```
  table inet solace_proxy_tproxy {
    chain prerouting {
      type filter hook prerouting priority -150; policy accept;
      meta l4proto tcp socket transparent 1 meta mark set 1 accept
    }
  }
  ip rule add fwmark 1 lookup 100
  ip route add local 0.0.0.0/0 dev lo table 100
  ip -6 rule add fwmark 1 lookup 100
  ip -6 route add local ::/0 dev lo table 100
  ```

  Mark 1 and table 100 are example values; the operator may change them,
  together. F-L19 covers the IPv4 form only: the `ip -6` lines, the `inet`
  table with `socket transparent` for IPv6 traffic, and the chain priority
  -150 are `[LAB]` (U15). The TPROXY target is not needed, because the
  proxy only originates connections (inferred, F-L19, F-L20) `[LAB]`
  (U15). nftables socket matching needs Linux 4.18 or later. Whether a
  strict `rp_filter` or `ip_forward` matter here is not established
  `[LAB]` (U15). The shipped oneshot unit applies and removes all of it
  (section 13); F-L27 names the host-native alternatives on RHEL-like
  hosts.
- On the brokers: the route back to every client network must pass
  through the proxy host, for every node a transparent route can select
  (in `dr` mode, both sites). A client on the same subnet as a broker is
  answered directly, and its connection breaks. This is a hard
  prerequisite, checked in the lab `[LAB]` (U19).

Topology (A10, H37): for a given client network only one proxy instance
can be on a broker's return path. The broker replies to the client address
and its IP routing picks the next hop by destination address only, so this
is a property of the network, not of the proxy: the proxy does not code it
and cannot remove it, and the proxy code is the same in both forms. H37
delivers both, selected by the instance-wide key `transparent.topology`
(E47):

- `active-passive` (the default, and the form of the shipped example sets):
  one active instance plus a standby that takes over the gateway address
  (VRRP or similar, outside the proxy; no VRRP file is shipped), serving
  every broker of the group; in `dr` mode the brokers of both sites, which
  needs an L3 path from the remote site's brokers back to that gateway. A
  takeover drops every connection through the instance. The active and the
  standby read the same config file.
- `multi-active`: several active instances, each with its own disjoint
  client networks. Each instance has its own config file, because
  `allow_sources` differs per instance (the exception to "replicas read one
  config", H25, which stays for standard mode). Every transparent listener
  must then list that instance's client networks in `allow_sources` (E47),
  so a client that reaches the wrong instance is refused cleanly by the
  allow-list (E19), not left to hang or be reset when the broker's reply
  goes to another instance. There is no takeover: when an instance fails,
  its client networks are down until the operator changes the brokers'
  routes and the clients' direction. Operator prerequisites are in
  `docs/deployment.md` (WO-23).

Nothing else differs between the two values: dialling, routing, hold,
refusal and metrics are identical. Capacity: section 14.

The load rule checks that `allow_sources` is present, not that the
instances' networks are disjoint: a catch-all prefix passes it and gives no
protection.

The choices TC1 to TC7 (E47) and the other option of each, which the human
can ask for instead:

- TC1, TC2: no key and no rule; multi-active purely by deployment.
- TC3: a load error instead of the WARN.
- TC4, TC5: no other option listed.
- TC6: ship a VRRP example file.
- TC7: no multi-active drill.

Observability: `/status` shows the source mode per listener and the
topology next to it; one INFO line at start, and at a reload that changes
it, names the topology (no new metric); the gauge
`solace_proxy_transparent_listeners` counts transparent listeners; the
connection log already carries client address and upstream local address
(here the client IP with a port the proxy's kernel chose).

## 7. Hot reload (H11)

Triggers: SIGHUP; when `reload.watch_interval` is set, a change of the
SHA-256 over the config file and every file it references, seen in two
consecutive polls (the Kubernetes example sets 10s, H28). Reloads are
serialized and coalesced. After shutdown has started, every trigger is a
logged no-op.

1. Parse and validate the file; read referenced secrets and the CA; re-run
   the fd and port-range self-checks against the new limits, and the
   transparent capability self-check when at least one listener is
   transparent (6.7, 8). Any error rejects the reload.
2. Prepare: bind every bind address that is not open yet; build all new
   route tables and the new probe set. Any error closes what was bound and
   rejects the reload.
3. Commit (cannot fail), in this order: publish config and route tables as
   one atomic pointer; start accept loops on new sockets; close sockets
   whose bind address is gone; hand the probe set to the round runner; new
   limits, keepalive, log level and timers apply to new connections and to
   the next round.

Socket identity is the bind address alone:

| Change | Effect |
| --- | --- |
| Same bind; name, protocol, SNI table, routes, VPN, target, backend ports, caps, `allow_sources` or `upstream_source` change | Same socket; route table swapped; connections stay (a new allow-list or source mode applies to new connections) |
| Bind address added | New socket |
| Bind address removed | Listening socket closes; established connections continue until they end |
| Two listeners swap bind addresses in one reload | Treated as table changes on the two existing sockets |
| `transparent.topology` changed | Validation only (E47); `/status` and the INFO line follow; no socket or connection changes |
| `mode`, `group`, `admin.bind` or `admin.pprof` changed | Rejected: restart required |

State store on reload (R27): never rebuilt. Node state (verdict, counters,
the tick it left `ACTIVE`), its VPN readings, site results and hold start
times are keyed by site and node; VPN values and results by VPN name. They
are kept while the key survives and the node identity (site, name, host,
probe host, SEMP scheme and port; E29) is unchanged. A changed node starts
`UNKNOWN` with no previous target and no readings: a route that pointed at
it resets with `signal-lost` at once and is never held (`ha-conflict`
instead while its site is in a run of conflict rounds and both nodes claim,
below). A removed node or VPN drops its state.
Deadlines are stored as start times, so a changed `hold` applies as start
plus the new value, except that a conflict episode's deadline can only
shorten (below). A changed credential file is re-read; any reload ends every
SEMP backoff, a file changed or not; a changed `semp.timeout` applies to the
next request; a request in flight for a changed node is dropped (4.2).

On commit the store re-evaluates every route of the new table against the
kept node states and readings and publishes at once, without waiting for
the next round (4.9). Site and VPN results are part of the kept state: a
site or VPN whose inputs the reload did not change (for a site its nodes
and their identity; for a VPN the resolved node of each site, as the
sites' results after the commit give it, and its identity, the nodes of an
HA conflict at either site, R30 point 9, and its `pinned_site`) keeps the
result of the round the snapshot rests on, a `Held` or a conflict-held
picture with its deadline included (a changed `hold` applies to its
deadlines as stated above and below; a kept `Held` or conflict-held
picture whose deadline is then at or before the commit is published as
`Unresolved` with the reason of its cause, or for a VPN refused with it,
as E35 does for a round, and its episode keeps the held target, E41); the
others are computed again at that round's tick, with the run and episode
state as that round left them; the routes are then evaluated against these
results (R23). The re-evaluation
has no samples of its own and judges no fresh answers (E48): a site
computed again has a node that is new, changed (`UNKNOWN`) or gone, so
outside a run it never has two nodes `ACTIVE` with a latest `A`; the
inconclusive mark of the last round is kept for the next round. A VPN
added by the reload has the value `none`; its routes reset with `starting`
until the first round after the reload has been published, then follow the
rules (`signal-lost` while it still has no reading). A route added over an
existing VPN follows R23 at once. A reload never re-enters warm-up (R26).

A changed `interval`, `rise`, `fall` or `semp.timeout` (E38): the ticker
restarts at the commit (4.2); requests in flight are cancelled for changed
nodes only; rise and fall runs are kept and judged against the new values
at the next sample; a running hold keeps its start and takes the new
`hold` (R27) if it still runs at the commit, judged with the `hold` in
force until then. The end of a kept reading is the one stored when the reading
was last current (4.10); a changed `fall`, `interval` or `hold` lowers it
to the tick of that round plus the new `fall * interval + hold` when that
is earlier, and never raises it, as for a claim end (below, E45): a reload
never keeps a kept `Up` longer, so it never stretches a DR conflict or the
time a kept `Up` blocks a promotion (SC70).

Conflict episodes on reload (R27, R30 point 6, E44): kept per site and per
VPN while the site or VPN exists. A changed `hold` can shorten an
episode's deadline, never lengthen it: the new deadline is the earlier of
the current one and the opening tick plus the new value, and a deadline
that has passed stays passed. A changed `fall`, `interval` or `hold`
lowers each node's claim end to its `A`'s tick plus the new `fall *
interval + hold` when that is earlier, and never raises it (E45). The
re-evaluation is not a round: it never starts, continues or breaks a run
of conflict rounds (the run test reads the last published round), never
opens or closes an episode, and counts neither as a round with the
conflict nor as one without it. A site or VPN that keeps its result
(above) keeps a running conflict hold with its deadline: an unrelated
reload never cuts it short or makes it flap. A site
or VPN computed again whose result is a conflict is refused at once
(`Unresolved(ha-conflict)` or `dr-conflict`), whether or not an episode is
open, and an open episode keeps no held target until a return sets one
(E41): for example a node of the site whose identity changed while both
nodes claim (the changed node keeps the claim it had until its first
answer, E45, so the routes reset with `ha-conflict`, not `signal-lost`; a
held node whose identity changed is no longer a held target in any case),
or `pinned_site` set and removed again within an open episode while both
sites read the VPN `Up`.
With no episode open (`pinned_site` removed while both sites read the VPN
`Up`, for example), the next conflict round opens one with nothing held,
since the result published last before it was a refusal (E41). The mark
of 4.5 and 4.6 (seen settled, E64) follows the same split: a site or VPN
that keeps its result keeps its mark, and loses it only when its kept
hold is published as a refusal past its lowered deadline; a site or VPN
that is computed again loses it whatever the re-evaluation gives, since
it is no longer the pair that was seen -- for a site a change of either
node, not only of the dialled one. The re-evaluation never sets the
mark; the next round with an `N` of the other node, or a current reading
other than `Up` at the other site, beside a dial sets it again. So a
conflict that a reload causes and a later round detects is refused at
once (SC27: a2's probe address pointed at a1). A reload
never opens an episode, lengthens an episode's deadline, a claim or a kept
reading, or holds through the operator's own change; only the hold of R14
takes a longer `hold` (R27).

A rejected reload keeps the running config, logs the full error list,
increments `reload_total{result="rejected"}` and shows in `/status`. The
file watcher does not retry a rejected hash until it changes; a SIGHUP
always makes a full attempt.

## 8. Lifecycle

Startup: parse flags -> load config -> self-checks -> bind admin and
listeners -> start rounds -> warm-up ends -> ready.

Self-checks (`internal/sysinfo`, Linux; stubs elsewhere), logged in the
startup summary and re-run on reload:

- Hard `RLIMIT_NOFILE` against `6 * limits.max_connections + 1024` (F-G2).
  Below it, `fd_check: enforce` stops startup (or rejects the reload) with
  the numbers and the three places to raise the limit (Compose `ulimits`,
  quadlet `Ulimit=`, node runtime for Kubernetes); `warn` logs it.
- Ephemeral port range from `/proc/sys/net/ipv4/ip_local_port_range`: warn
  when the connections that can reach standard listeners exceed 75
  percent of the range (F-L1, and the TIME_WAIT budget of section 14).
  With only standard listeners that is `max_connections`. In a mixed
  config it is the sum of the `max_connections` of the standard
  listeners, or the global cap when any standard listener has no cap of
  its own. With only transparent listeners there is no warning:
  transparent connections use the client's address, so the range does not
  bind the instance for them (14).
- Transparent capability (6.7), only while at least one listener has
  `upstream_source: client`, independent of DNS and of the node
  addresses: open one TCP stream socket of each family, `AF_INET` and
  `AF_INET6`, set `IP_TRANSPARENT` (`IPV6_TRANSPARENT` on `AF_INET6`) and
  `IP_BIND_ADDRESS_NO_PORT` on each, then close both. `EPERM` on either
  family stops startup (or rejects the reload); there is no warn mode. The
  error names the missing capability (`CAP_NET_RAW`), says that a rootless
  container cannot hold it over the host network namespace (F-L24), and
  names the keys that grant it in each transparent set (quadlet:
  `AddCapability=NET_RAW` and `Network=host`; Compose: `cap_add:
  [NET_RAW]`, `network_mode: host` and `user: "0:0"`; section 13).
  `EAFNOSUPPORT`,
  `EPROTONOSUPPORT` or `ENOPROTOOPT` on `AF_INET6` is a logged warning and
  makes that family unusable (its clients get `no-address-family`, 6.7);
  any other errno on `AF_INET` stops startup and names the errno. Whether
  `IP_BIND_ADDRESS_NO_PORT` can be set on an `AF_INET6` socket is `[LAB]`
  (U16). A non-Linux build refuses a transparent listener at `run`.
- Pipe probe: create one pipe and read `fs.pipe-user-pages-soft` and
  `-hard`; a failure or a non-zero hard limit is logged as "splice may fall
  back to buffered copy" with the memory consequence.
- `somaxconn`, `GOMEMLIMIT` and `GOMAXPROCS` are logged.

Readiness (`/readyz`): listeners bound, warm-up complete, not draining. It
does not depend on any route being resolved: all instances see the same
brokers, so a broker failover must not empty a Kubernetes Service.

Liveness (`/healthz`): the round runner, the watchdog and each accept loop
tick a heartbeat from their own loop, not from traffic (an accept loop sets
a listener deadline so that `Accept` returns at least once per `interval`);
stale beyond `10 * interval` fails it. It never depends on a broker.

Shutdown on SIGTERM or SIGINT:

1. Report not ready. Disable reload triggers and wait for a reload in
   flight.
2. Wait `pre_stop_delay` while still accepting (covers endpoint removal on
   Kubernetes, F-L12).
3. Close listening sockets.
4. Wait up to `drain_timeout` for connections to end.
5. Close the rest gracefully (FIN on both legs), spread evenly over
   `close_spread`, so reconnects do not hit the remaining instances in one
   burst. The close is a stop, not a socket close (E56): each connection's
   read deadlines are set in the past, so each copy direction ends at its
   next read, after it has written everything it read; then both legs are
   half-closed and closed without a linger setting, so each peer gets a FIN
   after the last relayed byte. What remains: bytes a peer sends after the
   stop are not relayed, and a leg that still holds such unread bytes when
   it is closed may see a reset after the FIN (F-L28); a direction that is
   blocked writing to a peer that does not read ends only with the user
   timeout, with the peer, or with the process. A connection admitted
   after the close of the rest has begun is stopped at once. An accept
   handler that has not reached the registry yet is not counted by the
   drain.

The sum of the three settings must stay below the orchestrator's kill
timeout; the examples set that timeout explicitly and a test checks the
sum.

## 9. Admin endpoint, metrics, logs

Plain HTTP, read-only, on its own listener. The `http.Server` sets
`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` and
`MaxHeaderBytes`; only GET and HEAD are served (others get 405). The
standard examples never publish the admin port and the Kubernetes Service
never lists it; the transparent examples (host network, nothing published)
bind it to a loopback or management address (13).

- `/healthz`, `/readyz`: 200 or 503 with a one-line JSON body.
- `/status`: JSON, `schema: 1`: version, instance (3), mode, group,
  readiness and warm-up, config hash and last reload result; the last
  round (tick time, publish time, `valid_until`) and the `semp-outage`
  flag (4.11).
  - Per node: the configured identity (site, name, host, probe host, SEMP
    scheme and port) and the cached addresses; the role string and both
    activity strings as read; `mate_active` and `mate-router-name` as
    read, for display only (R17); the latest sample with its detail, the
    verdict and the suspect flag; per request kind (`redundancy`,
    `message-vpn`) the result class of the last request, its duration and
    its age; the auth backoff deadline; in `dr` mode the reading of every
    configured VPN (`local-status` text, `down-reason`, value, current or
    kept, age).
  - Per site: the result and its reason, the resolved node, the standby
    node, and while held the hold's cause (`signal-lost` for R14,
    `ha-conflict` for R30), deadline and seconds left; an open conflict
    episode with its opening tick, deadline and held node.
  - Per VPN: per site the value, the node it comes from, current or kept
    and the end of a kept reading; the VPN result and its reason with the
    detail; while conflict-held the held active and standby site, the
    deadline and the seconds left; an open conflict episode; the four
    slots.
  - Per listener: the source mode (`proxy` or `client`, 6.7), with the
    transparent topology next to it (E47), and the
    routes, each with outcome, target node, reason, deadline with its
    cause (E42) and counters.
  No secret and no credential file content or path. Broker text (role,
  activity, status, `down-reason`, router name) is cut to 256 bytes with
  its invalid UTF-8 replaced before it is stored (4.1 step 6); it and the
  VPN names are JSON strings, escaped by the encoder.
- `/metrics`: Prometheus text format, from `client_golang` (D7, H27).
- `/debug/pprof` only when `admin.pprof` is true (loopback bind only).
- `solace-proxy healthcheck` calls `/readyz` on the admin address from the
  config and exits 0 or 1. Compose and quadlet health checks use it; the
  image has no shell.

Metrics. Label values come from validated config (site, node, listener,
route and VPN names) or are fixed words; never from client input, and never
from a broker reply: broker text is mapped to a fixed word first (a value,
a sample, a result class). `client_golang` writes label values escaped as
the exposition format requires (backslash, double quote, line feed); a VPN
name may contain inner spaces (F-M1), which need no escaping, and the
config grammar admits printable ASCII only (3).

```
solace_proxy_build_info{version,commit}
solace_proxy_probe_total{site,node,probe,result}           per round and request kind
solace_proxy_probe_duration_seconds{site,node,probe}       histogram, whole request, pages included
solace_proxy_probe_malformed_items_total{site,node}
solace_proxy_probe_auth_backoff{site,node}                 0/1
solace_proxy_semp_outage                                   0/1 (4.11)
solace_proxy_node_ha_verdict{site,node,verdict}            0/1
solace_proxy_crosscheck_total{site,check}
solace_proxy_site_ha_state{site,state}                     0/1
solace_proxy_site_hold_until_timestamp_seconds{site}       0 when no hold (R14 or R30)
solace_proxy_vpn_site_value{vpn,site,value}                0/1
solace_proxy_vpn_site_value_kept{vpn,site}                 0/1
solace_proxy_vpn_state{vpn,state}                          0/1
solace_proxy_vpn_conflict_hold_until_timestamp_seconds{vpn} 0 when no hold (R30)
solace_proxy_vpn_absent{vpn}                               0/1 (4.11)
solace_proxy_route_state{listener,route,state}             0/1
solace_proxy_route_target_changes_total{listener,route}
solace_proxy_connections_open{listener}
solace_proxy_connections_total{listener,result}
solace_proxy_connection_rejects_total{listener,reason}
solace_proxy_dial_errors_total{listener,reason}
solace_proxy_closed_connection_bytes_total{listener,direction}
solace_proxy_sni_peek_total{listener,result}
solace_proxy_reload_total{result}
solace_proxy_config_last_reload_success_timestamp_seconds
solace_proxy_tls_verify_disabled, solace_proxy_semp_plaintext
solace_proxy_transparent_listeners                         count (6.7)
```

The registry also carries the standard Go runtime and process collectors
(`go_goroutines`, `go_memstats_*`, `process_resident_memory_bytes`,
`process_open_fds`, `process_max_fds`); the load gates read them.

Label values of the signal metrics: `probe` is `redundancy` or
`message-vpn`; `result` is `ok`, `pending`, `backoff` or a failure class of
4.1 (`timeout`, `connect`, `tls`, `auth`, `redirect`, `http`, `execute`,
`parse`); `verdict` is `active`, `not-active`, `unknown` or `excluded`;
`check` is `same-role`, `active-vpn-not-up` (WARN and INFO only, never
ERROR), `inactive-vpn-up` or `site-two-nodes-up` (4.11); site `state` is
`resolved`, `held`, `conflict-held`, `ha-conflict`, `signal-lost` or
`none-active`; `value` is `up`, `standby`, `not-up` or `none`; VPN `state`
is `resolved`, `conflict-held`, `ha-conflict`, `dr-conflict`,
`signal-lost`, `none-active` or `vpn-not-up` (the VPN result of R21;
`starting` and `standby-unavailable` belong to routes and slots); route
`state` is `dial`, `held` or a refusal reason. These are the state names
of `scenarios.md` 3.1 in lower case with hyphens: verdict `NOT_ACTIVE` is
`not-active`, value `Up` is `up`, site result `Resolved` is `resolved`,
`Held` is `held` with the cause `signal-lost` (R14) and `conflict-held`
with the cause `ha-conflict` (R30), a conflict-held VPN result is
`conflict-held`, `Unresolved(r)` and a VPN or route refusal are the reason
`r` itself, and a route with `Dial` is `dial`, or `held` while it rests on
a hold of either kind. A hold is active while `site_ha_state` is 1 for
`held` or `conflict-held`, or `vpn_state` for `conflict-held`; the time
left is the hold timestamp minus `time()`, and `/status` shows it in
seconds. A conflict hold adds no reset reason: it serves, and its refusal
keeps `ha-conflict` or `dr-conflict` (E43). Removed 2026-12-17:
`solace_proxy_node_spool_down`,
`solace_proxy_ha_signal_disagreement_total` (now the cross-checks) and
`solace_proxy_vpn_site_role` (now the VPN value).

`connection_rejects_total` reasons: the refusal reasons of 4.6, plus
`source-denied` (6.2), `source-not-routable` (6.7), `cap-global`,
`cap-listener`, `cap-source`, `peek-slots`, `dial-slots`,
`peek-timeout`, `not-tls`, `no-sni`, `unknown-sni`, `handshake-timeout`,
`dial-failed`. `source-denied` and `source-not-routable` increment only
`connection_rejects_total`, never `connections_total` (6.2).
`dial_errors_total` reasons: those of 6.4, the transparent ones of 6.7
included.

Label values of the connection metrics (E51): `connections_total` `result`
is `relayed` (the connection reached the relay) or `rejected` (it was reset
before the relay, with its reason in `connection_rejects_total`);
`sni_peek_total` `result` is `matched`, `no-sni`, `unknown-sni`, `not-tls`
(a malformed hello, a client that closes during the peek and more than
66 KiB without a hello included) or `timeout`; `closed_connection_bytes_total`
`direction` is `to-upstream` or `to-client`; `reload_total` `result` is `ok`
or `rejected`. `probe_duration_seconds` has the buckets 0.005, 0.01, 0.025,
0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10 and 30 seconds.

`closed_connection_bytes_total` is added when a connection closes; it is not
a throughput gauge. `process_open_fds` against `6 * connections_open` shows
whether splice is in use.

Logs: `log/slog` text handler to stderr, UTC, one `component` attribute per
line, facts as attributes, fixed message texts. Levels: ERROR needs
attention (a conflict, at the opening of its episode and at each return
within it, naming the site or VPN, the held target or "none: refused at
once" and the deadline, R30, E43; when a target was being served but the
pair was not seen settled, the held target reads "none: refused at once,
the pair was not seen as active and standby", E64; rejected
reload, rejected credentials with the file paths, excluded node,
`semp-outage`, two nodes answering as one broker, a configured VPN absent
from every reply, a contradicting cross-check that lasts `fall` rounds; 4.1,
4.11); WARN is recoverable (probe failures by class, rate-limited; an
activity text outside F-H8; a cross-check, and the start of
`active-vpn-not-up`; a duplicate VPN entry with another `local-status`; a
failed DNS lookup; resets by cap; the first conflict round at or after a
conflict deadline in which the episode has a held target, once per
episode, E43); INFO is lifecycle and every state change
(verdict, site result, VPN value and result, route target, hold start and
end, kept readings start and end, the close of a conflict episode, the end
of `active-vpn-not-up`, the mate's view, reload summary, shutdown steps);
DEBUG is per connection. Broker text and VPN names are quoted attributes,
broker text cut to 256 bytes with its invalid UTF-8 replaced (4.1 step 6).
`log.connections` raises connection lines to INFO: `errors` logs failed and
rejected ones (rate-limited), `all` logs every close with client address,
listener, route, node, upstream local address, duration, bytes each way and
close reason. The startup summary carries `instance` (3).

## 10. Security

| Concern | Control |
| --- | --- |
| Operator input | One validation gate (`internal/validate`); every config field has a registered rule (reflection test); values reach sinks only as typed, validated fields |
| Injection into URLs and XML | The path `/SEMP` and the two request bodies (P1, P2a) are constants (4.1); the proxy never sends a VPN name to a broker (P2a asks for `*`). The one body a broker supplies is the `more-cookie` of a paged reply: decoded, checked against an allow-list (root `rpc`, one `show`, one `message-vpn`, below it only `vpn-name`, `following`, `following-vpn-name`, `count` and `num-elements` as plain text of at most 64 bytes each; at most 64 KiB in all; anything else is `parse`), re-encoded with `encoding/xml`, and sent back only to the node that sent it (4.1, E21). `tools/labcapture` asks the same two requests (WO-04); for capture C9 only it can add `count` and `num-elements` to the VPN-list request, which the proxy never does |
| Credential leak | `secret` type masks itself in `String`, `GoString` and `LogValue`; files only, never argv or env; redirects refused; no environment proxy; a next-page request goes to the same node, scheme, port and path; plain-HTTP SEMP only by named opt-in; errors name paths, not contents; during an auth backoff the files are hashed, never logged (4.1) |
| Probe TLS | Verified by default against a CA file or system roots, TLS 1.2 or later; skipping is a named opt-in with a warning and a gauge |
| Spoofed probe answers | SEMP over plain HTTP (named opt-in `allow_plaintext`), or over HTTPS with verification skipped, is spoofable on the path. Example configs use HTTPS with verification. A spoofed `show redundancy` can make a standby node the target, which rejects clients (F-H10), or refuse routes; a spoofed VPN list can make a site serve or refuse a VPN. The broker still enforces logins: a wrong route ends in a rejection, never in data reaching the wrong place (principle 1) |
| Account lockout | SEMP probes back off after a rejected login (4.1, R6) |
| Broker reply content | Parsed into typed fields with `encoding/xml`, strict, no DTD, compression off, header and body bounded (4.1); strings are compared, never interpolated or evaluated; every broker string, the certificate names of a `tls` error and the element path of a `parse` failure included, is cut to 256 bytes and its invalid UTF-8 replaced before it reaches a log line (a quoted attribute), an error, `/status` (a JSON string) or a metric help text (4.1 step 6); never a metric label (mapped to fixed words first, 9). A malformed item is skipped and counted (4.1) |
| Client input | Only the ClientHello is read, by `crypto/tls`, under a time and size limit and a per-listener cap. No client value becomes a metric label |
| Resource exhaustion | Global, per-listener and per-source connection caps; per-listener peek slots; per-node dial slots; one handshake deadline; half-close timeout; accept backoff; probe replies bounded (4 MiB per page, 100 pages, one request per kind and node in flight, 4.1, 4.2); rate-limited reject logs |
| Admin surface | Read-only, GET and HEAD, server timeouts, separate listener, no secrets in output, pprof only on loopback, never published in the standard examples, bound to a loopback or named management address in the transparent set, a wildcard refused (3, 13), NetworkPolicy in the Kubernetes example |
| Source allow-list | Per listener, checked first after accept (6.2, E19): a denied source takes no slot and causes no dial. It sees the last hop's address (NAT, load balancer); it is per listener, not per SNI route, and has no deny form (`OPT-7`, `OPT-8`). It complements broker ACLs by client address and, in standard mode, can stand in for them |
| Transparent mode: spoofed source addresses | In this mode the process can, by design, originate packets with arbitrary source addresses, and `CAP_NET_RAW` also lets it open raw and packet sockets; whether it also lets it set a socket mark is `[LAB]` (U17). What still contains it: opt-in per listener; the source is always the peer address of the accepted connection, never a value from client data, and the destination always a node address of the snapshot; loopback and link-local peers are reset (`source-not-routable`, 6.7); `CAP_NET_RAW` only, the narrower of the two capabilities the kernel accepts, never `CAP_NET_ADMIN`, which owns interface configuration, routing tables and firewall administration (E17, F-L21); user 65532 in the quadlet set and user 0 in the Compose set, no new privileges, read-only root, engine-default seccomp, no other capability (13), provided U17 holds for the quadlet set and U22 for the Compose set; otherwise that set stops and the question returns to the human; fail closed, no fallback (E16); the allow-list limits who reaches the dial; the standard examples keep forbidding the capability |
| Transparent mode: host network namespace | The process shares the host network namespace: it can reach services on the host's loopback and bind any host port of 1024 or above. What still contains it: bind addresses only from validated config; a wildcard `admin.bind` is refused by the config rule of section 3 and by the posture test (13), so the admin endpoint sits on a loopback or a named management address, and a named management address is exposure the operator owns; the host recipe is applied by the operator, never by the proxy; only a rootful Podman quadlet and a rootful Docker Compose set are shipped (H29) |
| Transparent mode: uid 0 (Compose set, H29) | The Compose set runs the process as uid 0 inside the container with `NET_RAW` as its only capability; the quadlet set runs it as 65532. What uid 0 adds: it owns root-owned files, so the owner permission bits apply to them: a root-owned file that is mounted in and whose owner bits allow reading is readable, and on a writable mount a root-owned file whose owner bits allow writing is writable. Under a rootful engine uid 0 inside is the host's uid 0 unless the operator configures user-namespace remapping, which the example does not `[LAB]` (U22). That uid 0 without capabilities does not bypass the permission bits of files owned by others and cannot change file ownership is `[LAB]` (U22). What still contains it: every other capability dropped, no new privileges, read-only root filesystem, no writable mount in the example (the config is a read-only bind mount and the secrets are file secrets), engine-default seccomp, and the standard sets forbidding uid 0 |
| Supply chain | Toolchain pin, `GOTOOLCHAIN=local` in the image build, exact dependency versions, base images by digest, Actions by commit SHA (from the init-devops templates), `govulncheck` and image scan in `scan`, licence texts in the image |
| Container posture | Section 13, every artifact set; each line pinned by a test |
| Secrets at rest | Stated per runtime in section 13 and `docs/security.md` |
| Core dumps | The examples set the core limit to 0: process memory holds the SEMP password |

Direct dependencies (exact pins, reason stated in `go.mod` comments):
`gopkg.in/yaml.v3` v3.0.1 (strict config decode);
`github.com/prometheus/client_golang` v1.25.0 (exposition, D7 and H27);
`golang.org/x/sys` at the exact version the human records when WO-04 adds
it (the socket option constants of 6.7, F-G16). Everything
else is the standard library.

## 11. Module boundaries and style

Allowed imports (a test parses every package's imports with `go/parser` and
fails on anything else):

| Package | May import (internal) |
| --- | --- |
| `model`, `validate`, `secret` | nothing |
| `config` | `model`, `validate`, `secret` |
| `probe` | `model`, `secret`; its test files also `fakebroker` (E57) |
| `state`, `proxy`, `admin`, `metrics`, `sysinfo` | `model` |
| `fakebroker` | `model` |
| `testkit` | `model`; imported by test files only |
| `app` | all of the above except `fakebroker` and `testkit` |
| `archtest`, `integration`, `tools/*`, `deploy` (tests) | anything; nothing imports them |
| `cmd/solace-proxy` | `app`, `config`, `model` |

Version and commit are the link-time variables `main.version` and
`main.commit` (the symbol the dev-script contract stamps). `main` passes
them down as a `model.BuildInfo` value; no package reads them directly.

Seams in `model`, so that no package needs another's types:

- Settings as plain structs: `NodeSpec`, `ProbeSpec`, `ResolutionSpec`,
  `ListenerSpec`, `RouteSpec`, `SNIPolicy`, `KeepaliveSpec`, `LimitsSpec`.
  `app` maps `config` to them.
- `RoundResult` with the P1 and P2a outcomes (probe to state, 4.10);
  `Snapshot` and route lookup (state to proxy and admin).
- `Recorder`: typed counter, gauge and histogram ids as constants with fixed
  label sets (metrics are bounded by construction); `metrics` implements
  it; tests inject a recording fake.
- `Heartbeat`, `ListenerStatusSource`, `Clock`, `Dialer`, DNS resolver.
- Source interfaces that `app` implements or wires (E53): `SnapshotSource`
  (the current snapshot, for `proxy`, `admin` and the probe watchdog),
  `HeartbeatSource` (the heartbeats to watch, which change at a reload),
  `ReadinessSource` (listeners bound, warming up, draining) and
  `StatusSource` (the `/status` header: build, instance, mode, group,
  readiness, config hash, last reload result and time).
- `RouteIDs(listeners)` is the one definition of the route-table order
  (listeners in config order; a listener's routes in order, then its SNI
  default), which `app` hands to `state` and `proxy` alike; the route lookup
  of a snapshot takes the index, the route id and what the route selects
  (E52).
- `Dialer` takes a dial spec: address, timeout, keepalive and, on a
  transparent listener, the local IP and a control hook (a function
  value), so the transparent dial of 6.7 needs no new seam and tests
  inject a recording hook. The Linux hook lives in `internal/proxy`; the
  capability probe of the self-check is a function of `internal/sysinfo`
  that `app` injects. `ListenerSpec` carries the allow-list prefixes and
  the source mode.
- `PeerAddr`: a peer-address hook on the connection handler options
  (default: the connection's remote address), so in-process tests, whose
  clients all connect from loopback, can present documentation-range and
  IPv4-mapped peers (WO-08b).
- The enumerations of reject reasons (6.2, 6.7, 9), dial error reasons
  (6.4, 6.7), metric ids and listener status fields (the source mode
  included) live in `model` (WO-03).
- `LogLimiter` (`Allow(key) bool`) with one clock-driven implementation,
  for every rate-limited log line; the logging setup only configures it.

Factories: each package exports `New...(deps) ...` returning a small
interface or a struct of functions. No package-level mutable variables, no
`init` wiring. Errors are wrapped with `%w` and state what failed, the
offending value (secrets masked) and the next action. Files that need an OS
are `_linux.go` plus a stub with the opposite build tag, each with its own
test.

## 12. Portability

CI runs the gate on Linux and on Windows, so the module must build and its
tests must pass on both. The product itself ships only as a Linux image.

| Topic | Linux | Windows |
| --- | --- | --- |
| Copy path | splice | 32 KiB buffer per direction (tests only) |
| `TCP_USER_TIMEOUT`, fd, pipe and `/proc` self-checks | `_linux.go` | stub that reports "not supported" |
| Transparent dial and its capability self-check (6.7) | `_linux.go` | stub: `run` refuses a transparent listener; `check-config` parses it |
| SIGHUP | delivered | never delivered; tests call the reload function |
| Signals for shutdown | SIGTERM, SIGINT | SIGINT only; tests call the stop function |
| Abortive close | `SetLinger(0)` | same call |
| Errno classification (reset, port exhaustion) | `syscall` values | Winsock values through a helper |
| Line endings | `.gitattributes`: `* text=auto eol=lf` | goldens compare byte for byte |

## 13. Image and deploy examples

Image: builder `golang:1.27.5-alpine` pinned by digest (the human records
the digest; `../msg-utility/docker/Dockerfile` shows the pattern),
`ENV GOTOOLCHAIN=local`, cross-compiled with `--platform=$BUILDPLATFORM`,
`CGO_ENABLED=0`, `-trimpath`, `-ldflags "-s -w -X main.version=$VERSION -X
main.commit=$COMMIT"`; final stage `FROM scratch` with the CA bundle, the
binary and `/licenses` (the project licence, the solace-proxy Non-Production License 1.0
(`LicenseRef-solace-proxy-NonProduction-1.0`, H36, `licence.md`), and the
licence and notice files of every linked module, and the notice of the CA
bundle, which is under the MPL 2.0); `USER 65532:65532`; `ENTRYPOINT
["/solace-proxy"]`, `CMD ["run", "--config",
"/etc/solace-proxy/config.yaml"]`. `ARG VERSION` and `ARG COMMIT` are
declared (the tag workflow and the dev scripts pass them). No shell, no
package manager, no writable path is needed. The same Dockerfile has one
more stage, `fakebroker`, used only by the dev stack (`--target
fakebroker`). It sits before the runtime stage: the runtime stage is last,
so a build without `--target` always yields the product image; a test
asserts that order.

Examples under `deploy/` are static files (H8). The posture test covers a
named artifact set: `deploy/compose/compose.yaml`, `deploy/quadlet/*.container`
and `*.network`, `deploy/kubernetes/*.yaml`, and the transparent sets
`deploy/quadlet-transparent/` and `deploy/compose-transparent/` with their
host set-up files (below). It does not scan `*_test.go` or `README.md`.
Compose and Kubernetes files are parsed as YAML and quadlet files with a small INI reader; required items
are asserted as exact values on parsed keys (a comment cannot satisfy
them); forbidden items are matched on parsed keys and, after comments are
stripped, on the raw text.

The posture test also loads the `config.yaml` of every set and checks the
instance-agnostic rule of section 3: the standard examples bind the
wildcard address for listeners and admin, the transparent examples bind
admin to loopback, and no value is host-specific (H25). Every example
config, `mode: ha` included, carries the `probes.semp` block with both
credential files (3, H30), and its secrets list holds both files.

Network reach, every set: the proxy connects to the SEMP port of every
broker node (`probes.semp.port`, at `probe_host` when it is set, else at
`host`; 1943 with `https`, 8080 with `http`, F-H7), to the client service
ports its listeners name (`backend_port` and the overrides), and to the
name servers for name resolution; nothing else. No broker health-check
port is used (H31, H32). `docs/deployment.md` lists these as
prerequisites, with the read-only SEMP account of 4.1 (U4).

Required in every standard example (each transparent set has its own table
below):

| Item | Compose | Quadlet | Kubernetes |
| --- | --- | --- | --- |
| Not privileged | `privileged: false` | (no such key; see forbidden list) | `privileged: false` |
| Capabilities | `cap_drop: [ALL]` | `DropCapability=all` | `capabilities.drop: [ALL]`, no `add` |
| No new privileges | `security_opt: [no-new-privileges=true]` | `NoNewPrivileges=true` in `[Container]` | `allowPrivilegeEscalation: false` |
| Identity | `user: "65532:65532"` | `User=65532`, `Group=65532` | `runAsNonRoot: true`, `runAsUser`, `runAsGroup`, `fsGroup` 65532 |
| Root filesystem | `read_only: true` | `ReadOnly=true`, `ReadOnlyTmpfs=false` | `readOnlyRootFilesystem: true` |
| Seccomp | engine default (known gap below) | engine default (known gap below) | `seccompProfile.type: RuntimeDefault` |
| Network | a named bridge network | a `.network` unit (bridge) | `hostNetwork: false`; no `hostPort` |
| Secrets | `secrets:` from files, absolute `target` under `/run/secrets` | `Secret=...,type=mount,target=/run/secrets/...,uid=65532,gid=65532,mode=0400` | Secret volume, `defaultMode: 0400`, absolute `mountPath` |
| Config | read-only bind mount | read-only `Volume=` | ConfigMap volume, built by the kustomize generator from the plain file `config.yaml` with `disableNameSuffixHash: true` (a changed config is reloaded in place, not rolled); directory mount, not `subPath` |
| fd limit | `ulimits: nofile` | `Ulimit=nofile=` | node runtime (documented; no pod field, F-L4) |
| Core dumps | `ulimits: core: 0` | `Ulimit=core=0:0` | documented as a node setting |
| Memory | `mem_limit`, `GOMEMLIMIT` | `MemoryMax=` in `[Service]`, `GOMEMLIMIT` | requests and limits, `GOMEMLIMIT` |
| Health | `healthcheck` with the `healthcheck` subcommand | `HealthCmd=` | `readinessProbe`, `livenessProbe`, `startupProbe` on the admin port |
| Stop | `stop_grace_period` | `StopTimeout=`, `TimeoutStopSec=` above it | `terminationGracePeriodSeconds` |
| Restart | `restart: unless-stopped` | `Restart=always` | Deployment |
| Reload | documented `kill -s HUP` | `ExecReload=` with `podman kill --signal HUP` | `reload.watch_interval: 10s` |
| Image | one rule for all three: `ghcr.io/hafio/solace-proxy:<tag>@sha256:<digest>`; Compose takes it from a required variable, the other two carry the placeholder `REPLACE_TAG@sha256:REPLACE_DIGEST`; `:latest` and a missing digest fail the test |
| Ports | only the listener ports of the example config; the admin port is never published | same | Service `type: ClusterIP` with the listener ports only |
| Other | `TZ=UTC` | `TZ=UTC`; `[Install] WantedBy=` | `automountServiceAccountToken: false`, PodDisruptionBudget, required anti-affinity across nodes, NetworkPolicy (admin port only from the monitoring namespace) |
| Floors | a comment at the top of each file states the version floor; the test asserts it is present |

Forbidden, per runtime (matched as described above):

- Compose: `privileged: true`, `cap_add`, `devices`, `sysctls`,
  `network_mode: host`, `pid: host`, `ipc: host`, `read_only: false`,
  `no-new-privileges=false`, `seccomp=unconfined`, `apparmor=unconfined`,
  `user` of `root` or uid 0, `:latest`.
- Quadlet: `AddCapability=`, `AddDevice=`, `Sysctl=`,
  `SecurityLabelDisable=`, `SeccompProfile=`, `Unmask=`, `Network=host`,
  `Pid=host`, `Ipc=host`, `PodmanArgs=`, `ReadOnly=false`,
  `ReadOnlyTmpfs=true`,
  `NoNewPrivileges=false`, `User=0`, `:latest`.
- Kubernetes: `privileged: true`, `capabilities.add` non-empty,
  `allowPrivilegeEscalation: true`, `runAsNonRoot: false`, `runAsUser: 0`,
  `readOnlyRootFilesystem: false`, `hostNetwork: true`, `hostPID`,
  `hostIPC`, `hostUsers`, `hostPort`, `sysctls`, `seccompProfile.type:
  Unconfined`, `:latest`.

Known gap, stated in the deployment doc: Compose and quadlet inherit the
engine's default seccomp profile (naming a profile needs a host file); the
test forbids switching it off.

Where secrets rest: Compose reads the host files directly (Compose ignores
`uid`, `gid` and `mode` for file secrets, so the host files must be owned
by 65532 with mode 0400, F-L11; in the transparent Compose set by uid 0,
because the process is uid 0, U22); quadlet uses the Podman secret store of
the runtime user (file driver), and Podman copies each secret into the
container's storage directory while the container exists; neither is
encrypted on disk; Kubernetes keeps
them in etcd (enable encryption at rest) and in a tmpfs on the node.
Secrets never use `environment:`.

`deploy/dev/` (the `up` and `down` stack: four fake brokers from the
`fakebroker` stage and the proxy, both built locally) is a development aid,
not a shipped example. It meets the same rows except fd limit and image
reference; its secrets are files at the same targets, but with made-up
values, so their owner and mode do not matter; the health row holds for the
proxy only, since the fake broker's image has neither a shell nor a health
command. It publishes the admin port on `127.0.0.1` only; the test checks it
with that reduced set. The fake brokers get their activity and their VPNs
from the `-node` options `activity=` and `vpn=`; the state is fixed while
the stack runs, because the control endpoint listens on the loopback of its
own container.

Version floors: Podman 5.0 or later (F-L10); Docker Compose v2 with the long
`secrets` syntax; Kubernetes 1.25 or later. Rootless Podman is supported
for host ports of 1024 and above and is a smaller-scale tier until measured
(F-L8, F-L9); that holds for the standard mode only, transparent mode needs
rootful Podman or rootful Docker (below).

The seven posture audit greps of the house container checklist must pass on
`deploy/`; they are part of the WO-17b human-run list. In
`deploy/quadlet-transparent/` exactly two hits are expected and accepted,
grep 4 (`AddCapability=NET_RAW`) and grep 5 (`Network=host`);
In `deploy/compose-transparent/` the same two hits are expected, grep 4
(`cap_add`) and grep 5 (`network_mode: host`), and grep 7, which lists
every `user:` line, shows `user: "0:0"`, the third exception.
`docs/deployment.md` names all of them and WO-23 runs the greps again.

Transparent quadlet set (`deploy/quadlet-transparent/`, H15, H29): a
rootful Podman quadlet, next to the unchanged standard examples and the
Compose set below. Exactly two
posture lines differ from the standard quadlet: one capability is added
(`NET_RAW`, nothing else) and host networking is used (asked for by H15).
Everything else stays: not privileged, no new privileges, non-root user,
read-only root filesystem, secrets as files, image pinned by tag and
digest. Podman puts an explicitly added capability into the ambient set of
a non-root user (F-L23), so the process keeps user 65532 and holds
`NET_RAW`; that ambient capabilities survive no-new-privileges is expected
but unverified `[LAB]` (U17, F-L22). A failed U17 stops the quadlet set
(WO-23), and the question returns to the human; the Compose set is not
affected.

| Item | Quadlet, transparent set |
| --- | --- |
| Capabilities | `DropCapability=all`; `AddCapability=` present exactly once, with the value `NET_RAW` (posture exception 1) |
| Network | `Network=host` (posture exception 2); no `.network` unit |
| Ports | no `PublishPort=`: the listeners bind host ports directly, 1024 and above; a low client port (443) needs a host nft redirect to the listener port, an operator-owned host rule described in `docs/deployment.md` and not part of the pinned set |
| Admin | a wildcard `admin.bind` is refused by the config rule of section 3; the example config binds a loopback address, and the test asserts it is not a wildcard address |
| Identity, privileges, root filesystem | `User=65532`, `Group=65532`, `NoNewPrivileges=true` in `[Container]`, `ReadOnly=true`, as exact values (keys: F-L25) |
| Every other row | as the quadlet column of the standard table (secrets, config, fd limit, core dumps, memory, health, stop, restart, reload, image, other) |
| Floors | the floor comment states Linux 4.18 or later (F-L19) and the Podman version proven in the U17 drill (provisional in WO-23, confirmed in LAB-03), not below 5.0, which the shared `StopTimeout=` and repeatable `Ulimit=` keys need (F-L10) |
| Ordering | the `.container` unit has `Requires=` and `After=` on `solace-proxy-tproxy.service` |
| Host set-up files | `solace-proxy-tproxy.nft` (the table of 6.7) and `solace-proxy-tproxy.service`, one systemd oneshot unit that loads the nft file (`ExecStart=/usr/sbin/nft -f <path>`) and adds the policy rule and the local route for IPv4 and IPv6, and in `ExecStop` deletes the table, the rules and the routes; both pinned by byte-exact goldens |

Forbidden in the transparent set: everything the standard quadlet list
forbids except `AddCapability=` and `Network=host`; an `AddCapability=`
value other than `NET_RAW`; a second `AddCapability=` line; any
`PublishPort=`. The standard sets keep forbidding host networking and every
added capability; a test plants each token in a copy of a standard file
and expects a failure.

Transparent Compose set (`deploy/compose-transparent/`, H29): a rootful
Docker Compose set, next to the quadlet set above, which stays unchanged.
Rootful Docker only; rootless Docker cannot work, by the same
user-namespace rule that stops rootless Podman (F-L24). Exactly three
posture lines differ from the standard Compose example, each a named
exception: one capability is added (`NET_RAW`, nothing else), host
networking is used (asked for by H15), and the user is 0. User 0 is needed
because Docker does not make an added capability effective for a non-root
process (no ambient capabilities, F-L23) and no-new-privileges disables
file capabilities (F-L22); the process therefore runs as root inside the
container with every capability dropped except `NET_RAW`. Everything else
stays: not privileged, no new privileges, read-only root filesystem,
secrets as files, image pinned by tag and digest. That the process then
holds `NET_RAW` as its only effective capability, that the transparent
dial works with the same host recipe, and that Docker's own packet-filter
rules do not interfere with the mark rule is `[LAB]` (U22). A failed U22
stops only this set, as a failed U17 stops only the quadlet set. The
threat statements for both sets are in section 10.

| Item | Compose, transparent set |
| --- | --- |
| Identity | `user: "0:0"` as an exact value (posture exception 3) |
| Capabilities | `cap_drop: [ALL]`; `cap_add` present exactly once, with the list `[NET_RAW]` (posture exception 1) |
| Network | `network_mode: host` (posture exception 2); no named network |
| Ports | no `ports:`: the listeners bind host ports directly, 1024 and above; a low client port (443) needs a host nft redirect, as in the quadlet set |
| Privileges, root filesystem | `privileged: false`, `security_opt: [no-new-privileges:true]` (the test reads `:` and `=` as one option), `read_only: true`, as exact values |
| Secrets | as the standard Compose column (`secrets:` from files, absolute `target` under `/run/secrets`); the host files must be readable by the container user (F-L11), here uid 0: owned by uid 0, mode 0400; a file owned by 65532 with mode 0400 may be unreadable for uid 0 with every capability dropped `[LAB]` (U22) |
| Admin | a wildcard `admin.bind` is refused by the config rule of section 3; the example config binds a loopback address, and the test asserts it is not a wildcard address |
| Every other row | as the Compose column of the standard table (config, fd limit, core dumps, memory, health, stop, restart, reload, image, other) |
| Floors | the floor comment states Linux 4.18 or later (F-L19), Docker Compose v2 with the long `secrets` syntax, and the Docker Engine version proven in the U22 drill (provisional in WO-23, confirmed in LAB-03) |
| Ordering | Compose cannot order the container after a systemd unit: the `README.md` of the set and `docs/deployment.md` tell the operator to enable and start `solace-proxy-tproxy.service` before the container |
| Host set-up files | `solace-proxy-tproxy.nft` and `solace-proxy-tproxy.service`, the same two files as in the quadlet set (copies, held byte-identical to the same goldens) |

Forbidden in the Compose transparent set: everything the standard Compose
list forbids except `cap_add`, `network_mode: host` and a `user` of uid 0;
the only accepted `user` value is the exact string `"0:0"` (`root`, `0` and
every other spelling fail, so that the value stays one pinned string); a
`cap_add` value other than `NET_RAW`; a second `cap_add`; any `ports:`;
`privileged: true`. The standard sets keep forbidding all three exceptions;
a test plants each of the three tokens in a copy of a standard file and
expects a failure.

Not shipped for transparent mode: rootless Podman cannot work, because the
capabilities of a rootless container do not apply to the host network
namespace (F-L24); the quadlet unit is a system unit. Rootless Docker
cannot work either, by the same user-namespace rule. Kubernetes has no
ambient capabilities (F-L23), and the Pod Security Standards baseline and
restricted forbid `hostNetwork` and adding `NET_RAW` (F-L26); it is
documented as not supported for transparent mode (H29).

## 14. Capacity

All memory figures and the default-instance sizes below are provisional
until LAB-02 replaces them (the transparent instance: LAB-03); the examples
carry a comment that says so.

Per proxied connection:

| Resource | Cost | 20,000 | 50,000 |
| --- | --- | --- | --- |
| File descriptors (splice both ways) | 6 | 120,000 | 300,000 |
| Goroutines | 2 | 40,000 | 100,000 |
| Go memory (stacks, table), estimate | 8 to 20 KiB | 160 to 400 MiB | 0.4 to 1.0 GiB |
| Go memory if splice falls back to buffers | 64 KiB more | 1.25 GiB more | 3 GiB more |
| Kernel sockets and pipes, idle, estimate | 7 to 10 KiB | 140 to 200 MiB | 350 to 500 MiB |
| Kernel socket buffers under throughput | grows per busy socket | measured in L7 | measured in L7 |
| Source ports toward one broker `ip:port` (standard mode; transparent mode: per client address) | 1 live, plus 60 s in TIME_WAIT after each close the client started | see below | over the range |
| Conntrack entries on a NAT host | about 2 | 40,000 | 100,000 |

Source ports (standard mode): when a client closes cleanly the proxy sends
the first FIN upstream and keeps that port in TIME_WAIT for 60 s. Budget:
`live + 60 s * clean-close rate` must stay under the range (28,232 by
default, F-L1). A cap of 20,000 leaves room for about 135 clean closes per
second, or one burst of 8,000. A larger clean-close burst followed by
reconnects to the same node gives `port-exhausted` dial errors until
entries expire; clients retry. Named opt-ins that the shipped examples
never contain (D1 chose scale-out, H25): `net.ipv4.ip_local_port_range`
(wider range) and `net.ipv4.tcp_tw_reuse=1` (the kernel default 2 reuses
TIME_WAIT ports for loopback only).

Source ports (transparent mode, 6.7): each upstream connection uses its
client's IP, so the budget above applies per client address toward one
broker `ip:port`, not per instance (F-L18), and the range no longer binds
the instance. Clients behind one NAT address still share one range per
broker `ip:port`. In a mixed config the budget above applies to the
connections that can reach standard listeners: the sum of their
`max_connections`, or the global cap when any of them has no cap of its
own (the port-range warning of section 8). The per-instance cap can
therefore be raised; file descriptors and memory become the limits.
50,000 connections need a hard nofile above `6 * 50,000 + 1,024`
(301,024). The transparent examples
(quadlet and Compose) carry cap 50,000, hard nofile 524,288, and the
memory limit and `GOMEMLIMIT` of the default instance scaled by the ratio
of the caps (2.5); provisional until L9.

Default instance (standard mode, D1 and H25): cap 20,000; hard nofile
262,144; memory limit 1.5 GiB with `GOMEMLIMIT=900MiB`; 2 CPUs. It is
sized for working splice. Where the pipe probe warns of the buffer
fallback, lower the cap to about 8,000 or raise the memory limit to 3 GiB
with `GOMEMLIMIT` to match.

Sizing rule for several instances (standard mode): with N instances and
peak P, one instance down must still fit: `P / (N - 1) <= cap`. For
50,000 at cap 20,000 that is N = 4 (12,500 each; 16,667 each with one
down). Each instance needs its own source address toward the brokers:
separate hosts or nodes (required anti-affinity), or routed pod
addresses; several instances behind one host's masquerade address share
one port range (F-L3). The PodDisruptionBudget allows one instance down.

Replicas (standard mode, H25). N replicas are N copies of one container
and one config file: every replica reads the same file unchanged, on every
host (the config is instance-agnostic, 3), so the Kubernetes example (a
Deployment with several replicas, one ConfigMap) and the quadlet and
Compose examples on several hosts run one config. Replicas are stateless
and all active: no shared state, no leader, no coordination. Each polls
the brokers itself and decides alone. That implies:

- Two replicas can disagree for a short time during a failover. Their probe
  rounds are not synchronised, so each confirms the new node 3 to 6 s after
  it takes over when SEMP answers fast (TM1; load gate L3), and the two
  differ by at most one probe interval, 3 s at the defaults (SC54; derived
  from R10 and TM1, not measured). A replica whose SEMP is unreadable keeps
  its `Held` target until 18 to 21 s after the fault (`hold`, 15 s, after
  the 6 s of the fall window; TM3) and then refuses on its own (SC55), so it
  disagrees longer. A client in that window is sent to the old node, which
  rejects it as a standby or does not answer (SC4, SC6), or to the new node;
  it retries (F-T8), and the retry can land on the other replica. No
  connection is split, and established connections are untouched (H6).
  During a conflict each replica holds from its own declaration, so the
  refusals start up to one interval apart; a replica that starts during
  the conflict has nothing to hold and refuses at once while the others
  hold, for up to `hold` (R30, SC54, SC65).
- How clients are spread over the replicas is outside the proxy: a VIP, a
  DNS name with several addresses, an external load balancer or a
  Kubernetes Service. The proxy does not balance, does not know its peers
  and cannot move a client to another replica; readiness does not depend
  on the brokers (E11), so a broker failover does not empty that front.
- Several hosts: replicas on different hosts have their own source address
  toward the brokers by nature, and so their own port budget. Replicas on
  one host behind the container bridge share the host's masquerade address
  and therefore one port budget (F-L3, derived, not measured): on one host
  their caps add up against the one range, and they count as one instance
  for the sizing rule above. The Kubernetes example requires
  anti-affinity across nodes for that reason.
- Not in transparent mode: its instances do not share one config or one client network (A10, H37).

Transparent mode has no such rule (A10, H37). In active-passive one active
instance carries the whole peak of its client networks, and a standby takes
over the gateway address. In multi-active each instance carries the peak of
its own client networks; capacities do not pool, because a client network
is served by one instance only. There is no room for one instance down in
either form: in active-passive a takeover drops every connection through
the instance and the clients reconnect through the standby; in multi-active
the client networks of a failed instance are down until the operator
changes routes and client direction.

Host prerequisites the proxy cannot set (documented, checked where it can
be read): conntrack table size on NAT hosts; the fd limit the runtime
grants; for rootless Podman the user's hard nofile and the pasta flow
ceiling; in transparent mode the host recipe and the brokers' return
route (6.7).

Pipes: past the per-user soft limit new splice pipes are two pages, which
costs system calls, not correctness (F-G3). The copy path sits behind one
function so WO-19 can swap it if LAB-02 shows a need.

Load gates (LAB-02, human-run, results recorded in `docs/capacity.md`). The
load generator, the proxies and the fake brokers run on separate addresses
or hosts; every run records peak fds, goroutines and memory.

| Gate | Scenario | Pass |
| --- | --- | --- |
| L1 | One default instance, 20,000 connections for 30 minutes, one 256-byte message per connection every 10 s | No unexpected close; no `EMFILE`, no dial error; memory under the limit; fds at most `6 * connections + 1024` |
| L2a | Reconnect storm, abortive: all 20,000 are reset and reconnect within 60 s | All reconnected within 120 s; no crash; peak fds under the limit |
| L2b | Reconnect storm, clean close: all 20,000 close with FIN and reconnect | All reconnected within 180 s; `port-exhausted` errors are expected and counted; no crash |
| L3 | Failover under load: the fake broker moves activity | New connections reach the new node within `rise * interval` of the move (6 s at defaults, TM1) plus the round's publication lag (TM8); established connections untouched |
| L4 | Reload under load: change a route and add a listener | No established connection closes |
| L5 | Standard mode: 50,000 across four instances on four source addresses, all started from one config file (H25); then one instance stopped | As L1; the config hash in `/status` is equal on all four; after the stop the other three take the load without reaching the cap |
| L6 | Soak: 20,000 with 1 percent churn per minute for 24 h | No growth trend in fds or memory |
| L7 | Throughput: 2,000 connections at a sustained high message rate, and a consumer that stops reading on some | Memory under the limit; a stalled consumer is cut at `user_timeout` (10 s at the default), not earlier; nothing else closes; an idle peer that vanishes is found within 30 s, the time recorded (U21) |
| L8 | Blackholed node: one VPN's target drops packets while another VPN's clients connect | The healthy VPN connects without resets |
| L9 | Transparent mode (run in LAB-03): one instance of the transparent quadlet example with the host recipe; 50,000 connections from at least four client source addresses (loadgen `-source-addr`) on a load-generator host other than the proxy host (a local client would be reset with `source-not-routable`), on networks the fake brokers route back through the proxy host, for 30 minutes; then the standby takes over the gateway address (the active-passive form; the multi-active drill is separate, LAB-03) | Before the takeover as L1, with no `port-exhausted`, `transparent-denied` or `no-address-family`, and every upstream local address carries its client's IP; after the takeover all clients are reconnected through the standby within 120 s; no crash; the Compose set repeats the run up to the takeover (LAB-03) |

## 15. Testing

- Unit tests with every work order, for the lines it touches. Security and
  error boundaries always: bad input rejected and the downstream call not
  made; every refusal reason; every fallback.
- Resolver: tests named by rule: every row and branch of R8, R10, R11, R13
  to R15 and R19 to R30 (`scenarios.md` section 3); the figures TM1 to TM12
  (TM4 removed) on a fake clock; and one scripted test per scenario SC1 to
  SC71 that the proxy decides (SC25 and SC26 are removed; a scenario that
  only the broker or the network decides, such as SC8 or SC58, asserts that
  nothing changes), plus a seeded randomized test of the invariants:
  - one target per route;
  - the default slot dials only a node that P1 resolves as its site's
    active node and whose own reading of the VPN, current or kept, is `Up`
    (R19);
  - an `*/active` slot targets a node with verdict `ACTIVE`, or a `Held`
    node with verdict `UNKNOWN` and an unexpired deadline;
  - a `*/standby` slot targets a node with verdict `NOT_ACTIVE` whose site
    has a `Resolved` or `Held` node (R15);
  - the four role slots of one replicated VPN never share a node;
  - a `dr-conflict` refuses every slot of that VPN, the standby slots
    included (R23 rows 2 and 3); an `Unresolved(ha-conflict)` refuses
    every slot of that site; a conflict hold is not a refusal: its slots
    follow the held target or picture until the deadline (R30); an
    excluded node is never a target;
  - no node has two `pending` rounds in a row (R3), except across a
    ticker restart on reload (E38);
  - while a conflict episode is open and past its deadline, no slot
    dials either node of the site (HA) or either site (DR) unless the
    conflict has ended: on an answer (R30 point 3), or when a node's
    claim or a site's kept reading ended (R30 points 4 and 5);
  - a conflict hold implies that its pair, the site or the VPN, was
    seen settled in the present run of dial results, and a conflict
    round whose pair was not seen settled before it is never a dial
    (R30 points 2 and 3, E64);
  - past `valid_until`, a hold deadline of either kind or the end of a
    kept reading the route refuses (R24, R28).
- Probes: golden tests against the fake broker, and against the lab
  fixtures when present (the bodies of F-M1, F-M4 and F-M7 to F-M9 are
  the reference); every failure class of R5 and what it logs; paging
  (cookie followed; every element, attribute and size outside the
  allow-list of E21 refused as `parse`; de-duplication, E27; a reply that
  stops early; the page cap); the reply shapes of E34; broker text cut and
  cleaned (4.1 step 6); a compressed body and an oversized header refused
  (E40); the round close and `pending` on a fake clock (R2, R3); the auth
  backoff schedule (3, 6, 12, 24, 48, 60 s), both request kinds backed off
  after a rejection on either, and its end on a changed file and on reload
  (R6); no request carries a configured VPN name.
- State store: the round order of E35; a late result for a round the
  watchdog marked is dropped (E37); warm-up counts watchdog rounds (E32);
  the initial `starting` snapshot without `valid_until` (4.9); reload
  re-evaluation, a VPN added by reload and changed timing keys (7, E38),
  with a kept reading's end lowered by a changed `fall`, `interval` or
  `hold` when the new formula is earlier and never raised, also over two
  reloads (`hold` 15s -> 60s -> 30s keeps the first end; SC70).
- Conflict hold (R30): one scripted test per scenario changed or added by
  H34 and its review (SC3, SC12, SC21, SC27, SC34, SC35, SC36, SC39, SC47,
  SC51, SC53, SC54, SC55, SC56, SC57, SC59, SC63 to SC70), and one test each
  for: the kept claim in its three sequences (both nodes unread, the claimer
  unread, the held node unread; E45); `N` then a failure, which does not
  bring the conflict back; no conflict from a kept claim after a round
  without the conflict, a normal failover in the tail of an episode (SC64);
  the fresh-answer rule (R13 rule 1, H38, E48): a dead-host crash with a
  takeover inside one interval, whose `pending` round is no fresh answer,
  so no conflict is declared and the new node is resolved (R30 point 5);
  from SC64 the takeover at 10 in the tail of an episode (inconclusive at
  12: `Resolved(a2)`, the node with the fresh `A`, H40; a1 `UNKNOWN` at 15
  without a hold; the episode closes at 21) and the quick failback
  X -> Y -> X (at defaults no round is inconclusive: `Resolved(a2)` at 6
  and 9, `Resolved(a1)` at 12; with `fall: 3` the round at 9 is
  inconclusive and gives `Resolved(a1)` at once; no
  episode); an inconclusive round resolving the node with the fresh `A`
  at once (H40, E62) and, when neither node gave one (both `pending`: on
  a constructed state, or across a ticker restart, below), keeping the
  result published last with
  its deadline (a `Held` keeping
  its `until`, judged at the round's tick by E35),
  and counting as a round without the conflict but never closing an
  episode (last conflict round 6; a2 `N` at 9, 12 and 15, `A` at 18 and
  confirmed at 21 while a1, in its first slow round, is `pending` at 21:
  `Resolved(a2)`, no close at 21; at 24 both answer `A`, a return inside
  the episode past
  its deadline, refused at once); a `pending` round inside a run, still a
  conflict round; a real conflict with one node in its first slow round
  declared one round later, with the fresh answerer held (SC12:
  inconclusive at 6 with `Resolved(a2)`, declared at 9 with `Held(a2,
  until 24)`), and with the two nodes out of step in the round after the
  inconclusive one (SC12: a2 `pending` at 9 while a1 answers `A`: declared
  at 9 with `Held(a2, until 24)`, no flip back to a1); the cost of H38
  (`scenarios.md`
  5.2, SC68): a1's SEMP cut after its `A` at 3 (inconclusive at 6 with
  `Resolved(a2)`; timeout at 9: a1 `UNKNOWN` without a hold,
  `Resolved(a2)` by rule 2 with no ERROR), the same with a1's SEMP back
  for the round at 9 (declared at 9, `Held(a2, until 24)`) and back at 12
  (a1 confirmed again at 15: declared at 15, `Held(a2, until 30)`), and
  the mirror (a1 in its first slow round `pending` at 6, a2 confirmed at
  6: `Resolved(a2)`; a2 failing at once from 9 while a1 answers `A`:
  `Resolved(a1)` by rule 2, never declared while a2 fails; a2's request
  of 9 hanging instead: declared at 9 by the out-of-step test, `Held(a2,
  until 24)`, refused from 24 until a2's claim ends at 27, then
  `Resolved(a1)`); a return whose running answer ends in a
  failure is the takeover at 10 above (the same samples whether a1 died or
  is alive behind a cut path); the known case of `scenarios.md` 5.2
  (`Resolved(a2)` by rule 2 alternating with inconclusive rounds that
  resolve a1, never declared);
  two `pending` rounds in a row across a ticker restart on reload (E38,
  with `semp.timeout: 5s` and `fall: 3` set:
  a1 `A` at 6, its request of 9 running until its timeout at 14, a2
  confirmed at 9; inconclusive at 9 with `Resolved(a2)`; a reload that
  restarts the ticker
  commits at 11.5 with `interval` kept at 3 s; a1 still `pending` at 11.5
  and a2 `pending` in its first slow round: inconclusive again with no
  fresh `A`, `Resolved(a2)` stands; the failure counted at 14.5
  -> `Resolved(a2)` by rule 2); positive confirmation (H40, E62): SC71 as
  scripted (inconclusive at 6 with `Resolved(a2)`; a1 `UNKNOWN` at 9
  without a hold while the suspect a2, the previous target, is still
  dialled; `Unresolved(signal-lost)` from 12); R13 rule 3 passing over a
  lone suspect that is not the previous target, and a suspect not ending
  the hold of a silent target (the conflict of SC12 declared at 6 with
  `Held(a1, until 21)`; a1 `pending` at 9 and `UNKNOWN` at 12 while a2
  reads `N` at 12: the run ends, a2 is passed over and rule 5 gives
  `Held(a1, until 27)` by R14; a2 `NOT_ACTIVE` at 15: still `Held(a1,
  until 27)`); a return inside an episode only on fresh answers
  from both nodes; the inconclusive mark kept across a reload's
  re-evaluation; a reload that changes `fall`,
  `interval` or `hold` lowering a node's claim end when the new formula is
  earlier and never raising it, also over two reloads (`hold` 15s -> 60s
  -> 30s keeps the first end; E45); the close
  after `hold` and `fall` rounds without the conflict and its residual, a
  new hold after a gap of `hold`; the return rule, by the standard test
  only (fresh answers), holding the side of the result published last
  before it; an HA and a DR conflict at once (R30 point 9), with a reading
  of a node of the conflict that is not the resolved node kept for R21 rule
  1 for up to 21 s after its last current round and ending then (R29, R21
  rule 1), and the default slot resetting with `ha-conflict` while the held
  active site counts `Up` only through the other node of its HA conflict
  (R23); the reload cases of SC70 (point 6, E44): the re-evaluation is not
  a round (it neither continues nor breaks a run nor counts toward closing
  an episode), an unrelated reload leaves a running conflict hold and its
  deadline as they are (a changed standby node b2 at the other site of a
  DR conflict included: the VPN's inputs are unchanged), a kept hold whose
  deadline a shorter `hold` moved to or before the commit is published as
  `Unresolved(ha-conflict)` at the commit, not kept until the next round,
  and a reload that changes a site's nodes or a VPN's pin and meets a
  conflict refuses it at once, also within an open episode (`pinned_site`
  set and removed again), with no held target for the rest of the run; a
  watchdog round judged at its scheduled tick (E46);
  the held target and every case without one (no round published, a
  refusal before, a VPN added by reload, a changed node identity, a refusal
  by a reload's re-evaluation that computes the site again, but not a kept
  hold it publishes as `Unresolved` past its lowered deadline; point 2);
  the mark of H41 (point 2, E64): set by one fresh `N` of the other node
  beside a dial and by one current reading other than `Up` at the other
  site, not by the dialled node's own `N`, a kept reading, a watchdog
  round or a re-evaluation; kept through a `Held`, an H40 switch, a held
  picture and a change of the target; cleared by each kind of
  `Unresolved` and by a VPN refusal; on reload cleared for a site or VPN
  computed again and kept otherwise; the staggered starts of SC65
  (variants A, B and C refused at once, the `dr` table, and the
  counter-cases with one `N` or one `Standby` first, held); a conflict
  that opens or returns with the mark unset refused at once, with the
  ERROR saying why (SC27 after a reload, SC35, SC39, SC66, SC67);
  the deadline at the round's tick
  and per connection by the clock, with the reason of the deadline that
  passed and the tie of E42 (point 3); the lower deadlines ending a VPN's
  hold first, and the hold of R14 never bounding an HA conflict hold nor
  ended by the other node's being `ACTIVE` during a run (point 4, R14);
  a node reading `N` ending the conflict at once also after the deadline,
  and the previous target cleared by `ha-conflict` until the next
  `Resolved`, so rules 2 to 5 never dial a node of the conflict while
  both claim (points 3 and 5); `hold: 0s` (point 6); the standby slots
  (point 7); and the log, metric and `/status` lines of E43: an ERROR at
  the opening and at each return, the WARN once per episode in the first
  conflict round at or after the deadline with a held target (also when
  the conflict is absent at the deadline and returns later, and when only
  a return set the held target), none when nothing was held.
- Config: the VPN-name grammar of 3 (non-ASCII, a control character, `*`,
  `?`, an outer space and 33 characters each refused, with the key and the
  quoted value), an empty optional key read as not set, the SEMP port
  default per scheme, `check-config` with and without `--files`, a `rise`
  of 1 refused with the error of 3, and the standby-slot load error of E30.
- SNI peek: ClientHellos made in the test (Go client: SNI, no SNI, ALPN,
  one byte at a time, split records), plain text, SSLv2, oversized, slow
  sender; real ClientHellos from LAB-01 when present; a fuzz test that
  asserts no panic and bounded reads.
- Relay: half close each way, reset each way, half-close timeout, peeked
  bytes replayed exactly, deadlines cleared (a connection idle longer than
  `peek_timeout` still relays), byte counts.
- Peers: in-process clients connect from loopback, so allow-list and
  transparent tests present their peers through the `PeerAddr` hook
  (section 11): documentation-range addresses (`192.0.2.10`,
  `2001:db8::10`) and IPv4-mapped forms.
- Source allow-list: a denied source is reset and no dial happens (the
  injected dialer records no call), counted only as `source-denied`; it
  takes no cap or peek slot; an IPv4-mapped peer is unmapped and a zone
  dropped before the match; an empty list allows every source; a reloaded
  list applies to new connections only.
- Transparent mode (in CI, without privileges): dial option construction
  through the dialer seam with an injected control hook; family filtering;
  loopback and link-local peers reset with `source-not-routable`, no dial
  and no cap or peek slot taken (one case with a real loopback client);
  error mapping (`EPERM`,
  `EADDRNOTAVAIL`, `EADDRINUSE`, an unmapped errno, no address of the
  family); no fallback on any error; the self-check through an injected
  capability probe, per family and errno, and a reload rejected when the
  probe fails. No test in CI needs a capability; the real dial is proven
  by LAB-01 (U15 to U19) and LAB-03.
- Posture: section 13, every artifact set (the standard sets and both
  transparent sets) and the goldens of the host set-up files.
- Integration (in process, with `-race`): four fake brokers and backends,
  one scenario per class of `scenarios.md` 5.1 (at least SC4, SC6, SC15,
  SC16, SC32, SC34, SC35, SC39, SC44, SC61, SC63), reload under traffic,
  shutdown.
- Shared fixtures live in `internal/fakebroker` and `testdata`; tests refer
  to each other by file and test name.

## 16. Engineering defaults chosen by the agent

Not asked of the human; each is a default the human can overrule.

| # | Default | Reason |
| --- | --- | --- |
| E1 | One probe interval for both requests, rounds on one tick (4.2) | Deterministic resolver input; at most 8 SEMP requests per round (four nodes in `dr` mode, `scenarios.md` 3.8) |
| E2 | VPN status from one `show message-vpn *` request per node, not one request per VPN | No operator value in a request; one request per node (R4) |
| E3 | A site's VPN value is read only from the site's resolved node; the other nodes' readings are cross-checks (R19, 4.11) | The simplest rule that is always right; the cross-checks show where another rule would differ |
| E4 | SNI through `crypto/tls`, not a hand-written parser | Security-sensitive parsing stays in the standard library |
| E5 | Splice path by default, behind one function | No user-space buffers in the normal case; measured in LAB-02 |
| E6 | DNS in the control plane; the data plane dials addresses | No resolver load in a reconnect storm |
| E7 | Keepalive 15 s / 5 s / 3 on both legs; `TCP_USER_TIMEOUT` `10s`, configurable (`auto` = 30 s, `0` = off; D12) | A peer that stops acknowledging, or keeps a zero window, is cut after 10 s; an idle dead peer is found between 15 s and 30 s, exact figure `[LAB]` (U21). Cost: a peer that stalls for 10 s with data pending is cut too (6.4). A longer value trades one for the other; L7 measures it, and the human may revisit the default after L7 |
| E8 | No idle timeout; a 60 s half-close timeout | Solace sessions are long-lived; a half-closed leg must not hold fds for ever |
| E9 | Bind ports 1024 and above only | Binding never needs a capability or sysctl (transparent mode needs `CAP_NET_RAW`, for the dial only, E17) |
| E10 | Admin on port 9900, plain HTTP, read-only | Works with Kubernetes probes; not published in the standard examples; bound to a loopback or management address in the transparent sets (13) |
| E11 | Readiness independent of broker state | A broker failover must not remove every instance from a Service |
| E12 | Spread, graceful closes at shutdown | Avoids a reconnect burst on the remaining instances |
| E13 | `mode` and `group` need a restart | Keeps reload a pure diff of listeners, routes and probes |
| E14 | removed 2026-12-17: the default health-check path (A9 superseded by H32) | |
| E15 | Peek slots per listener, dial slots per node | One slow listener or one dead node cannot starve the rest |
| E16 | A transparent listener never falls back to the proxy address: a dial that cannot be made is reset, and loopback and link-local peers are reset before any dial (`source-not-routable`, 6.7) | Broker ACLs may rely on the client address; a fallback would let a client, or under host networking any local process, in under the proxy's address |
| E17 | `CAP_NET_RAW`, not `CAP_NET_ADMIN`, for transparent mode | Either passes the kernel check (F-L16); `CAP_NET_RAW` is the narrower one: interface configuration, routing tables and firewall administration belong to `CAP_NET_ADMIN` (F-L21). It does allow raw and packet sockets, and possibly a socket mark `[LAB]` (U17); the proxy uses neither |
| E18 | Transparent mode does not keep the client's source port; the kernel picks one (`IP_BIND_ADDRESS_NO_PORT`) | Keeping the port can upset connection tracking (F-L20); `OPT-9` if it is ever needed |
| E19 | The source allow-list is the first step after accept | A denied source takes no cap, peek or dial slot |
| E20 | SEMP connections and sessions are reused (4.1). Replaces, on 2026-12-23 by the human's decision (H44), the agent default of a fresh connection and a Basic login per request. One transport per node with keep-alive and two idle connections; the broker's `Session` cookie instead of Basic auth while it is taken; both are given up when the node's address changes. Agent defaults for giving up a cookie: a failing reply drops it only for a request kind that had worked with it, at most three times per kind in 15 minutes; a refused cookie is kept unless the Basic login that follows is accepted; a reload drops a cookie whose latest request of a kind failed | A broker has a limited number of SEMP sessions (F-T9), and a login per poll can use them all and lock out the proxy and the administrators. The address check keeps a kept connection and its cookie from outliving the address; a reused connection also saves a TLS handshake |
| E21 | Paging of P2a: at most 100 pages; a cookie of at most 64 KiB, decoded, checked against an allow-list (root `rpc` with only `semp-version`, one `show`, one `message-vpn`; below it only `vpn-name`, `following`, `following-vpn-name`, `count`, `num-elements`, without attributes or children, text of at most 64 bytes each) and re-encoded before it is sent; anything else is `parse` (4.1) | Bounds a reply and keeps a next-page request inside the one command the design asks. The list is derived from the schema (F-X1, F-X2, F-X5, the request schema) because paging was never observed (F-M1, U8); capture C9 confirms the real cookie, and widening the list is a one-line change |
| E22 | During an auth backoff the prober hashes both credential files once per tick (4.1) | A fixed credential file ends the backoff without a reload (SC23) |
| E23 | "Absent from every reply" (R4, SC60) is judged only in a round in which the resolved node of every site the VPN is read at gave a complete reply; otherwise the condition keeps its previous state (4.11) | A site whose list fails does not raise a false absence ERROR |
| E24 | A malformed entry of the VPN list is skipped and counted; a configured VPN whose entry is malformed reads `not-up` (4.1) | One bad entry does not fail the node's whole list (principle 6), and it never serves |
| E25 | The 2.4 cross-check "active node, VPN not `Up`" counts only a `not-up` reading, not `Standby`; it is one WARN at its start, one INFO at its end and a metric, never an ERROR (4.11, O5 item 15) | The resolved node of a standby site reads `Standby` in steady state; counting it would warn every round. The route's own reason `vpn-not-up` already reports the condition, so an ERROR would stay for as long as a VPN is deliberately disabled or absent at one site |
| E26 | Role, activity, `local-status` and VPN-name text of a reply is trimmed of surrounding whitespace, then compared exactly and case-sensitively (4.1 step 5) | Tolerates formatting whitespace in a reply without guessing at case or spelling; a free string (F-X2, F-X6) is never interpreted |
| E27 | A second entry of one VPN name in a reply, in one page or across pages, is skipped and counted as malformed; the first wins (4.1) | One deterministic reading per node; the count shows a broker that repeats itself |
| E28 | `check-config`, `run` and reload warn when `fall * interval + hold` exceeds 120 s (3) | Above it a silent target stays dialled, a kept `Up` blocks a promotion, and an unread node of a conflict keeps it refused, for minutes (R29, R30 point 5, SC34); the conflict hold itself lasts `hold` |
| E29 | The node identity of R27 is site, name, host, probe host, SEMP scheme and port (7) | A renamed or moved node is a new node: no verdict, hold or reading carries over to it |
| E30 | A role-targeted standby slot of a pinned VPN that the pinned site can never provide (`standby/*`; `active/standby` on a one-node pinned site) is a load error; otherwise a missing standby node is `standby-unavailable` at run time (4.6, 5, R22) | A route that can never dial is a config mistake and fails loudly at load (principle 6) |
| E31 | VPN name: 1 to 32 characters, printable ASCII only (0x20 to 0x7E), not `*` or `?`, no leading or trailing space; anything else is a load error naming the key and the quoted value (3) | Reply text is trimmed before comparison (E26), so a name with outer spaces could never match; invisible and non-ASCII characters are refused at the boundary rather than failing silently at run time |
| E32 | The first tick fires at start (t = 0); warm-up counts published rounds, watchdog rounds and all-`U` rounds included; a reload never re-enters warm-up (4.2, 4.5) | Warm-up ends at a known time whatever the brokers do (TM7); a reload does not refuse routes that are being served |
| E33 | The previous target of a site (R13 rules 4 and 5; now rules 3 to 5, E62) is the node of its last `Resolved` or `Held` result, kept through `Unresolved` results of any reason except `ha-conflict`, which clears it until the next `Resolved` (R30 point 5; conservative, intended), replaced only by the next `Resolved`, cleared when that node is removed or its identity changes (4.5) | A short refusal does not forget which node to hold; a node that is gone is never held; a refused conflict never hands the old node out again through rules 4 and 5 |
| E34 | Reply shapes: `ok` without the `message-vpn` element is `parse`; the element without entries is a complete reply in which every configured VPN is absent; the round result says so with an explicit absence per VPN that the request asked about, and a configured VPN without an entry in it was not asked about (a reload added it after the request was started): it gets no reading and is not absent (7, 4.11); a malformed entry reads `not-up` and is not an absence; an empty `local-status` reads `not-up`; `ok` without the `redundancy` element is `parse` (4.1) | A reply that lacks its container cannot be told from a truncated one; an empty list is a real broker state |
| E35 | A round is applied in the order samples, debounce, site results, VPN values, VPN results, routes; "the hold runs" and every deadline are judged against the round's tick time; a `Held` whose deadline is at or before the tick is published as `Unresolved` with the reason of its cause, `signal-lost` for R14 and `ha-conflict` for R30, and a reload's re-evaluation does the same at the commit for a kept result (7); the `until` of an HA conflict hold is always the episode's deadline, never bounded by the hold of R14 (R13 rule 1, R14), while a VPN's conflict hold is still bounded by the held site's own deadlines (R30 point 4) (4.5, 4.9) | Results are reproducible from the round sequence and do not depend on publication lag (TM8) |
| E36 | The tick time is the scheduled tick on the monotonic clock; a runner late by more than one interval skips the missed ticks and does not replay them (4.2) | No burst of catch-up requests after a stall; the watchdog covers the gap (R28) |
| E37 | The state store is the only writer; runner results and watchdog marks reach it through one serialised path with their round number; a real result for a round the watchdog marked is dropped; the watchdog's 12 s (now 9 s, E62) count from the last publication of a round or the last start of the ticker, whichever is later (4.2, E38) | No race between a late round and the watchdog, and no state applied twice |
| E38 | A reload that changes `interval`, `rise`, `fall` or `semp.timeout` restarts the ticker at the commit (first tick at the commit); its first round has the number after the highest of the last tick's, the snapshot's and the watchdog's last mark, and the watchdog counts from the restart when that is later than the last publication, its first mark after the full `(fall + 1) * interval`; requests in flight are cancelled for changed nodes only; rise and fall runs are kept and judged against the new values at the next sample; a running hold keeps its start and takes the new `hold`; the end of a kept reading, stored when the reading was last current with the values in force then, is lowered by a changed `fall`, `interval` or `hold` to that round's tick + the new `fall * interval + hold` when that is earlier and never raised, so `hold` 15s -> 60s -> 30s keeps the first end; `valid_until` is raised to the publish time + the new `(fall + 2) * interval`, never lowered, and not once it has passed (decided by the human on 2026-12-23) (4.2, 4.9, 4.10, 7) | The new values apply at once without discarding what the store has learnt; no round of the new schedule is lost to a mark of the watchdog; a reload never stretches a kept reading, the DR mirror of a claim end (E45). Without the raised `valid_until`, a reload to an `interval` and `semp.timeout` above about 10 s refused every new connection until its first round closed, when a node hung on the first request of the new schedule |
| E39 | The connection path loads the snapshot at decision time, after the SNI peek and just before the dial, and checks the deadlines (R24) and `valid_until` at that moment (4.9, 6.1) | A slow peek never dials on state older than the decision |
| E40 | The SEMP transport has compression off and a response header bound of 64 KiB, besides refusing redirects (4.1) | The 4 MiB cap applies to the body as parsed; a broker or a spoofer on the path cannot exhaust memory through headers or a compressed body |
| E41 | Conflict episode state (R30) is kept per site and per VPN: opening tick, deadline, held target, the tick of the last conflict round and the count of published rounds since. The held target comes from the result published last before the conflict, a reload's re-evaluation included, and only when the pair was seen settled in the present run of dial results (E64), is replaced on the same conditions by the result published last before a conflict that returns within the episode, and is cleared when a reload's re-evaluation computes the site or VPN again and refuses the conflict, but not when it publishes a kept hold past its lowered deadline as `Unresolved` (7); for a VPN "a dial" means a result with an active site (R21 rule 2), and the picture held is that result's active and standby site. The episode closes in the first published round without the conflict whose tick is at least `hold` after the last conflict round, once at least `fall` rounds without it were published; an inconclusive round counts among them but never closes the episode itself, the close waiting for the next round (E48); watchdog rounds count, at their scheduled tick (E46) (4.5, 4.6) | The episode is reproducible from the round sequence; a published refusal never becomes a held target; a conflict that comes and goes within `hold` is held once |
| E42 | A route's deadline is the earliest of the hold of R14, the deadline of R30 and the end of a kept reading it rests on; a connection past it resets with that deadline's cause, and on a tie with the conflict reason (`ha-conflict` or `dr-conflict`) (4.6, 4.7, R24); a standby-site slot rests on the active site's hold and kept reading as well (E61) | One deadline and one reason per outcome; on a tie the conflict reason is the one the operator was warned about at the declaration |
| E43 | Conflict visibility: an ERROR at the opening of an episode and one at each return of the conflict within it, naming the site or VPN, the held target (or "none: refused at once"; or "none: refused at once, the pair was not seen as active and standby" when a target was being served but the pair was not seen settled, E64) and the deadline; one WARN per episode, logged by the round evaluation in the first conflict round whose tick is at or after the deadline in which the episode has a held target (also when the conflict is absent at the deadline and returns later, and when only a return set the held target; with nothing held at any time the ERRORs already say so and no WARN follows); one INFO when the episode closes; the label value `conflict-held` on `site_ha_state` and `vpn_state`; `solace_proxy_vpn_conflict_hold_until_timestamp_seconds{vpn}`; the hold's cause, deadline and episode in `/status`, and per route the deadline with its cause (9) | The operator learns at once that a conflict exists and when refusal starts; no new reset reason, since the hold serves and the refusal keeps `ha-conflict` / `dr-conflict` |
| E44 | On reload an episode is kept while its site or VPN exists; a changed `hold` gives the earlier of the current deadline and the opening tick plus the new value, and a deadline that has passed stays passed; the re-evaluation is not a round: it never starts, continues or breaks a run, never opens or closes an episode, and counts neither as a round with the conflict nor as one without it; a site or VPN whose inputs the reload did not change (for a site its nodes and their identity; for a VPN the resolved node of each site and its identity, the nodes of an HA conflict at either site (R30 point 9), and its `pinned_site`) keeps the result of the last round, a running conflict hold with its deadline included, and a kept `Held` or conflict-held picture whose deadline is then at or before the commit is published as `Unresolved` with the reason of its cause, or for a VPN refused with it, as E35 does for a round; one whose inputs changed and that meets a conflict is refused at once, whether or not an episode is open, and an open episode keeps no held target until a return sets one (a held node whose identity changed is never a held target again; a changed node keeps its claim until its first answer, E45, so the site resets with `ha-conflict`); with no episode open the next conflict round opens one with nothing held; a site or VPN computed again loses the mark of E64 and one that keeps its result keeps it; a reload never opens an episode or lengthens an episode's deadline, a claim end or the end of a kept reading (7) | A reload cannot stretch a conflict hold (H34 issue 4), an unrelated reload (a change at the standby node of a site that is not in an HA conflict included) cannot cut one short or make it flap, `/status` never shows a hold that has expired, and the operator's own change is never held |
| E45 | The kept claim (R30 point 5) is computed from per-node state: the latest answer (`A`, `N` or `X`) and its tick, which failures, `pending` and rounds without an attempt leave as they are, and the claim end, set at each `A` to its tick + `fall * interval + hold` with the values in force at that tick; a node claims while that answer is `A` and its claim end is after the round's tick. It counts only in an unbroken run of conflict rounds (the site's last published round was one; a reload's re-evaluation is not a round); a conflict starts and returns only by the standard test of R13 rule 1, on fresh answers (E48). A node whose identity changed on reload keeps that answer and its claim end for the claim only, until its first answer. A reload that changes `fall`, `interval` or `hold` lowers each claim end to the `A`'s tick + the new `fall * interval + hold` when that is earlier and never raises it, so `hold` 15s -> 60s -> 30s keeps the first end (4.5, 4.10, 7) | The HA mirror of a kept `Up` (R29): a failing SEMP does not end a conflict and renews no hold while the episode is open (until `hold` after the last conflict round; later, the residual of R30 point 1); a normal failover onto a node that is not `ACTIVE` in the tail of an episode is no conflict (SC64); a takeover by a node still `ACTIVE` (the tail of an episode, a quick failback X -> Y -> X with Y dying) is no conflict either, as a failed node gives no fresh answer after its last `A` (E48, SC64); a reload never stretches a claim |
| E46 | A synthetic (watchdog) round carries the round number and the scheduled tick time of the round it marks, after a restart of the ticker those of the restarted schedule (E38), each repeat the next ones; deadlines, claims and the close of a conflict episode are judged at that tick (4.2) | Every time-based judgement uses one clock, the tick, whether the round is real or synthetic |
| E47 | Transparent topology (H37, TC1 to TC7): one instance-wide key `transparent.topology` (TC1), `active-passive` (default) or `multi-active`; reloadable, it only validates. With `multi-active`, every listener with `upstream_source: client` needs a non-empty `allow_sources` (this instance's client networks; one address is allowed), otherwise the load fails naming the listener and saying to list the instance's client networks or to use `active-passive`; a reload that breaks it is rejected and the running config stays (TC2). Nothing else differs: dialling, routing, hold, refusal and metrics are identical. One WARN at each successful load (start or reload) when the value is `multi-active` and no listener has `upstream_source: client`; an explicit `active-passive`, or the key absent, never warns (TC3). `/status` shows the topology next to the per-listener source mode; one INFO line at start and at a reload that changes it; no new metric (TC4). In multi-active each instance has its own config file (an exception to H25, which stays for standard mode); in active-passive the active and the standby read one file (TC5). The takeover in active-passive stays outside the proxy, documented, no VRRP file shipped; multi-active has no takeover (TC6). L9 runs in the active-passive form; the multi-active drill is U28 in LAB-03 and blocks nothing (TC7) H37 asked for both topologies and "configurable" without saying how. A client that reaches the wrong instance would otherwise hang or be reset, because the broker's reply goes to another instance; the allow-list refuses it cleanly through the path of E19. The alternatives to each choice are listed in 6.7; the human can overrule any of TC1 to TC7 |
| E48 | Fresh answers (H38, `scenarios.md` 3.1, R13 rule 1; the human decided that only fresh answers start a conflict, the detail is the agent's, `scenarios.md` O5 item 38): an HA conflict starts, or returns within an episode, only in a round in which both nodes answered `A` (both samples of the round `A`), or in the round after an inconclusive round when the node whose answer was then running answered `A` and the other, which answered `A` then, is now `pending` (slow answers out of step; the first node answered `A` before and after the other's `A`); a `pending` sample, a failure or no attempt never starts or brings back a conflict. An inconclusive round -- two nodes `ACTIVE`, each with a latest `A`, outside a run, without fresh answers -- keeps the site result published last, deadlines included (from round sequences it is always `Resolved` of the node whose answer is running) (now: `Resolved` of the node that gave a fresh `A` in the round; the result published last stands only when neither gave one, H40, E62), is not a conflict round, counts as a round without the conflict but never closes an episode (the close waits for the next round), and is marked, with the node or nodes whose answer was then running, so that the next round can apply the out-of-step case; the next round decides, except across a ticker restart on reload (E38), where a request in flight can leave a node `pending` until its timeout and the round stays inconclusive. Inside a run the claims decide as before (E45). A reload's re-evaluation has no samples: it keeps the mark, and a site it computes again never has two nodes `ACTIVE` with a latest `A` outside a run (4.5, 4.10, 7) | A failed node, whose request is `pending` and then fails, never starts a conflict at any `rise`, so a failover, also onto a node still `ACTIVE`, is served from the round in which the failed node's request fails or the new node is confirmed, as before H34; a real conflict is declared one round later when the running answer is `A`; when it ends in a failure no conflict is declared and R13 rule 2 serves the other node (`scenarios.md` 5.2, TM6); the node served before keeps new connections until the picture is definite (H34) (now: the node that answers `A` is served at once, H40, E62) |
| E49 | Validation details of WO-03 (3): a site is not named `active` or `standby`; a file path holds only letters, digits, `. _ - + @ , = :`, space and separators and is at most 4096 bytes; an error echoes a value only when it is at most 64 bytes of safe characters (a VPN name: escaped to ASCII), else `(value not shown)`, and the two credential file keys never echo; whole numbers are canonical decimal (no `+`, leading zero or `-0`; the same for the port of a bind address); a host name whose last label is all digits or a hex number (`0x...`) is refused; `server_name` is a name only | One reading of `target.site`; nothing a shell, a log line or a terminal could misread reaches an error or a path; an operator who pastes the password where the path goes does not see it logged; a YAML decoder would read `010` as octal; a malformed IPv4 literal is never taken as a name |
| E50 | Secret files (WO-03): the path must be absolute on the running OS and name a regular file (checked before the open, so a FIFO cannot block a load or a reload; the opened file must be the same file); at most 4 KiB; exactly one trailing `\n` or `\r\n` is trimmed; empty content, control characters, invalid byte sequences and invisible characters (categories Cf, Zl, Zp: a byte-order mark, zero-width and bidi characters) are refused; an error names the path and the reason, never the content, its length or a position. The `Secret` value keeps its content in a closure, so no format verb, logger, encoder or reflection shows it, also through an unexported struct field | A credential with an editor's byte-order mark would be rejected by the broker every round (R6); the type cannot leak by accident |
| E51 | Label values the design left open (9): `connections_total` `result` `relayed`, `rejected`; `sni_peek_total` `result` `matched`, `no-sni`, `unknown-sni`, `not-tls`, `timeout`; `closed_connection_bytes_total` `direction` `to-upstream`, `to-client`; `reload_total` `result` `ok`, `rejected`; `probe_duration_seconds` buckets up to 30 s | Every label is bounded by construction (11); `probes.semp.timeout` reaches 30 s and the library's default buckets stop at 10 s |
| E52 | Route identity (4.9, 7, 11): the route-table order is defined once, by `model.RouteIDs`; a connection asks the snapshot with its route index, its route id and what its route table says the route selects (VPN and target, a target left out as the default one); when the route at the index does not carry the id the route is found by id, and a route the snapshot does not know, or knows with another selection, is `Refuse(starting)`; `/status` asks the same way. A Dial is taken only when the route tables and the snapshot describe its node the same way (the whole configured node: site, name, host, probe host, SEMP scheme and port), else it is `Refuse(starting)` too, since the tables give the backend port and the snapshot the addresses. An id does not say what a route means: SNI routes are named by position, so a reload that inserts one moves the ids after it, and a plain listener keeps its id when its VPN changes. `backend_port_overrides` are keyed by node identity (site and name) inside the proxy | Between the swap of the route tables and the re-evaluation of a reload commit, a new index can meet the old snapshot, and a connection that was in its SNI peek at the commit holds the old table against the new snapshot; without these checks a connection could get another route's, or another VPN's, target, or a node's address of one configuration with its port of the other. Such a connection is reset once and its next attempt is routed by the new configuration. A node name alone is ambiguous when two sites use the same name |
| E53 | Seams added by the WO-03 check against the later work orders (11): the four source interfaces, `Snapshot.NodeAddresses` (the dial path copies only the addresses), the `log.connections` and `local-status` word lists, the 255-byte SNI log helper; a state label built from a reason outside its list is `signal-lost`; `Round.Published` of a snapshot published by a reload re-evaluation stays the publish time of the round it rests on (4.9); the reload status in `/status` is the result and its time, without the error list (it can name file paths, 9) | No later package needs a new type in `model` or an import outside its row; labels stay bounded by construction |
| E54 | Fake broker (WO-09, 4.1, 15). Invented where no fact shows the shape, each to be confirmed or replaced by a lab capture (H33: a difference is a follow-up item, never a blocker): the `semp-version` value on the reply root; the response headers and the 401, 404 and 405 replies; the contents of `more-cookie` (only the allow-listed leaf elements, with a token per node, so a cookie sent to another node is refused); the `execute-result` failure reply and the reply to an unrecognised body (HTTP 200, `code="fail"`); the reply of a `Monitor` or other role (no virtual-router status) and of a `Backup` role; the element order of `show redundancy`, and the position of `down-reason` and of the counters in a VPN entry. Choices: the two request bodies are matched byte for byte; Basic auth is required by default (H30) and the request log never keeps a credential; a raw reply body can be scripted (the only way to send invalid UTF-8); the control endpoint of `tools/fakebroker` binds a loopback address only, needs `Content-Type: application/json` and a loopback `Host` with its port, and checks a whole request before it changes anything | The prober of WO-10 is tested against the fake, so a lenient fake would hide a wrong prober; the invented shapes are the list that WO-05 part B checks against captures |
| E55 | SNI peek and route tables (WO-08a; 6.3, 7). The peek never reads past 66 KiB (67584 bytes); a client whose first 66 KiB hold no complete hello is `not-tls`, not a timeout. A hello that `crypto/tls` refuses to parse (an SNI with a trailing dot, an empty or a second `host_name`) is `not-tls`; a name it passes through unchanged (upper case, an IP literal, other bytes) is looked up and is normally `unknown-sni`; an ECH hello is routed by its outer name. Names are lower-cased in ASCII only (RFC 4343). The one extra label of a wildcard match must be a DNS label (1 to 63 bytes of letters, digits and `-`, not starting or ending with `-`); any other name is unknown. The TLS stack's error text is dropped, since it can quote client bytes. The result label names what the peek found, also when a `default` policy routes the connection (`no-sni`, `unknown-sni`); `matched` is a name found in the table. `Decide` reports a peek timeout as `peek-timeout`; when the handshake deadline was the earlier one the accept path reports `handshake-timeout` (WO-08b). All route tables are one immutable set behind one atomic pointer, indexed in the order of `model.RouteIDs`, so a reload swaps every listener in one step. A peek slot can hold about four times the limit (264 KiB) while it lasts (the recording plus the TLS stack's copies; an estimate from reading `crypto/tls`, a few kilobytes for an ordinary hello), which bounds what `max_peeks` may cost | The peek parses bytes from an unauthenticated client: every outcome is bounded and lands in one fixed class; nothing the client sends reaches a label or an error text |
| E56 | Relay, registry and limits (WO-07; 6.4, 6.5, 8). `Relay` takes the absolute handshake deadline for the preface write and the connection's stop handle; a preface without a deadline is refused. Close reasons, words of the close log line and not metric labels: `client-closed`, `upstream-closed`, `reset`, `error`, `half-close-timeout`, `preface-failed`, `proxy-closed`. The byte counts are those of the two copies; the preface is reported apart and the accept path adds it to `to-upstream`. A reset is `ECONNRESET`, and on Linux also `EPIPE` in the copy and `ENOTCONN` on the half close (F-L28); a connection the kernel ends on the keepalive or the user timeout (`ETIMEDOUT`) is `error`. Shutdown stops a connection instead of closing its sockets (8 step 5); the accept path checks the stop after the peek and after the dial. The caps come with each admission, so a reload applies new caps to new connections only; a refused admission reserves nothing and changes no gauge, and the registry returns the reject reason while the accept path counts and logs it. The spread closes connection i of n at `i * close_spread / n`, the first at once, in admission order. `connections_open` is set on every change, and a listener's series first appears with its first connection | The review of the first version found that a socket close under a running copy resets a peer with unread bytes and drops bytes already read; a stop ends each direction after it has written what it read |
| E57 | Probes (WO-10; 4.1, 4.2, 11, 15). Test files of `probe` may import `fakebroker`: design 15 and the work order test the prober against the fake, and the import table had no row for it; no other package gains it. A reply whose text holds invalid UTF-8 is refused by the strict decoder and is `parse`, not an answer with a cut text; step 6 of 4.1 applies to what the decoder hands back, to `Location` values and to certificate names. A response header above 64 KiB is `parse`; a connection that drops in the middle of a reply is `connect`. The request `Content-Type` is `application/xml`. A duplicate entry is tracked for configured names only, so a reply cannot grow the prober's memory with other names. `pending` and `backoff` outcomes carry no duration and no end time. The watchdog numbers its synthetic rounds after the last round of the snapshot and reads the snapshot to tell its own results from a publish. The round results go to one sink that both the runner and the watchdog call, so it must be safe for concurrent use. The gauges for disabled TLS verification and plain-text SEMP are set by `app`, not by the prober. Added by the review: the dial, the TLS handshake and the lookup end with their request, since `net/http` detaches a dial from the request's cancellation; each address but the last gets the time left divided by the addresses left, so a dead first address cannot use the whole deadline; a resolver that ignores its context cannot hold a refresh or `Close`; a failed credential re-read keeps the hash in use; a malformed reply is logged with its line number only; in a paging cookie a repeated leaf and CDATA in a leaf are accepted and a duplicate `semp-version` is refused; the sink must never block past the prober's `Close` | The work order and the design left these open; each takes the reading that never turns an unreadable reply into an answer |
| E58 | Listeners, accept path, dial (WO-08b; 6.1, 6.2, 6.4, 7, 9). A connection that the shutdown stop cuts during its handshake is closed with a FIN, has no reject reason and is not counted in `connections_total`. The dial slot is released when the dial returns; the replay of the peeked bytes stays under the handshake deadline. A dial that fails at or after the handshake deadline is `handshake-timeout`, otherwise `dial-failed`; `dial_errors_total` counts each failed address and `connection_rejects_total` the connection once. A failed replay is a relayed connection with the close reason `preface-failed`. `handshake-timeout` replaces `peek-timeout` only when the handshake deadline is strictly the earlier one. Reject lines are rate-limited per listener and reason: caps and full slot pools are WARN, every other reason (also `source-denied`) is DEBUG, raised to INFO by `log.connections` `errors` or `all`. A connection whose bind left the configuration between accept and handling is reset without a counter. A socket option that cannot be set logs a WARN and the path goes on. A peer whose address cannot be read is denied when an allow-list is set. The accept loop backs off from 5 ms, doubling to 1 s. The settings read per connection travel with the route tables behind the one pointer of 7 step 3, so a changed `half_close_timeout` applies to new connections. `RouteCounters.TargetChanges` is not filled by the connection path; the state store owns target changes. The transparent step of 6.1 (`source-not-routable`) is WO-22 | The design named the steps and reasons but not these edges; each reading keeps a refusal counted once and never closes an established connection |
| E59 | State store (WO-11; 4.3 to 4.11, 7, `scenarios.md` section 3). The watchdog's failed `U` has no detail and does not change `semp-outage`. Two conflict deadlines that end at the same instant give `dr-conflict` (R23 row 2 comes before row 5). Two `ACTIVE` nodes with a latest `A` but without fresh answers and without two claims are an inconclusive round: the result published last stands (now only when neither gave a fresh `A`; else the node with the fresh `A` is resolved, E62). The cross-checks of 4.11 are judged on answers of the same round, otherwise the state is kept; `inactive-vpn-up` holds as soon as one answering node shows it and clears only when every node of the site answered; `crosscheck_total` counts once per round in which a check holds. A reload re-evaluation that publishes `Unresolved(ha-conflict)` clears the previous target. A kept VPN result that rests on a kept reading whose end a reload lowered to or before the tick keeps its result and refuses every slot with `signal-lost` until the next round (E61). The store trims text as the parser does. The store owns no timer; the watchdog's wait is the prober's and counts from the round's publish time. A changed `hold` applies to a hold still running, not to one that has run out; that is judged at the commit with the `hold` in force until then (E61). The absent-VPN ERROR first comes in the first round in which every site the VPN is read at has a resolved node with a complete reply. A target change is every change of the dialled node, to and from none included. Warm-up, once ended, never starts again; during warm-up a changed `rise` or `fall` is judged at the next round. The replay of lab fixtures through the parser and the store lives in `integration`, since `state` tests may not import `probe` | `scenarios.md` stays the normative text; these are the points where two places differed or one was silent, each with a test named after its rule |
| E60 | Accept path, review fixes (WO-08b; 6.1, 6.3, 6.4, 8). The dial budget: the address that connected last is tried first only while it connects, and is cleared when a dial to it fails (only the value that dial started with, so an address another connection stored meanwhile stays); each address but the last is capped at the time left to the handshake deadline divided by the addresses left, and every address at `dial_timeout`, the rule of the prober (E57), so a blackholed address cannot use the whole budget. A panic in the path of one connection is recovered by its connection goroutine and logged at ERROR with a fixed message, the bind address, the panic value cut like broker text and the stack; the path closes its sockets abortively and gives back its registry entry and its slots in deferred steps, so the panic ends only that connection and the process goes on. The read deadlines of the handshake phase on the client go through the stop handle under the lock of the stop, so a deadline set or cleared after a stop never replaces the deadline of the stop. A stop cancels a running dial through a function the dial registers with the stop handle, without a goroutine per connection; such a connection is closed as a stopped one (E58), counts no dial error and keeps the address that connected last. `SetLegOptions` tries the keepalive and the user timeout both and reports both errors joined. An accept loop whose socket reports `net.ErrClosed` although the listener was not closed logs an ERROR and ends | Found by the independent review of the accept path: each is a case in which one dead address, one client or one late stop could cost more than its own connection |
| E61 | State store, review fixes (WO-11; 4.6, 4.10, 7; R14, R23, R24, R27, R29). A kept VPN takes its new spec, the `pinned_site` included, when the settings are installed, so a reload committed before the first round is not lost. At a reload commit every hold of R14 is first judged with the `hold` in force until then: one that has run out by the clock has ended, also when the round that would end it is not applied yet, and only a hold that still runs takes start plus the new value, for a kept site and for one computed again alike. The kept readings of a node end for good when it stops being its site's resolved node (their end becomes that tick), a current reading never; while the site is in an HA conflict its nodes keep them (R30 point 9) and the end waits for the first result outside the conflict. Every slot of a VPN rests on the active site: a standby-site slot also carries the `until` of a `Held` active site and is in route state `held`, and no slot dials while a kept result's active site has a value other than `Up`; the exception is a conflict-held result whose held active site is in an HA conflict, where the standby-site slots follow the picture to the VPN's deadline (SC69). A standby-site slot does not dial either once the kept reading of the standby site has ended: `signal-lost` until the next round, then `standby-unavailable`; the exception there is a conflict-held result whose standby site is in an HA conflict. Not changed, open for the human: R13 rule 3 dials a lone suspect that was never the target and ends the silent previous target's hold (now closed: rule 3 resolves only the previous target, and a suspect ends no hold, E62) | Found by the independent review of the state store. In each case the store dialled, or would have, on state the rules had ended: a lost pin, a revived hold, the readings of a replaced node, a standby-site slot outliving the active site that defines it. E59 is narrowed in two sentences |
| E62 | Defaults and positive confirmation (2026-12-20; H39, H40; `scenarios.md` R3, R10, R13, R14, 3.7, SC71). H39, the human's: the default of `probes.semp.timeout` is 3 s (was 5 s) and the default of `probes.fall` is 2 (was 3); both stay config keys with their ranges, and the bound of R3 (`semp.timeout` at most `2 * interval - 1 s`) stays. H40, the human's: positive confirmation wins over an answer that is still running. In an inconclusive round of R13 rule 1 the node that gave a fresh `A` in the round is `Resolved` at once, and the result published last stands only when neither node gave one; the round is still not a conflict round, opens, continues and re-times no episode and never closes one, and the out-of-step test of E48 applies to the round after it, so two slow nodes out of step end in a declared conflict, not in a flip. If the running answer then arrives as `A`, the conflict is declared in the next round and the held target is the node served last, now the fresh answerer. The agent's readings: (1) R30 is kept unchanged as the fail-closed net, not a designed operating mode: two nodes with fresh `A` answers hold the node served last for `hold`, then `ha-conflict`, and with nothing served before, as at a start, the conflict is refused at once (SC65; H41 has since limited the hold to a pair seen settled, E64); (2) R13 rule 3 resolves a lone suspect only when it is the previous target (E33, which now serves rules 3 to 5); one that is not is passed over and the result falls to rule 5, where it gives `Held` or `signal-lost`, never `none-active`; (3) the hold of R14 belongs to the target only: a node that is not the target when it leaves `ACTIVE` for `UNKNOWN` starts no hold, and of the other node only its being `ACTIVE` with a latest `A` ends a running hold, a suspect does not; (4) "we try again on a1" means that a1 is served again only when it is confirmed `ACTIVE` again, and the round at 12 of SC71 needs no new rule (rule 5: `signal-lost`). Every figure and scenario table of `scenarios.md`, of this file and of the README was recomputed at the new defaults: `fall * interval` 6 s, `fall * interval + hold` 21 s, the watchdog 9 s, `valid_until` 12 s, warm-up two rounds. With the timeout equal to `interval` a request has ended by the next tick, so `pending` comes only in the first slow round, and an answer used is at most `2 * interval - 1 s` old at the close of its round, not `semp.timeout` (R3, R10) | The brokers decide among themselves who serves: a node that answers active has been given activity, and two active nodes at once is not a situation the proxy is designed to arbitrate (the human, H40). Readings (2) and (3) close the point E61 left open, as the review of the state store recommended: a suspect that was never the target is not dialled and does not end the hold of a silent target. The human can overrule each of the four readings. Found by the review of this change and decided by the human since (H41, E64): at a start where both nodes answer active but are confirmed one round apart, the conflict is refused at once when the second node is confirmed, with no hold; the same per VPN in `dr` mode. The review also added the `dr` cases of H40 to SC71 and to `scenarios.md` 5.2: the switch takes the newly confirmed node's own VPN reading at once (R19) and ends the kept readings of the old target (R29) |
| E63 | Request limit counted from the tick (WO-10; 4.1, 4.2, R3, R10, H39). With `semp.timeout` equal to `interval` the old limit, counted from the send, fell just after the next tick on a real clock: that tick started no request, a hanging node was asked every second round, and one timed-out request cost two misses, which with `fall` 2 takes a confirmed node out of `ACTIVE`; on the fake clock the order of ticker and timer was not defined. Now the limit is the round's tick + `semp.timeout`, fixed at start; at a tick and at a round close the runner first ends every request whose limit is at or before that instant (cancelled, result `timeout`, ended at the limit), then decides. The request keeps its own timer for a limit between ticks. Readings: a fast failure of the round's own request replaces the uncounted timeout of the request before, as an answer does; an answer that lands exactly at the limit counts if it was reported before the tick is handled, else the timeout; a tick handled late shortens the request it starts; the goroutine and socket of an ended request end on the cancel, a moment after the tick, while the next request starts. Added by the review of this change: a request is judged by its own times -- an answer or failure that ended after the limit is the `timeout`, ended at the limit, whoever reports it -- and every request is booked exactly once by the runner, which alone measures and logs it (one duration observation; for a failure one WARN, for `auth` the ERROR and the backoff), so the sample, the histogram, the log and the backoff always agree, and a round is never published before the WARN of a request counted in it; a report that arrives after the runner ended the request at its limit is dropped without a trace, as is the report of a request that ends during shutdown or belongs to a node a reload removed. A request whose limit has passed when it is to start (only with a timeout below `interval` and a tick handled more than the timeout late, at most `interval - timeout`) is not sent: a `timeout` of duration zero, logged once as `semp request not sent`. A reload to `ha` mode drops the VPN-list request in flight and its uncounted result (the state store refuses a changed mode, E13; the prober does not rely on that). Residual: a request that ended at or before its limit but whose report reached the runner only after the tick or close at that limit was handled counts as the `timeout`, and its real outcome (an answer, or an `auth` with its ERROR and backoff) is lost for that one request; likewise the end of a request is read after its reply is parsed, so a reply that arrived in time but whose parsing ended after the limit counts as the `timeout`. The WARN of a failure is now written by the runner, as the `auth` ERROR always was: a log handler that blocks delays the rounds, and the watchdog (R28) still marks them | Found when H39 made the two values equal. The runner decides from the limit and the tick alone, so there is no race between the ticker and a timer and the runner never waits on a request. A timeout that is no multiple of `interval` behaves as before |
| E64 | Conflict hold only for a pair seen settled (2026-12-20; H41; `scenarios.md` R21 rule 1, R30 points 2, 3, 6 and 8, SC65, O5 item 39; 4.5, 4.6, 4.10, 7, 9). H41, the human's: a staggered start with both nodes active -- one node confirmed a round before the other -- is refused at once and not held for `hold` first, because the second node was never seen as not active; the same per VPN across DR sites. The formalisation is the agent's. The store keeps one mark per site and one per VPN, "seen settled in the present run of dial results". Site: set by a round whose result is a dial (`Resolved` or `Held`) while another node of the site has the sample `N` in that round; cleared by every `Unresolved` result, so the run begins with the first `Resolved` after a start, after a change of the site's identity or after an `Unresolved` result. VPN: set by a round whose result names an active site while the other site's value is current (not kept, not `none`) and not `Up`; cleared by every result without an active site. A held target (E41) is set, at the opening of an episode and at a return within it, only when the result published last was a dial and the mark is set; a conflict round with the mark unset is never a dial. Readings: (1) the condition is about the pair, not about the rival: in the accepted case of H40 (E62) the fresh answerer is still held, since the pair was seen settled before the switch; (2) it applies to a return within an open episode as to an opening; (3) the hold also needs the mark in every conflict round of the run, a guard that no round sequence reaches (inside a run with a held target the mark is not cleared) and that makes the invariant structural; (4) a fresh `N` is the sample `N` of that round: not an `X`, a failure or a running answer, and not the dialled node's own `N`; (5) for a VPN a dial is any result with an active site (R21 rule 2, a held picture, R22); `not-up` and `Standby` at the other site both count; the active site's own value may be kept; (6) reload: a site or VPN that is computed again (7; for a site any node added, removed or changed, not only the dialled one; for a VPN any change of its inputs, a removed pin included) loses the mark, one that keeps its result keeps it, a kept hold published as a refusal past its lowered deadline clears it, and a re-evaluation never sets it, having no samples; (7) a watchdog round never sets it (no answers, no current readings), and its `Unresolved` result clears it; (8) an `N` beside a refusal sets nothing: a run begins with a dial; (9) a pinned VPN never conflicts; its mark is set like any other and lost when the pin is removed; (10) the mark is store state only, not in `internal/model`, the snapshot or `/status`: the outcome of the pure rule says "not settled" to the store, and the ERROR of E43 then names the held target as "none: refused at once, the pair was not seen as active and standby". Consequences beyond the staggered start (SC65 variants A and B and the `dr` table: served for one round, the detection time of `rise` 2, then refused; before, held for `hold` first): a node unreachable for the whole run that then answers active is refused at once (SC65 variant C; SC66 and SC67 for a conflict that comes back after its episode closed, where a1 was held again before; SC27 when a reload points a2's probe address at a1); a VPN that is not replicated, served while the other site was unread, is refused at once when that site answers (SC39); and in `dr` mode a site that returns still active (SC35) gives `dr-conflict` at once, with no hold of the promoted site, when its VPN reads `Up` in the round that confirms its node and the VPN was refused with `signal-lost` before the promotion (a loss longer than the hold) or the proxy started during the loss; with one round that reads the returning site as other than `Up`, or with a promotion while the lost site was still held and no `dr-conflict` round before its kept `Up` ended (SC34 with P before 21, SC47, SC51), the hold is as before | The hold is for a pair the proxy has seen as active and standby (the human, H41): only then does "originally active" carry knowledge of which side was the settled one. A side that was served only because the other was not confirmed yet carries none. Every consequence is a refusal that comes earlier, never a dial that lasts longer, so the change fails closed. The human accepted the consequences on 2026-12-23. Those that change a published scenario are (2), (6) and the clearing by every refusal; the other option for the last, a mark that survives refusals as the previous target of E33 does, would keep the hold in SC35, SC66 and SC67 and would hold for a pair seen long ago. Put to the human: whether the returning site of SC35 without a hold is acceptable; whether a booting broker reads the VPN `Up` before its node is confirmed is not measured (U10) |
| E65 | Panic line rate-limited per listener (2026-12-20; H43; WO-08b, 6.1, E60). The ERROR line written when a connection path panics is rate-limited per listener through the shared `model.LogLimiter` (key `panic|<bind>`, one line per window, the same one-minute window as the other limited lines). Panics inside the window still end only their own connection, with the abortive close, but are counted, and the next line written carries that count as `suppressed`. The limiter cannot report what it held back, so the listener keeps the count itself; a panic moves no counter or metric | A bug that every connection meets would write one stack per connection, thousands a second at the connection cap. The human agreed to the agent's recommendation (H43) |
| E66 | Lab capture tool (WO-04; 4.1, 6.7, `lab-spike.md`; independent review of 2026-12-22). `internal/probe/labexport.go` re-exports the two request bodies, the path, the page cap and the cookie check, so the tool sends what the prober sends and no check is copied. Every node has its own loop: a run is numbered by its tick, a tick that passes while that node's run is still going is dropped, `-for` bounds the elapsed time, and the manifest lists the run numbers made per node (`node_runs`). One manifest per run of a mode (`<start>_<mode>_manifest.json`). `-config`, `-out`, `-dump`, `-map` and `-in` take absolute paths. The mask (the password and the Basic token, not the user name) runs before any cut and on every stored text, and a capture exchange carries `masked`, the number of replacements, when the mask altered it. `scrub` matches every form a stored file holds (as written, XML-escaped, JSON-escaped; host names without regard to case), refuses a `-out` that is not empty or is a directory of `-in`, follows no link and writes no file that still holds a real text. `sni-listen -dump` never overwrites a fixture. The `count` request is `count` followed by `num-elements` (`facts.md` F-X5) | The review found that one silent node stalled the sampling of every node and that the three probes overwrote each other's manifest; both would have lost the timings the lab run is made for. A stored exchange must say when it is not the broker's own text, because a lab password that is also a common word is replaced wherever it occurs |
| E67 | Config (WO-06; 3, 7, 9). The config hash covers the bytes of the config file only; no credential or CA file content goes into any value that is shown. A config needs at least one listener, and an `sni` block needs a route or a default. `sni.default` written as a scalar names a site; the route names are `main`, `sni-<i>` and `sni-default`. A YAML null is an unset key. A file over 1 MiB is refused. `--config` may be a relative path. `Parse` returns warnings and opt-ins for the caller to log (the package has no logger). The "one broker" message is given in mode `ha` only; a `dr` config with one site gets the site-count error. A problem with no single value (the whole file, a block where one value stands) prints `(value not shown)`. The wording of the `check-config` output is the agent's. After the independent review of 2026-12-22: a null list entry and a null key are refused (the decoder would drop them without a word, so `allow_sources: [~]` loaded as "all sources"); anchors, aliases and merge keys are refused everywhere; after a repeated key or a wrong shape the rules are not run on the block the decoder emptied; bind uniqueness compares sockets, not text, and a wildcard bind is refused next to any other address on its port, the admin bind included (a wildcard `Listen` on network `tcp` opens one dual-stack socket); the identity of a listener in `Diff` stays its bind as written, so a respelled wildcard bind is a removal plus an addition and needs a restart; the config, the credential files and the CA file are read by one bounded reader (a regular file of at most 1 MiB) | `/status` shows the hash, and a SHA-256 over known config bytes and a short password can be guessed offline; a reload re-reads the credential files in any case (4.1, E22). A proxy with no listener serves nothing, which is a misconfiguration to refuse at load, not to run with |
| E68 | Metrics, admin endpoint, logging (WO-12; 9, 10, 11). The logging setup lives in `internal/admin` (`logging.go`), because the import table has no row for a logging package; it validates, holds and applies `log.connections` at a reload, and the levels of the lines stay in `proxy`. `admin` takes `/metrics` as an `http.Handler`, so only `metrics` imports client_golang. A bad metric call (an unknown id, a wrong label count, a value outside the fixed list, a negative or NaN amount, invalid UTF-8) is dropped and reported to a hook, never a panic or a new series. `/healthz` is stale beyond `10 * interval` and answers 200 while no heartbeat is registered. The admin server matches exact paths, so it never redirects, and ends with `Close` when its context ends. `/status`: times in RFC 3339 UTC, ages in whole seconds, the metric words for verdicts and values, the key `mate_router_name`. The test of the full snapshot asserts every field of 9 by its JSON path; only the initial snapshot has a byte-for-byte golden. After the independent review of 2026-12-22: the watchdog wakes at least once per interval, so its heartbeat stays inside `10 * interval` for every legal `fall`; `target_changes` in `/status` is filled by `app` from the recorder (E69) and not by `proxy`; `reload_total` is exported at 0 from the start; `OPTIONS *` answers 405 and the pprof paths never redirect; one `/status` answer is built from one snapshot; after a step of the system clock the printed tick times and the two hold timestamp gauges are off by the step until a restart, which `docs/operations.md` says (the seconds left and the ages stay right) | No change to the import rules was needed. A golden of the full snapshot could not be written by hand with certainty; the field-by-field test pins the same content |
| E69 | App wiring, startup, self-checks (WO-13a; 3, 8, 9, 11, 12). `app.Process` holds every OS seam; there are two clocks: `Clock` for the control plane (log time, rounds, store, heartbeats, the registry's close spread, the bound of the stop, and the time at which the connection path judges a route's outcome, since `valid_until` and the holds are stamped on it: `proxy.HandlerOptions.DecisionClock`) and `WallClock` for the socket deadlines and what is measured against them (accept loops, the handshake deadline, the dial budget, the relayer), because socket deadlines are absolute wall times. The start is a list of named stages, each registering its teardown; a failed start and the stop run them last first, so a failed bind leaves nothing open. The admin endpoint is served on a context that outlives the run's, so `/readyz` can say `draining` during the stop, and is bound before the listeners. The round results go straight to `Store.Apply` (serialised by its mutex, never blocking), not through a channel. The state store owns the target-change line and `route_target_changes_total`; `app` wraps the recorder to count the same event for the `target_changes` of `/status`. The two named opt-in gauges are set from the config booleans at each start, with one WARN per opt-in; `build_info` and the last-load timestamp are set at start; `transparent_listeners` is left to WO-22, since the config refuses `upstream_source: client` until then. A file descriptor limit that cannot be read is a WARN in both `fd_check` modes (the check cannot say the limit is below the budget); a hard limit below the budget fails the start only with `enforce`. The port-range warning uses the global cap for a standard-only config and the mixed rule of 8 otherwise. `healthcheck` reads only `admin.bind` (`config.AdminBind`: the key without the strict rules, the default applied, the value held to the validation gate), so a mistake in another key does not make a running instance unhealthy, and calls `/readyz` there, a wildcard or empty host mapped to the loopback address of its family. The self-checks run before the startup summary, which carries their results (the hard fd limit and the need, the port range, the pipe probe, `somaxconn`, `GOMEMLIMIT`, `GOMAXPROCS`) and the names of the opt-ins in use, so the one line every `log.level` shows records them; their WARN lines stay and follow the summary. A SIGHUP is a reload trigger (E71); it never ends the process. The CA file is read through the same file seam as the credential files (`probe.Deps.LoadCA`). `internal/admin` gains `Logging.Base()` (the logger without a `component`, since `probe`, `state`, `proxy` and `admin` add their own) | The design named the order and the checks but not these seams; each reading keeps a failure loud at start, a stop bounded, and the metrics, log and `/status` counting each event once |
| E70 | Shutdown and drain (WO-13b; 8, 7, 9). The sequence of 8 runs on the control clock in `internal/app` (`stop.go`) and every cause of a stop (a signal, a cancelled context, the end of the admin endpoint) runs the same one; only the exit code differs. Step 1 sets the flag that says shutdown has started (the one `/readyz` reads as `draining`; every reload trigger is a logged no-op against it, and step 1 waits for a reload in flight, E71). Step 2 waits `pre_stop_delay` with the accept loops, the probe rounds and the state store running. Step 3 closes the listening sockets and waits, bounded by 10 s, for the accept loops to end (not for their connections). Step 4 waits up to `drain_timeout` for the open connections and ends at once when none is open. Step 5 calls `registry.CloseAll(close_spread)` (the registry is on the control clock, so the spread is tested on the fake clock). Then the rest comes down in the reverse of the start order: the probe rounds, the admin endpoint and the sockets run until step 5 is over, so `/readyz` and `/metrics` can be read during the drain. A setting of `0s` skips its wait without a timer. Agent defaults for what 8 leaves open, each overruled by the human at will: (1) after the spread, the wait for the stopped connections to end is bounded by 2 s on the control clock; what is still open then is the remainder that 8 names (most likely a peer that reads slowly or not at all): one WARN with the count, the process ends, and this alone does not make the exit code non-zero; a piece of the process itself that does not end (the reload in flight, the reload triggers, an accept loop, also that of a listener which a reload removed (E71), the admin endpoint, the probe rounds) is an ERROR and exit code 1, each bounded by 10 s; only SIGKILL ends a long drain early; (2) a further SIGINT or SIGTERM while the shutdown runs is one INFO line naming the step in progress and changes nothing, as design 7 does for a reload trigger; (3) each step is one INFO line (component `app`, attribute `step`) with the setting applied and the figures: connections open at the start of the drain, how many ended during it, how many the spread closed, how many were still open at the end; (4) the accept loops' heartbeats are no longer watched by `/healthz` once step 3 has ended the loops on purpose, so a drain of up to 1 h cannot turn the liveness probe stale (`10 * interval`); the round runner and the watchdog keep beating. A start that fails half way still closes its connections and waits for them as in WO-13a | 8 fixed the order and left the bound after the spread, a repeated signal, the log content and the liveness during a long drain open; each reading keeps the stop bounded, the exit code about the process itself and the operator told what each step did |
| E71 | Hot reload (WO-14; 7, 4.1, 4.2, 8, 9). Agent decisions, each overruled by the human at will: (1) Triggers come through seams of `app.Process`: `Reload` delivers SIGHUP (`OSProcess` catches it instead of ignoring it); a file watcher runs on the control clock when `reload.watch_interval` is set, and a reload that changes the interval turns it on, off or to the new period. One goroutine takes every trigger, so reloads are serialized; the triggers that wait during a reload are drained into one further attempt; a SIGHUP always makes a full attempt. (2) The watcher hashes the config file and every file it references (the two credential files, the CA) with SHA-256 in memory only: never logged, never in `/status`, a metric or an error; the digest that the operator sees stays `config.Hash` over the config bytes (E67). A change must be seen by two consecutive polls with the same digest (the first says so at DEBUG); a file that cannot be read during a poll is one WARN under a constant limiter key. While the config file on disk is the one in force, such a poll is neither a change nor an attempt and counts as unequal to the last; so does a poll that cannot read the config file itself, or finds it over 1 MiB, whatever it held before (there are no bytes to hash, so this stays a WARN only). When the config file differs from the one in force, a named file that cannot be read enters the digest as a fixed marker, so two equal polls start an attempt, which is rejected like any other (7: any error rejects the reload); a config that arrives before its separately mounted secret therefore gives one counted rejection and is accepted when the file appears. The watcher does not try a rejected digest again until a poll has seen another one, and then forgets it. A digest taken before the files are read is the one remembered, also the one of the start, so a change during a read is a change at the next poll. Once shutdown has started the watcher does not poll and its ticker stops. (3) A rejected reload changes nothing; the full error list is one ERROR line; `reload_total{result="rejected"}` goes up; `/status` `reload` shows result, time and `config_hash`, the hash of the rejected file (additive field `ReloadStatus.ConfigHash`, `reload.config_hash`), never content or the errors. A file that could not be read or did not parse has no hash, in the line or in `/status`: it may hold a pasted secret, and a hash over otherwise known bytes can be guessed offline (E67). `/status` reads its header, snapshot and listener statuses again, three times at most, while the config hash or the snapshot changes under it. (4) Validation order: read, parse, read the files, `config.Diff` (a change of `mode`, `group`, `admin.bind` or `admin.pprof` is rejected naming the keys and the restart), the bind conflicts, the self-checks against the new limits (`enforce` rejects). A bind that is added while a bind that opens the same socket is removed (a respelled wildcard, or a specific address under a wildcard on one port: `config.SocketsConflict`) is rejected naming both and the restart, not with the OS error. (5) The commit cannot fail: prepare calls `state.Settings.Validate` and compares the mode (the store's two refusals), `admin.LogConfig.Validate` (the one refusal of `Logging.Apply`), `probe.Prober.Prepare` (reads the files and builds the set, so `Apply` reads nothing; its only error is a prober that is closing, and it can wait for a round runner that is stuck reading a credential file, which step 1 does not wait for beyond its bound), and builds the accept loops of the new sockets with `proxy.NewListener` (options checked), started at the commit with `Start`. The commit discards those errors explicitly, with a comment, and has no error branch. (6) The config and its hash are one atomic pointer; the route tables carry their settings (limits, keepalive, `log.connections`, topology) and swap as one pointer. The connection path reads those tables and the state store's snapshot, which follows later in the commit; a connection whose route selects another VPN or target than the snapshot's route, or whose node the snapshot describes otherwise than the tables, is refused with `starting` (E52). Commit order: tables, config, state store, accept loops of the new sockets, close of the removed ones (their connections go on), then what cannot block: log settings, heartbeats (an accept loop's is named `accept-<bind>`, the socket identity of 7), the registry's listener set (the `connections_open` series of a removed listener goes once its count is 0), a wake of the accept loops (so a lowered `probes.interval` keeps `/healthz` fresh: the loops read `IntervalFunc`), the warnings of a load; then the hand-over of the probe set (`Prober.Apply`, which wakes the watchdog), and last the load gauges, the counter, the status and the summary, which say that the commit is over. The close of the removed sockets waits for their accept loops at most 10 s for all of them together: one WARN, the reload goes on, and the stop waits for them again. A hand-over that lasts longer than 10 s is one ERROR and the wait goes on. (7) Shutdown step 1 sets draining and then waits for a reload in flight, at most 10 s on the control clock, before it reads the `shutdown` settings. When the bound runs out, exactly one of the two wins under one small lock: an attempt that has not begun its commit is abandoned (it releases what it bound, changes nothing, logs one WARN), and a commit that has begun is waited for, leaving only the hand-over to the round runner behind if that does not answer; it is an ERROR and exit code 1 when the attempt was abandoned or the hand-over was left behind. Accepted: a shutdown whose bound ran out before the commit reached the hand-over leaves it behind at once, so a round runner that is only a moment late is reported the same way. The wait for the reload triggers (a poll stuck reading files) and for the probe rounds in the teardown are bounded the same way. An attempt that starts after it logs `reload trigger ignored: shutdown has started` and does nothing. (8) One INFO line `reload accepted` per accepted reload (trigger, listeners added, removed and changed, `topology_changed`, nodes whose identity changed, old and new hash); the startup summary is not written again. The opt-in and config warnings and the last-load gauge are written at each accepted reload | 7 named the three steps and the table but not the seams, the digest scope, the retry memory, the rejection's `/status` content or how the commit stays infallible; each reading keeps the secrets out of every output, the running state intact on a rejection and the connection path on one atomic load |
| E72 | Role-targeted listeners (WO-16; 3, 5, 9). Agent decisions, each overruled by the human at will: (1) A listener's own `target` beside its `sni` block is a load error, whatever it says, the default selector written out included; the routes do not inherit it. The error says "write target on each route and on sni.default". An empty `target` block, or one with null values, is not written. (2) `site: standby` in `ha` mode is a load error: 5 says that a `standby` site selector needs a replicated VPN, and `ha` mode has none. The store still refuses such a route with `standby-unavailable` (R23 row 4), as a guard that no config reaches. (3) One mistake is one error line: in a group with one node at each site `active/standby` on a pinned VPN gets the error of the group and not also that of the pin; a `target` beside `sni` is not judged further. (4) The notice of a selector other than the default is an INFO line, `config notice` of the component `startup`, at every start and every accepted reload, and a `notice:` line of `check-config`. It names the key path, the selector and the broker behaviour of 5. On a replicated VPN in a group of 2 + 1 nodes the notice of a role selector with `node: standby` also names the one-node site and `standby-unavailable`. The config package returns the notices (`Config.Notices`), as it does the warnings (E67) | (1) The key was validated and then dropped, so once other selectors are accepted a listener that says `standby` would send its clients to the active node without a word; with inheritance a route's own `target` would have to say which of its two keys it overrides. (2) A route that can never be served is a mistake at load, as for a pinned VPN (E30). (4) The operator chose the selector: nothing is wrong and nothing is to be done, so it is no WARN, and `log.level: info`, the default, shows it |
