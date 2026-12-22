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

The conflict lines (R30): an ERROR at the opening of a conflict episode and
at each return within it, naming the site or VPN, the held target (or "none:
refused at once", or "none: refused at once, the pair was not seen as active
and standby") and the deadline; a WARN, once per episode, in the first
conflict round at or after the deadline in which the episode has a held
target (none when nothing was held); an INFO at the close. The metric
word is `conflict-held`, and the gauges are `site_hold_until_timestamp_seconds`
and `vpn_conflict_hold_until_timestamp_seconds`.

`log.connections` raises the per-connection lines to INFO: `off` leaves them
at DEBUG, `errors` logs failed and rejected connections (rate-limited), `all`
logs every close with the client address, listener, route, node, upstream
local address, duration, bytes each way and close reason. `log.level` and
`log.connections` apply to new lines after a reload.

Rate limiting: every rate-limited line goes through one limiter that allows a
line per key (node, request kind and class; listener and reason) and one
minute. A repeated line inside the window is dropped; the counters carry the
totals.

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

One known limit: the snapshot keeps the validity of its round across a reload,
so a reload that raises both `probes.interval` and `probes.semp.timeout` while
one node does not answer can make every route refuse with `signal-lost` for some
seconds, until the first round under the new settings closes.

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
