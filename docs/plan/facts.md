# Facts the design rests on

Collected 2026-12-15/16 by a research pass, then checked by a second pass
against the cited pages. "unverified" marks what no source states. "(single
read)" marks a fact the second pass could not re-read (page too large or not
fetched); treat it as likely, and confirm it in the work order that depends
on it. The SEMP v2 facts were read from the OpenAPI spec for broker version
10.26.12. The Go facts were read from the Go 1.27.5 source tree.

F-G16 to F-G18 and F-L16 to F-L27 (transparent mode, H15) were added on
2026-12-17 from one research pass over the cited pages; the second check
has not run on them yet.

The 2026-12-17 measurements (F-M1 to F-M11), the SEMP v1 schema facts (F-X1
to F-X6) and the documentation facts (F-R1 to F-R5) were recorded from
single captures and single reads and had no second check.

Rule for implementers: a broker behaviour that is not listed here, or is
marked unverified, is settled by the lab fixtures (`lab-spike.md`), not by
memory. For the signal logic, F-M1 to F-M11 and the human's statements are
the design basis (H33 in `README.md`); the captures confirm them during the
build and block no work order.

## 1. HA activity

Note 2026-12-17: the design does not use the health-check service since H31
(readiness dropped) and H32 (`direct-active` and `guaranteed-active` not
allowed); the facts below stay as verified reference.

- F-H1 Health-check service: plain port 5550, enabled by default on fresh
  software-broker installs. The TLS health check (port 5553 by convention)
  is off until a server certificate and a TLS listen port are configured
  (single read). No authentication in any documented example. Not exposed
  on Solace Cloud. [S1][S2][S3][S4]
- F-H2 `GET /health-check/guaranteed-active`: 200 on the HA-active node when
  the message spool is up; 503 on the active node when the spool is down, on
  the standby node and on the monitor node. Not used by the design (H32).
  [S1]
- F-H3 `GET /health-check/direct-active`: 200 on the HA-active node whatever
  the spool state; 503 on standby and monitor. Not used by the design (H32). [S1]
- F-H4 A standalone broker answers like an active node.
  `/health-check/readiness`
  is for Kubernetes disruption budgets, not for routing; the design does not
  ask it (H31). [S1] Note
  2026-12-17: measured on a standalone broker and on both sides of a
  replicated pair of standalone brokers: `readiness`, `direct-active` and
  `guaranteed-active` all answer 200, `readiness` with `{"ready":true}`
  (F-M5, F-M10). See F-R1.
- F-H5 Only 200 and 503 are documented. One community capture shows the
  headers `Cache-Control: no-cache` and `Content-Length: 0` (single
  observation; nothing may depend on them). Any other status and any
  transport error is "unknown". [S1]
- F-H6 The health check has no replication dimension. What an HA-active node
  at a replication-standby site returns is unverified (expected 200). Note
  2026-12-17: measured for a standalone node at the standby side of a
  replicated pair: all three paths answer 200 (F-M10). Still unverified for
  the HA-active node of an HA pair at a standby site (U1, obsolete: the
  design does not use the health check, H31, H32).
- F-H7 SEMP v1: `POST /SEMP` on the management port (8080 plain, 1943 TLS),
  Basic auth, body `<rpc><show><redundancy/></show></rpc>`. The reply must
  carry `execute-result code="ok"`. Path
  `/rpc-reply/rpc/show/redundancy/` holds `config-status`,
  `redundancy-status` (`Up` or `Down`), `active-standby-role` (`Primary`,
  `Backup`, `Monitor`, `Undefined`), `mate-router-name` and
  `virtual-routers/{primary|backup}/status/activity`. Which role string a
  monitor node reports is not settled (a documented example shows
  `Undefined`); the design treats every value other than `Primary` and
  `Backup` as "not a messaging node". [S5][S6][S7]
- F-H8 Activity values: `Local Active`, `Mate Active`, `Local Inactive`,
  `Subscriptions Pending`, `Shutdown`. A node is HA-active when the virtual
  router that matches its own role reads `Local Active`. Do not match on the
  operating-mode text. [S5][S6]
- F-H9 SEMP v2 (monitor API) has no HA activity or redundancy attribute and
  no path for it. HA activity over SEMP needs SEMP v1. [S8]
- F-H10 The standby node rejects client connections; the exact TCP behaviour
  is unverified. The monitor node carries no traffic. A typical HA failover
  takes about 30 seconds. The quorum rule is designed to prevent two active
  nodes; how long two nodes can both read `Local Active` during a
  failover is unmeasured (U11). The human: "much shorter in practice" than
  the documented 30 seconds (H31; takeover time K, U26). [S9]
- F-H11 Reference cadences: a published HAProxy sample uses `inter 3s fall 3
  rise 2` on `direct-active`; the Solace Helm chart probes `guaranteed-active`
  every 5 s; cloud load-balancer examples use 5 to 10 s with a threshold of
  2. Informative only; the design does not use these paths (H32).
  [S10][S11][S12]

## 2. Replication (DR)

Note 2026-12-17: the design does not use SEMP v2 (F-D3, F-D4, F-D9) since
H30 and H31; the role is read with SEMP v1 `local-status`, and these facts
stay as verified reference.

- F-D1 The replication role is per Message VPN (`replication state active |
  standby`, default standby) and takes effect only when replication is
  enabled for the VPN. There is no broker-wide role. Different VPNs may be
  active at different sites. [S13][S14]
- F-D2 Role and enablement are config-synced to the HA mate, never to the
  other site. [S13][S15]
- F-D3 SEMP v2 monitor, `GET /SEMP/v2/monitor/msgVpns` (and
  `/msgVpns/{msgVpnName}`), attributes readable at `vpn/read-only`: `state`
  (`up`, `down`, `standby` = operationally replication standby),
  `replicationRole` (`active`, `standby`; the configured role),
  `replicationEnabled`, `enabled`, plus `replicationBridgeUp`,
  `replicationQueueBound`, `serviceSmfPlainTextUp`, `serviceSmfTlsUp`,
  `serviceWebPlainTextUp`, `serviceWebTlsUp`,
  `serviceRestIncomingPlainTextUp`, `serviceRestIncomingTlsUp`. [S8] Note
  2026-12-17: measured values. On a replicated VPN, `state` reads `up` and
  `replicationRole` `active` at the active side, and `state` `standby` at
  the standby side (F-M7, F-M8). On a VPN without replication,
  `replicationEnabled` reads false and `replicationRole` reads `standby`
  while the VPN serves clients (F-M3). So `replicationRole` alone is not
  "standby site": it is the configured role and reads `standby` by default.
  `state` `standby` is the operational replication standby. Not used by the
  design (H31).
