# Lab spike (LAB-01)

Purpose: confirm the signal design against real brokers, answer the
unknowns of `facts.md` section 6, and capture real broker replies as test
fixtures. The signal captures (sections 3 to 6: the confirmations C1 to C10
of `scenarios.md` 6.2, C6 removed) confirm the design basis and block no
work order (H33): the human runs them when the labs are free, and a
difference from the design opens a follow-up item. The human runs
everything here; the agent of WO-05 turns the output into
`docs/lab-findings.md`, fixtures and follow-up items. Section 5 (client
checks U5, U6, U7, U14) and section 8 (the transparent-mode drills, H15,
U15 to U19 and U22) are part A of LAB-01 and WO-05; only the section 8
drills keep their stop conditions (WO-22, WO-23), and LAB-03 repeats them
with the product; the client checks are findings that confirm during the
build and block no work order (H33). The multi-active drill of section 8
(H37, U28) runs only in LAB-03 and stops nothing.

## 0. Before starting

- The capture tool only reads. The drills in section 4 are operator actions
  that change broker state (failover, role switch, shutdown of a spool, a
  service or a VPN).
- L-DR is a real DR environment. Before any drill the human confirms that no
  production client and no production data use the VPNs under test, exports
  the broker configuration, and restores it afterwards.
- `dr-both-active` is run only on an isolated test VPN that holds no spooled
  messages. If that is not possible the row is marked "not tested".
- All output goes to a directory outside the repo.
- The transparent drills of section 8 change routing, nftables and sysctl
  state on the lab host and add a route on the lab brokers' side. They run
  only on the lab host, the lab brokers and a test VPN, never against
  production. L-TP uses the L-HA brokers by default; it uses the L-DR
  brokers only when the human has confirmed in the answer sheet (section
  6) that the DR broker hosts carry no production traffic to or from the
  client network. Before the drills the human runs the checks of section
  8, which have stop conditions, and saves the state of the lab host and
  of each broker host; afterwards both are restored (section 8). The only
  nft change is a table of its own, deleted at the end.

## 1. Labs

| Lab | Topology | Used for |
| --- | --- | --- |
| L-HA | One HA group: primary, backup, monitor (local containers) | HA states, standby behaviour, client refusal behaviour |
| L-DR | The real DR environment: two sites, HA pair each, at least two replicated test VPNs | Replication states, mixed roles, failover drills |
| L-SA | Required for DR only (H16): one standalone broker; a second standalone broker with replication to or from it, or a broker paired with an HA group's site, is needed for `sa-repl` | Standalone replies, `show redundancy` after `release-activity` (U3 second half), a replicated pair with the bridge up (C5) |
| L-TP | A Linux lab host (4.18 or later, F-L19; rootful Podman 5.0 or later, which the shared quadlet keys need, F-L10; rootful Docker with Compose v2 for the Compose set, U22) that runs `forward -transparent`; the L-HA brokers with a test VPN (L-DR only after the confirmation of section 0); one client host on a network the brokers route back through the lab host, and one client host on a broker's subnet (on-link). Every client is another host or another network namespace, never the lab host's own stack | Transparent mode (section 8) |

L-SA is required because DR only is a named shape (H16): a one-node site (which
exists only in `dr` mode, H24) is a standalone broker. The HA with DR on one
site only shape needs nothing
beyond L-SA and L-DR: a standalone broker and, if available, replication to
or from it (`sa-repl`). The standalone mapping is the measured one (F-M4,
F-M9). If the human has no standalone broker, the DR-only shape ships with
U3 (second half) "not run", and the release notes say so.

Record for each lab: broker version, the SEMP ports, whether TLS is enabled
on SEMP and on each client service, and the access level of the SEMP
account used (U4).

## 2. Preparation

1. A read-only SEMP user, the account the proxy will use in every mode.
   Start with the lowest access level believed to work and note what is
   refused (U4): first a VPN-scoped read-only user, then a global read-only
   user. For each level and each node record whether `show redundancy`
   answers, whether `show message-vpn *` lists every Message VPN or only
   those the account may read, the reply for a VPN it may not read (the
   absent-VPN case, SC60) and the `execute-result` code of each refusal.
2. Credential files and, for TLS ports, the CA file, readable by the user
   that runs the tool. For `rest-probe`, a client user of each test VPN.
