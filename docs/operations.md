# Operations

What the operator sees and does: the admin endpoint, the metrics, the
logs, and what to do about each refusal, reject and dial error. The design
is `docs/plan/design.md` (sections 9 and 10); the meaning of the routing
states is in `docs/behaviour.md`.

`internal/admin` and `internal/metrics` hold the code. The test
`TestOperationsDocNamesEveryMetricAndReason` (`internal/admin/docs_test.go`)
fails when a metric name or a reason that `internal/model` lists is not
written here in backticks, so a new id needs an entry in this file.

## The admin endpoint

Plain HTTP, read-only, on its own listener (`admin.bind`). Only `GET` and
`HEAD` are served; any other method gets 405 with `Allow: GET, HEAD`, and
any other path gets 404, both with a fixed one-line JSON body that never
repeats the request. The server runs under read-header (5 s), read (10 s),
write (60 s) and idle (60 s) timeouts and a 16 KiB header limit, so a slow
client is cut. Every response carries `Cache-Control: no-store` and
`X-Content-Type-Options: nosniff`.

The standard runtime examples never publish the admin port
(`deploy/compose/`, `deploy/quadlet/` and `deploy/kubernetes/`; how to deploy
them: `deployment.md`), and the design has the transparent ones bind it to a
loopback or a management address. A
wildcard `admin.bind` is refused by the config check while a listener has
`upstream_source: client`, and only then.

| Path | Answer |
| --- | --- |
| `/healthz` | Liveness. 200 `{"status":"ok"}`, or 503 `{"status":"stale","stale":["rounds"]}` naming each heartbeat older than 10 probe intervals: `rounds` (the round runner), `watchdog`, and `accept-<bind>` for each accept loop (by the bind, so a rename or a swap of listeners keeps it). It never depends on a broker. |
| `/readyz` | Readiness. 200 `{"status":"ready"}`, or 503 `{"status":"not-ready","reasons":[...]}` with `listeners-not-bound`, `warming-up` and `draining`. It does not depend on any route being resolved, so a broker failover does not empty a Kubernetes Service. |
| `/status` | The state as JSON, `schema: 1` (below). |
| `/metrics` | Prometheus text format (below). |
| `/debug/pprof/` | Only when `admin.pprof` is true, which the config allows on a loopback bind only. Absent (404) otherwise. |

`solace-proxy healthcheck [--config <file>]` reads `admin.bind` from the
config and calls `/readyz` there, with a 5 s limit, no proxy from the
environment and no redirect followed. A wildcard or empty host is called on
the loopback address of its family. It reads that one key only: a mistake in
any other key (an edit that waits for the next start) does not make a running
instance unhealthy, and the exit follows `/readyz`. Exit codes: 0 when the
answer is 200 (it prints `ready`), 1 when the endpoint cannot be reached,
answers anything else, the file cannot be read or is not YAML, or `admin.bind`
itself is invalid (the message on stderr names the URL and what it saw), 2 for
a bad command line. The image has no shell, so Compose and quadlet health
checks use it.

### /status

The document is indented JSON. Times are RFC 3339 in UTC; `seconds_left` and
`age_seconds` are whole seconds read at the moment of the request. A field
that has no value is left out, except where a field says `null`. Ticks, and
the deadlines counted from them, are scheduled on the monotonic clock: after
a step of the system clock their printed times, and the two hold timestamp
gauges, are off by the step until the process restarts, while `seconds_left`
and `age_seconds` stay right. The `listeners` part is decided at the moment of the request;
the rest is the last published round. When the round or the `config_hash`
changes while the answer is being put together, it is read again, at most three
times in all.

- Header: `schema`, `version`, `commit`, `instance` (the host name read once
  at start), `mode`, `group`, `ready`, `readiness` (`listeners_bound`,
  `warming_up`, `draining`), `config_hash`, and `reload` (`result`, `at` and
  `config_hash` of the last reload; empty before the first). The
  `reload.config_hash` is the SHA-256 of the config file that the reload read,
  also of a rejected one; it is left out when the file could not be read or did
  not parse, because such a file may hold a pasted secret. No error text is
  shown: the error list goes to the log, because it can name credential file
  paths.
- `round`: `number`, `tick`, `synthetic`, `published`, `valid_until`.
  `semp_outage`: `in_force` and the failure class per node.
- `nodes[]`: identity (`site`, `name`, `host`, `probe_host`, `semp_scheme`,
  `semp_port`) and the cached `addresses` (`host`, `probe_host`, `last_good`,
  `last_error`); `role`, `primary_activity` and `backup_activity` as read;
  `mate_active` (null when unreadable) and `mate_router_name`, for display
  only; the latest `sample` with its `sample_detail`, the `verdict` and the
  `suspect` flag; `requests[]`, one per request kind (`redundancy`,
  `message-vpn`), with the `result` class of the last request, its
  `duration_ms` and its `age_seconds`; `backoff_until` (the auth backoff
  deadline); in `dr` mode `readings[]`, one per configured VPN: `local_status`
  text, `down_reason`, `value`, `current` or kept, `age_seconds`, `kept_until`.
- `sites[]`: `result` (`resolved`, `held`, `unresolved`), `state` (the metric
  word), `reason`, `resolved_node`, `standby_node`; while held a `hold` with its
  `cause` (`signal-lost` or `ha-conflict`), `until` and `seconds_left`; an open
  `conflict_episode` with `opened`, `deadline`, `seconds_left` and `held_node`.
- `vpns[]`: `values[]` per site (`value`, `node`, `kept`, `kept_until`),
  `result` (`state`, `active_site`, `standby_site`, `reason`, `detail`; while
  conflict-held `conflict_held`, the held picture, `deadline` and
  `seconds_left`), an open `conflict_episode`, the four `slots[]` with their
  outcome, and `absent`.
- `listeners[]`: `source_mode` (`proxy` or `client`) with the `topology` next
  to it, `open`, and `routes[]` with the `outcome` (`state`, `kind`, `node`,
  `reason`, `deadline` with its `cause`, `detail`) and `counters`
  (`connections`, `refused`, `target_changes`).

No secret and no credential file path is ever in the document. Broker text
(role, activity, status, `down-reason`, router name) is
cut to 256 bytes with invalid UTF-8 replaced, and every string is escaped by
the JSON encoder.

## Metrics

Label values are validated config names (site, node, listener, route, VPN) or
fixed words. A call whose label values are not in the fixed list of their label
(or have the wrong count) is dropped by the recorder and reported to the drop
hook that `app` wires to a rate-limited WARN; broker text and client input
never become a label value. Label values are escaped as the
exposition format requires (backslash, double quote, line feed). The registry
also carries the Go and process collectors (`go_goroutines`,
`go_memstats_*`, `process_resident_memory_bytes`, `process_open_fds`,
`process_max_fds`). `process_open_fds` against `6 * connections_open` shows
whether splice is in use.

The series of the counters and of the histogram for a listener, node, site or
route that a reload removed stay exported until the process restarts.
`connections_open` of a removed listener is removed when its count reaches 0.
Gauges of the state store (sites, VPNs, routes, nodes) are forgotten at the
reload.