- F-D4 SEMP v2 mechanics: reply keys `data`, `links`, `meta`; paging through
  `meta.paging.nextPageUri`; `select=` takes a comma list whose commas must
  not be percent-encoded; a monitor GET of a missing object answers 400. The
  broker serves its own spec at `/SEMP/v2/monitor/spec`. Not used by the design (H31); paging of the SEMP v1
  list is F-R4. [S8][S16]
- F-D5 By default a replication-standby VPN rejects client logins. The
  error "403 Replication Is Standby" is sourced for SMF only; "503 Message
  VPN Unavailable" for a down VPN comes from a different community thread.
  Other protocols are unverified (U5). On active to standby the broker
  disconnects all clients except the replication bridge and clients whose
  client profile sets `allow-clients-when-standby`. Those clients have
  limited rights: Direct publish and subscribe, no Guaranteed publish, no
  endpoint create or modify, consume only from endpoints with ack
  propagation disabled. The docs differ on whether they are disconnected at
  the switch. [S14][S17][S18]
- F-D6 DR failover is a manual operator action. A controlled failover has a
  window in which both sites are standby. An uncontrolled failover, or a
  failed site that returns, can leave both sites active; Solace states proper
  operation cannot be guaranteed then. [S19][S20][S21]
- F-D7 With DMR, a VPN may stay down on a newly active node until cluster
  sync completes. The design's equivalent: a VPN
  is served only where `local-status` of `show message-vpn *` reads `Up`
  (`scenarios.md` R19, R20). [S9]
- F-D8 SEMP v1 `replication` form:
  `<rpc><show><message-vpn><vpn-name>NAME</vpn-name><replication/></message-vpn></show></rpc>`
  gives `admin-state` and `config-state` (`active`, `standby`, `n/a`). Not
  asked by the design (H31). [S6][S22] Note 2026-12-17:
  the wildcard form (`*` as the VPN name) is measured and expands (F-M2).
  On a VPN without replication, `config-state` reads `standby` with
  `admin-state` `shutdown` while the VPN serves clients, so `config-state`
  alone never means "replication standby" (F-M2). The role is read from
  `local-status` of `show message-vpn *` alone (F-M1, F-M7, F-M8; H30 and
  H31 in `README.md`).
- F-D9 What SEMP v2 reports for `state` and `replicationRole` on an
  HA-standby node, and whether SEMP v2 answers there at all, is unverified.
  Note 2026-12-17: measured only on standalone brokers, both replication
  sides (F-M3, F-M7, F-M8); an HA-standby node stays unverified (U2,
  obsolete: SEMP v2 is not used).

## 3. Services, TLS and transport

- F-T1 Default ports (software broker): SMF 55555, compressed 55003, TLS
  55443; Web transport 8008 and 1443; SEMP 8080 and 1943; health check 5550
  and 5553 (not used by the design, H31). Per-VPN services (REST 9000/9443,
  MQTT 1883/8883, MQTT over WebSocket 8000/8443, AMQP 5672/5671) have
  defaults only on the default VPN; on other VPNs the port is unassigned
  until set and must be unique. SMF and Web transport ports are broker-wide.
  [S3][S4]
- F-T2 Broker object (`GET /SEMP/v2/monitor`): `/virtualHostnames` maps an
  SNI host name to a Message VPN for clients that connect to a broker-wide
  port; SNI only; attributes `virtualHostname`, `msgVpnName`, `enabled`
  (default false). [S8]
- F-T3 No source says brokers accept the PROXY protocol; one Solace Cloud
  page says they do not. [S23] Measured on 2026-12-17 against a lab broker:
  with a PROXY v1 or v2 header sent ahead of the TLS ClientHello, the SMF
  TLS port answered with a TLS alert (v1, the same as for a garbage line) or
  a reset (v2), and the SEMP TLS port did not complete the handshake; the
  control connections without a header succeeded. Not tested: plain-text
  ports, the other client services, and a broker-side switch (none is
  documented). Behind a proxy that dials from its own address (the
  standard mode) the broker sees the proxy address as the client address;
  transparent mode (`design.md` 6.7) dials from the client's IP instead.
- F-T4 A broker holds one server certificate; it is not config-synced, so
  each node needs it. Clients validate the certificate against the host name
  they dialled (JCSMP and JMS validate SAN since API 10.14.0). [S24][S25][S26]
- F-T5 SNI is documented only for JCSMP and JMS (since API 10.10.0). C, .NET,
  Go, JavaScript and Python are unverified. No client sends SNI for a literal
  IP address. [S26]
- F-T6 Client-certificate authentication works only through pass-through.
- F-T7 Keepalive: the client APIs send an application keepalive every 3 s;
  the broker client profile default for TCP keepalive is idle 3 s, interval
  1 s, count 5. Solace gives no idle-timeout guidance for load balancers.
  [S27][S28]
- F-T8 Client guidance: a reconnect window of at least 300 s for HA. The
  recommended values are reconnect retries 20, retry wait 3000 ms and
  retries per host 5; the same page gives retries per host 1 for host
  lists. What counts is that retries x retries per host x wait reaches
  300 s. API defaults are far shorter (JCSMP: 3 retries, 3 s wait, about
  9 s). Reconnect retries -1 for DR. [S29][S30]
- F-T9 SEMP sessions. A broker has a limited number of them: the page on
  Broker Manager sessions gives 50 on a software broker scaled for 100
  connections, 150 for 1000 or more and 2,000 on an appliance. By default a
  session ends after 15 minutes idle or after 30 days in all. A broker with
  no free session answers `529 No SEMP Session Available`. A connection may
  be kept open; at most 500 SEMP v1 requests run at once, and at most ten
  requests per second are advised. [S76][S77][S78][S74]
  Measured for SEMP v1 on a lab broker (10.26) on 2026-12-19: a Basic login
  without a session cookie opens a new session; the reply sets the cookies
  `Session` and `ProxySession`; `Session` alone is accepted as the login and
  is not re-issued on later replies; SEMP v1 has no logout. What a broker
  answers for an expired session is not documented.
  Measured on the same broker on 2026-12-24: a `Session` cookie the broker
  does not know, a request without a login and a wrong password are each
  answered with HTTP 401 (`WWW-Authenticate: Basic realm="CLI"`), and so is
  the cookie of a session whose CLI user was deleted. A session left idle for
  16 minutes still answered: the two limits are broker settings, read with
  SEMP v2 as `serviceSempSessionIdleTimeout` and
  `serviceSempSessionMaxLifetime` in minutes, and that broker had 3600 and
  43200. So the reply to a session that ended at the idle limit itself is not
  measured, and a broker can keep an unused session far longer than 15
  minutes. SEMP v2 lists the open sessions (`/SEMP/v2/monitor/sessions`, with
  user, creation and last use). Every Basic login of that check stayed listed
  as a session of its own.

## 4. Go standard library (Go 1.27.5 source)

- F-G1 `io.Copy` between two `*net.TCPConn` on Linux uses `splice(2)`
  (`net/splice_linux.go`, `internal/poll/splice_linux.go`). Any wrapper type
  on either side, or an overridden `Read`/`Write`, falls back to a 32 KiB
  buffer per direction.