3. `lab.json` for `labcapture`: the nodes of the lab (name, host, SEMP port
   and scheme), the monitor node, the VPN names to pick out of the replies
   (compared with reply text and never sent to a broker), the client ports
   per VPN, the credential and CA file paths. The shape (every path
   absolute; `monitor` and `ca_file` are optional; `service` is one of
   `smf`, `smf-compressed`, `smf-tls`, `web`, `web-tls`, `rest`, `rest-tls`,
   `mqtt`, `amqp`; a VPN with a `rest` or `rest-tls` port needs the two
   `rest_` files, the client user of that VPN):

   ```
   {"nodes": [{"name": "a1", "host": "a1.lab.test", "semp_port": 8080,
               "semp_scheme": "http", "monitor": false}],
    "vpns": [{"name": "default",
              "ports": [{"service": "smf", "port": 55555},
                        {"service": "rest", "port": 9000}],
              "rest_user_file": "/path/rest-user",
              "rest_password_file": "/path/rest-password"}],
    "semp": {"user_file": "/path/semp-user", "password_file": "/path/semp-password",
             "ca_file": "/path/ca.pem"}}
   ```

   Each run of a mode writes one `<start time>_<mode>_manifest.json` next
   to the exchanges (the three probes share the directory of a label, and a
   label may be captured more than once); its `vpns_seen` lists, per node,
   the configured VPN names found in the replies, and its `node_runs` the
   run numbers each node made. An exchange the credential mask changed
   carries `masked`, the number of replacements made in it; the field is
   absent when the mask changed nothing.
4. A scrub mapping file kept outside the repo.
5. For the SNI checks, host names that end in `.test` (for example
   `vpn1.lab.test`) pointing at the machine that runs `sni-listen`, through
   the hosts file of the client machine.
6. For section 8: root on the L-TP lab host; a client network that is on no
   broker's subnet, with a route from the brokers (or their gateway) to it
   through the lab host; a mark and a routing table number that are unused
   on the lab host (the examples use 1 and 100); a small image with a
   shell, `ip`, `nft` and `ping`, pinned by digest, for the capability
   checks (`tp-ambient`, `tp-ambient-docker`, `tp-privs`); the human
   records its name and digest in the U17 row and, for the Docker drills,
   in the U22 row. The `tp-privs` drill assumes that its `ping` is
   the iputils one, whose `-m` option sets the socket mark (`SO_MARK`); a
   BusyBox `ping` has no `-m`. If the tool is missing or has no `-m`, the
   human records "SO_MARK: not tested, no tool" in the U17 row. An `OUT`
   directory on a file system not mounted `nosuid` (file capabilities are
   ignored there).
7. On the test VPN: a client username for the drills, and an ACL profile
   whose client-connect default action is disallow, with an exception for
   the client network of item 6 (U18).

## 3. Commands

Run from the repo root; `OUT` is the absolute path of a directory outside
the repo and `LAB` the absolute path of `lab.json`, which stays outside the
repo too (the tool refuses a relative path for `-config`, `-out`, `-dump`,
`-map` and `-in`); `<broker host>` is the `host` of a node in `lab.json`.

```
go run ./tools/labcapture capture    -config $LAB -label <state> -out $OUT
go run ./tools/labcapture tcp-probe  -config $LAB -label <state> -out $OUT
go run ./tools/labcapture capture    -config $LAB -label <state> -out $OUT -every 1s -for 120s
go run ./tools/labcapture capture    -config $LAB -label paging -out $OUT -count 2
go run ./tools/labcapture tcp-probe  -config $LAB -label <state> -out $OUT -every 1s -for 120s
go run ./tools/labcapture rest-probe -config $LAB -label <state> -out $OUT -every 1s -for 120s
go run ./tools/labcapture sni-listen -bind 0.0.0.0:55443 -dump $OUT/clienthello -label <api>
go run ./tools/labcapture sni-listen -bind 0.0.0.0:55443 -reset
go run ./tools/labcapture forward    -bind 0.0.0.0:55443 -to <broker host>:55443
go run ./tools/labcapture scrub      -map <mapping file> -in $OUT -out <scrubbed dir>
```

For section 8 the tool is built once and given `CAP_NET_RAW` as a file
capability, so it runs as the human's own user with that one capability,
the posture of the product; a copy without it records the errno of a
missing capability:

```
go build -o $OUT/labcapture ./tools/labcapture
cp $OUT/labcapture $OUT/labcapture-nocap
sudo setcap cap_net_raw+ep $OUT/labcapture
$OUT/labcapture       forward -bind 0.0.0.0:55443 -to <broker host>:55443 -transparent 2>&1 | tee $OUT/<label>.log
$OUT/labcapture       forward -bind 0.0.0.0:55443 -to <broker host>:55443 -transparent -skip-option 2>&1 | tee $OUT/<label>.log
$OUT/labcapture-nocap forward -bind 0.0.0.0:55443 -to <broker host>:55443 -transparent 2>&1 | tee $OUT/<label>.log
```

One `forward` runs per broker port under test (SMF, Web transport, REST,
MQTT, AMQP), each on its own bind port.

`capture` records per node, with a timestamp and a duration on every
exchange, exactly two SEMP v1 requests, each `POST /SEMP` on the SEMP port,
with Basic auth or with the `Session` cookie of an earlier login (the
connection is kept too; a refused cookie is followed by Basic auth; the cookie
is never stored; H44):

- P1 `show redundancy`: `<rpc><show><redundancy/></show></rpc>`.
- P2a `show message-vpn *`:
  `<rpc><show><message-vpn><vpn-name>*</vpn-name></message-vpn></show></rpc>`,
  followed through every `more-cookie` page, one stored exchange per page.