| Metric | Labels | Meaning |
| --- | --- | --- |
| `solace_proxy_build_info` | `version`, `commit` | Always 1. |
| `solace_proxy_probe_total` | `site`, `node`, `probe`, `result` | SEMP requests per round and request kind. |
| `solace_proxy_probe_duration_seconds` | `site`, `node`, `probe` | Histogram of the whole request, pages included; buckets 0.005 to 30 s. |
| `solace_proxy_probe_malformed_items_total` | `site`, `node` | Malformed items skipped in SEMP replies. |
| `solace_proxy_probe_auth_backoff` | `site`, `node` | 1 while probes of the node back off after rejected credentials. |
| `solace_proxy_semp_outage` | none | 1 while SEMP fails on every node. |
| `solace_proxy_node_ha_verdict` | `site`, `node`, `verdict` | 1 for the node's current verdict. |
| `solace_proxy_crosscheck_total` | `site`, `check` | Consistency checks that found a contradiction. |
| `solace_proxy_site_ha_state` | `site`, `state` | 1 for the site's current state. |
| `solace_proxy_site_hold_until_timestamp_seconds` | `site` | End of the hold as a Unix time; 0 when none. |
| `solace_proxy_vpn_site_value` | `vpn`, `site`, `value` | 1 for the VPN's current value at the site. |
| `solace_proxy_vpn_site_value_kept` | `vpn`, `site` | 1 while the value rests on a kept reading. |
| `solace_proxy_vpn_state` | `vpn`, `state` | 1 for the VPN's current result. |
| `solace_proxy_vpn_conflict_hold_until_timestamp_seconds` | `vpn` | End of the conflict hold as a Unix time; 0 when none. |
| `solace_proxy_vpn_absent` | `vpn` | 1 while the VPN is absent from the reply of every node. |
| `solace_proxy_route_state` | `listener`, `route`, `state` | 1 for the route's current state. |
| `solace_proxy_route_target_changes_total` | `listener`, `route` | Changes of the node a route dials. |
| `solace_proxy_connections_open` | `listener` | Connections open now. |
| `solace_proxy_connections_total` | `listener`, `result` | Connections accepted past the source checks. |
| `solace_proxy_connection_rejects_total` | `listener`, `reason` | Connections reset by the proxy. |
| `solace_proxy_dial_errors_total` | `listener`, `reason` | Failed dials to a node. |
| `solace_proxy_closed_connection_bytes_total` | `listener`, `direction` | Bytes relayed, added when a connection closes; not a throughput gauge. |
| `solace_proxy_sni_peek_total` | `listener`, `result` | SNI peeks by result. |
| `solace_proxy_reload_total` | `result` | Reloads: `ok` or `rejected`. |
| `solace_proxy_config_last_reload_success_timestamp_seconds` | none | Time of the last successful load. |
| `solace_proxy_tls_verify_disabled` | none | 1 while `insecure_skip_verify` is on. |
| `solace_proxy_semp_plaintext` | none | 1 while SEMP probes run over plain HTTP (`scheme: http`). |
| `solace_proxy_transparent_listeners` | none | Listeners that dial from the client address. |

Fixed label values:

- `probe`: `redundancy`, `message-vpn`. `result` of `probe_total`: `ok`,
  `pending`, `backoff`, or a failure class: `timeout`, `connect`, `tls`,
  `auth`, `redirect`, `http`, `execute`, `parse`.
- `verdict`: `unknown`, `active`, `not-active`, `excluded`.
- `check`: `same-role`, `active-vpn-not-up` (WARN and INFO only), `inactive-vpn-up`,
  `site-two-nodes-up`.
- Site `state`: `resolved`, `held`, `conflict-held`, `ha-conflict`,
  `signal-lost`, `none-active`. `value`: `up`, `standby`, `not-up`, `none`.
  VPN `state`: `resolved`, `conflict-held`, `ha-conflict`, `dr-conflict`,
  `signal-lost`, `none-active`, `vpn-not-up`. Route `state`: `dial`, `held`
  or a refusal reason.
- `connections_total` `result`: `relayed`, `rejected`. `sni_peek_total`
  `result`: `matched`, `no-sni`, `unknown-sni`, `not-tls`, `timeout`.
  `direction`: `to-upstream`, `to-client`.

A hold is active while `site_ha_state{state="held"}` or
`{state="conflict-held"}` is 1, or `vpn_state{state="conflict-held"}` is 1;
the time left is the hold timestamp minus `time()`. A conflict hold adds no
reset reason: it serves, and its refusal keeps `ha-conflict` or
`dr-conflict`.

### Refusal reasons

A refusal accepts the TCP connection and resets it at once, counted in
`connection_rejects_total` under the reason; established connections are
never touched. The route `state` carries the same word.

| Reason | Meaning | What the operator does |
| --- | --- | --- |
| `starting` | Warm-up: for the first `max(rise, fall)` published rounds after a start (3 to 5 s at the defaults) a route that does not resolve to a dial resets with `starting`, whatever its own reason would be; a route that resolves is served at once. Also the routes of a VPN that a reload added, until the first round after that reload. Also, once, a connection that was being accepted while a reload committed (usually one still sending its ClientHello), when its route is gone, is new, or now selects another VPN or target, or when the node it would be dialled to changed identity; the next attempt is routed by the new config (see Reload). | Nothing; `/readyz` answers `warming-up` until warm-up ends, and from then on the route shows its own reason (`signal-lost`, `none-active`, ...). Failed and watchdog rounds count, so unreachable brokers do not prolong it: a `starting` that lasts means that no round is published at all; check `/healthz` and the log of the round runner. |
| `signal-lost` | The target was silent longer than the hold, or the snapshot is older than `valid_until`. | Check SEMP on the node: credentials, TLS, the management path, the SEMP port. `probe_total` by result names the class (`auth`, `tls`, `timeout`, `connect`). |
| `none-active` | Every node of the site answers but none is active, or no VPN site is active. | A failover is running or the pair is down; check the brokers. Clears when a node is confirmed active. |
| `ha-conflict` | Two nodes of one site answer as active (or the held target ran out of time). | Fix the broker HA pair; this is a broker fault. See the conflict log lines below. |
| `dr-conflict` | A replicated VPN is up at both sites. | Disable or demote the VPN at one site. See the conflict log lines below. |
| `vpn-not-up` | The VPN is not up at the active site (or at the pinned site). | Enable the VPN at the site. If the VPN is missing from every reply, `vpn_absent` is 1: check the SEMP user's access and the VPN name. |
| `standby-unavailable` | A route asks for a standby that is not there now: the site has no standby node (its other node is not confirmed `not-active`, the site has one node, or the site is in an HA conflict round), or the VPN has no standby site (the other site does not read it `Standby`, or that reading has ended). | Check the other node of the pair in `/status` (`verdict`, `standby_node`) and, for a standby-site route, the VPN's value at the other site. A standby slot that can never be provided is refused when the config is loaded; in a group with a two-node and a one-node site a `node: standby` route refuses like this while the one-node site is the one selected, which is expected. |

### Reject reasons

`connection_rejects_total` also counts the reasons of the accept path. The
seven refusal reasons above are rejects too.