- F-G2 A splice holds one pipe for the whole call, also while idle: 6 file
  descriptors per proxied connection (2 sockets, 2 pipes). Pooled pipes linger
  for one or two GC cycles after a burst. Pipe creation failure silently falls
  back to the buffered loop.
- F-G3 Go asks for 1 MiB per pipe and ignores a refusal. Past the per-user
  soft limit (`fs.pipe-user-pages-soft`, default 16384 pages) new pipes are
  two pages. Throughput per call drops; correctness does not change.
- F-G4 Non-Linux targets copy through a 32 KiB buffer per direction (64 KiB
  per connection, about 3 GiB at 50,000).
- F-G5 Peeked bytes are replayed with a plain `Write` to the upstream
  `*net.TCPConn`, then `io.Copy` runs on the raw connections. `io.MultiReader`
  and replay wrappers lose splice or pin a 32 KiB buffer.
- F-G6 SNI peek without hand parsing: `tls.Server` over a recording
  connection whose `Write` fails and whose `Close` does nothing, with
  `GetConfigForClient` capturing `ServerName` and returning a sentinel error.
  The callback runs before any server write. Non-TLS and SSLv2 input yields
  `tls.RecordHeaderError` without calling the callback. A ClientHello is at
  most 65536 bytes plus record headers. Every byte read must be replayed.
- F-G7 Half close with `CloseWrite`; a clean end returns nil from `io.Copy`.
  A copy error does not say which side failed, so the relay rule is: nil
  half-closes the other leg, any error closes both legs. `SetLinger(0)`
  then `Close` is an abortive close. A reset is `ECONNRESET` on Linux and
  `WSAECONNRESET` on Windows.
- F-G8 `net.KeepAliveConfig` (Go 1.23+). Accepted and dialled connections
  get keepalive 15 s / 15 s / 9 and `TCP_NODELAY` unless told otherwise.
- F-G9 Listeners try MPTCP by default on Linux;
  `ListenConfig.SetMultipathTCP(false)`
  turns it off.
- F-G10 `Accept` under `EMFILE`/`ENFILE` returns the error without consuming
  the pending connection and without backoff. `net.Error.Temporary` is
  deprecated; test with `errors.Is(err, syscall.EMFILE)` or `ENFILE`.
- F-G11 Go never sets `IP_BIND_ADDRESS_NO_PORT`, `TCP_USER_TIMEOUT`,
  `SO_LINGER` or buffer sizes on its own. `syscall.TCP_USER_TIMEOUT` exists
  for linux/arm64 but not linux/amd64; the Linux value is 18 on every
  architecture.
- F-G12 `signal.NotifyContext` is one-shot: right for shutdown, wrong for
  SIGHUP. SIGHUP is never delivered on Windows.
- F-G13 Go does not read the cgroup memory limit; `GOMEMLIMIT` must be set.
  `GOMAXPROCS` follows the cgroup CPU quota since Go 1.25. Exception: only the
  quota of the process's own cgroup is read; a quadlet unit's `CPUQuota=` sits
  on the parent (service) cgroup, so the unit sets `GOMAXPROCS` (read in the
  Go and Podman sources, not run).
- F-G14 Go raises the soft `RLIMIT_NOFILE` to the hard limit at start on
  Unix. The hard limit must come from the runtime.
- F-G15 Initial goroutine stack: 2 KiB on Linux, 8 KiB on Windows, adaptive.
- F-G16 `golang.org/x/sys/unix` defines `IP_TRANSPARENT` (0x13),
  `IP_BIND_ADDRESS_NO_PORT` (0x18) and `IPV6_TRANSPARENT` (0x4b) for Linux
  (`zerrors_linux.go`). [S50]
- F-G17 `net.Dialer.Control` runs "after creating the network connection
  but before actually dialing". A `LocalAddr` of one address family with a
  destination that has addresses of the other family only fails with "no
  suitable address found" (`src/net/dial.go`). [S51]
- F-G18 The splice path looks at neither the local address nor socket
  options (`src/net/splice_linux.go`). [S51]

## 5. Linux and container runtimes

- F-L1 Default ephemeral range 32768-60999 (28,232 ports), per network
  namespace [S31]. Derived, not stated by a source: connections from one
  source address to one destination `ip:port` cannot exceed the range size,
  because each needs its own source port. Exhaustion on `connect` is
  `EADDRNOTAVAIL` [S32].
- F-L2 `net.ipv4.ip_local_port_range` is on the Kubernetes safe-sysctl list
  and is settable per container in Docker and Podman on a private network
  namespace. [S33][S34]
- F-L3 With bridge networking and masquerade, several containers on one host
  share the host address toward a broker, so their port spaces are not
  independent at the host. (Derived, not measured.)
- F-L4 Docker Engine 29 lowered the default container `RLIMIT_NOFILE` to 1024
  soft. Podman defaults to 1048576 unless the rootless user's hard limit is
  lower. Kubernetes has no stable pod-level ulimit field; pods inherit the
  runtime's limit. `fs.nr_open` (default 1048576) caps it. [S35][S36][S37]
- F-L5 `net.core.somaxconn` defaults to 4096 in a new network namespace; Go
  reads it at listen time. An overflowing accept queue drops the handshake
  and the client retransmits. [S31]
- F-L6 Conntrack: bridge networking with published ports costs about two
  entries per proxied connection in the host table (derived). The table
  maximum is global and not settable from a container. Established entries
  time out after 5 days (kernel default) or 24 h (kube-proxy default); TCP
  keepalive keeps them alive. [S38][S39]
- F-L7 Kernel socket memory and pipe buffers are charged to the container's
  memory cgroup (cgroup v2). [S40]
- F-L8 Binding below `net.ipv4.ip_unprivileged_port_start` (default 1024)
  needs a capability. Publishing a low host port to a high container port
  needs none on rootful Docker, rootful Podman and Kubernetes Services.
  Rootless Podman cannot publish host ports below 1024 without a host
  setting. [S31][S41]
- F-L9 Rootless Podman networking is `pasta` from Podman 5.0; one pasta
  instance has a flow-table ceiling of 131,071 flows. No runtime document
  gives a recipe for high connection counts. (single read) [S42][S43]
- F-L10 Quadlet key floors: quadlet itself 4.4; `Secret=`, `Health*=` 4.5;
  `Ulimit=` 4.7; `ReadOnlyTmpfs=` 4.8; `StopTimeout=` and repeatable
  `Ulimit=` 5.0. Quadlet generates neither `Restart=` nor `TimeoutStopSec=`
  for a `.container` unit. `NoNewPrivileges=` belongs in `[Container]`.
  (single read) [S44]
- F-L11 Compose: file-sourced secrets ignore `uid`, `gid` and `mode`, so the
  host file must already be readable by the container user.
  `stop_grace_period` defaults to 10 s. (single read) [S45]