- With `-count <n>` (the `paging` run only, C9): the P2a request with that
  `count`.

Nothing else is asked: no health-check path, no `show redundancy detail`,
no `show config-sync`, no `replication` form, no SEMP v2. (The values
measured on 2026-12-17 for those stay in `facts.md` 5a.)

`tcp-probe` records, per node and per client port (SMF plain, compressed and
TLS, Web transport plain and TLS, and the REST, MQTT and AMQP ports of each
listed VPN), whether the connection is refused, accepted, or accepted and
closed. `rest-probe` sends one REST publish per interval to each listed VPN
and records the answer; where a VPN has no REST port, the human runs any
client in a reconnect loop instead and notes the times.

With `-every` and `-for` each node has a loop of its own, so a slow node
delays only itself. `-for` bounds the time, not a count; a run is numbered
by its tick (the second of the run, from the start), so one run number is
the same second on every node. A tick that passes while the node's run is
still going is dropped: the gaps in `node_runs` of the manifest are the
record that the node did not answer in that second, and `runs` is the
highest run number made.

## 4. States to capture

Run `capture` and `tcp-probe` with a label for each state. Wait for the
state to settle unless the row says "during"; a "during" row uses the
repeating form of all three probes, started before the operator action. A
state stays in this table only because a capture or a scenario of
`scenarios.md` needs it as a confirmation; the last column names it.

Before the first "during" row that uses `rest-probe`, the human checks once,
with a wrong and a right credential, that the reply to the constant publish
path tells a refused login from an accepted one (no fact in the repo settles
it: a broker may answer an unknown path with the same status whatever the
login). The human records the status and the body of both replies in the
answer sheet; if they do not differ, the `rest-probe` column of the "during"
rows cannot show a login and a client in a reconnect loop is used instead.

| Label | Lab | State | Serves |
| --- | --- | --- | --- |
| `ha-steady` | L-HA | Primary active, backup standby | C7, Add-1; SC1 |
| `ha-during-failover` | L-HA | During: the active node is stopped | C7, C10; SC6 |
| `ha-after-failover` | L-HA | Backup active, primary down | C7; SC6, SC10 |
| `ha-primary-back` | L-HA | Primary restarted, backup still active | SC10 (first answer of a returning node) |
| `ha-during-release` | L-HA | During: `redundancy release-activity` on the active node, then `no release-activity` | C7, C10, U3 second half; SC4 |
| `ha-spool-down` | L-HA | Message spool shut down on the active node | SC8 (the activity stays `Local Active`) |
| `ha-mate-link-down` | L-HA | The HA mate link down, both nodes alive (optional) | C7, U25; SC59 |
| `ha-monitor` | L-HA | The monitor node alone (what a misconfigured target returns) | Add-2; SC14, R11, U9 |
| `dr-steady` | L-DR | VPN-1 and VPN-2 active at site A | C1 |
| `dr-mixed` | L-DR | VPN-1 active at A, VPN-2 active at B | C1; SC31 |
| `dr-during-demotion` | L-DR | During: VPN-1 set from active to standby at A | C2; SC32 |
| `dr-both-standby` | L-DR | VPN-1 standby at both sites (the controlled-failover window) | C2; SC32 |
| `dr-during-activation` | L-DR | During: VPN-1 set from standby to active at B | C2; SC32, SC40 |
| `dr-switched` | L-DR | VPN-1 active at B, standby at A | C2; SC32 |
| `dr-both-active` | L-DR | VPN-1 active at both sites, promotion before demotion (see section 0): the overlap of the conflict hold (H34, `scenarios.md` R30), so also what the brokers do with clients and with messages published at both sites while both read `Up`, if the drill can be isolated | C5, U23; SC35, SC36, SC63 |
| `dr-vpn-shutdown` | L-DR | VPN-1 shut down at its active site | C3; SC37 |
| `dr-vpn-absent` | L-DR | A configured VPN name absent from one site's list | C3; SC38 |
| `dr-dmr-promoted` | L-DR | A DMR VPN right after promotion | C3; SC40 |
| `dr-repl-disabled` | L-DR | A VPN with replication not enabled at one site | C3, U12; SC39 |
| `dr-site-ha-failover` | L-DR | During: HA failover inside the active site, then inside the standby site | C4; SC44, SC45, SC46 |
| `sa-steady` | L-SA | Standalone broker | R12 (confirms F-M4); SC31 |
| `sa-release` | L-SA | Standalone broker after `redundancy release-activity` | U3 second half (R12); SC4 |
| `sa-repl` | L-SA | A VPN replicated between two standalone brokers with the replication bridge up, and between a standalone broker and one HA-active node (the asymmetric shape): P1 and P2a on each; then a demotion, an activation and a promotion before demotion. Run only if a second standalone broker or a replication peer is available; otherwise "not run" | C5, U20 (confirms the one-site-HA shape); SC32, SC36 |
| `paging` | any | One node of the broker with the most Message VPNs, more than 100 if one exists | C9; SC60 (R4) |

For every DR state capture all four nodes, including both HA-standby nodes
(U23, C1).