| Reason | Meaning | What the operator does |
| --- | --- | --- |
| `source-denied` | A client outside the listener's `allow_sources`. Counted only here, never in `connections_total`; it takes no slot and causes no dial. The proxy sees the last hop's address, so behind a NAT or a load balancer the list sees the forwarder. | If the client should be served, add its network (or the forwarder's) to `allow_sources` of that listener and reload. If not, nothing: the list is working. A burst from an unknown address is a scan or a misrouted client. |
| `source-not-routable` | A transparent listener got a loopback or link-local client; such a source cannot be used off-host. | Point local clients at a standard listener. |
| `cap-global` | `limits.max_connections` reached. | Raise the cap (and the file-descriptor limit with it) or find the client that opens too many. |
| `cap-listener` | The listener's `max_connections` reached. | As above, for that listener. |
| `cap-source` | One client address reached `max_per_source` (clients behind one NAT share it). | Raise `max_per_source`, or find the client that leaks connections. |
| `peek-slots` | All SNI peek slots of the listener are busy. | A flood of slow handshakes; check the clients and `peek_timeout`. |
| `dial-slots` | All dial slots of the node are busy (`max_dials_per_node`). | The node is slow to accept; check it. |
| `peek-timeout` | The client sent no complete ClientHello within `peek_timeout`. | Check the client and the network; a port scan looks like this. |
| `not-tls` | The client did not speak TLS (a malformed hello, a close during the peek, more than 66 KiB without a hello). | The client talks plain text on a TLS listener; fix the client or the port. |
| `no-sni` | TLS without an SNI and `no_sni: reject`. | Set the SNI in the client, or set `no_sni: default`. |
| `unknown-sni` | An SNI that no route matches and `unknown_sni: reject`. | Add the route, or correct the client's host name. |
| `handshake-timeout` | The handshake deadline ran out before the dial finished. | The node is slow or blackholed; check the dial errors and the node. |
| `dial-failed` | The dial to the node failed; the dial error reason says why. | See the dial errors below. |

### Dial errors

`dial_errors_total` counts each failed address; a connection with a failed
dial is also one `dial-failed` reject.

| Reason | Meaning | What the operator does |
| --- | --- | --- |
| `refused` | The node refused the connection. | The broker is not listening on that port; check the service port and `backend_port`. |
| `timeout` | The dial timed out. | A firewall drops the packets, or the node is down. On a transparent listener the return route from the broker to the client network must pass through this host. |
| `port-exhausted` | No local port is free for the connection (`EADDRNOTAVAIL`). | Widen `ip_local_port_range`, lower the connection count, or move to a transparent listener. |
| `other` | Any other error; the errno is in the log line. | Read the log line. |
| `transparent-denied` | The socket option of a transparent dial was refused (`EPERM`): the process lacks `CAP_NET_RAW`. | Grant `CAP_NET_RAW` as the example for that runtime does. |
| `no-address-family` | The client's address family has no node address, or the family is unusable. | Give the nodes an address of that family, or serve the client from a standard listener. |

## Role-targeted routes

A route goes to the active node of the active site unless its `target` says
otherwise (`docs/configuration.md`, Target selectors). The proxy only picks the
node and copies bytes. Whether that node lets the client in is the broker's
decision, and a standby node or a standby VPN refuses most clients.

| Selector (`site/node`) | Use it for | What a client meets on the broker |
| --- | --- | --- |
| `active/active`, the default | Messaging | Normal service |
| `standby/active` | Clients whose client profile sets `allow-clients-when-standby`; monitoring and SEMP of the DR site while the active site is up | The standby VPN rejects every other client at login. An allowed client has limited rights: direct publish and subscribe, no guaranteed publish, no endpoint create or modify, consume only from endpoints with ack propagation disabled |
| `active/standby`, `standby/standby` | Management of the HA-standby node (SEMP, monitoring) | The standby node rejects messaging connections |
| `<site>/active` | Consumers or management that belong to one site; a VPN with `pinned_site` when the route is to stay open whatever the VPN reads; management of the DR site that must work while the active site is down | Normal service while the VPN is active at that site; otherwise as `standby/active` for a standby VPN, and a login to a VPN that is down fails |
| `<site>/standby` | Management of that site's HA-standby node | The standby node rejects messaging connections |

Not confirmed on a broker yet, so do not build on it (`docs/plan/facts.md`):

- What the rejection looks like. The documentation gives `403 Replication Is
  Standby` for a login to a standby VPN over SMF only; web transport, MQTT, AMQP
  and REST are open, and so is what a standby node does with a TCP connection:
  refuse it, accept and close it, or reject the login (F-D5, F-H10, U5). What
  a login to a VPN that is shut down gets is open too (U12); `503 Message VPN
  Unavailable` is known from a community report only (F-D5). When
  the node refuses the connection itself, the proxy counts `dial-failed`; after
  an accepted one, `connections_total` counts `relayed`, although the client was
  rejected.
- Whether the broker closes an open connection when its node or its VPN becomes
  standby. For a VPN the documentation says that it disconnects every client
  except the allowed ones and differs on those; for a node nothing is stated
  (F-D5, U14). The proxy never closes it.
- That a VPN reads `Down` on an HA-standby node (U23). No route depends on it:
  the proxy does not check the VPN on the node that a standby selector picks.
  If a standby node reads the VPN `Up` or `Standby` all the same, the
  cross-check `inactive-vpn-up` logs a WARN, and an ERROR after `fall` rounds
  in a row.

How the routes follow the brokers:

Every route by VPN rests on the active site of the VPN, the `site: standby`
routes included: without an active site the proxy does not know which site is
the standby. So a `site: standby` route stops when the active site fails,
although its own site is healthy. For management of a DR site that must work
then, use `<site>/active`.

| Event | What a new connection on the route gets |
| --- | --- |
| HA failover at the active site of the VPN, or at the site a `<site>` route names | A `node: standby` route of that site goes to the node that is no longer active. While no node of the site is confirmed active: reset, `none-active` (a route by VPN also `vpn-not-up`) |
| HA failover at the standby site of the VPN | The `site: standby` routes: reset, `standby-unavailable`, until the new node is confirmed active; then `standby/active` goes to the new active node and `standby/standby` to the old one. The active site stays served |
| DR switchover of the VPN | A `site: standby` route goes to the site that was active. In between: reset, `none-active` while both sites are standby, `vpn-not-up` while the VPN is still coming up. A `<site>` route stays |
| The standby node does not answer SEMP | A `node: standby` route: reset, `standby-unavailable`, after 3 to 6 s at the defaults and until the node answers again. There is no hold for a standby node |
| The active node of the active site, or of the site a `<site>` route names, does not answer SEMP | The `node: standby` route of that site is held as the default route is, then reset, `signal-lost`. The `site: standby` routes of the VPN too, although their own site answers |
| HA failover or HA conflict at the active site | The `site: standby` routes follow the VPN: reset, `vpn-not-up` then `none-active`, during the failover; in a conflict held, then reset, `ha-conflict` |
| The active node of the standby site does not answer SEMP | The `site: standby` routes are held as the default route would be, then reset, `standby-unavailable`. The active site stays served |
| Two active nodes at the active site or at a named site (HA conflict) | A `node: standby` route of that site: reset, `standby-unavailable`, at once; `ha-conflict` once the hold is over |
| Two active nodes at the standby site | `standby/standby`: reset, `standby-unavailable`, at once and for as long as the conflict lasts. `standby/active` is held on the node served before, then reset, `standby-unavailable`. The active site stays served |
| A VPN active at both sites (DR conflict) | Every route by VPN keeps its node while the conflict is held, then reset, `dr-conflict`. A `<site>` route is not affected |
| The other site does not read the VPN `Standby` | A `site: standby` route: reset, `standby-unavailable` |

At every load each selector other than the default is one INFO line, `config
notice`, component `startup`: the key, the selector and the broker behaviour in
short. It is no fault and needs no action.

## Logs

`log/slog` text handler to stderr, UTC, one `component` attribute per line,
facts as attributes and fixed message texts. Broker text and VPN names are
quoted attributes; broker text is cut to 256 bytes with invalid UTF-8
replaced. No secret and no credential file value is logged; a credential
error names the file path, never the content.

| Level | Meaning |
| --- | --- |
| ERROR | Needs attention: a conflict, a rejected reload, rejected credentials (with the file paths), an excluded node, `semp-outage`, two nodes answering as one broker, a configured VPN absent from every reply, a cross-check that lasts `fall` rounds. |
| WARN | Recoverable: probe failures by class (rate-limited), an activity text outside the five known, a cross-check, the start of `active-vpn-not-up`, a duplicate VPN entry with another `local-status`, a failed DNS lookup, resets by a cap. |
| INFO | Lifecycle and every state change: verdicts, site results, VPN values and results, route targets, hold start and end, kept readings, the close of a conflict episode, the end of `active-vpn-not-up`, the mate's view, the reload summary, shutdown steps. |
| DEBUG | Per connection. |

The startup summary is one INFO-level line that every `log.level` shows, and
the first line of the log. It carries the version, commit, `instance` (the
host name read at start), mode, group, config hash, admin bind, the listeners
and the log settings, the names of the opt-ins in use (`opt_ins`, `none` when
there is none) and what the self-checks read: `fd_hard` and `fd_need`,
`port_range`, `pipe` (`ok`, `hard-limit-set` or `probe-failed`), `somaxconn`,
`gomemlimit_bytes` and `gomaxprocs`. A figure that could not be read shows as
`unreadable`; the text of the error is in the WARN line of that check. When
the host name cannot be read the instance is `unknown` and a WARN says why.

The conflict lines (R30): an ERROR at the opening of a conflict episode and
at each return within it, naming the site or VPN, the held target (or "none:
refused at once", or "none: refused at once, the pair was not seen as active
and standby") and the deadline; a WARN, once per episode, in the first
conflict round at or after the deadline in which the episode has a held
target (none when nothing was held); an INFO at the close. The metric
word is `conflict-held`, and the gauges are
`solace_proxy_site_hold_until_timestamp_seconds` and
`solace_proxy_vpn_conflict_hold_until_timestamp_seconds`. What to do about a
conflict is under [The conflict hold](#the-conflict-hold).

`log.connections` raises the per-connection lines to INFO: `off` leaves them
at DEBUG, `errors` logs failed and rejected connections (rate-limited), `all`
logs every close with the client address, listener, route, node, upstream
local address, duration, bytes each way and close reason. `log.level` and
`log.connections` apply to new lines after a reload.

Rate limiting: every rate-limited line goes through one limiter that allows a
line per key (node, request kind and class; listener and reason) and one
minute. A repeated line inside the window is dropped; the counters carry the
totals.

## Start, self-checks and stop

`solace-proxy run [--config <file>]` starts in the order of design 8: read and
parse the config, read the credential files and the CA file, set up logging
and metrics, run the self-checks, write the startup summary (with their
results), write the lines of the checks, bind the admin
endpoint and then every listener, start the probe rounds and the accept
loops. `/readyz` is 503 with `listeners-not-bound` until the last bind has
succeeded and with `warming-up` until `max(rise, fall)` rounds have been
published; it turns 200 then, and stays 200 while every route refuses, so a
broker failover never empties a Service. A start that fails at any stage
closes what it had opened and exits 1 with one message that says what failed,
why (the offending value, never a secret or a credential file's content) and
what to do: an unreadable or invalid config (every problem of the file is
listed), an unreadable credential file, a self-check that enforces, an
address that cannot be bound (the message names `admin.bind` or the
listener), a credential file the prober cannot read.

The self-checks run before the startup summary, so its line holds their
results at every `log.level`. They also log one line each, component
`selfcheck`, right after the summary (INFO when a check is fine, WARN
otherwise, so `log.level` filters these lines):

| Check | Line | Meaning |
| --- | --- | --- |
| File descriptors | INFO `file descriptor limit ok`; WARN with `limits.fd_check: warn`; the start fails with `enforce` | The hard `RLIMIT_NOFILE` against `6 * limits.max_connections + 1024`. The failure names the limit and the budget and the three places to raise it (Compose `ulimits: nofile`, quadlet `Ulimit=nofile=`, the node runtime's limit for Kubernetes). A limit that cannot be read is a WARN in both modes. |
| Port range | WARN when the connections that can reach standard listeners (`limits.max_connections` with standard listeners only) exceed 75 percent of `/proc/sys/net/ipv4/ip_local_port_range` | Dials to one node can run out of local ports (`port-exhausted`) and TIME_WAIT sockets count against the range. Widen the range or lower `limits.max_connections`. |
| Pipe probe | WARN "splice may fall back to buffered copy" when one pipe cannot be created or `fs.pipe-user-pages-hard` is not 0 | Without splice each connection holds two 32 KiB copy buffers; the line states the memory at `limits.max_connections`. |
| Runtime | INFO `somaxconn`, `go runtime` | `somaxconn`, `GOMEMLIMIT` (`unset` when none) and `GOMAXPROCS`. |

Warnings of the load are logged at every start, component `startup`: one WARN
`named opt-in in use` for each of `probes.tls.insecure_skip_verify` and
`probes.semp.allow_plaintext` that is on (attribute `opt_in`), with
`solace_proxy_tls_verify_disabled` and `solace_proxy_semp_plaintext` set to 1
(0 when off), and one WARN `config warning` for each other warning of the
config, among them `fall * interval + hold` above 120 s. Beside them is one INFO
`config notice` for each `target` other than the default (see Role-targeted
routes).

A SIGHUP reloads the configuration (see Reload below); it never ends the
process.

### Shutdown

A SIGINT or SIGTERM, a cancelled context or the end of the admin endpoint
starts the same sequence (design 8), timed on the process clock with the
three `shutdown` settings:

1. `/readyz` answers 503 `draining` at once.
2. The proxy waits `shutdown.pre_stop_delay` and keeps accepting: a client
   that connects in this window is served as usual, the probe rounds run on.
3. The listening sockets close and the accept loops end.
4. The proxy waits up to `shutdown.drain_timeout` for the open connections to
   end; it goes on at once when none is open.
5. The rest are stopped gracefully (a FIN on both legs after the last
   relayed byte), spread evenly over `shutdown.close_spread`: with 100
   connections and 5 s, one every 50 ms, the first at once.

Then the probe rounds, the admin endpoint and the sockets come down. The admin
endpoint stays up through all five steps, so `/readyz` and `/metrics` can be
read during the drain, and `/healthz` stays 200: the accept loops, which ended
on purpose, are no longer watched. A setting of `0s` skips its wait. A further
SIGINT or SIGTERM while this runs is one INFO line ("the signal is ignored")
naming the step, and changes nothing: only SIGKILL ends a long drain early.

A reload that is in flight when the sequence starts is waited for first, at most
10 s; the settings above are the ones in force after it. A reload that does not
end in time and has not begun to apply is abandoned and changes nothing; its one
WARN `reload abandoned` appears when the attempt returns, so not at all if the
process ends first. One that has already begun to apply finishes, without
waiting for the probe rounds if they do not answer. It is an ERROR and exit code
1 when the reload was abandoned or had to leave the probe rounds behind.

The log shows one INFO line per step (component `app`, attribute `step`):
`shutdown: not ready` (the three settings), `shutdown: waited while still
accepting`, `shutdown: listening sockets closed` (`listeners`), `shutdown:
drain over` (`drain_timeout`, `open_at_start`, `ended`, `open_at_end`) and
`shutdown: the rest closed` (`close_spread`, `closed`, `open_at_end`), then
`stopping` and `stopped` around them. After the close of the rest the proxy
waits at most 2 s for the stopped connections to end. A connection that is
still open then most likely has a peer that reads slowly or not at all: one WARN
`connections are still open after the close` with the count, and the process
ends anyway (what those peers had not taken yet may be lost); this alone does
not change the exit code. Exit code 0 follows a clean stop; 1 follows a piece of
the process itself that did not end within 10 s (the reload in flight, the
reload triggers, an accept loop, the admin endpoint or the probe rounds: an
ERROR `stop did not complete`) or a failed admin endpoint (an ERROR `the admin
endpoint failed` when it happens).

The orchestrator's kill timeout must exceed `pre_stop_delay + drain_timeout +
close_spread` plus a few seconds for the pieces to end (2 s for the stopped
connections and the stops of the loops, the reload, the admin endpoint and the
probe rounds); otherwise the orchestrator kills the process in the middle of the
sequence. Kubernetes: `terminationGracePeriodSeconds`; Compose: `stop_grace_period`;
quadlet: `StopTimeout=` in `[Container]` (Podman kills the container when it
runs out), and `TimeoutStopSec=` in `[Service]` above it.

## Reload

`kill -HUP <pid>` reloads the config file without closing an established
connection, or a listening socket whose bind stays configured (design 7). When
`reload.watch_interval` is set (the Kubernetes example sets `10s`) the proxy
also polls: it hashes the config
file and every file it names (the two credential files and the CA file) and
reloads when the hash has changed and two polls in a row saw the same new
value, so a file that is still being written is not read half way. The hash
of the watcher stays in memory; it is never logged, shown or exported, because
it covers credentials. The `config_hash` of `/status` is the SHA-256 of the
config file alone.

Reloads run one at a time. Triggers that arrive while one runs are one more
attempt, however many there are. A SIGHUP always makes a full attempt. The
watcher does not try a rejected file again until it changes; once a poll has
seen other content, the same content that comes back is tried again.

A file that the watcher cannot read during a poll is one WARN `reload watcher: a
file cannot be read` (at most once per window). While the config file on disk is
the one in force, or when the config file itself cannot be read or is over
1 MiB, that poll is not a change and no reload is tried. When the config file
differs from the one in force and a file it names cannot be read, two polls that
agree start a reload, which is rejected like one sent by SIGHUP. So a config
that arrives before its separately mounted secret gives one counted rejection,
and is accepted when the file appears.

A reload has three steps. It first reads and validates the file, reads the
credential files and the CA, and runs the file descriptor and port-range
self-checks against the new limits (`limits.fd_check: enforce` rejects). Then
it prepares: it binds every address that is not open yet and builds the route
tables and the probe set. Last it commits, which cannot fail: the new config
and route tables are published as one, accept loops start on the new sockets,
the sockets of removed binds close, the probe set goes to the round runner and
the state store re-evaluates every route and publishes at once, without waiting
for a round. New limits, keepalive, log level, `log.connections`, allow lists
and timers apply to new connections and to the next round; a connection that is
open is never touched. A new connection that was accepted before the commit
(one still sending its ClientHello) is reset with `starting` when the id of its
route no longer exists or now selects another VPN or target. SNI routes are
named by their position in the list (`sni-0`, `sni-1`, ...), so inserting,
removing or reordering routes does this to the waiting clients of routes that
did not change themselves. A connection that meets the commit is reset the same
way when the node it would be dialled to changed identity (`host`,
`probe_host`, SEMP scheme or port). The next attempt is routed by the new
configuration.

The commit waits at most 10 s for the accept loops of removed binds (one WARN
`did not end in time` names the binds, and the reload goes on). The hand-over of
the probe set waits for the round runner, which can be stuck reading a
credential file on a stalled mount. After 10 s that is one ERROR `the probe
rounds have not taken the new probe set`: the new listeners, routes and log
settings are in force, the probes are not. Restart the process. The reload is
counted and logged as accepted when the runner comes back, or when a shutdown
stops waiting for it after 10 s (then with a WARN, an ERROR and exit code 1).

The running routing state stays valid across a reload until the first round under
the new settings closes, also when `probes.interval` and `probes.semp.timeout`
are raised a lot and a node does not answer: its validity, `(fall + 2) *
interval`, follows the new values when they give a later end.

What a reload can change, and what it cannot:

| Change | Effect |
| --- | --- |
| A listener's name, protocol, SNI table, routes, VPN, target, backend ports, caps, `allow_sources` | The same socket keeps its connections; the route table is replaced |
| A listener added | A new socket |
| A listener removed | Its socket closes; its connections end on their own; its `connections_open` series goes when the last one has ended |
| Two listeners swap binds | Both sockets stay; each takes the other's route table |
| `limits`, `keepalive`, `probes`, `resolution`, `log`, `shutdown`, `transparent.topology`, `reload.watch_interval`, nodes, VPNs | Applied; see below for a changed node |
| `mode`, `group`, `admin.bind`, `admin.pprof` | Rejected: restart the process |
| A bind moved to an address that overlaps one the same reload removes (`0.0.0.0:P` to `[::]:P`, or a specific address under a wildcard) | Rejected: the new socket cannot be bound while the old is open; restart |

A node whose identity (site, name, host, probe host, SEMP scheme or port)
changed starts `UNKNOWN`, and the routes that pointed at it reset with
`signal-lost` at once (`ha-conflict` while its site is in a conflict and both
nodes claim). A change of `probes.semp.scheme` or `probes.semp.port` does this
to every node; a changed scheme with no explicit port changes the default port,
with the same effect.

A reload ends every SEMP backoff, whether or not a credential file changed,
and re-reads the credential files and the CA. A changed `probes.interval`,
`rise`, `fall` or `semp.timeout` restarts the ticker; the accept loops and the
watchdog are woken so that `/healthz` measures against the new interval at
once.

A rejected reload changes nothing: not the config, the sockets, the route
tables, the probe set, the log level nor the state. The full list of errors is
one ERROR line, `reload rejected`, with the hash of the rejected file (`err`
holds every problem; a credential error names the path, never the content).
`solace_proxy_reload_total{result="rejected"}` goes up and `/status` shows
`reload.result: rejected`, the time and `reload.config_hash`, the hash of the
rejected file. A file that could not be read or did not parse has no hash, in
the line or in `/status`.

An accepted reload logs one INFO line, `reload accepted`: the trigger
(`sighup` or `watch`), `listeners_added`, `listeners_removed`,
`listeners_changed`, `topology_changed`, `nodes_identity_changed`, `old_hash`
and `new_hash`. It also writes the warnings and notices of a load again (the
named opt-ins, the config warnings and the config notices), the lines of the
self-checks against the new limits,
sets `solace_proxy_config_last_reload_success_timestamp_seconds` and counts
`solace_proxy_reload_total{result="ok"}`. The startup summary is not written
again.

Once shutdown has started the watcher stops polling, a SIGHUP is a logged no-op
(`reload trigger ignored: shutdown has started`), and the shutdown waits for a
reload in flight before `pre_stop_delay`.

## Runbooks

One entry per event: what the operator sees, what the proxy does and in what
time, what the operator does, and how to tell that it is over. Figures are for
the defaults (`interval` 3 s, `semp.timeout` 3 s, `rise` 2, `fall` 2, `hold`
15 s) with SEMP answers under 2 s. With answers of 2 to 3 s a node is
confirmed 6 to 9 s after it takes over instead of 3 to 6 s, and a hold ends
about 18 to 22 s after the event instead of 18 to 21 s. The figures are those
of the specification (`docs/plan/scenarios.md`), not measurements on a broker.

No routing change closes an established connection. What the broker does to
open connections on a release or a demotion has not been measured.

The log messages quoted here are fixed texts; the node, site, VPN and the
rest are attributes of the line. `/status` shows verdicts in lower case
(`active`), the log in upper case (`ACTIVE`).

### HA failover (unplanned)

**Seen.** WARN `semp probe failed` for a node that stops answering, then INFO
`node verdict changed`, `hold started` (`cause=signal-lost`), `site result
changed` and `route target changed`. `solace_proxy_site_ha_state` moves from
`resolved` to `held`; `/status` `sites[].hold` shows `until` and
`seconds_left`. A crash also shows `dial-failed` rejects (the `connection
rejected` line names the node) and `solace_proxy_dial_errors_total` (by
listener and reason, not by node).

**Proxy.** The new node is confirmed, and dialled, 3 to 6 s after it takes
over.

- The old node is silent: it stays the target until 18 to 21 s after the
  event, so dials to a dead node fail after `limits.dial_timeout` (5 s). After
  that, and with no node confirmed, new connections are reset with
  `signal-lost`.
- The old node answers "not active": it is dialled for one more round (until
  3 to 6 s after the event), then new connections are reset with `none-active`
  (every node answers) or `signal-lost` (the other node is unread). In `dr`
  mode that one round is reset with `vpn-not-up`.

**Operator.** Nothing on the proxy. Check the broker pair and bring the failed
node back; it returns as the standby and changes no default route.

**Over.** `sites[]` shows `result: resolved` with the new `resolved_node`, and
`standby_node` once the other node is back and reads `not-active`. The routes
show `state: dial`.

### Planned maintenance of an HA pair

Restart the standby node, switch activity to it, then restart the former active
node. Before each next step, wait until the restarted node reads `verdict:
not-active` in `/status` and the site shows it as `standby_node`; the verdict
lags the restart by 3 to 6 s, so the first look can show the old one. This says
only that the node answers and is not active: a node in `Shutdown`, `Local
Inactive` or `Subscriptions Pending` reads the same. Before step 2, check on the
broker itself that redundancy is up and the standby can take over. After a
switch by `release-activity`, withdraw the release (`no release-activity`)
before counting the former active node as a standby.

| Step | New connections on the default route | What the operator sees |
| --- | --- | --- |
| 1. Restart the standby | Not affected. A standby-node route is reset with `standby-unavailable` from 3 to 6 s until the node answers again | WARN `semp probe failed`, verdict changes of the restarted node |
| 2. Switch activity (release or redundancy switch) | One round still goes to the old node, which rejects it; then reset with `none-active` until the new node is confirmed, 3 to 6 s after it takes over. In `dr` mode the first round is reset with `vpn-not-up` instead. If the new node takes over before the first round after the release, the `none-active` part does not occur; the one round before it does, in both modes | `node verdict changed`, `site result changed`, `route target changed` |
| 3. Restart the former active node | As step 1 | As step 1 |

**Over.** As for an HA failover.

### DR controlled failover

**Operator.** For each VPN, set it to standby at the site that serves it
first, and only then set it to active at the other site. The other order makes
both sites read `Up`, which is a conflict (below).

**Seen.** INFO `vpn value changed`, `vpn result changed` and `route target
changed`. `/status` `vpns[].values[]` and `result` show each step.

**Proxy.** Each step is seen 0 to 3 s after it (3 to 6 s with answers of 2 to
3 s). After the first step both sites read `Standby` and new connections are
reset with `none-active` at once. While the second site's VPN is coming up they
may be reset with `vpn-not-up`. From its first `Up` reading they are dialled to
that site. A route that names a site (`<site>/active`) keeps its node.

**Over.** `vpns[].result` shows `state: resolved` with the new `active_site`,
and the old one as `standby_site`; `solace_proxy_vpn_state{state="resolved"}`
is 1.

### DR uncontrolled failover and the returning site

**Seen.** For the lost site: WARN `semp probe failed`, `node verdict changed`,
`hold started`, later `hold ended`; then `vpn result changed` and `route
target changed`. `semp-outage` is not logged while the other site answers.

**Proxy.** New connections are dialled to the lost site, and fail, until 18 to
21 s after the loss; then they are reset with `signal-lost`. The proxy does not
promote a site. Once the operator has promoted the other site, it is served
from the first round that reads it `Up`.

**Operator.** First make sure that the site is really lost, at the site itself.
A cut SEMP path to that one site, rejected credentials or an expired certificate
there give the same lines and the same `signal-lost`, also without a
`semp-outage`, while its brokers still serve; promoting then makes both sites
active. The `class` of `semp probe failed` helps (`auth`, `tls`, `http`,
`execute` and `parse` come from something that answers). When clients still
connect through to the site during the hold, without `dial-failed` rejects, it
is not lost; `dial-failed` alone can also be a cut network between the proxy and
the site. Then promote the surviving site on the brokers. A promotion within
about 21 s of the loss is read as a conflict with the lost site, which is held:
the ERROR `conflict declared` is logged, new connections fail or are reset with
`dr-conflict`, and the surviving site is served 18 to 21 s after the loss. This
needs no action.

**Then, before the lost site is reachable again, set its VPNs to standby.** A
site that boots still configured active reads `Up` beside the promoted site.
That is a conflict: once the returning node is confirmed, the promoted site, the
right one, is either held for 15 s and then reset with `dr-conflict`, or reset
with `dr-conflict` at once. At once is what happens when the VPN was refused in
between (no promotion within about 21 s of the loss) and the returning node
reads `Up` in the round that confirms it. After a promotion within that time the
promoted site is held, except in the first 15 s after the end of that first
conflict, when its old deadline still counts. How the site is kept out of reach
until its VPNs are standby is outside the proxy. Established connections on the
promoted site stay; with both sites active, proper operation of the brokers
cannot be guaranteed.

**Over.** `vpns[].result` shows `state: resolved`, the promoted site as
`active_site` and, once the returned site answers, `standby_site`; its value in
`values[]` is `standby`.

### The conflict hold

A conflict is two nodes of one site that both answer active (`ha-conflict`), or
two sites that both read a VPN `Up` (`dr-conflict`). The brokers decide who
serves; the proxy does not pick a winner.

**Seen.** The attributes of the lines are `kind`, `site` or `vpn`, `held` (the
node or site held) and `deadline`; the closing line has only the first two.

| Line | When |
| --- | --- |
| ERROR `conflict declared` | A conflict episode opens |
| ERROR `conflict returned` | The conflict comes back inside the open episode |
| WARN `conflict hold is over: new connections are refused` | Once per episode, in the first conflict round at or after the deadline, and only when something was held |
| INFO `conflict episode closed` | No round has seen the conflict for `hold` and at least `fall` rounds (15 s at the defaults) |

When nothing is held, `held` reads `none: refused at once`, or `none: refused
at once, the pair was not seen as active and standby`.

While held, `/status` shows:

- for a site: `sites[].state: conflict-held`, `hold` with `cause:
  ha-conflict`, `until` and `seconds_left`, and `conflict_episode` with
  `deadline`, `seconds_left` and `held_node`;
- for a VPN: `vpns[].result` with `state: conflict-held`, `conflict_held:
  true`, `active_site`, `deadline` and `seconds_left`, and `conflict_episode`
  with `held_active_site`; each dialled outcome carries its own `deadline` and
  `cause`.

The metric word is `conflict-held` on `solace_proxy_site_ha_state` or
`solace_proxy_vpn_state`; the deadline is in
`solace_proxy_site_hold_until_timestamp_seconds` or
`solace_proxy_vpn_conflict_hold_until_timestamp_seconds`.

**Proxy.** New connections stay on the side served before until the deadline,
`hold` (15 s) after the declaration, and are then reset with `ha-conflict` or
`dr-conflict`. An HA conflict is declared 3 to 6 s after the second node claims
activity, a DR conflict 0 to 3 s after the second site reads `Up`. A conflict
that ends inside the hold resets nothing; one that ends later is served again
at once. An HA conflict takes the site's standby-node routes down
(`standby-unavailable`) at once.

- There is one hold per episode. A conflict that returns inside the episode
  keeps the first deadline. A new hold needs a closed episode and a pair seen
  as active and standby since.
- The side held is the one served before, which may be the side being left, as
  after a promotion before the demotion.
- There is no hold, and the refusal comes at once, when nothing was served
  before; when a node was unread for the whole time and never answered "not
  active" before answering active; when a lost site returns after the VPN had
  been refused and reads it `Up` as soon as its node is confirmed; when a VPN
  that is not replicated and has no `pinned_site` was served while the other
  site was unread; after a reload that changes what a conflicted site or VPN
  rests on; and with `hold: 0s`.
- Replicas decide alone and can differ for up to `hold`: one that started or
  restarted during the conflict refuses at once while the others hold.
- A node of the conflict that stops being read keeps the conflict until 21 s
  after its last "active" answer. If the original node dies during an overlap,
  new connections fail on it until the deadline, are then reset, and reach the
  survivor only 21 s after the dead node's last "active" answer.

**Operator.** 15 s leaves little time, so alarm on the ERROR.

- HA conflict: a fault of the broker pair; repair it. First rule out two
  configured nodes that reach one broker (ERROR `two configured nodes answer
  as one broker`).
- DR conflict: first look at `vpns[].values[]`. A site that stays `kept: true`
  is no longer read. If that site is lost and the other one was just promoted,
  the conflict ends by itself 18 to 21 s after the loss; do not demote the
  promoted site (see [DR uncontrolled
  failover](#dr-uncontrolled-failover-and-the-returning-site)). When both sites
  answer, set the VPN to standby at one of them. Which side should serve is
  decided on the brokers' side, not from which side the proxy holds. For a VPN
  that is not replicated, set `pinned_site`.

**Over.** `state` is `resolved` again as soon as a round no longer sees the
conflict and a node or site serves. The hold gauge is no sign of it: it also
goes to 0 at the deadline, when the refusals start. `conflict episode closed`
normally follows 15 s after the last conflict round, so 12 s after the first
round without the conflict.

### SEMP credential rotation or a locked account

**Seen.** ERROR `semp credentials rejected` (`site`, `node`, `probe`, `status`,
`username_file`, `password_file`) on the first rejection of a node, then WARN
`semp probe failed` with `class=auth`. `solace_proxy_probe_auth_backoff` is 1;
`/status` shows `backoff_until` on the node and `auth` or `backoff` as the
request `result`. When every node rejects, `semp-outage` follows.

**Proxy.** It reads both credential files again at once, then backs off per
node: 3, 6, 12, 24, 48 and then every 60 s (the cap is reached 93 s after the
first rejection). New connections that rest on a rejecting node are reset
with `signal-lost` from 18 to 21 s after the fault.

**Operator.** For a planned rotation use a second read-only account: create it
on every broker, write it into the two credential files, reload (quadlet:
replace the two secrets and restart, one replica at a time), check that
`nodes[].requests[].result` reads `ok` on every replica and that no `semp
credentials rejected` is logged, and only then remove the old account. When the
password of the account in use changes instead, brokers and files must agree
again within about 18 s, or new connections are refused.

For a repair, write the new values into the two credential files, or fix the
account on the broker. In the quadlet example the files are Podman secrets,
which a running container does not read again: replace the secret and restart
the service (`deploy/quadlet/README.md`). Besides a successful request, two
things end the backoff at once:

- a changed credential file, noticed at the next tick;
- any reload (`kill -HUP`, or the watcher), whether or not a file changed.

After a fix on the broker alone the next attempt comes within 60 s. Recovery is
then at most 60 s plus the 3 to 6 s that confirm the node; a reload skips the
wait.

**Over.** INFO `semp auth backoff ended` (`why` is `a request succeeded`, `a
credential file changed` or `the configuration was reloaded`). Only the first
of these shows that the account works: check that the gauge stays 0 and the
requests read `ok`.

### SEMP sessions

A broker has a limited number of SEMP sessions (by its documentation 50 on a
software broker scaled for 100 connections, 150 for 1000 or more, 2,000 on an
appliance), shared with its administrators. The proxy keeps its connection and
the session cookie of its login, so it normally holds one session per node and
replica. In `dr` mode the two request kinds can both log in after a start, or
after the session was dropped, so up to two per node and replica; the one not
used ends at the broker's idle limit (15 minutes by default). A restart of the
proxy logs in again, and the old sessions stay until that limit, since SEMP v1
has no logout.

A reply that fails (`http`, `redirect`, `execute`, `parse`) makes the proxy give
up the session only when that request kind had worked with it, and at most three
times in 15 minutes per request kind and node; a query that fails from the start
does not log in again. A query above the account's access level is such a
failure (a lab broker answers it `execute` with reason `unauthorized`). A reload
makes the next poll log in again when the last request of a kind with the cookie
got a failing reply, or was refused and its new login not accepted; after
`timeout`, `connect` or `tls` the session is kept. A 401 or 403 is different:
the proxy tries the credentials at once, so a query that keeps being answered so
logs in again with every attempt (see the credential runbook above).

**Seen.** WARN `semp probe failed` stays for one node with `class` `http`,
`execute` or `parse` although the broker is healthy and the account is right.
**Do:** reload; the reload drops a session whose last request failed.

**Seen.** WARN `semp session kept although a reply failed: the node has logged
in again three times in 15 minutes for this request kind; a reload logs in
again` (`site`, `node`, `probe`), at most once in 15 minutes per node. Replies
of that query alternate between good and failing. A session that is dead and not
answered with 401 or 403 can now stay up to 15 minutes. **Do:** look at the
`semp probe failed` lines of the node; reload to log in at once.

**529.** WARN `semp probe failed` with `class=http` and `status=529`: the
broker has no free session. Wait for idle sessions to end, or delete unused
ones on the broker. The line comes from a request that had to log in.

**Seen.** WARN `semp session cookie refused, not used again until a reload ...`
(`site`, `node`), once. The broker, or something between it and the proxy,
did not accept the cookie of three logins in a row. Probing goes on with Basic
auth, but every poll now opens a session on the broker and its slots can run
out. Check what sits on the SEMP path (a load balancer or a gateway that drops
or rewrites cookies), then reload, which tries cookies again.

### Loss of the SEMP path

**Seen.** WARN `semp probe failed` with a `class` (rate-limited);
`solace_proxy_probe_total` by `result`; when every node fails, ERROR
`semp-outage` with the class per node, `solace_proxy_semp_outage` 1 and
`semp_outage.in_force` in `/status`. The ERROR comes with the first failed
round, before anything is refused. It is not logged while one node answers.

| `class` | What it says |
| --- | --- |
| `timeout` | No complete reply within `semp.timeout` (3 s): packets dropped on the path, or a broker that is slow or hung |
| `connect` | Refused, unreachable, no address, or the connection broke: the SEMP service or port, routing, DNS (WARN `dns lookup failed`, ERROR `node name never resolved`) |
| `tls` | Handshake or verification failed: expired certificate, wrong CA file, a name that does not match. The line names `server_name` |
| `auth` | 401 or 403: see the credential runbook above |
| `redirect` | The reply was a redirect, which is refused: check the SEMP port and anything between |
| `http` | Another HTTP status; the line carries it. 529: the broker has no free SEMP session, see SEMP sessions below |
| `execute` | HTTP 200, but the broker did not report the command as `ok`: check what the SEMP account may run |
| `parse` | The reply could not be used: not the expected XML or fields, or over the size limit |

`pending` and `backoff` in the metric are not failure classes. WARN `semp
request not sent: its time limit had passed when it was to start`, or `no round
result published, marking the overdue round`, points at a stalled proxy
process or host, not at a broker.

**Proxy.** New connections are reset with `signal-lost` from 18 to 21 s after
SEMP is lost; VPN routes from 15 to 18 s when the VPN list had no answer in its
last round before that. This holds although the brokers may be healthy. It lasts
until SEMP is readable and the node is confirmed again, 3 to 6 s later.
Established connections are untouched. When only one of several replicas has the
outage, it keeps its share of the clients and refuses them, since `/readyz`
stays 200: take it out of the front until its path is repaired. A failure on the
standby node takes only the standby-node routes; in `dr` mode a failure at one
site takes what is served by that site.

**Operator.** Repair the path the class points at. Do not restart the proxy to
clear it: a restart closes the established connections, which cannot come back
while every route refuses, and a new process holds no earlier target and
refuses at once. Restart, one replica at a time, only when the repair needs it
(a new Podman secret in the quadlet example, a key that a reload cannot change)
or when the proxy itself is stalled (`/healthz` answers 503, or
`round.synthetic` stays `true` in `/status`).

**Over.** INFO `semp-outage ended` when a first node answers; the routes follow
once a node is confirmed (`route target changed`, `state: dial`).

### Consistency checks

These log and count; none of them changes a route. All but the first are `dr`
mode only, and for a pinned VPN apply to the pinned site. For the four checks,
`solace_proxy_crosscheck_total` carries `site` and `check` and goes up in every
round in which the check holds; the log line also carries `vpn`.

| Seen | Meaning | What the operator does |
| --- | --- | --- |
| ERROR `two configured nodes answer as one broker` (`check=same-role`), once when it begins | Both nodes of a site report the same `active-standby-role`: usually both addresses reach one broker. An active one is then also an `ha-conflict` | Correct `host` or `probe_host` of the nodes and reload |
| WARN `cross-check` with `check=active-vpn-not-up`, once when it begins, never an ERROR | The active node's VPN reads `not-up`. New connections of the default route are refused with `vpn-not-up`, unless the other site reads the VPN `Up`: that site then serves, and only the standby-site routes are refused | Enable the VPN, unless it is disabled or absent at this site on purpose |
| WARN `cross-check` with `check=inactive-vpn-up` (rate-limited), then ERROR `cross-check contradiction lasts` after `fall` rounds | A node that does not read `Local Active` reads the VPN `Up` or `Standby` | Compare `primary_activity`, `backup_activity` and `readings[]` of the node with the broker. That a healthy HA-standby node reads `Down` is not confirmed on a broker |
| The same pair with `check=site-two-nodes-up` | Both nodes of one site read the VPN `Up` | Check the HA pair |
| ERROR `VPN is not in the reply of any node; check the SEMP user's access (U4, U8) and the VPN name` (rate-limited); `solace_proxy_vpn_absent` 1; `vpns[].absent` | Every resolved node the VPN is read at sent a complete list without it. The proxy keeps running and refuses the VPN's routes | First the access level of the SEMP account, then the VPN name in the config, then whether the VPN exists. INFO `VPN is in a reply again` ends it |

INFO `cross-check ended` closes a cross-check. A related ERROR, `not a
messaging node; remove it from the config`, names a node whose role is neither
`Primary` nor `Backup`, such as a monitor node.

### A rejected reload

ERROR `reload rejected` lists every problem;
`solace_proxy_reload_total{result="rejected"}` goes up and `/status` shows
`reload.result: rejected`. The running config stays in force, but the next
start, an unplanned one included, reads the rejected file: an invalid file stops
that start, and a file that was rejected only because its change needs a restart
(`mode`, `group`, `admin.bind`, `admin.pprof`, an overlapping bind) is applied
by it. So correct or restore the file soon and send SIGHUP again; `reload
accepted` ends it. For a change that needs a restart, restart instead. Details
are under [Reload](#reload).

### Rolling restart of several replicas

**Operator.** Restart one replica at a time, and only when no conflict is open,
no site shows `state: held` and no `semp-outage` is in force: a new process
holds nothing and refuses where the others still hold, and the clients that the
restart drops may find no replica that serves. A restart that is itself the
repair is the exception. Before the next one, wait until the restarted replica
answers 200 on `/readyz` and its routes show the same `state` and `node` as on
the other replicas (`dial` on the default routes). `/readyz` alone is not
enough: it is 200 while every route refuses, and it is all that a Kubernetes
rollout waits for. So pause the rollout when the first pod is replaced (`kubectl
-n solace-proxy rollout pause deployment/solace-proxy`), check that pod, then
`rollout resume`. The others must have room for its clients (`capacity.md`,
Sizing rule).

**Proxy.** A stopping replica follows [Shutdown](#shutdown): `not-ready` at
once, `shutdown.pre_stop_delay` (default 0 s) of accepting on,
`shutdown.drain_timeout` (20 s) for connections to end, the rest closed over
`shutdown.close_spread` (5 s); those clients reconnect. A starting replica has
its listeners open before warm-up ends and resets with `starting` for 3 to 5 s,
so whatever spreads clients should follow `/readyz`. A TCP check of a listener
port passes already during warm-up. The Compose and quadlet examples do not
publish the admin port (do not publish it for this): there, take the replica
out of the front before the restart and put it back when it is ready.

The kill timeout must exceed the sum of the three settings plus a few seconds.
The shipped examples set `stop_grace_period: 40s` (Compose), `StopTimeout=40`
with `TimeoutStopSec=60` (quadlet) and `terminationGracePeriodSeconds: 45`
(Kubernetes, with `pre_stop_delay: 5s`, one pod at a time). Raise them with the
settings. See `deployment.md` for each runtime.

**Over.** Every replica is ready and reports the same `version` and
`config_hash` in `/status`.

### Capacity alarms

No load gate has been run yet: the default cap of 20,000 connections and every
memory figure are design figures, not measurements (`capacity.md`).

| Alarm on | At | Why |
| --- | --- | --- |
| Sum of `solace_proxy_connections_open` over the listeners of an instance | Above `(N - 1) / N * limits.max_connections` with N replicas (15,000 for 4 at 20,000) | Above it, the other replicas cannot take the load of one that is down |
| `solace_proxy_connections_open` of a listener | Near its `max_connections`, when one is set | Clients are reset at the cap |
| Any increase of `solace_proxy_connection_rejects_total` with `cap-global`, `cap-listener`, `cap-source`, `peek-slots` or `dial-slots` | Any | A limit is being hit (see Reject reasons) |
| Any increase of `solace_proxy_dial_errors_total{reason="port-exhausted"}` | Any | No local port left toward a node: live connections plus 60 s of clean closes have filled the port range |
| `process_open_fds` against `process_max_fds` | Approaching it; the budget is `6 * limits.max_connections + 1024` | New connections fail when descriptors run out |
| `process_resident_memory_bytes`, and the container's own memory figure | Approaching the memory limit (1.5 GiB in the shipped examples) | Without splice each connection costs 64 KiB more; kernel socket memory is not in the process figure |

How close to a limit an alarm fires is the operator's choice.

The reject and dial error series do not exist before their first event, so
`increase()` alone misses the first burst. Alarm also when a series appears,
for example `solace_proxy_dial_errors_total{reason="port-exhausted"} unless
solace_proxy_dial_errors_total{reason="port-exhausted"} offset 5m`.

## Troubleshooting by refusal reason

The reason of a route is in `/status` (`listeners[].routes[].outcome.reason`,
with a `detail` text) and in `solace_proxy_connection_rejects_total`. The line
`connection rejected` is INFO at the default `log.connections: errors` and DEBUG
with `off` (WARN for a cap or a full slot pool), one a minute per listener and
reason; the counter has the totals. The causes below are in the order to check
them.

### `starting`

1. Warm-up after a start, 3 to 5 s; a VPN just added by a reload, until the
   next round; a connection caught by a reload commit. All pass on their own.
2. No round is being published, if it lasts.

First look: `/readyz`, then `/healthz` and `round.number` in `/status`.

### `signal-lost`

1. The SEMP path or account: see the two runbooks above.
2. A node that is down with no other node confirmed (failover running, or the
   site lost).
3. `dr` mode: the VPN list alone fails, so the readings have ended.
4. A reload that changed a node's identity (passes in 3 to 6 s), or a stalled
   proxy (published state older than 12 s).

First look: `semp_outage` and `nodes[].requests[].result` in `/status`.

### `none-active`

1. A failover or switchover is running.
2. `dr` mode: both sites read `Standby`, as between the two steps of a
   controlled failover.
3. Every node answers but none is active: redundancy released or shut down, or
   the configured nodes are not messaging nodes.

First look: `nodes[].verdict`, `primary_activity` and `backup_activity`; in
`dr` mode `vpns[].values[]`.

### `ha-conflict`

The end of a conflict hold, or a conflict with nothing to hold.

1. Two configured nodes reach one broker (ERROR `two configured nodes answer as
   one broker`).
2. A real fault of the HA pair: both nodes claim activity.
3. One node of an earlier conflict went unread: it clears 21 s after that
   node's last "active" answer.

First look: the `conflict declared` ERROR, then both nodes in `/status`.

### `dr-conflict`

The end of a conflict hold, or a conflict with nothing to hold.

1. A promotion within about 21 s of a site loss: the last `Up` of the lost site
   is kept (`values[].kept`). It ends by itself; demote nothing.
2. A returning site that was not set to standby.
3. A promotion before the demotion.
4. A VPN that is not replicated, has no `pinned_site` and is `Up` at both
   sites.

First look: `vpns[].result.detail` and `values[]`.

### `vpn-not-up`

`dr` mode only. The detail names each site and its value (`Up`, `Standby`,
`not-up` or `none`), with `(kept)` for a kept reading; for a pinned VPN it
starts with `pinned;` and names the pinned site only.

1. A switchover or an HA failover is running: the VPN is not yet `Up`.
2. The VPN is disabled, down or shut down where it should serve.
3. The VPN is missing from the list: a wrong name, or the access level of the
   SEMP account. `kind` is then `absent` in `nodes[].readings[]`;
   `vpns[].absent` is `true` only when it is missing at every site.
4. A VPN with `pinned_site` reads `Standby` there: it was switched to the other
   site, and a pinned VPN does not follow a switchover.

First look: the detail, then `nodes[].readings[]` (`local_status`,
`down_reason`).

### `standby-unavailable`

Only a route with a standby selector gets it.

1. The standby node is down or unread.
2. The other site does not read the VPN `Standby`, or its reading has ended.
3. An HA conflict round, which has no standby node.
4. The group has no such standby: `ha` mode has no standby site, and a
   one-node site has no standby node.

First look: the detail, then `sites[].standby_node` and
`vpns[].result.standby_site`.

## Guidance for client applications

- **One host name.** Give clients one name for the proxy (a VIP, a DNS name or
  a load balancer in front of the replicas), the same for both DR sites: the
  proxy picks the site, so a client needs no host list. The port or SNI name a
  client uses must match the VPN it logs in to.
- **Reconnect for at least 300 s.** Solace's HA guidance, not tested against
  this proxy: reconnect retries 20, retry wait 3000 ms and retries per host 5
  (20 x 5 x 3 s = 300 s). For DR, reconnect retries -1. API defaults are far
  shorter (JCSMP: about 9 s), shorter than a failover can take.
- **A refusal is accept, then reset.** The TCP connection opens and is reset at
  once, before the broker is reached. The client should treat it as any lost
  connection and retry.
- **Established connections** are left alone by the proxy in a failover; they
  end when the broker closes them, or by keepalive and the TCP user timeout
  when the peer is dead.
- Which client APIs send SNI has not been measured.
- What the broker does to open connections on a release or a demotion has not
  been measured.