- F-L12 Kubernetes: `terminationGracePeriodSeconds` defaults to 30 s;
  endpoint removal runs concurrently with SIGTERM; readiness failure removes
  the pod from the Service, liveness failure restarts it.
  `externalTrafficPolicy: Local` keeps the client source address. [S46][S47]
- F-L13 The "restricted" Pod Security Standard requires
  `allowPrivilegeEscalation: false`, `capabilities.drop: [ALL]`,
  `runAsNonRoot: true` and a seccomp profile of `RuntimeDefault` or
  `Localhost`. [S48]
- F-L14 `TCP_USER_TIMEOUT` bounds how long transmitted data may stay
  unacknowledged, and how long buffered data may stay untransmitted because
  of a zero window, before the kernel closes the connection with
  `ETIMEDOUT`. With keepalive on, it overrides keepalive in deciding when
  to close after a keepalive failure; it does not change when probes are
  sent. Without it, a packet is retransmitted `tcp_retries2` times (default
  15, about 13 to 30 minutes). [S49]
- F-L15 The side that sends the first FIN keeps the connection's port pair
  in TIME_WAIT (60 s, a kernel constant; from memory, confirmed by gate
  L2b). `net.ipv4.tcp_tw_reuse` is 2 on current kernels (read on a 6.12
  host): TIME_WAIT ports are reused for loopback only.

Transparent mode (H15, added 2026-12-17):

- F-L16 `IP_TRANSPARENT` and `IPV6_TRANSPARENT` return `EPERM` unless the
  caller has `CAP_NET_RAW` or `CAP_NET_ADMIN` in the user namespace that
  owns the socket's network namespace (`net/ipv4/ip_sockglue.c`,
  `net/ipv6/ipv6_sockglue.c`). `CAP_NET_RAW` is accepted since Linux 3.2
  (commit 6cc7a765c298). The man page: "This requires that routing be set
  up in a way that packets going to the foreign address are routed through
  the TProxy box". [S52][S53][S54][S55]
- F-L17 Option numbers (kernel uapi `in.h`, `in6.h`): `IP_FREEBIND` 15,
  `IP_TRANSPARENT` 19, `IP_BIND_ADDRESS_NO_PORT` 24, `IPV6_TRANSPARENT` 75.
  `IP_FREEBIND` or the sysctl `ip_nonlocal_bind` allow the bind to a
  non-local address but not the connect from it: the output route lookup
  accepts a non-local source only for a transparent socket
  (`net/ipv4/route.c`, `FLOWI_FLAG_ANYSRC`). The kernel version that added
  `IPV6_TRANSPARENT` is unverified. [S56]
- F-L18 `IP_BIND_ADDRESS_NO_PORT` (Linux 4.2): "The port will later be
  automatically chosen at connect(2) time, in a way that allows sharing a
  source port as long as the 4-tuple is unique." No source read states how
  it combines with `IP_TRANSPARENT` (U16). [S57]
- F-L19 The kernel TPROXY document gives the recipe that delivers packets
  addressed to a non-local address to a local transparent socket: a socket
  match that sets a packet mark (nft form `meta l4proto tcp socket
  transparent 1 meta mark set 1 accept`), `ip rule add fwmark 1 lookup 100`
  and `ip route add local 0.0.0.0/0 dev lo table 100`; nf_tables support
  from Linux 4.18. It does not state that a proxy that only originates
  connections can do without the TPROXY target; that is inferred from the
  document and from the Envoy and mmproxy set-ups (F-L20, U15). [S58]