Confirmations (`scenarios.md` 6.2; C6 is removed). For each: the drill, the
exact fields to record, and the unknown it answers. Every row also records,
per exchange, the timestamp, node, HTTP status, `execute-result` code and
duration, which the tool stores. P1 fields are `active-standby-role`, the
activity of the primary and of the backup virtual router, `mate-router-name`
and (recorded, never used) `redundancy-status`; P2a fields, per VPN entry,
are `name`, `local-status`, `down-reason` when present, `enabled`,
`operational` and `locally-configured`.

| Id | Drill | Fields to record | Answers |
| --- | --- | --- | --- |
| C1 | `dr-steady` and `dr-mixed`: `capture` on all four nodes, twice, 30 s apart | P1 and P2a fields on every node; for every configured VPN the `local-status` and `down-reason` of each node; the listed VPNs that are not configured | U23: the four-way picture of `scenarios.md` 2.4 (`Up`, `Down`, `Standby`, `Down`); R19 to R21 |
| C2 | `dr-during-demotion`, `dr-both-standby`, `dr-during-activation`, `dr-switched`: `capture -every 1s -for 120s` on all four nodes and `rest-probe`, started before the operator action; the human notes the second of each action | per second and node: P1 activities and the `local-status` of the VPN under test; the `rest-probe` status per second | U10, U23: the sequence of `local-status` values per site and its seconds, and what a login gets meanwhile (SC32, SC35, SC36, SC40) |
| C3 | `dr-vpn-shutdown`, `dr-vpn-absent`, `dr-dmr-promoted`, `dr-repl-disabled`: `capture` on the HA-active node of the site concerned and `rest-probe` | the `local-status` text and `down-reason` of the VPN; whether its entry is listed at all; the `rest-probe` result | U12, U23: `Disabled`, `Down` and absent in practice (SC37 to SC40) |
| C4 | `dr-site-ha-failover`: `capture -every 1s -for 120s` on both nodes of each site, the failover on the active site, then on the standby site | per second and node: the own-role and the other activity and the `local-status` of each VPN; every second in which a node's activity and VPN reading disagree; the first second a new node reads `Local Active` and its `local-status` in that second; what the released node reads at once | the cross-checks of 2.4; SC44, SC45, SC46 (U23) |
| C5 | `sa-repl` with the bridge up (state of the bridge read from the broker CLI and written down), then a demotion, an activation and a promotion before demotion: `capture -every 1s` on both brokers | `local-status` per second on each broker; P1 once per state | `local-status` with the bridge up (as F-M7, F-M8); the sequence and seconds of SC32 and SC36 (U10, U23); if the drill can be isolated, what the brokers do with clients and with messages published at both sites while both read `Up` (the overlap of the conflict hold, `scenarios.md` R30, SC63) |
| C7 | `ha-steady`, `ha-during-failover`, `ha-after-failover`, `ha-during-release`, `ha-primary-back`, `ha-spool-down`, `ha-mate-link-down`: `capture -every 1s -for 120s` on both nodes | the own-role and the other activity string on each node in every state; the whole reply to the release; `mate-router-name`; on `ha-spool-down` whether the activity stays `Local Active`; the first answer of the returning node on `ha-primary-back` | U25 (the mate's view, R17), U3 second half; SC4, SC8, SC10, SC59 |
| C8 | the stored durations of every request in the 1 s runs of C2, C4, C7 and C10 | p50, p99 and maximum per request kind and per state; every exchange without an answer and its failure; whether SEMP answered during the failover | U26: `semp.timeout`, TM10 |
| C9 | `paging`: `capture -count 2`, then `-count 1`, then a count above the number of VPNs, on one node | per page: the number of VPN entries and the text of `more-cookie`; whether a name repeats across pages; the total of names; that the last page has no cookie; the real `more-cookie` verbatim (scrubbed), so that the cookie shape the proxy accepts (design 4.1) can be confirmed; with a VPN-scoped account, the reply for a VPN it may not read | U8, U4 (R4, SC60) |
| C10 | `ha-during-failover`, `ha-during-release`: `capture -every 1s -for 120s` on both nodes | the longest span, in seconds, in which both nodes read `Local Active`; the seconds from the stop to the first `Local Active` on the other node (K) | U11 (R13 rule 1); U26 (K, TM10) |
| Add-1 | `ha-steady` on a real HA pair | the exact path of each virtual router's activity in the reply (`virtual-routers/<role>/status/activity`, `<role>` being `primary` or `backup`) and both activity strings, on both nodes; every activity string outside the five of F-H8 | design 4.1 item 3 (the path the prober reads); F-H8 |
| Add-2 | `ha-monitor` | on the monitor node: whether `active-standby-role` is present and its text; what `virtual-routers` holds (is an own-role router present, with which activity); the `execute-result`; the P2a reply too | U9: the role guard (R11, SC14) |
| Add-3 | the `dr-steady` run of C1 | `local-status` and `down-reason` (if present) on the HA-standby node of each site, as read, and the P1 activity of the same node in the same exchange | U23: the stated and the assumed `Down` |

## 5. Client checks

For each client API in use at the site (JCSMP, JMS, C, .NET, Go, Python,
JavaScript in Node and in a browser, an MQTT client, an AMQP client, a REST
client):

1. SNI: point the client at `sni-listen -dump` with a TLS URL that uses a
   `.test` host name. Record whether an SNI name arrives and what it is
   (U6). The dump becomes a test fixture.
2. Refusal: point the client at `sni-listen -reset` with the reconnect
   settings of F-T8. Record whether the client retries and how fast, or
   gives up (U7).
3. Standby behaviour: connect the client directly to an HA-standby node and
   to a replication-standby VPN. Record the error the application sees, per
   protocol (U5).
4. Certificates: connect through `forward`, using the proxy host name, and
   record whether the broker certificate is accepted.
5. Open connections: keep one client connected through `forward` during
   `ha-during-release`, `dr-during-demotion` and a node stop. Record
   whether the broker closes the connection and what the client does (U14).
6. Close by the proxy: stop `forward` (clean close) and repeat with
   `sni-listen -reset` after connect. Record the reconnect behaviour for
   each.

## 6. Answer sheet

The human fills this in; WO-05 turns it into `docs/lab-findings.md`. The
signal rows are confirmations (H33): each is answered "confirms the
design", "differs" (with the evidence) or "not run". An unknown that
`facts.md` section 6 marks answered or obsolete says so here, with the date,
and is not asked again; no U id is renumbered (U24 was proposed in
`scenarios.md` together with readiness and removed with it; it was never
added to `facts.md`).

| # | Question | Answer | Evidence (label, file) |
| --- | --- | --- | --- |
| U1 | Obsolete 2026-12-17: the design does not use the health check (H31, H32). Not asked | obsolete | - |
| U2 | Obsolete 2026-12-17: SEMP v2 is not used (H30, H31). Not asked; the HA-standby node's `local-status` is U23 | obsolete | - |
| U3 | First half answered 2026-12-17 (standalone `show redundancy`: `Primary`, own-role activity `Local Active`, F-M4). Second half: `show redundancy` after `release-activity`, on a standalone broker (`sa-release`) and on an HA pair (`ha-during-release`) | | |
| U4 | Lowest SEMP access level that works for `show redundancy` and for `show message-vpn *`; whether a non-admin read-only account sees every Message VPN; the reply for a VPN it may not read (section 2 item 1) | 2026-12-24, one standalone broker: global `read-only` is the lowest level that answers both and lists every VPN; below it the reply is HTTP 200 with `execute-result` `fail`, reason `unauthorized`. Open: a VPN the account may not read (access-level exception) | `facts.md` F-M12; no capture file, the replies were read directly |
| U5 | TCP and login behaviour of a standby node and a standby VPN, per protocol | | |
| U6 | SNI per client API | | |
| U7 | Client behaviour on accept-then-reset | | |
| U8 | Partly answered 2026-12-17 (five VPNs in one reply, no cookie, F-M1). Open: `more-cookie` paging on a broker with many VPNs (C9, `paging`) and the reply for a VPN the account may not read | | |
| U9 | `show redundancy` on the monitor node: role and activity strings, whether `active-standby-role` is present, what `virtual-routers` holds (Add-2, `ha-monitor`) | | |
| U10 | Sequence of `local-status` values and seconds between them, on activation and on demotion of a replicated VPN, and the login result in that window (C2, C5) | | |
| U11 | Longest time two nodes of one site both read `Local Active` (C10) | | |
| U12 | `local-status` and login result for a shut-down VPN and for a VPN with replication disabled at one site (C3; 2026-12-17 measured only a VPN without replication, `Up`, F-M1) | | |
| U13 | Answered 2026-12-17 as far as the design needs (1 to 32 characters, no `*`, `?` or control characters, spaces allowed, F-X1, F-M1; a VPN name is never sent). Not asked | answered | - |
| U14 | Open connections on release-activity, demotion and node stop | | |
| U20 | Answered 2026-12-17 for a replicated pair of standalone brokers (`Up` / `Standby` in `local-status`, F-M7, F-M8; `show redundancy` equal on both, F-M9). The one-site-HA shape is confirmed by U23 and by `sa-repl` ("not run" if no second standalone broker) | | |
| U21 | Not asked in LAB-01: closed in LAB-02 by load gate L7 (idle dead-peer detection time with `user_timeout` 10 s; zero-window cut). Leave empty here | | |
| U23 | `local-status` and `down-reason` on all four nodes of a real HA pair with DR, including the HA-standby node of each site (C1, Add-3); the sequence during demotion, activation and promotion before demotion (C2), and, if the drill can be isolated, what the brokers do with clients and with messages published at both sites during the overlap (C5, `dr-both-active`); `Disabled` and absent (C3) | | |
| U25 | Own-role activity on a standby while its mate is active, on the survivor between its mate's death and the takeover, and with the mate link down (C7) | | |
| U26 | Latency of P1 and P2a during an HA failover and a DR activation (C8); does SEMP answer during a failover; the takeover time K (C10) | | |
| - | The exact path of each virtual router's activity and both activity strings on both nodes of a real HA pair (Add-1) | | |
| - | Activity strings seen other than the five in F-H8 | | |
| - | Seconds from the start of a failover to the first `Local Active` on the new node (K, C10) | | |
| U15 | Host recipe delivers broker replies without the TPROXY target, over IPv4 and over IPv6 (`ip -6` lines, `inet` table, chain priority -150); what `rp_filter`, `ip_forward` and firewalld need (`tp-recipe`, `tp-sysctl`, `tp-firewalld`, `tp-v6`); if `tp-v6` did not run, the IPv6 part says "not run: no IPv6 in the lab" | | |
| U16 | `IP_TRANSPARENT` (and `IPV6_TRANSPARENT`) with `IP_BIND_ADDRESS_NO_PORT`, also on an `AF_INET6` socket; errno without the option; errno without the capability; errnos seen on a transparent bind or connect (`tp-recipe`, `tp-no-option`, `tp-no-cap`, `tp-v6`); if `tp-v6` did not run, the `AF_INET6` part says "not run: no IPv6 in the lab" | | |
| U17 | CapEff of a non-root rootful-quadlet user with `AddCapability=NET_RAW` and `NoNewPrivileges=true`; Podman version; under that posture, the result of adding a route, adding an nft table and setting `SO_MARK` (`tp-ambient`, `tp-privs`); image name and digest | | |
| U18 | Client address the broker shows, and ACL exceptions applied to it, per protocol (`tp-broker-view`, `tp-acl`) | | |
| U19 | Return route on the lab brokers; what an on-link client sees (`tp-routes`, `tp-on-link`) | | |
| U22 | Under rootful Docker with the Compose transparent keys: CapEff; which of the two mode-0400 files (owner uid 0, owner 65532) could be read; the results of adding a route, adding an nft table and setting `SO_MARK`; whether the transparent dial worked with the host recipe and the client IP showed as upstream local address; whether Docker's own packet-filter rules interfered with the mark rule; Docker Engine version; image name and digest (`tp-ambient-docker`, `tp-docker-dial`); "not run: no rootful Docker" if the lab has none | | |
| U28 | Multi-active drill (LAB-03, with the product; section 8): the three results of `tp-multi-serve`, `tp-multi-refuse`, `tp-multi-wrongroute`; "not run: one proxy host only" if the lab has no second proxy host | | |
| - | Kernel version of the L-TP lab host (`uname -r`) | | |
| - | Mark and routing table used, if not 1 and 100 (section 8 checks) | | |
| - | Only if L-TP uses L-DR: the human confirms that the DR broker hosts carry no production traffic to or from the client network | | |

## 7. Handling the output

- The capture directories may hold site names and addresses. They stay
  outside the repo. Only scrubbed fixtures that the human has reviewed are
  committed.
- If a state cannot be produced in the lab, the row is marked "not tested".
  A signal row then changes nothing: the design stays as written, and the
  v0.1.0 proposal lists the confirmation as not run (H33). For a
  transparent drill the matching `[LAB]` item in `design.md` keeps its
  conservative default.
- The outputs of section 8 hold client, host and broker addresses; they
  are scrubbed like the rest.
- The mapping file of `scrub` is one JSON object with the classes `hosts`,
  `addresses`, `router_names`, `vpn_names`, `client_usernames`,
  `client_names`, `queue_names`, `topic_names`, `certificate_subjects`,
  `serial_numbers` and `licence_details`; each maps a real text to its
  replacement (host replacements end in `.test`, address replacements are
  IP addresses in their plain canonical form without a zone, the others
  plain text without an ampersand, an angle bracket, a quote, an apostrophe,
  a backslash or a slash; a replacement that holds a real text is refused
  when the mapping is loaded). The longest real text wins; each real text is
  also replaced in the forms a stored file holds it in (XML-escaped, and
  JSON-escaped, such as `R\u0026amp;D` for `R&D`), and a host name is
  matched without regard to case; file and directory names are replaced
  too. A file that still holds a real text after the replacement is not
  written and the run ends with exit code 1. A raw `.clienthello` file is
  copied as it is, but only if it holds no real text; links are not
  followed. `-out` must not exist or must be empty (the run refuses a
  directory that holds files, before it reads anything), and it must not be,
  even through a link, a directory of `-in`.
- `-in` takes everything under the directory, so built binaries, credential
  files and the mapping file are kept outside it. The SEMP and REST user
  names are not masked by the tool: they belong in the mapping (class
  `client_usernames`) if they must not appear in fixtures.

## 8. Transparent-mode drills (H15)

Lab L-TP. These close U15 to U19 and U22 before WO-22 is built; LAB-03 repeats
them with the product. Every command is run by the human; the ones that
change host state run as root. Label each output directory like the
states of section 4. Every client runs on another host or in another
network namespace, never on the lab host's own stack, except in
`tp-local`: `forward -transparent`, like the product, closes a loopback
or link-local client with `source-not-routable` and dials nothing.

Placeholders: `<client network>` is the routed client network of section
2 item 6 and `<lab host address>` the address of the lab host that the
brokers use as next hop; `<client v6 network>` and `<lab host v6
address>` are the IPv6 counterparts. `tp-v6` runs only when the lab host,
the brokers and the client host have IPv6 connectivity; if not, the
IPv6 forms below are skipped, the answer sheet records "not run: no IPv6
in the lab" for the IPv6 parts of U15 and U16, and the IPv6 statements of
`design.md` 6.7 stay `[LAB]`.

Check first; each check has a stop condition:

- On each broker host (or its gateway): `ip route get <client ip>`, for an
  address of the routed client network (not the on-link client). Stop if
  the answer comes from a route other than the default route: the prefix
  is already routed elsewhere, and the drill would take traffic from it.
  For `tp-v6`, the same with `ip -6 route get <client v6 address>`.
- On the lab host: `ip rule show`, `ip -6 rule show` and `nft list
  ruleset`. Stop if mark 1 or table 100 is in use (a rule with `fwmark
  0x1` or `lookup 100`, a non-empty `ip route show table 100`, or a rule
  that sets mark 1); then pick unused values, note them in the answer
  sheet, and use them in every command below and in `tp-lab.nft`.

Save, on the lab host:

```
uname -r                   > $OUT/tp-before-uname.txt
nft list ruleset           > $OUT/tp-before-nft.txt
ip rule show               > $OUT/tp-before-rule4.txt
ip -6 rule show            > $OUT/tp-before-rule6.txt
ip route show table 100    > $OUT/tp-before-table100.txt    # must be empty
ip -6 route show table 100 > $OUT/tp-before-table100-6.txt  # must be empty
sysctl -a --pattern 'rp_filter|ip_forward' > $OUT/tp-before-sysctl.txt
```

Save, on each broker host (or its gateway), `<host>` being its name:

```
ip route show              > $OUT/tp-before-routes-<host>.txt
ip -6 route show           > $OUT/tp-before-routes6-<host>.txt  # tp-v6 only
```

Apply, on the lab host: save the `table inet solace_proxy_tproxy` block of
`design.md` 6.7 as `tp-lab.nft` (with the mark chosen above), then:

```
nft -f tp-lab.nft
ip rule add fwmark 1 lookup 100
ip route add local 0.0.0.0/0 dev lo table 100
ip -6 rule add fwmark 1 lookup 100
ip -6 route add local ::/0 dev lo table 100
```

Apply, on each broker host (or its gateway):

```
ip route add <client network> via <lab host address>
ip -6 route add <client v6 network> via <lab host v6 address>   # tp-v6 only
```

| Label | Check | Records |
| --- | --- | --- |
| `tp-recipe` | The routed client (another host) connects through `labcapture forward -transparent` (SMF plain and TLS) | Connection works; the forward line shows the client IP as upstream local address (U15, U16) |
| `tp-sysctl` | Repeat `tp-recipe` with `rp_filter` 1 (strict) and 2 (loose) on the lab host's interfaces, and with `ip_forward` 0 and 1 | Which combinations work (U15) |
| `tp-firewalld` | With firewalld running: `firewall-cmd --reload`, then repeat `tp-recipe` | Whether the own nft table survives (U15) |
| `tp-no-option` | `forward -transparent -skip-option` | The errno (U16) |
| `tp-no-cap` | `labcapture-nocap forward -transparent` | The errno (U16) |
| `tp-v6` | As `tp-recipe` over IPv6 (the IPv6 return route above in place), only where the lab has IPv6 | U15 for the IPv6 recipe, U16 for `IPV6_TRANSPARENT` |
| `tp-broker-view` | During `tp-recipe`, per protocol (SMF, Web transport, REST, MQTT, AMQP): the broker CLI `show client <name> detail` or SEMP, looked up by hand by the human on the broker, only to see which client address the broker records (`clientAddress`); it is never a proxy input | The address the broker shows (U18) |
| `tp-acl` | With the ACL profile of section 2 item 7: connect through `forward -transparent`, then through plain `forward` (the lab host's address) | Allowed and denied as expected, per protocol (U18) |
| `tp-on-link` | The on-link client connects through `forward -transparent` | What happens: dial timeout, reset, or anything else (U19) |
| `tp-routes` | The brokers' routes toward both client networks | (U19) |
| `tp-local` | A client on the lab host itself connects to `127.0.0.1:55443` through `forward -transparent` | Closed with `source-not-routable`, nothing dialled |
| `tp-ambient` | A throwaway rootful quadlet `/etc/containers/systemd/tp-ambient.container` with the posture keys of the transparent set (`User=65532`, `DropCapability=all`, `AddCapability=NET_RAW`, `NoNewPrivileges=true`, `ReadOnly=true`, `Network=host`; `design.md` 13) and the stand-in image of section 2 item 6, running `grep Cap /proc/self/status`; then `systemctl daemon-reload`, `systemctl start tp-ambient.service`, and the output read with `journalctl -u tp-ambient.service`; decode with `capsh --decode=<CapEff>` | Expected CapEff `0000000000002000` (`CAP_NET_RAW` only) and the Podman version (U17) |
| `tp-privs` | The quadlet of `tp-ambient` with its command changed to a shell line that tries, one after the other: `ip route add 192.0.2.0/24 dev lo`, `nft add table inet tp_probe`, `ping -c 1 -m 1 127.0.0.1` (sets `SO_MARK`); `systemctl daemon-reload`, start, results read with `journalctl -u tp-ambient.service` | Expected: the route and the nft table refused (`CAP_NET_ADMIN` missing); `SO_MARK` allowed or refused, recorded as found (U17). Anything that succeeded is removed in the restore |
| `tp-ambient-docker` | A throwaway Compose file `$OUT/tp-docker.compose.yaml` with the posture keys of the Compose transparent set (`user: "0:0"`, `cap_drop: [ALL]`, `cap_add: [NET_RAW]`, `security_opt: [no-new-privileges:true]`, `read_only: true`, `network_mode: host`, `privileged: false`; `design.md` 13), the stand-in image of section 2 item 6, a read-only bind mount of two test files (mode 0400, one owned by uid 0 and one by 65532) and the command `sh -c 'grep Cap /proc/self/status; cat <file 1>; cat <file 2>'`; run with `docker compose -f $OUT/tp-docker.compose.yaml run --rm tp`; decode with `capsh --decode=<CapEff>`; then the same file with the command changed to the three tries of `tp-privs` | Expected CapEff `0000000000002000` (`CAP_NET_RAW` only); the Docker Engine version; which of the two files could be read; the results of the three tries as found (U22) |
| `tp-docker-dial` | `$OUT/labcapture-nocap` (the copy without the file capability: the container supplies `NET_RAW`) bind-mounted read-only into the stand-in image under the keys of `tp-ambient-docker`, running `forward -bind 0.0.0.0:55443 -to <broker host>:55443 -transparent`, with the host recipe above in place and the Docker daemon running with its own rules (`nft list ruleset` and `iptables -S` saved before and during); the routed client (another host) connects through it, SMF plain and TLS | Whether the dial works and the forward line shows the client IP as upstream local address; whether Docker's own packet-filter rules interfere with the mark rule (U22) |

Multi-active drill (H37, U28). It runs in LAB-03 with the product, not in
LAB-01, because `forward -transparent` has no `allow_sources`. It needs two
proxy hosts (or two addresses on separate hosts) with the host recipe, two
disjoint client networks (A and B) with one client source each, and on every
broker host one return route per network: A via proxy host 1, B via proxy
host 2. Both instances run with `transparent.topology: multi-active`; the
first lists network A in `allow_sources`, the second network B, each in its
own config file. It stops nothing else (U28 is a confirmation): if the lab
cannot run it, the answer sheet says "not run" and the question returns to
the human.

| Label | Check | Records |
| --- | --- | --- |
| `tp-multi-serve` | A client of network A through instance 1 and a client of network B through instance 2, at the same time | Both connect; each forward line and each broker shows the client's own IP as address (U28) |
| `tp-multi-refuse` | The client of network B connects to instance 1, then the client of network A to instance 2 | Each is reset at once at that instance, `connection_rejects_total{reason="source-denied"}` counts it, nothing is dialled (U28) |
| `tp-multi-wrongroute` | With the allow-list of instance 1 widened by the human to include network B for this check only, the client of network B connects to instance 1 while the brokers' route for B still points at proxy host 2 | What the client sees (dial timeout, reset or anything else); recorded as the documented symptom (U28); the allow-list is put back |

The routes added on the brokers are removed with the restore of the
brokers below.

Restore, on the lab host:

```
nft delete table inet solace_proxy_tproxy
ip rule del fwmark 1 lookup 100
ip -6 rule del fwmark 1 lookup 100
ip route flush table 100
ip -6 route flush table 100
sysctl -p $OUT/tp-before-sysctl.txt
ip route del 192.0.2.0/24 dev lo      # only if tp-privs added it
nft delete table inet tp_probe        # only if tp-privs added it
rm /etc/containers/systemd/tp-ambient.container
systemctl daemon-reload
docker compose -f $OUT/tp-docker.compose.yaml down --remove-orphans   # only if the Docker drills ran
rm $OUT/tp-docker.compose.yaml                                        # only if the Docker drills ran
```

Restore, on each broker host (or its gateway):

```
ip route del <client network> via <lab host address>
ip -6 route del <client v6 network> via <lab host v6 address>   # tp-v6 only
```

Then compare `uname -r`, `nft list ruleset`, `ip rule show`, the route
tables (IPv4 and IPv6) and the `sysctl` values with the saved files, on the
lab host and
on each broker host; any difference is fixed before the hosts are used for
anything else.
The Docker drills run with the Docker daemon already started when the
"before" files are saved, so Docker's own rules are part of both sides of
the comparison.