- F-L20 Prior art states the same prerequisite. HAProxy `source ... usesrc
  clientip`: "the destination servers have to route their traffic back to
  this address through the machine running HAProxy"; it needs root or
  `cap_net_raw`; `usesrc client` also keeps the client port but "can cause
  problems when IP connection tracking is enabled". nginx `proxy_bind
  $remote_addr transparent` (workers inherit `CAP_NET_RAW` since 1.13.8):
  "It is also necessary to configure kernel routing table to intercept
  network traffic from the proxied server". Envoy original source filter:
  "The network must be configured to forcefully route any traffic whose IP
  was replicated by Envoy back through the Envoy host". mmproxy and
  go-mmproxy work only for a backend on the same host (loopback routing).
  [S59][S60][S61][S62]
- F-L21 capabilities(7): ambient capabilities (Linux 4.3) are preserved
  across `execve` of an unprivileged program and become permitted and
  effective. Both `CAP_NET_ADMIN` and `CAP_NET_RAW` list "bind to any
  address for transparent proxying". Interface configuration, routing
  tables and firewall administration belong to `CAP_NET_ADMIN`;
  `CAP_NET_RAW` covers raw and packet sockets (from memory, not re-read).
  Whether `CAP_NET_RAW` also allows `SO_MARK` on the lab kernel is open
  (U17). [S63]
- F-L22 `no_new_privs` renders file capabilities non-functional. Whether it
  leaves ambient capabilities intact is not stated there (U17). [S64]
- F-L23 Podman sets the ambient and inheritable capabilities of a non-root
  user from the explicit cap-add list
  (`pkg/specgen/generate/security_linux.go`). Docker does not: an added
  capability of a non-root process is not effective (moby issue 8460; moby
  has no ambient handling). Kubernetes does not either (kubernetes issue
  56374 open; KEP-2763 not implemented; a CRI-O comment: "Kubernetes is not
  yet ambient capabilities aware"). [S65][S66][S67]
- F-L24 user_namespaces(7): "Privileged operations on resources governed by
  the nonuser namespace require that the process has the necessary
  capabilities in the user namespace that owns the nonuser namespace". A
  rootless container therefore holds no capability over the host network
  namespace. [S68][S69]
- F-L25 Quadlet keys (podman-systemd.unit(5)): `AddCapability=`,
  `DropCapability=` (`all` drops all), `Network=`, `User=`,
  `NoNewPrivileges=`, `ReadOnly=`. Quadlet exists since Podman 4.4.0; the
  page states no version floor for these keys (compare F-L10). [S44]
- F-L26 Pod Security Standards: baseline forbids host namespaces
  (`hostNetwork`) and adding capabilities outside a list that contains
  neither `NET_ADMIN` nor `NET_RAW`; restricted allows adding only
  `NET_BIND_SERVICE`. [S48]
- F-L27 Persistence on RHEL-like hosts: `nftables.service` loads the
  includes of `/etc/sysconfig/nftables.conf` (RHEL pages seen in search
  results only, not read in full); NetworkManager profiles carry
  `ipv4.routing-rules` and routes with a `table` attribute. [S70][S71]
- F-L28 A reset after a FIN (seen in the relay tests on Linux 6.12, not a
  documented source): a socket that has already read its peer's FIN keeps
  reporting end of stream when the peer resets afterwards; the reset shows
  only on the next write, as `EPIPE`, and a half close of a leg that was
  reset before it fails with `ENOTCONN`. A close of a socket that still
  holds unread bytes sends a reset instead of a FIN.

## 5a. Measured on lab brokers, 2026-12-17

Two kinds of lab broker, both software brokers, version 10.26.0: a
standalone broker (no redundancy, no replication enabled; M1 to M6 in
`scenarios.md`) and a replicated pair of standalone brokers (no HA
redundancy; one Message VPN replicated between them; the replication
bridge between the two read down at that moment; M7 to M11). "Active side"
is the broker whose copy of the VPN holds the replication role active,
"standby side" the other. Read-only requests only. The values below were
checked against the raw captures by the agent on 2026-12-17.

- F-M1 Standalone broker, SEMP v1 `show message-vpn` with the VPN name `*`:
  one reply listed all five Message VPNs, with no `more-cookie`; the `*`
  was expanded by the broker. Each VPN, none of them replicated, read
  `enabled` `true`, `operational` `true` and `local-status` `Up`. Per VPN
  the reply began with `name`, `is-management-message-vpn`, `enabled`,
  `operational`, `locally-configured` and `local-status`, followed by
  counters; no `down-reason` element was present. VPN names containing
  spaces came back.
- F-M2 Standalone broker, SEMP v1 `show message-vpn` with the VPN name `*`
  and the `replication` form: the `*` was expanded, one entry per VPN. On
  every VPN (none replicated) `admin-state` read `shutdown` and
  `config-state` read `standby`, while the VPN served clients.
- F-M3 Standalone broker, SEMP v2 monitor VPN list: on every VPN (none
  replicated) `state` read `up`, `replicationEnabled` false and
  `replicationRole` `standby`.
- F-M4 Standalone broker, SEMP v1 `show redundancy`: `config-status`
  `Shutdown`, `redundancy-status` `Down`, `redundancy-mode` `N/A`,
  `active-standby-role` `Primary`, `mate-router-name` empty, activity of
  the primary virtual router `Local Active`, of the backup virtual router
  `Shutdown`. The same with and without replication and on both
  replication sides (F-M9).
- F-M5 Standalone broker, health-check port: `/health-check/readiness`
  answered 200 with `{"ready":true}`; `/health-check/direct-active` and
  `/health-check/guaranteed-active` answered 200 with an empty body.
- F-M6 Standalone broker, durations: SEMP v1 requests took 0.15 to 0.26 s,
  the SEMP v2 request 0.33 s; each request used a fresh TLS handshake, on
  an idle broker, with few observations.
- F-M7 Replicated pair, active side, the replicated VPN: SEMP v1
  `show message-vpn` `enabled` `true`, `operational` `true`, `local-status`
  `Up`; the `replication` form `admin-state` `enabled` and `config-state`
  `active`; SEMP v2 `state` `up`, `replicationEnabled` true and
  `replicationRole` `active`.
- F-M8 Replicated pair, standby side, the replicated VPN: SEMP v1
  `show message-vpn` `local-status` `Standby`, with `enabled` `true` and
  `operational` `true`; the `replication` form `admin-state` `enabled` and
  `config-state` `standby`; SEMP v2 `state` `standby`, `replicationEnabled`
  true and `replicationRole` `standby`. The system VPN `#config-sync` was
  in the list on this broker only: `local-status` `Up`; in the
  `replication` form `admin-state` `n/a` and `config-state` `n/a`; SEMP v2
  `state` `up`, `replicationEnabled` false, `replicationRole` `standby`.
  `operational` `true` on a standby VPN means `operational` is not
  "serving".
- F-M9 Replicated pair, SEMP v1 `show redundancy` on both brokers: the same
  values as F-M4, the own role's virtual router `Local Active` on both.
  The reply carries no replication role; it reads the same on the active
  side and on the standby side.
- F-M10 Replicated pair, health-check port on both brokers: readiness
  answered 200 with `{"ready":true}`, and `direct-active` and
  `guaranteed-active` answered 200 with an empty body, on the active side
  and on the standby side.
- F-M11 Replicated pair, durations on idle brokers, a fresh TLS handshake
  each: SEMP v1 requests took 0.13 to 0.39 s, once 0.89 s; SEMP v2
  requests 0.26 to 0.32 s.
- F-M12 SEMP v1 access levels of a CLI user, one standalone lab broker
  (10.26), 2026-12-24, with a user made for the check and deleted after it
  (answers U4 in part). Global access level `read-only`: `show redundancy`
  and `show message-vpn *` both answer, the list with all five Message VPNs,
  whether the user's default VPN access level is `none` or `read-only`.
  Global `none` with VPN default `read-only`: `show redundancy` is refused,
  the VPN list answers with all five. Global `none` with VPN default `none`:
  both are refused. A refusal is HTTP 200 with
  `<execute-result code="fail" reason="unauthorized" reasonCode="72"/>` and
  the element `<permission-error>Command prohibited due to Authorization
  Access Level</permission-error>`, so it is the class `execute`, not
  `auth`. Not measured: a user with an access-level exception for single
  VPNs (the reply for a VPN it may not read), and an HA or replicated node.

Limits: nothing was measured on an HA pair, on a monitor node, during a
failover or switchover, or with a VPN down or disabled.

## 5b. SEMP v1 schema (request and reply XSD, broker 10.26.0)

Read locally, schema version broker/10.26.0. Line numbers are those of the
schema files. [S6][S72]

- F-X1 The name type of the `show message-vpn` request is a string of 1 to
  32 characters with no pattern (request lines 474 to 476), so the schema
  does not forbid `*` for `show` and says nothing about expansion
  (expansion is measured, F-M1, F-M2). The name types of the `configure`
  requests have the same length limits and the pattern `[^*?]+`: they
  forbid `*` and `?` (request lines 486 to 496).
- F-X2 The summary reply (`show message-vpn`) fields are at reply lines 5862
  to 5935: among them `name`, `local-status` (a free string with no
  enumeration, line 5877), `enabled`, `operational`, `locally-configured`
  and `down-reason` (an optional free string, line 5878). The documented
  `local-status` values are in F-R5.
- F-X3 (the design does not ask this form, H31, H32; kept as reference)
  The `replication` reply is at reply lines 6953 to 7138: `vpn-name`,
  `admin-state`, `config-state` and the bridge states; no `operational`
  field. `admin-state` is enumerated as `enabled`, `shutdown`, `n/a`;
  `config-state` as `active`, `standby`, `n/a` (lines 6953 to 6980).
- F-X4 (the design does not ask this form, H31, H32; kept as reference)
  The summary reply and the `replication` reply are alternatives of one
  choice (reply line 5862): a reply carries one or the other, so the two
  need two requests. Top-level `show replication` has no per-VPN list
  (request line 25865, reply line 8290).
- F-X5 `count` and `num-elements` exist on the summary form only (request
  lines 24788 to 24790); the `replication` form has no count option
  (request lines 24817 to 24827). `more-cookie` is an opaque optional child
  of the reply (reply lines 9829 to 9834). How the `replication` form pages
  on a broker with many VPNs is unknown.
- F-X6 In `show redundancy` every role and activity field is a free string,
  without enumeration. The values of F-H7 and F-H8 are documented or
  observed, not enforced by the schema.

## 5c. Documentation research, 2026-12-17

Note 2026-12-17: the design asks none of F-R1 to F-R3 (readiness and the
health-check port are dropped, H31, H32); they stay as verified reference.

- F-R1 `/health-check/readiness` "determines if an event broker is ready for
  failover operations". 200 ready, 503 not ready, 400 invalid request. Body
  `{"ready":true}` or `{"ready":false,"unreadySubsystems":[...]}`, naming
  `config-sync` and `redundancy`. Made for orchestration, in particular
  Kubernetes readiness probes. A pod-disruption-budget note speaks of "a
  standby that reports not ready". The page states neither the status per
  role (active, standby, monitor) nor the broker version that introduced
  the path. [S1]
- F-R2 The Solace Kubernetes Helm quickstart's readiness script
  (`templates/solaceConfigMap.yaml`, `readiness_check.sh`) uses
  `guaranteed-active` and SEMP (it checks for `Mate Active` on a pod that is
  not active), not `/health-check/readiness`. [S11]
- F-R3 A monitor node answers 503 on both `guaranteed-active` and
  `direct-active`; on 10.25.11 and earlier the health-check port is off by
  default on monitor nodes. [S2]
- F-R4 SEMP v1 paging (`scenarios.md` R4 follows it): "Show commands may return paged data even if paging
  was not requested"; the `more-cookie` in the reply carries the next
  request; at most 100 objects per request; the HTTP reply size limit is
  33,554,432 bytes. The community Prometheus exporter follows `more-cookie`
  and removes duplicate VPN names. [S74][S75]
- F-R5 `show message-vpn *` "displays all Message VPNs". The documented
  `local-status` values are Disabled, Down, Up and Unconfigured ("Up means
  the Message VPN is administratively enabled and external clients are
  allowed to connect"). `Standby` is not documented; it is measured (F-M8), and is
  the basis of the reading of `scenarios.md` R20. One community forum post (single, unofficial) also reports "Status:
  Standby" on a replication-standby node. [S73]

## 6. Lab unknowns (confirmed by captures)

Under H33 no signal unknown blocks a work order: they are confirmations
made during the build. The transparent-mode unknowns U15 to U19 and U22 keep
their stop conditions; U28 (multi-active, H37) stops nothing. An unknown that is answered or no longer needed keeps
its row and gets a dated note.

| # | Unknown | Design effect |
| --- | --- | --- |
| U1 | Health-check result on the HA-active node of a replication-standby site, and during activation. Obsolete 2026-12-17: the design does not use the health check (H31, H32). Measured answer kept: for a standalone node at the standby side, 200 on all three paths (F-M10); the HA-active node of an HA pair was never measured | None (obsolete) |
| U2 | SEMP v2 `state`, `replicationRole` on an HA-standby node; does SEMP v2 answer there. Obsolete 2026-12-17: SEMP v2 is not used (H30, H31). Measured answer kept: standalone brokers only, `state` `standby` at the standby side and `replicationRole` `standby` with `replicationEnabled` false on a non-replicated VPN, F-D3 | None (obsolete); the four-way picture of the HA-standby node is U23 |
| U3 | `show redundancy` reply on a standalone broker and after `release-activity`. First half answered 2026-12-17: standalone `show redundancy` reads own-role activity `Local Active`, role `Primary`, `redundancy-status` `Down`, F-M4. Second half open, a confirmation: the reply after `release-activity` | Probe parsing |
| U4 | Minimum SEMP access level for `show redundancy` and for `show message-vpn *`, and whether a non-admin read-only account sees every Message VPN (`scenarios.md` SC60). Mostly answered 2026-12-24 (F-M12): global access level `read-only` is the lowest that answers both, and it lists every VPN; a lower level is refused with `execute-result` `fail`, reason `unauthorized`. Open: an account with an access-level exception for single VPNs | Deployment docs; A3 |
| U5 | TCP and login behaviour of a standby node and of a standby VPN, per protocol (SMF, Web transport, REST, MQTT, AMQP) | Client docs; refusal mode (H23, decided; this measures what a client sees) |
| U6 | Which client APIs send SNI | SNI routing coverage |
| U7 | Client API behaviour on accept-then-reset | Refusal mode (H23, decided; this measures what a client sees) |
| U8 | Paging (`more-cookie`) behaviour of `show message-vpn *`; reply for a VPN the user may not read (partly answered 2026-12-17: five VPNs came back in one reply without a cookie, F-M1; paging on a broker with many VPNs and the reply for a VPN the user may not read are open) | Probe parsing (`scenarios.md` R4) |
| U9 | `show redundancy` on a monitor node: role and activity strings | Role guard (design 4.1) |
| U10 | The sequence of `local-status` values, and the seconds between them, on activation and on demotion of a replicated VPN; what a login gets in that window | The windows of `scenarios.md` SC32 to SC36 and SC40 (R20, R21) |
| U11 | Longest time two nodes of one site both read `Local Active` during a failover | `rise`; the `ha-conflict` rule |
| U12 | `local-status` and login result for a VPN that is shut down, and for one with replication disabled at one site (not answered; 2026-12-17 measured only a VPN without replication, which serves and reads `Up`, F-M1, F-M2; nothing on a VPN shut down or with replication disabled at one site) | The `not-up` reading (`vpn-not-up`, `scenarios.md` R20) |
| U13 | Characters and length the broker accepts in a VPN name. Answered 2026-12-17 as far as the design needs: names of 1 to 32 characters without `*`, `?` or control characters (the SEMP v1 schema's configure pattern, F-X1), spaces allowed (F-M1); a VPN name is never put into a request (the wildcard is used), it is only compared with reply text. The proxy's own grammar is narrower than the broker's (decided 2026-12-17): 1 to 32 characters, printable ASCII only (0x20 to 0x7E), not `*`, not `?`, no leading or trailing space | VPN-name grammar (design 3) |
| U14 | Do open client connections close on release-activity, on demotion to standby, on node stop | Client guidance; H6 wording |
| U15 | Does the host recipe of `design.md` 6.7 (socket match and mark, policy rule, local route, no TPROXY target) deliver broker replies to the transparent socket on the lab host, for IPv4 and for IPv6 (the `ip -6` lines, the `inet` table with `socket transparent`, chain priority -150; F-L19 covers only the IPv4 form); what `rp_filter`, `ip_forward` and firewalld need | Host set-up files and deployment doc (WO-23) |
| U16 | Do `IP_TRANSPARENT` (and `IPV6_TRANSPARENT`) and `IP_BIND_ADDRESS_NO_PORT` work together, and can `IP_BIND_ADDRESS_NO_PORT` be set on an `AF_INET6` socket; which errno comes back without the option and without the capability; which errnos a transparent bind or connect returns and how they map to dial error reasons | Transparent dial, its error mapping and the self-check (`design.md` 6.7, 8, WO-22) |
| U17 | Does a non-root container user keep ambient `NET_RAW` under `NoNewPrivileges=true` in a rootful Podman quadlet (CapEff); under that posture, do adding a route, adding an nft table and setting `SO_MARK` fail | Transparent quadlet posture (`design.md` 10, 13, WO-23); a failed U17 stops only the quadlet set |
| U18 | Does the broker show the client address (`clientAddress`, `show client`) and apply client-connect ACL exceptions to it, per protocol | Whether transparent mode serves its purpose (H15) |
| U19 | What the return route from the lab brokers to the client networks looks like; does an on-link client break as expected | Prerequisites (`design.md` 6.7); A10; deployment doc |
| U20 | Do two brokers without HA redundancy that replicate a VPN (DR only), and a replicated pair where only one side has HA redundancy (HA with DR on one site only), report the per-VPN replication role in `local-status` as an HA pair does; what does `show redundancy` say on them. Answered 2026-12-17 for a replicated pair of standalone brokers: the per-VPN role reads `Up` / `Standby` in `local-status`, F-M7, F-M8; `show redundancy` carries no replication role and reads `Local Active` on both, F-M9; the one-site-HA shape is a confirmation (U23) | Role mapping of a one-node site (`design.md` 2, 4.1, 4.6); the DR-only and one-site-HA shapes (H16) |
| U21 | With keepalive 15 s / 5 s / 3 and `TCP_USER_TIMEOUT` 10 s on a leg (D12), after how many seconds is an idle peer that vanished closed; and does a live peer that keeps a zero window for 10 s with data waiting get cut at 10 s (F-L14 states the bounds only) | `keepalive.user_timeout` default and the dead-peer text (`design.md` 6.4, E7, L7) |
| U22 | Under rootful Docker with the keys of the Compose transparent set (`user: "0:0"`, `cap_drop: [ALL]`, `cap_add: [NET_RAW]`, `no-new-privileges`, read-only root, host networking): does the process hold `NET_RAW` as its only effective capability (CapEff); does the transparent dial work with the same host recipe as the quadlet set; do Docker's own packet-filter rules interfere with the mark rule; can the process read a mode 0400 file owned by uid 0 and one owned by 65532; what do adding a route, adding an nft table and setting `SO_MARK` do | Compose transparent posture (`design.md` 10, 13, WO-23); a failed or missing U22 stops only the Compose set |
| U23 | `local-status` on the four nodes of a real HA pair with DR (the four-way picture of `scenarios.md` 2.4: `Up`, `Down` assumed, `Standby`, `Down` stated); the sequence of values during demotion, activation and promotion before demotion (the windows of SC32, SC35, SC36, SC40); `Disabled` and absent in practice. A confirmation (H33) | `scenarios.md` R19 to R21 |
| U25 | `show redundancy` own-role virtual router activity on a standby while its mate is active, on the survivor between its mate's death and the takeover, and with the mate link down. A confirmation (H33), needed only for a later change that uses the mate's view | `scenarios.md` R17 |
| U26 | Latency of `show redundancy` and `show message-vpn *` during an HA failover and a DR activation (idle brokers: F-M6, F-M11); does SEMP answer during a failover; the real takeover time K. A confirmation (H33) | `semp.timeout`; `scenarios.md` TM10 |
| U28 | Multi-active transparent topology (H37; run in LAB-03 with the product on two proxy hosts): do two transparent instances with disjoint client source addresses serve at the same time with each client's IP as upstream local address; is a source that is not on an instance's `allow_sources` refused cleanly at that instance; what does a source see that reaches an instance while the brokers' route for it points at the other instance (the documented symptom). A confirmation: if it fails or cannot run, the key stays and multi-active is documented as not verified | `design.md` 6.7, E47; `docs/deployment.md` (WO-23); not a stop condition |

U24 was proposed in `scenarios.md` together with readiness and removed with
it; it was never added to this table. No id is renumbered.

U21 is not closed by LAB-01. It is measured in LAB-02 with load gate L7
(`design.md` 14) and recorded in `docs/capacity.md`; WO-05 carries it as
open. Until then the design states only the bounds of F-L14.

U20 (answered 2026-12-17 on a replicated pair of standalone brokers, see
the table) is further confirmed by the L-SA drills of `lab-spike.md` section
4 (`sa-repl`, `sa-steady`), which need a standalone broker (a second one with
replication to it, if available); without them it is recorded "not run".

U15 to U19 (transparent mode) are closed by the drills of `lab-spike.md`
section 8 in LAB-01, run with `labcapture forward -transparent` before the
feature is built; LAB-03 repeats them with the product. The drills per
unknown: U15 `tp-recipe`, `tp-sysctl`, `tp-firewalld`, `tp-v6`; U16
`tp-recipe`, `tp-no-option`, `tp-no-cap`, `tp-v6`; U17 `tp-ambient`,
`tp-privs`; U18 `tp-broker-view`, `tp-acl`; U19 `tp-on-link`, `tp-routes`.
`tp-v6` runs only where the lab has IPv6; otherwise U15 and U16 keep their
IPv6 part open and the IPv6 statements of `design.md` 6.7 stay `[LAB]`.
A U17 that failed or was not run means WO-23 builds no quadlet set, the
same as an unrun U22 for the Compose set below.

U22 (the Docker posture of the Compose transparent set, H29) is closed by
the drills `tp-ambient-docker` and `tp-docker-dial` of the same section,
which need rootful Docker on the lab host; LAB-03 repeats them with the
product. Without rootful Docker the answer is "not run", and WO-23 does not
build the Compose set.

## 7. Sources

- [S1] https://docs.solace.com/Admin/Health-Checks-Readiness-Probes.htm
- [S2] https://docs.solace.com/Admin/Load-Balancer-Health-Check.htm
- [S3] https://docs.solace.com/Admin/Default-Port-Numbers.htm
- [S4] https://docs.solace.com/Software-Broker/SW-Broker-Configuration-Defaults.htm
- [S5] https://docs.solace.com/Features/HA-Redundancy/Monitoring-SW-Broker-Redundancy.htm
- [S6] https://products.solace.com/download/PUBSUB_STAND_SEMP_REPLY_SCHEMA
- [S7] https://github.com/solacecommunity/solace-prometheus-exporter/blob/master/internal/semp/getRedundancySemp1.go
- [S8] https://docs.solace.com/API-Developer-Online-Ref-Documentation/swagger-ui/software-broker/monitor/index.html
- [S9] https://docs.solace.com/Overviews/SW-Broker-Redundancy-and-Fault-Tolerance.htm
- [S10] https://github.com/arih1299/solace-haproxy-sample/blob/master/haproxy.cfg
- [S11] https://github.com/SolaceProducts/pubsubplus-kubernetes-helm-quickstart
- [S12] https://docs.solace.com/Cloud/Deployment-Considerations/installing-ps-cloud-k8s-eks-specific-req.htm
- [S13] https://docs.solace.com/Features/DR-Replication/Replication-VPN-Level-Settings.htm
- [S14] https://docs.solace.com/Features/DR-Replication/Replication-Deployment-Options.htm
- [S15] https://docs.solace.com/Overviews/Config-Sync-Overview.htm
- [S16] https://docs.solace.com/Admin/SEMP/SEMP-API-Archit.htm
- [S17] https://docs.solace.com/Security/Configuring-Client-Profiles.htm
- [S18] https://community.solace.com/t/how-do-avoid-403-replication-is-standby/1447
- [S19] https://docs.solace.com/Features/DR-Replication/Switching-Service-Overview.htm
- [S20] https://docs.solace.com/Features/DR-Replication/Perf-Con-Fail-Over.htm
- [S21] https://docs.solace.com/Features/DR-Replication/Recov-Uncon-Fail-Over.htm
- [S22] https://docs.solace.com/Features/DR-Replication/Monitoring-Replication.htm
- [S23] https://docs.solace.com/Cloud/Deployment-Considerations/installing-in-k8s-ske.htm
- [S24] https://docs.solace.com/Security/Managing-Server-Certs.htm
- [S25] https://docs.solace.com/Security/Configuring-Server-Cert-Validation.htm
- [S26] https://products.solace.com/download/JAVA_API_RN
- [S27] https://docs.solace.com/API/API-Developer-Guide/Setting-Client-Keepalive.htm
- [S28] https://docs.solace.com/Services/Configuring-TCP-Settings.htm
- [S29] https://docs.solace.com/API/API-Developer-Guide/Redundancy-BP.htm
- [S30] https://docs.solace.com/API/API-Developer-Guide/Replication-BP.htm
- [S31] https://www.kernel.org/doc/html/latest/networking/ip-sysctl.html
- [S32] https://man7.org/linux/man-pages/man2/connect.2.html
- [S33] https://kubernetes.io/docs/tasks/administer-cluster/sysctl-cluster/
- [S34] https://docs.docker.com/reference/cli/docker/container/run/
- [S35] https://docs.docker.com/engine/release-notes/29/
- [S36] https://docs.podman.io/en/latest/markdown/podman-run.1.html
- [S37] https://www.kernel.org/doc/html/latest/admin-guide/sysctl/fs.html
- [S38] https://www.kernel.org/doc/html/latest/networking/nf_conntrack-sysctl.html
- [S39] https://kubernetes.io/docs/reference/command-line-tools-reference/kube-proxy/
- [S40] https://www.kernel.org/doc/html/latest/admin-guide/cgroup-v2.html
- [S41] https://github.com/containers/podman/blob/main/rootless.md
- [S42] https://github.com/containers/podman/blob/main/RELEASE_NOTES.md
- [S43] https://passt.top/passt/tree/flow.h
- [S44] https://docs.podman.io/en/latest/markdown/podman-systemd.unit.5.html
- [S45] https://github.com/compose-spec/compose-spec/blob/main/05-services.md
- [S46] https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/
- [S47] https://kubernetes.io/docs/tutorials/services/source-ip/
- [S48] https://kubernetes.io/docs/concepts/security/pod-security-standards/
- [S49] https://man7.org/linux/man-pages/man7/tcp.7.html
- [S50] `golang.org/x/sys/unix`, file `zerrors_linux.go`
- [S51] Go source at go1.27.5: `src/net/dial.go`, `src/net/splice_linux.go`
- [S52] https://raw.githubusercontent.com/torvalds/linux/master/net/ipv4/ip_sockglue.c
- [S53] https://raw.githubusercontent.com/torvalds/linux/master/net/ipv6/ipv6_sockglue.c
- [S54] https://lore.kernel.org/all/1319148614-6739-1-git-send-email-zenczykowski@gmail.com/ (commit 6cc7a765c298)
- [S55] https://man7.org/linux/man-pages/man2/IP_TRANSPARENT.2const.html
- [S56] Linux source (torvalds/linux, master): `include/uapi/linux/in.h`,
  `include/uapi/linux/in6.h`, `net/ipv4/route.c`
- [S57] https://man7.org/linux/man-pages/man2/IP_BIND_ADDRESS_NO_PORT.2const.html
- [S58] https://docs.kernel.org/networking/tproxy.html
- [S59] https://docs.haproxy.org/3.0/configuration.html
- [S60] https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_bind
- [S61] https://www.envoyproxy.io/docs/envoy/latest/configuration/listeners/listener_filters/original_src_filter
- [S62] https://blog.cloudflare.com/mmproxy-creative-way-of-preserving-client-ips-in-spectrum/
- [S63] https://man7.org/linux/man-pages/man7/capabilities.7.html
- [S64] https://man7.org/linux/man-pages/man2/PR_SET_NO_NEW_PRIVS.2const.html
- [S65] Podman source (github.com/containers/podman):
  `pkg/specgen/generate/security_linux.go`
- [S66] moby/moby issue 8460 (github.com/moby/moby)
- [S67] kubernetes/kubernetes issue 56374; kubernetes/enhancements KEP-2763;
  the CRI-O source comment quoted in F-L23
- [S68] https://man7.org/linux/man-pages/man7/user_namespaces.7.html
- [S69] http://blog.podman.io/2023/12/interaction-between-user-namespaces-and-capabilities/
- [S70] https://networkmanager.dev/docs/api/latest/nm-settings-nmcli.html
- [S71] Red Hat Enterprise Linux documentation on `nftables.service` and
  `/etc/sysconfig/nftables.conf`: seen in search results only, not read in
  full; no page is cited
- [S72] SEMP v1 schema (request and reply XSD), broker 10.26.0: the request
  schema, read locally (no published address recorded); the reply schema is
  [S6]
- [S73] https://docs.solace.com/Features/VPN/Monitoring-VPN-Stats.htm; one
  Solace community forum post (single, unofficial; no address recorded)
- [S74] https://docs.solace.com/Admin/SEMP/Using-Legacy-SEMP.htm
- [S75] https://github.com/solacecommunity/solace-prometheus-exporter
- [S76] https://docs.solace.com/Admin/SEMP/SEMP-Security.htm
- [S77] https://docs.solace.com/Admin/Broker-Manager/PubSub-Manager-Sessions.htm
- [S78] https://docs.solace.com/Services/Managing-Services.htm
- Pipe limits: https://man7.org/linux/man-pages/man7/pipe.7.html
- Go: `$GOROOT/src/net`, `internal/poll`, `crypto/tls`, `os/signal`,
  `syscall`, `runtime` at go1.27.5.
