# solace-proxy -- behaviour and scenarios

This document says, in plain words, what solace-proxy does with every new client connection, and
when. It is the readable account of `docs/plan/scenarios.md` (the specification, as revised to
2026-12-20) and of the human decisions H1 to H44 recorded in `docs/plan/README.md`. It is meant for
checking that the behaviour is the one intended. Where this document and the specification differ,
the specification governs; rule numbers (R1 to R30), timing figures (TM1 to TM12), scenario ids
(SC1 to SC71) and open-point numbers (O5 items, U numbers) point back into it.

The sections are arranged as follows. Section 1 is the summary. Section 2 lists the settings and the
timings that follow from them. Section 3 explains the words and the notation used in the timelines.
Section 4 retells the rules. Section 5 holds one entry for each of the 71 scenarios. Section 6 gives
the timing figures as questions and answers. Section 7 lists what the rules cost. Section 8 lists
the decisions that shape the behaviour. Section 9 lists what is still open.

## 1. Summary

The proxy is a Layer 4 pass-through (it does not terminate TLS) in front of Solace PubSub+ brokers:
an HA pair (`mode: ha`), or two DR sites, each with one node or an HA pair (`mode: dr`). Every
`interval` (3 s) it asks every broker node over SEMP who is active. From the answers it decides, for
each new client connection, which node to dial, or whether to refuse the connection. A refusal means
the proxy accepts the TCP connection and resets it at once. Connections that are already
established are never touched by a routing change.

The behaviour in short, at the defaults:

- A node is confirmed active after 2 answers "active" in a row: 3 to 6 s after it takes over (R10,
  TM1; SC4).
- A node is dropped after 2 rounds without an "active" answer: 6 s after its last "active" answer
  (R10, TM2; SC6).
- When the serving node goes silent (no answers at all), new connections are held on it for 15 s
  more, up to 21 s after its last "active" answer (18 to 21 s after the event). If the node is dead,
  the dials fail meanwhile; after that new connections are refused with `signal-lost` until a node is
  confirmed. In a crash new connections fail until the other node is confirmed, 3 to 6 s after it
  takes over, whatever the hold. The same hold and refusal apply to a healthy node whose SEMP
  cannot be read (a rotated password, an expired certificate, a blocked port, a cut management
  path): it is served for up to 21 s, then refused until SEMP is readable and the node is
  confirmed again, 3 to 6 s later (R14, TM3, TM10; SC6, SC15).
- When the serving node answers "not active", nothing is held. It is dialled for one more round
  (until 3 to 6 s after the event), then new connections are refused until a node is confirmed:
  with `none-active` when every node answers "not active", with `signal-lost` when the other node
  is unread. In `dr` mode that one round is refused with `vpn-not-up` once the node's own VPN no
  longer reads `Up` (R13 rules 3 and 5, R19; SC4, SC13, SC20, SC44).
- The proxy switches on positive confirmation: a node that has just been confirmed active is served
  at once, even while the answer of the node served before is still running. If that answer then
  arrives as "active", the conflict is declared one round later and the node held for 15 s is the
  newcomer, not the node served before the switch (R13 rule 1, H40; SC71, SC12).
- When no node is confirmed and no hold of a silent target runs, new connections are refused:
  `none-active`, at once and never held, if every node answers "not active" or is excluded; else
  `signal-lost` (R13 rule 5; SC13, SC20).
- When two confirmed nodes of one site both answer "active" in the same round, the node served
  last is held for 15 s and then new connections are refused with `ha-conflict` (18 to 21 s after
  the second node claims activity). They are refused at once when nothing was served before, or
  when the proxy has not seen the pair as one active and one standby -- the other node answering
  "not active" beside the served one -- since its start, since its last refusal for that site, or
  since a reload that changed one of the nodes. A node of the conflict that goes unread still
  counts as active for 21 s after its last "active" answer, so the conflict lasts until then
  (R30, H34, H41; SC12, SC65, SC66 to SC68).
- At the start, every route that does not already resolve to a dial is refused with `starting` for
  the first 2 rounds (3 to 5 s). A start while both nodes answer "active" is refused: with
  `ha-conflict` from the end of warm-up when both are confirmed in the same round; when they are
  confirmed one round apart, the first is served for that one round and then refused (R26, R30,
  H41, TM7; SC2, SC65).
- In `dr` mode the decision is made per Message VPN. The site whose node reads the VPN `Up` serves
  it; the other site reads `Standby`. A VPN that is not `Up` where it would be served is refused with
  `vpn-not-up` at once (R20, R21; SC31, SC37).
- When both sites read a VPN `Up`, the site served before is held for 15 s, then new connections for
  that VPN are refused with `dr-conflict`; at once when nothing was served before, or when the
  proxy has not read the other site as anything but `Up` beside the served one since its start or
  since its last refusal for that VPN (R21 rule 1, R30, H34, H41; SC35, SC36, SC39).
- When neither site reads the VPN `Up`: if a site has no reading at all (it has no resolved node,
  or its kept reading has ended), the reason of that site, which is `signal-lost` for an unread
  site; else, at once, `none-active` if both read `Standby` and `vpn-not-up` otherwise (R21 rules
  3 and 4; SC32, SC41).
- Established connections are never closed by the proxy because of a routing change or a conflict,
  during the hold or after it (R25, H6; SC4, SC12).
- A reload keeps the state of unchanged nodes. A node whose identity changed starts over and is
  never held. A changed `hold` can shorten a running conflict hold, never lengthen it; a running
  hold of a silent target ends at its start plus the new value, earlier or later (R27, R30; SC3,
  SC70).
- Several proxy replicas each decide alone and are all active. They can differ by about one interval
  during a failover. A replica that starts during a conflict refuses at once while the others still
  hold (H25, R30; SC54, SC65).

## 2. Settings and timings

### 2.1 The settings these rules use

| Setting | Default | Range | What it does |
| --- | --- | --- | --- |
| `probes.interval` | 3s | 2s..60s | time between rounds (R2) |
| `probes.rise` | 2 | 2..10 | answers "active" in a row to confirm a node (R10) |
| `probes.fall` | 2 | 1..10 | rounds without an "active" answer to drop a confirmed node (R10) |
| `probes.semp.timeout` | 3s | 1s..30s, and at most 2 x `interval` - 1 s | limit of one SEMP request; a larger value is refused at load (R3) |
| `resolution.hold` | 15s | 0..10m | the hold of a silent target and the conflict hold; `0s` turns both off (R14, R30) |
| `limits.dial_timeout` | 5s | not stated in the rules | a dial that gets no answer fails with `dial-failed`, which is not a refusal |
| `vpns[].pinned_site` | unset | a declared site | a VPN that is not replicated and lives at one site (R22) |
| `keepalive.user_timeout` | 10s | a duration, `auto`, or `0` for off | closes established connections to a dead peer (H21, R25) |

SEMP credentials are mandatory in every mode, in two credential files (H30). `fall` 2 and
`semp.timeout` 3 s are the human's defaults (H39); they were 3 and 5 s. Every figure in this
document is at the defaults unless it says otherwise.

### 2.2 Figures that follow from the settings

Times are tick times. The event is taken just after a round, so rounds fall at 3, 6, 9 and so on; an
event just before a round shortens each figure by up to 3 s, which is the range given. Fast SEMP
(answers well under 2 s) is assumed unless the row says otherwise. Section 6 shows the same figures
as questions.

| What | At the defaults | Formula |
| --- | --- | --- |
| A round closes | when every request has ended, at the latest 2 s after its tick | at the latest tick + (`interval` - 1 s) (R2) |
| A round's result is published | up to 2 s after its tick | the round close (R2, TM8) |
| Longest age of an answer that is used | 5 s | 2 x `interval` - 1 s (R3) |
| A node that turns active is confirmed | 3 to 6 s after it turns active; 6 to 9 s when answers take 2 to 3 s | `rise` answers "active" (R10, TM1) |
| A node is dropped after 2 rounds without an "active" answer | 6 s after its last "active" answer; 3 to 6 s after the event | `fall` x `interval` (R10, TM2) |
| The hold of a silent target ends | 21 s after the target's last "active" answer; 18 to 21 s after the event | `fall` x `interval` + `hold` (R14, TM3) |
| A kept VPN reading ends | 21 s after the last round with a good VPN list: 18 to 21 s after the list stops answering, 15 to 18 s when the list had no answer in its last round before that | `fall` x `interval` + `hold` (R29, TM11) |
| A silent node of a conflict still counts as active (the kept claim) | until 21 s after its last "active" answer | `fall` x `interval` + `hold` (R30 point 5) |
| A conflict is refused | 15 s after the round that declares it (`hold`): `ha-conflict` 18 to 21 s after the second node claims activity, `dr-conflict` 15 to 18 s after the second site reads the VPN `Up`; at once when nothing is held | the declaring round's tick + `hold` (R30, TM6, TM12) |
| A conflict episode closes | 15 s after the tick of its last conflict round, and not before `fall` rounds without the conflict have been published (five rounds in all, at the defaults) | at least `hold` after the last conflict round, and at least `fall` rounds without it (R30 point 1) |
| Warm-up | 2 rounds; `starting` lasts 3 to 5 s | the larger of `rise` and `fall` rounds (R26, TM7) |
| A VPN status change is seen | 0 to 3 s; 3 to 6 s while SEMP takes 2 to 3 s | the next round (TM5) |
| Watchdog feeds failed rounds when no result arrives | after 9 s | (`fall` + 1) x `interval` (R28, TM9) |
| A published state stays valid | 12 s, then every route is refused with `signal-lost` | (`fall` + 2) x `interval` (R28, TM9) |
| SEMP backoff after rejected credentials | next attempt after 3, 6, 12, 24, 48 s, then every 60 s | `interval`, doubling, capped at 60 s (R6) |

## 3. How to read the timelines

### 3.1 What the proxy asks

Every round, at the same time, the proxy sends two kinds of SEMP v1 request to each node (R1,
2.1 of the specification):

- `show redundancy` (called P1), to every node, every round, in every mode. It names the node that is
  HA-active: the node whose own-role virtual router reads `Local Active`. It is the only request that
  says which node of a pair is HA-active. A standalone broker reads as active.
- `show message-vpn *` (called P2a), to every node, every round, in `dr` mode only. It gives, per
  configured Message VPN, the `local-status`: `Up` on the replication-active broker, `Standby` on the
  replication-standby broker. On the HA-standby node of either site the VPN is expected to read
  `Down` (stated by the human for the standby site, assumed by the agent for the active site; not
  measured, U23), and a VPN without replication reads `Up` too. Any other text, or a VPN missing
  from a complete reply, counts as "not up". The proxy does not interpret why (H31).

In `ha` mode only the first request is asked and no VPN is read. Readiness and the health-check port
are not used (H31). `direct-active` and `guaranteed-active` are not used (H32).

### 3.2 Samples, node states, site results, VPN values

Each node gets one sample per round from its `show redundancy` answer (R8):

| Sample | In words | When |
| --- | --- | --- |
| `A` | the node "answers active" | its own-role virtual router reads `Local Active` |
| `N` | the node "answers not active" | it answers with another activity |
| `U` | the node "does not answer" | a failure (timeout, connect, tls, auth, http, parse, redirect, execute), no attempt (backoff), or a request still running at the round close (`pending`) |
| `X` | not a messaging node | the node's role is neither Primary nor Backup, for example a monitor node |

"Does not answer" covers two cases that the timelines show differently. A failure is a request that
ended without a usable answer; it is logged. `pending` is a request that is still running when the
round closes; it counts toward dropping a node but is not a failure, and it does not break the count
toward confirming one (R3, R10).

The samples are debounced into a state for each node (R10, R11):

| State | In words |
| --- | --- |
| `UNKNOWN` | not enough answers yet (every node starts so), or it stopped answering |
| `ACTIVE` | the node is "confirmed active": 2 answers "active" with nothing between them but `pending` |
| `ACTIVE*` | the node is "suspect": still confirmed, but without a latest `A` (below): its most recent sample that is not `pending` was `N` or a failure |
| `NOT_ACTIVE` | the node answers "not active" and is not confirmed |
| `EXCLUDED` | the role guard: the node answered `X`; it is never a target nor a standby |

Latest `A`: a node's most recent sample that is not `pending` is `A`. A `pending` round neither gives
nor takes away a latest `A` (3.1 of the specification, R13).

The nodes of one site give a site result (R13, 3.1):

| Site result | In words |
| --- | --- |
| `Resolved(n)` | node n is the site's active node and new connections are dialled to it |
| `Held(n, until)` | node n is kept as the target until the time `until`: for a silent target (cause `signal-lost`, R14) or for a conflict (cause `ha-conflict`, R30) |
| `Unresolved(reason)` | the site has no target; new connections are refused with that reason |

In `dr` mode each site's value for one VPN is the reading of the site's resolved node (R19, R20):
`Up`, `Standby`, `not-up` (anything else, absent included), or `none` (no reading at all: the site has
no resolved node, its node never answered the VPN request, or the kept reading ended). The VPN result
is then the active site (the site that reads `Up`), or a refusal with a reason (R21).

### 3.3 What a route does with them

A route is a listener, or one SNI route of a listener. It selects a slot. The default slot is
`active/active`: the active site's resolved node, and only if that node's own VPN reads `Up`. Other
slots reach a standby node or the standby site (`active/standby`, `standby/active`,
`standby/standby`) or a named site; they exist to reach nodes that do not serve the VPN, so the `Up`
check on the target is skipped for them (R19, R23). What a new connection gets is decided by the
first matching row of this list (R23):

1. During warm-up, and for a VPN added by a reload until the first round after it is published, a
   route that would be refused for any reason is refused with `starting`.
2. A VPN result of `dr-conflict`: refused with `dr-conflict`.
3. A VPN result with no active site: refused with that reason.
4. A slot that needs a standby site that does not exist: `standby-unavailable`.
5. The site result is `Unresolved(r)`: refused with `r`.
6. A slot that needs a standby node that does not exist: `standby-unavailable`.
7. `Resolved(n)`: dialled to n; when the VPN's value is a kept reading, until that reading ends,
   and during a VPN conflict hold until its deadline, whichever comes first (R24).
8. `Held(n, until)`: held on n until the time `until`, or until the end of a kept reading or of a VPN
   conflict hold, whichever comes first. After that time the route is refused, even before the next
   round is published (R24).

### 3.4 The cell notation in the scenario tables

These are the cell forms of the specification, with what each means (the notation list at the head of
section 4 of the specification):

| Notation | Meaning |
| --- | --- |
| `P1 : verdict` | a node cell: the sample of that round, then the node's state, for example `A : ACTIVE` |
| `P1 / local-status : verdict` | the same in tables that also show the node's VPN reading, for example `A / Up : ACTIVE` |
| `A` | the node answers active |
| `N` | the node answers not active (another activity) |
| `--` | the node does not answer: a failure or `pending`; the cause is written beside it, for example `-- (pending)` or `-- (timeout)` |
| `401`, `TLS` | the failure kind: credentials rejected, or the TLS handshake or verification failed |
| `X` | the node's role is not Primary or Backup |
| VPN cell | the `local-status` at site A / at site B, for example `Up` / `Standby`; or the value after R20 |
| `-> a1` | a new connection is dialled to a1 |
| `(held)` | the route is `Held`: the target is kept on purpose (R23) |
| `dial fails` | a failed dial: a dead host stalls the client for `dial_timeout` (5 s), then `dial-failed` |
| `rejected` | the dial succeeds but the broker refuses the client: a standby node rejects clients, a standby VPN rejects logins; the exact behaviour per protocol is not yet measured (U5) |
| `reset: reason` | the proxy refuses the connection: it accepts and resets it at once (R25), counted with the reason |
| `K` | the real HA takeover time after a crash: documented at about 30 s, "much shorter in practice" (the human), not measured |

Further conventions: a timeline row is a round at the time shown, and the times are tick times. Where
a table shows `(one A of two)` it counts the answers toward confirmation. Established connections are
untouched by the proxy unless a row says otherwise (R25); what the broker itself does to them, for
example when it demotes a VPN, is not the proxy's decision (U14).

### 3.5 The refusal reasons

A refused connection is accepted and reset at once (H23). The reason is counted and logged:

| Reason | When it occurs |
| --- | --- |
| `starting` | warm-up: no result yet, or a VPN added by a reload and no round published since (R26, R27); or, once, a connection caught in the middle of a reload commit (E52) |
| `signal-lost` | the target cannot be read and its hold is over or there was nothing to hold; also when no node is confirmed and some node is unread; in `dr` mode also when a site's resolved node has no VPN reading or its kept reading has ended; also when the published state is older than 12 s (R13 rule 5, R14, R21 rule 3, R28, R29) |
| `none-active` | the answers say no node of the site is active (every node answers "not active" or is excluded), or no site is active for the VPN (both sites `Standby`) (R13 rule 5, R21 rule 4) |
| `ha-conflict` | two nodes of one site claim activity and the conflict hold is over, or there was nothing to hold (R13 rule 1, R30) |
| `dr-conflict` | two sites read a VPN `Up` and the conflict hold is over, or there was nothing to hold (R21 rule 1, R30) |
| `vpn-not-up` | the VPN does not read `Up` where it would be served: `Down`, `Disabled`, `Unconfigured`, other text, or absent (R20, R21 rule 4) |
| `standby-unavailable` | a route asks for a standby node or standby site that does not exist now (R23 rows 4 and 6) |

A failed dial (`dial-failed`) is not a refusal: the proxy chose a node and the node did not answer
within `dial_timeout`, or refused (3.1 of the specification).

### 3.6 What "refused", "held" and "dialled" mean for a client

- Dialled to a node: the proxy connects the client to that node. If the node is a standby node, or
  the VPN there is on standby, the broker itself rejects the client (`rejected`).
- Held on a node: the proxy keeps dialling a node on purpose, while a hold runs. If the node is dead,
  the client waits `dial_timeout` (5 s) and ends with `dial-failed`.
- Refused: the proxy accepts the TCP connection and resets it at once, so the client sees an
  immediate reset, with a reason in the proxy's counters and log. The listening socket stays open.
- Established connections: untouched by every routing change, during a hold and after it. They end
  when the broker closes them, or by keepalive and the user timeout when the peer is dead (R25, H21).

## 4. The rules in plain words

The rules of section 3 of the specification, grouped as the specification groups them. Each
statement is followed by its rule numbers and one or two scenarios that show it. Where a rule is the
agent's reading that the human may overrule, the text says so ("agent default", with the item of the
open points, O5).

### 4.1 Rounds and requests

- Every round, every node gets the same requests at the same time: `show redundancy` in every mode,
  the VPN list as well in `dr` mode (R1; SC1, SC31).
- A round starts on a tick every 3 s. It closes when every request it started has ended, or 2 s
  after the tick, whichever comes first. Its result carries the tick time and is published at the
  close, so up to 2 s after the tick (R2, TM8). `interval` is at least 2 s, and the close is derived,
  not a setting (agent default, O5 item 3).
- A SEMP request times out after 3 s, counted from the tick of the round that started it. At most
  one request of each kind runs per node at a time; at a tick where one still runs, no new one
  starts (R3; SC21).
- A request still running when its round closes gives `pending`: the node has no answer in that
  round, but it has not failed. There is no WARN and no backoff (R3; agent default, O5 item 1; SC21).
- The timeout may not exceed 2 x `interval` - 1 s (5 s at the defaults); a larger value is refused
  at load and by `check-config`. With that bound a node never has two `pending` rounds in a row,
  except across a ticker restart on reload (R3; agent default, O5 item 25).
- A reply is an answer only when it is HTTP 200, reports `execute-result` `ok`, parses within 4 MiB
  and holds the expected fields. Every other outcome is a failure, classed `timeout`, `connect`,
  `tls`, `auth`, `redirect`, `http`, `execute` or `parse` (R5; SC15, SC23, SC24).
- The VPN list is read to its last page. A list that stops before its last page is a failure for
  every VPN of that node. A configured VPN missing from a complete list reads as not up. A VPN missing
  from the complete lists of every site is an ERROR with a metric from the first such round, and the
  proxy keeps running (R4; agent default, O5 item 14; SC38, SC60).
- Rejected credentials (`401`, `403`) count as any failure, and in addition give one ERROR naming the
  credential file paths (never their content), a re-read of the files, and a backoff of SEMP to that
  node: the next attempt after 3, 6, 12, 24, 48 s, then every 60 s. The backoff ends on the first
  success, when a credential file changes, or on any reload. A round without an attempt counts as a
  failure (`U`) (R6; agent default, O5 items 4 and 22; SC23).

### 4.2 The node

- A node's answer gives one sample per round: `A` when its own-role virtual router reads `Local
  Active`, `N` for any other activity, `U` when it does not answer, `X` when its role is neither
  Primary nor Backup (R8; SC1).
- Confirming: 2 samples `A` with nothing between them but `pending` make a node `ACTIVE`. An `N`, an
  `X` or any other `U` (a failure, or no attempt) resets the count. That `pending` does not break the
  count is an agent default; without it a node whose requests alternately time out and answer would
  never be confirmed (R10; O5 item 2; SC21).
- Dropping: a confirmed node that gives 2 samples in a row that are `N` or `U` (`pending` included)
  leaves `ACTIVE`: to `NOT_ACTIVE` when any of them was `N`, else to `UNKNOWN`. So a node that stops
  answering "active" is dropped at the tick of its last `A` + 6 s (R10, TM2; SC4, SC6).
- Outside `ACTIVE`, one `N` makes a node `NOT_ACTIVE` at once, and 2 samples `U` make it `UNKNOWN`
  (R10; SC2, SC9).
- Slow SEMP. When answers take 2 to 3 s (more than the round close of 2 s, under the 3 s timeout),
  the first slow round is `pending` and every later answer counts one round late. A confirmed node
  stays `ACTIVE` (one miss of two). A node that turns active is confirmed after 6 to 9 s, not 3 to 6
  s. A request that times out, followed by a slow answer, takes a confirmed node out of `ACTIVE` for
  two rounds (R3, R10, TM1; SC21).
- SEMP that alternates failure and `A` never confirms a node, and never drops a confirmed one; a
  route that needs such a node stays `signal-lost`. Requests that alternately time out and answer
  within 2 s are not this case: they read `pending`, `A`, and the node is confirmed (R10; agent
  default, O5; SC21).
- Role guard: an `X` sample marks a node `EXCLUDED` until an answer shows Primary or Backup. An
  excluded node is never a target and never a standby. A monitor node in the configuration is
  excluded this way (R11; SC14).
- A one-node site is read like any node; it has no standby node (R12; SC31).
- What a node says about its mate (`Mate Active`, for example) is shown in `/status` and logged. It
  is not used for routing in v0.1.0 (R17; agent default, O5 item 19). The consistency checks of R18
  write logs and metrics only; they never change a route.

### 4.3 The site

A site is the one or two nodes of one location. In `ha` mode there is one site. The site result is
`Resolved`, `Held` or `Unresolved`. The rules are tried in order and the first match decides (R13).
Rule 1, two nodes `ACTIVE` each with a latest `A`, is tried first and is told in 4.3.3 and 4.3.4;
while it matches, rules 2 to 5 (4.3.1) are not consulted.

#### 4.3.1 Choosing the target

- Exactly one node `ACTIVE` with a latest `A`: it is the target, `Resolved` (R13 rule 2; SC1). A
  second node that is `ACTIVE` without a latest `A` is a suspect on its way out and does not count
  (agent default, O5 item 6; SC56, SC63).
- Exactly one node `ACTIVE` without a latest `A` (a suspect), no other `ACTIVE`, and it is the
  previous target: it stays the target, `Resolved`. This is the fall tolerance: a target that answers
  "not active" is still dialled for up to `fall` - 1 rounds, which is one round at the defaults. A
  lone suspect that is not the previous target is passed over (R13 rule 3; agent default, O5 item 5;
  SC4, SC13).
- Two nodes `ACTIVE`, neither with a latest `A`: the previous target if it is one of them, else
  `Unresolved(signal-lost)` (R13 rule 4; agent default, O5 item 6).
- No node `ACTIVE`, or only a suspect that was passed over: if the previous target is `UNKNOWN` and its
  hold runs, `Held`; else if every node is `NOT_ACTIVE` or `EXCLUDED`, `Unresolved(none-active)` at
  once; else `Unresolved(signal-lost)` (R13 rule 5; SC6, SC13).
- The other node of a site is the standby node only while it is `NOT_ACTIVE` and the site has a
  `Resolved` or `Held` node. An `UNKNOWN` or `EXCLUDED` node is not a standby (agent default, O5 item
  9). A site in an HA conflict round, held or refused, has no standby node (R15, R30 point 7; SC12).

A controlled failover shows these rules in order (SC4, with the takeover 4 s after the release):

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 0 | release | | Resolved(a1) | -> a1 |
| 3 | N : ACTIVE* | N : NOT_ACTIVE | Resolved(a1) (fall tolerance) | -> a1, rejected |
| 6 | N : NOT_ACTIVE | A : NOT_ACTIVE (one `A` of two) | Unresolved(none-active) | reset: none-active |
| 9 | NOT_ACTIVE | A : ACTIVE | Resolved(a2) | -> a2 |

#### 4.3.2 The hold of a silent target

- A target that goes silent is held. The hold starts when the target leaves `ACTIVE` to `UNKNOWN`
  (every sample of the fall window was `U`) and ends 15 s after the tick of the round that carried
  that verdict, which is 21 s after the target's last `A`. During it new connections are still
  dialled to that node; at its end the site is `Unresolved(signal-lost)`, in force for new
  connections from the deadline itself (R14, R24, TM3; SC6, SC15).
- It ends earlier when the target answers `N`, when another node of the site is confirmed `ACTIVE`
  with a latest `A`, or when the target is confirmed `ACTIVE` again (R14; SC15).
- It belongs to the target only. A node that is not the target and goes silent starts no hold, and a
  suspect does not end a running one (R14; agent default, O5 item 7; SC71).
- A target that answers "not active" is never held (see 4.3.1); a VPN that reads other than `Up`, and
  both sites `Standby`, are refused at once (R14, R21; SC4, SC37). Keeping the last VPN readings
  when only the VPN list is unreadable is a separate rule, with the same 21 s (R29, 4.4).
- A crash failover is not made longer by the hold. New connections fail from the crash until the new
  node is confirmed, K + 3 to K + 6 s, whatever K and whatever the hold: first the dial goes to the
  dead node and fails, later the proxy resets at once (TM10; SC6, SC45).

A crash (SC6), with K the takeover time:

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 3 | -- (pending) : ACTIVE | N : NOT_ACTIVE | Resolved(a1) | -> a1, dial fails (from the crash at 0) |
| 6 | -- (timeout) : UNKNOWN | N | Held(a1, until 21) | -> a1 (held), dial fails |
| 21 | | | Unresolved(signal-lost) | reset: signal-lost |
| K + 3 | | A : NOT_ACTIVE (one `A` of two) | | as the row before |
| K + 6 | | A : ACTIVE | Resolved(a2) | -> a2 |

#### 4.3.3 Positive confirmation

- The brokers decide among themselves who serves. A node that answers "active" has been given
  activity. So when a node has just been confirmed (its second `A` in this round) while the answer of
  the node served before is still running, the round is inconclusive and the node that answered
  "active" is served at once. The same holds for a node that was confirmed earlier, is still
  `ACTIVE` and answers `A` again (a takeover one round after it answered "not active", SC64). It
  does not hold inside a run of conflict rounds: there a round with a running answer is a conflict
  round like any other, and the held target stays (R30 point 5). When both answers are still
  running, the result published last stands (R13 rule 1, H40; SC71, SC12).
- An inconclusive round is not a conflict round. It opens, continues and re-times no conflict episode,
  and it never closes one (R13 rule 1, R30 point 1; agent default, O5 item 38).
- The next round decides. If the answer that was running arrives as `A`, a conflict is declared then
  (4.3.4), and the node held is the node served last, the newcomer. If it ends in a failure, nothing
  is declared and the node that answers stays the target (R13 rules 1 and 2; SC12, SC71).
- When the newcomer then answers "not active" while the old target stays silent, the newcomer is
  dialled for one more round (the suspect), and then new connections are refused with `signal-lost`
  until a node is confirmed again (R13 rules 3 and 5; SC71). The refusal is the human's ("i would
  like to change 12 onwards to refuse since both sites are not active already"). That the old
  target is served again only once it is confirmed active again by 2 answers "active" is the
  agent's reading of the human's "only if a2 remains answered but not active, then we try again on
  a1"; the human can overrule it (H40; `design.md` E62).

The human's case (SC71, `ha`): a2 answers `A` at 3 and 6; a1's request of the round at 6 gets no
answer and a1 stays silent; a2 answers `N` from 9.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 3 | A : ACTIVE | A : NOT_ACTIVE (one `A` of two) | Resolved(a1) | -> a1 |
| 6 | -- (pending) : ACTIVE (miss 1 of 2) | A : ACTIVE (confirmed; fresh `A`) | inconclusive: Resolved(a2) | -> a2 |
| 9 | -- (timeout) : UNKNOWN (miss 2; no hold: not the target) | N : ACTIVE* (one `N` of two) | Resolved(a2) (the suspect is the previous target) | -> a2, rejected |
| 12 | -- : UNKNOWN | N : NOT_ACTIVE | Unresolved(signal-lost) | reset: signal-lost |

#### 4.3.4 Two active nodes: the conflict hold

- Only fresh answers start an HA conflict or bring one back: both nodes of the site are confirmed
  `ACTIVE` and both answered `A` in the round. A first `A` of the second node starts nothing; it
  must be confirmed first. A node whose request is still running cannot, and a running answer that
  ends in a failure declares nothing. One addition, for slow answers out of step: in the round
  after an inconclusive round (4.3.3), the node whose answer was running then answers `A` while
  the other, which answered `A` then, is `pending`; that counts as fresh answers too (agent
  default, O5 item 38) (R13 rule 1, H38; SC12, SC64, SC68).
- A conflict is not refused at once. The node served just before keeps new connections for 15 s,
  counted from the tick of the round that declares the conflict; then new connections are refused
  with `ha-conflict`. That is 18 to 21 s after the second node claims activity (R30, H34, TM12;
  SC12). Established connections are never closed (R25).
- The hold is granted only if there was a node being served before the conflict and the proxy had
  seen the pair as one active and one standby. That means: in the present run of dial results, some
  round dialled a node while the other node of the site answered `N` in the same round. If nothing
  was served before (a start, a refusal just before), or the pair was never seen settled, the conflict
  is refused at once. Examples: two nodes confirmed one round apart at a start; a node that was
  unread since the last refusal and then answers active; a node changed by a reload (R30 point 2,
  H41; SC65, SC66, SC67, SC27). The formal condition is the agent's reading of H41; the human
  accepted its consequences on 2026-12-23 (O5 item 39; 7.6).
- How the mark "seen as active and standby" is set and cleared. Only a round sets it: the other
  node's `N` in that round, beside a dial. An `X`, a failure, a running answer, the dialled node's
  own `N`, a watchdog round and a reload's re-evaluation do not. A run of dial results begins with
  the first `Resolved` after a start, after a reload that adds, removes or changes a node of the
  site, or after a refusal. It ends, and the mark is cleared, with any refusal of the site,
  whatever its reason (`signal-lost`, `none-active`, `ha-conflict`). Inside a run the mark stays
  through `Held` results, through a switch on positive confirmation (4.3.3) and through any other
  change of the target. So a standby that answers "not active" in every round, the normal state,
  always gives the hold (R30 points 2 and 6; agent default, O5 item 39; SC12, SC65).
- One hold per episode. An episode opens at the first conflict round, has one deadline (the opening
  tick + 15 s), and closes only after 15 s without the conflict (five rounds at the defaults). A
  conflict that returns while the episode is open keeps the deadline. A conflict that no round sees
  for 15 s between two bursts is a new one with a new hold, when its pair was seen settled again
  (R30 point 1; agent default, O5 item 31; SC64).
- The kept claim. Inside an unbroken run of conflict rounds a node that stops answering still counts
  as active for 21 s after its last `A`, so a conflict is not ended by a SEMP failure and no new hold
  is renewed. The claim only sustains a run; it never starts a conflict (R30 point 5; agent default,
  O5 item 34; SC66, SC67, SC68).
- A conflict that ends on an answer (a node of the conflict answers `N`) is served at once by the
  normal rules, also after the deadline. Answers that alternate give alternating dial and refusal; there
  is no hysteresis (R30 point 3; agent default, O5 item 36; SC12, SC63).
- During an HA conflict round the site has no standby node, so a slot that needs one is refused with
  `standby-unavailable` (R15, R30 point 7; SC12).
- With `hold: 0s`, the conflict is refused in the round that declares it (R30 point 6).
- This is a safety net, not a designed operating mode: two active nodes at once is not a situation
  the proxy is designed to arbitrate (R13 rule 1, R30, H40).
- What the operator sees: an ERROR when an episode opens and at each return of the conflict within
  it, naming the held target and the deadline, or saying that nothing is held and, when a node was
  being served but the pair was not seen as active and standby, that this is the reason; one WARN
  per episode when the refusal of a held target starts; one INFO when the episode closes.
  `/status` shows the hold with its cause and deadline; the mark "seen as active and standby" is
  not shown there (R30 point 8; O5 item 39).

An overlap (SC12): a2 claims activity at 0 while a1 keeps it.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 0 | | a2 claims activity | Resolved(a1) | -> a1 |
| 3 | A : ACTIVE | A : NOT_ACTIVE (one `A` of two) | Resolved(a1) | -> a1 |
| 6 | A : ACTIVE | A : ACTIVE | conflict declared: Held(a1, until 21), cause ha-conflict | -> a1 (held) |
| 21 | A : ACTIVE | A : ACTIVE | Unresolved(ha-conflict) | reset: ha-conflict, from 21 by the clock |
| when a2 reports `N` | A : ACTIVE | N : ACTIVE* | Resolved(a1) at once | -> a1 |

### 4.4 The VPN value and the DR decision

- In `dr` mode the decision is per Message VPN (H3). The value of a VPN at a site is the reading of
  the site's resolved node in its own reply, current or kept. `Up` is served; `Standby` marks the
  replication-standby site; `Down`, `Disabled`, `Unconfigured`, other text, or absent from a complete
  reply is `not-up` and is not served; no reading is `none`. The proxy does not interpret why a VPN
  is not `Up` (R19, R20, H31; SC31, SC37, SC38).
- The VPN result over the two sites, first match (R21):
  1. `Up` at both sites: the conflict hold of 4.3.4 for the VPN. The site served before, with its
     standby site, keeps new connections for 15 s, then new connections for that VPN are refused
     with `dr-conflict`. Refused at once when no site was served before, or when the VPN was not
     seen settled in its present run of dial results. Seen settled means: some round served the
     VPN at one site while the other site's value came from a current reading of that round (not
     a kept one, not `none`) that was not `Up`. A refusal of the VPN, whatever its reason, ends
     the run and clears the mark, and so does a reload that computes the VPN again
     (R21 rule 1, R30, H34, H41; SC35, SC36, SC39).
  2. `Up` at exactly one site: that site serves; the other is the standby site when it reads
     `Standby` (R21 rule 2; SC31).
  3. No `Up`, and a site's value is `none`: that site's reason (its refusal reason, else
     `signal-lost`). When both are `none` with different reasons, the first of `ha-conflict`,
     `signal-lost`, `none-active` (R21 rule 3; agent default, O5 item 11).
  4. No `Up`: `none-active` when both sites read `Standby`, else `vpn-not-up`. At once, no hold
     (R21 rule 4; SC32, SC37).
- Two active sites are judged on the observed status: two sites whose resolved nodes read `Up`. A
  site configured active that does not read `Up` yet is not counted; the proxy keeps serving the
  site that reads `Up`, until both read `Up`. This is the agent's reading of H22 and the human can
  overrule it (R21; O5 item 10; SC35, SC36).
- Kept readings. In a round in which a node's VPN list has no answer -- the list alone is
  unreadable, or the whole node is silent -- its last readings stay in force while it is its site's
  resolved node (`Resolved`, a suspect included, or `Held`), for at most 21 s after the last round
  in which they were current. A kept `Up` counts as `Up`, in the conflict rule too. After that, or
  as soon as the node stops being the resolved node, the value is `none` and those readings are not
  used again. With a silent target they end with its hold, or one interval earlier when the list
  had no answer in the round of the last `A`. This is separate from the hold (R29; agent default,
  O5 item 8; SC61, SC41, SC34).
- A site in an HA conflict keeps a DR conflict alive: it counts as `Up` when a node of its conflict
  reads the VPN `Up` (R21 rule 1, R30 point 9; SC69).
- A pinned VPN (a VPN that is not replicated and lives at one site) is served only at its
  `pinned_site`, only that site's reading routes it, and it can never conflict; when it does not
  read `Up` there it is refused with `vpn-not-up`. Without the pin, a VPN that is not replicated
  but exists at both sites reads `Up` at both and ends in `dr-conflict` (R22; SC39).
- The standby slots (a route that asks for the standby node or the standby site) apply `dr-conflict`
  and "no active site" like any slot; during a DR conflict hold they follow the held picture
  (R23; agent default, O5 item 16; SC52, SC56, SC57).

A promotion before the demotion (SC36): B is set active while A still serves the VPN.

| B `local-status` | VPN result | New orders |
| --- | --- | --- |
| `Standby` or `Down` (activation not done) | site A | -> a1 |
| `Up` (the declaration, 0 to 3 s after B reads `Up`) | conflict: site A held until the declaration + 15 s | -> a1 (held) |
| A demoted within the hold: `Standby` / `Up` | site B | -> b1 |
| A still `Up` at the deadline | dr-conflict | reset: dr-conflict |

### 4.5 Connections and routes

- Every new connection is compared with the clock against the deadlines its route rests on: the hold
  of a silent target, the conflict hold and the end of a kept reading. A route past one of them
  refuses at once, even before the next round is published, with the reason of the deadline that
  passed (`signal-lost`, `ha-conflict` or `dr-conflict`). On a tie the conflict reason is given
  (R24; agent default, O5 items 24 and 29; SC12, SC34).
- The route outcome is the first matching row of the list in 3.3 (R23).
- Refusal accepts and resets at once, and the listening socket is never closed for that reason (R25,
  H23).
- The proxy never closes an established connection because of a routing change or a conflict. A
  broker may close it (a demoted VPN, a released node; not yet measured, U14); a dead peer is closed
  by keepalive and the user timeout (R25, H6, H21; SC4, SC6, SC32).
- Several proxy replicas read the same config, keep no shared state, have no leader and are all
  active (H25). Their rounds are not aligned, so during a failover one can switch up to one interval
  before another; no connection is split. A conflict is declared by each replica in its own round.
  A replica that started or restarted during a conflict has no held target and refuses at once while
  the others hold, so replicas can differ for up to 15 s (R30; SC54, SC55, SC65).

### 4.6 Start and warm-up

- For the first 2 rounds a route whose outcome is not a dial is refused with `starting`, whatever its
  reason would otherwise be. A route that already resolves to a dial is served. The proxy reports
  ready when warm-up ends. After warm-up the real reason is used (R26, R23 row 1; agent default, O5
  items 17 and 27; TM7; SC2).
- Before the first round is published, every route is refused with `starting` (R26).
- Nothing is persisted. A proxy that starts while both nodes answer "active" has no served node to
  hold and refuses at once after warm-up with `ha-conflict`; in `dr` mode, `dr-conflict`. When the
  two nodes, or the two sites, are confirmed one round apart, the first is served for that one
  round (3 s) and the conflict is refused at once when the second is confirmed, because the pair
  was not seen as active and standby (R30, H41; SC65, SC39).
- A dead active node at the start: nothing is held, new connections are refused with `signal-lost`
  after warm-up until a node is confirmed (R13 rule 5; SC2).

A start (SC2):

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| before round 0 closes | - | - | none | reset: starting |
| 0 | A : UNKNOWN (one `A` of two) | N : NOT_ACTIVE (an `N` sets it at once) | none | reset: starting |
| 3 (to 5) | A : ACTIVE | NOT_ACTIVE | Resolved(a1) | -> a1; warm-up over, proxy ready |

### 4.7 Reload

- On a reload, unchanged nodes keep their state. A node whose identity (site, name, host, probe host,
  schemes, ports) changed starts `UNKNOWN` with no previous target: a route that pointed at it is
  refused with `signal-lost` at once and is never held. While its site is in a conflict and both
  nodes claim activity, the reason is `ha-conflict` instead (R27, R30 point 6; SC3, SC27, SC70).
- On commit every route is re-evaluated against the kept state and published at once. This is not a
  round: it never opens, continues or closes a conflict episode, and a site or VPN whose inputs did
  not change keeps its result, a running hold with its deadline included (R27, R30 point 6; SC70).
- A changed `hold` applies to a hold of a silent target that still runs at the commit (whether it
  still runs is judged with the `hold` in force until then): it then ends at its start plus the
  new value, earlier or later than before; one that has already run out is not revived. For a
  conflict the change is one-way: it can shorten an open conflict episode's deadline, never
  lengthen it. A changed `fall`, `interval` or `hold` can lower a node's claim end and the end of
  a kept reading, never raise them, so a hold of a silent target that a reload lengthens does not
  keep its VPN readings longer (R27, R29, R30 point 6; agent default, O5 item 37; SC3, SC70).
- A site or VPN whose inputs did change is computed again. If it meets a conflict, it is refused at
  once, whether or not an episode is open. It also loses the mark "seen as active and standby", so
  a later conflict of the changed pair is held only after the pair was seen settled again (R27, R30
  point 6, H41).
- A VPN added by a reload has the value `none`; its routes are refused with `starting` until the first
  round after the reload is published. A route added over an existing VPN follows the rules at once.
  A reload never re-enters warm-up. Any reload ends every SEMP backoff, and a changed credential file
  is re-read (R27, R6; SC3).

### 4.8 The watchdog and the validity limit

- If no round result arrives within 9 s, a watchdog feeds rounds in which every node is `U`. The
  sample counts as a failed `U`: it resets a rise run and counts toward a fall run; it is not
  `pending` (R28; agent default, O5 items 18 and 28).
- A published state is valid for 12 s, `(fall + 2) * interval`. After that every route is refused with
  `signal-lost` (R28, TM9; agent default, O5 item 18). A reload that raises `fall` or `interval`
  extends the running state to match, counted from its publication; it never shortens it and never
  revives a state that has run out (R28; `design.md` E38; the human, 2026-12-23).
- Warm-up counts published rounds, watchdog rounds included (R26).

## 5. Scenarios

Every scenario of the specification follows, in its order and with its number. The cell notation
is explained in section 3. Times are seconds after the event, at the defaults (interval 3 s,
timeout 3 s, rise 2, fall 2, hold 15 s). Established connections are untouched by the proxy unless
an entry says otherwise; what the broker itself does to them is not the proxy's decision (3.4).

### 5.1 HA only

Mode `ha`: site A has a1 as primary and a2 as backup. There is no VPN reading in this mode, so
only the HA state of the two nodes decides where new connections go.

#### SC1 -- Steady state

**Situation.** a1 is HA-active, a2 is standby.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| every round | A : ACTIVE | N : NOT_ACTIVE | Resolved(a1), standby a2 | -> a1 |

**What clients see.** Every new connection is dialled to a1.

**What the operator sees.** Nothing.

Spec: scenarios.md SC1; rules R8, R13 rule 2, R15.

#### SC2 -- Proxy start, no memory

**Situation.** The proxy starts and has no earlier result to rely on. It asks both nodes in round 0
and again in round 3.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| before round 0 closes | - | - | none | reset: starting |
| 0 | A : UNKNOWN (one `A` of two) | N : NOT_ACTIVE (an `N` sets it at once) | none | reset: starting |
| 3 (to 5) | A : ACTIVE | NOT_ACTIVE | Resolved(a1) | -> a1; warm-up over, proxy ready |

**What clients see.** New connections are refused (`starting`) until the round at 3 is published,
which is 3 to 5 s after the start. From then they are dialled to a1.

**Variants.**

- Active node dead at start: there is nothing to hold, so new connections are refused
  (`signal-lost`) after warm-up until a node is confirmed.
- SEMP failing at start: both nodes stay unknown, so new connections are refused (`signal-lost`)
  after warm-up until SEMP answers; then the active node is confirmed 3 to 6 s after SEMP first
  answers (at its second active answer, one round after the first).
- SEMP taking 2 to 3 s at start: see SC21.

Spec: scenarios.md SC2; rules R10, R13, R26; timing TM7.

#### SC3 -- Config reload

**Situation.** The operator reloads the configuration while the proxy runs. What new connections
see depends on what changed.

| Change | New connection |
| --- | --- |
| nothing about a node | unchanged; every route is re-evaluated and published at the commit |
| the target's site, name, host, probe host, scheme or port | reset: `signal-lost` at once (never held), dialled again 3 to 6 s later (TM1); `ha-conflict` instead while its site is in a run of conflict rounds and both nodes claim (R27) |
| `hold` | a hold of R14 that still runs at the commit, judged with the `hold` in force until then, ends at start + the new value (one that has run out by the clock has ended and is not revived); a conflict hold ends at the earlier of its deadline and its opening tick + the new value, never later; a claim end and the end of a kept reading are lowered, never raised, also by a changed `fall` or `interval` (R29, SC70) |
| anything, during an open conflict episode | the episode is kept and the re-evaluation is not a round; a site whose nodes and their identity are unchanged, or a VPN whose sites' resolved nodes and their identity, HA-conflict nodes and `pinned_site` are unchanged, keeps its result (a held result whose deadline the reload moved to or before the commit is published as `Unresolved`, or for a VPN refused), a running conflict hold with its deadline included; one whose inputs changed and that meets a conflict (a node's identity changed while its site is in a run of conflict rounds and both nodes claim; `pinned_site` removed while both sites read the VPN `Up`): refused at once, nothing held, open episode or not (SC70) |
| a credential file, or any reload | re-read; every SEMP backoff ends; next round asks again |
| a timeout | applies to the next request |
| a VPN added | value `none`; its routes reset with `starting` until the first round after the reload has been published, then follow the rules (`signal-lost` if it still has no reading) |
| a route added over an existing VPN | R23 at once |
| any change | warm-up is not re-entered |

**What clients see.** As the table says. Listening sockets with an unchanged bind stay open, and
established connections stay.

Spec: scenarios.md SC3; rules R27, R30.

#### SC4 -- Controlled failover

**Situation.** The operator releases activity on a1 at 0 (or does a redundancy switch). a2 takes
over at T. How long that takes is not stated in the broker facts and is still to be measured
(capture `ha-during-release`); the timeline is shown with T = 4 s.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 0 | release | | Resolved(a1) | -> a1 |
| 3 | N : ACTIVE* | N : NOT_ACTIVE | Resolved(a1) (fall tolerance) | -> a1, rejected |
| 6 | N : NOT_ACTIVE | A : NOT_ACTIVE (one `A` of two) | Unresolved(none-active) | reset: none-active |
| 9 | NOT_ACTIVE | A : ACTIVE | Resolved(a2) | -> a2 |

**What clients see.** For one round after the release new connections are still dialled to a1,
which rejects them as a standby. From 6 to 9 s they are refused (`none-active`). From 9 they are
dialled to a2. a2 is confirmed 3 to 6 s after it takes over (T + 3 to T + 6 s after the release).

- a1 answers `N`, so it is not held: it stays the target as a suspect for one round, until 3 to
  6 s after the release, and rejects new connections as a standby (R13 rule 3).
- If a2 is not confirmed when a1 leaves `ACTIVE`, the route is refused (`none-active`) from then
  until a2 is confirmed; here from 6 to 9.
- Only with a takeover before the first round after the release is a2 confirmed in the round in
  which a1 leaves, and nothing is refused.
- Established connections on a1: whether the broker closes them on release is not known (open).

**What the operator sees.** INFO lines for verdicts, site result and target change.

Spec: scenarios.md SC4; rules R10, R13 rules 2, 3 and 5; timing TM1, TM2; not verified on a
broker: U3, U14.

#### SC5 -- Activity given back to a1

**Situation.** The same as SC4 with a1 and a2 swapped: a2 releases activity and a1 takes it.

**What clients see.** As SC4 with the nodes swapped: one round of dials to the releasing node
(rejected), then a refusal (`none-active`) until the other node is confirmed, then dials to it.

Spec: scenarios.md SC5; rules R10, R13; timing TM1, TM2.

#### SC6 -- Active node crashes

**Situation.** a1 crashes and its host gives no TCP answer. a2 takes over at K, the real HA
takeover time.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 3 | -- (pending) : ACTIVE | N : NOT_ACTIVE | Resolved(a1) | -> a1, dial fails (from the crash at 0) |
| 6 | -- (timeout) : UNKNOWN | N | Held(a1, until 21) | -> a1 (held), dial fails |
| 21 | | | Unresolved(signal-lost) | reset: signal-lost |
| K + 3 | | A : NOT_ACTIVE (one `A` of two) | | as the row before |
| K + 6 | | A : ACTIVE | Resolved(a2) | -> a2 |

**What clients see.** New connections fail from the crash until a2 is confirmed (K + 3 to K + 6
s), for any K. Until the hold ends, each dial goes to the dead a1, stalls for the dial timeout
(5 s) and ends with `dial-failed`. After the hold, at 18 to 21 s, the proxy resets at once with
`signal-lost`. When a2 is confirmed before 18 to 21 s it ends the hold, and the `signal-lost` row
does not occur. The hold changes only how a connection fails.

- a1's SEMP requests to a dead host run to the 3 s timeout. The round at 3 is `pending`, and every
  round after it counts the timeout of the request before, both "does not answer". So a1 leaves
  `ACTIVE` at 6. The `pending` round at 3 keeps a1's latest `A`, and the timeout at 6 is the second
  miss, so a1 is never a suspect. Rounds with a silent node close 2 s after their tick.
- Established connections on a1 are closed by keepalive and the user timeout.

**What the operator sees.** WARN for probe failures; INFO for hold start and target change; metric
`dial_errors_total`.

**Variants.**

- Host up but broker process dead: SEMP gets `connect` refused at once, so a1 is a suspect at 3.
  The verdict times are the same; dials fail at once instead of after 5 s.

Spec: scenarios.md SC6; rules R3, R8, R10, R13 rule 5, R14; timing TM2, TM3, TM10.

#### SC7 -- Active node hangs

**Situation.** a1 hangs: TCP may still be accepted, but there is no reply.

**What clients see.** The verdict timeline is the same as SC6 (a timeout and `pending` both count
as "does not answer"). Whether a hung broker still accepts TCP connects, and whether its
established connections stay open at TCP level, is not known; the client APIs' keepalive finds a
dead session. Whether the broker's HA takes over a hung node is not stated in the facts (to be
confirmed in the lab). If it does not, new connections reach the hung node until 18 to 21 s and are
refused (`signal-lost`) after that, until the operator acts.

Spec: scenarios.md SC7; rules R10, R13, R14; timing TM2, TM3.

#### SC8 -- Message spool down on the active node

**Situation.** The message spool of a1 goes down. The HA query carries no spool field, so the
activity is expected to stay `Local Active` (to be confirmed in the lab, capture `ha-spool-down`).

**What clients see.** Nothing changes. By inference from the broker's own Guaranteed check, which
fails while the spool is down, Guaranteed messaging on a1 fails at the broker; what still works
is not stated. Whether the broker fails over on a spool fault is not stated.

**What the operator sees.** Broker alarms. The proxy does not report the spool.

Spec: scenarios.md SC8; rules R8.

#### SC9 -- Standby node down

**Situation.** a2, the standby, stops answering.

**What clients see.** a2 becomes unknown after two rounds (3 to 6 s). The default route is
unaffected. Routes that ask for the standby (`active/standby`) are refused (`standby-unavailable`).

**What the operator sees.** WARN and INFO lines.

Spec: scenarios.md SC9; rules R10, R15; see also SC56.

#### SC10 -- Failed node returns as standby

**Situation.** After SC6, a1 boots and its HA query answers `N` (role `Primary`, activity not
`Local Active`).

**What clients see.** a1 is not active at its first answer, so it is the standby node again. No
route change.

Spec: scenarios.md SC10; rules R10, R15.

#### SC11 -- Both nodes down

**Situation.** Both a1 and a2 stop answering and do not respond to TCP.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 3 | -- (pending) : ACTIVE | -- (pending) : NOT_ACTIVE | Resolved(a1) | -> a1, dial fails |
| 6 | -- (timeout) : UNKNOWN | -- (timeout) : UNKNOWN | Held(a1, until 21) | -> a1 (held), dial fails |
| 21 | | | Unresolved(signal-lost) | reset: signal-lost |

**What clients see.** Dials to a1 fail until the hold ends (18 to 21 s), then new connections are
refused (`signal-lost`). A node that returns active is confirmed after two `A` answers.

Spec: scenarios.md SC11; rules R13 rule 5, R14; timing TM3.

#### SC12 -- Both nodes report active

**Situation.** a2 takes activity while a1 keeps it. The broker's quorum rule is designed to prevent
this.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 0 | | a2 claims activity | Resolved(a1) | -> a1 |
| 3 | A : ACTIVE | A : NOT_ACTIVE (one `A` of two) | Resolved(a1) | -> a1 |
| 6 | A : ACTIVE | A : ACTIVE | conflict declared: Held(a1, until 21), cause ha-conflict | -> a1 (held) |
| 21 | A : ACTIVE | A : ACTIVE | Unresolved(ha-conflict) | reset: ha-conflict, from 21 by the clock |
| when a2 reports `N` | A : ACTIVE | N : ACTIVE* | Resolved(a1) at once | -> a1 |

**What clients see.** a1 served the site before the conflict, so it is held: new connections reach
a1 until 18 to 21 s after a2 claims activity, then they are refused (`ha-conflict`). If a2 reports
`N` before the deadline, nothing is refused (SC63). A conflict that returns before the episode
closes keeps the deadline (SC64). If a2's SEMP fails instead of reporting `N`, a2 still counts as
claiming activity for 21 s after its last `A` (SC67). Established connections on both nodes are
untouched.

**What the operator sees.** ERROR at 6 naming the held a1 and the deadline 21; a WARN at 21 when
the refusal starts. The fix is to repair the HA pair.

**Variants.**

- Routes that ask for the standby (`active/standby`): an HA conflict round has no standby node, so
  from 6 they are refused (`standby-unavailable`) during the hold, then `ha-conflict`.
- One node slow (SC21). When the round at 6, in which a2 is confirmed, is a1's first slow round
  (its answer takes more than 2 s for the first time), a1 does not answer in it (`pending`). Only
  fresh answers declare a conflict, so the round is inconclusive, and the node that answered `A`
  is served at once.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 6 | -- (pending) : ACTIVE | A : ACTIVE | inconclusive: Resolved(a2) | -> a2 |
  | 9 | A : ACTIVE | A : ACTIVE | conflict declared: Held(a2, until 24) | -> a2 (held) |
  | 24 | | | Unresolved(ha-conflict) | reset: ha-conflict |

  The conflict is declared one round later than with fast SEMP, and the held target is a2, the
  node served last, no longer a1 (the accepted consequence of serving the answering node at once).
- A node that is steadily slow (every answer 2 to 3 s) does not answer only in its first slow round
  and counts one round late after it. With a steadily slow a1 the conflict is declared at 6 as in
  the first table, with a1 held.
- Out of step: when the round at 9 is a2's own first slow round, a2 does not answer in it while a1
  answers `A`. The round at 9 follows the inconclusive round at 6 and has fresh answers (a1
  answered `A` at 3 and 9, around a2's `A` at 6): the conflict is declared at 9 with Held(a2, until
  24), not a flip back to a1.
- When the running answer ends in a failure, no conflict is declared and the node that answered
  stays the target (SC68, SC71).

Spec: scenarios.md SC12; rules R13 rules 1 and 2, R30; timing TM6, TM12; not verified on a broker:
U11.

#### SC13 -- Neither node reports active

**Situation.** Activity is released and no node takes over, or redundancy is shut on both nodes.

**What clients see.** a1 answers `N` at 3 and stays the target for that round as a suspect: new
connections go to a1 and are rejected. It is not held. It becomes not active at 6, and from then
new connections are refused (`none-active`).

**Variants.**

- In `dr` mode the suspect is dialled while its own VPN reads `Up` and gives `vpn-not-up` once it
  does not (as SC44). When it leaves, its readings end, and the VPN result takes the site's
  reason, `none-active`.

Spec: scenarios.md SC13; rules R10, R13 rules 3 and 5, R14, R21 rules 3 and 4, R29.

#### SC14 -- Monitor node configured by mistake

**Situation.** The config names a1 and the monitor node m; the real backup is not configured.

| t | a1 | m | Site A | New connection |
| --- | --- | --- | --- | --- |
| first round | A : ACTIVE | X : EXCLUDED | Resolved(a1), no standby | -> a1 |
| after a1 fails over to the unconfigured backup | N : NOT_ACTIVE after two rounds | EXCLUDED | Unresolved(none-active) | reset: none-active |

**What clients see.** While a1 is active they are dialled to a1. If a1 fails over to the
unconfigured backup, new connections are refused (`none-active`), because the monitor node never
counts as active.

**What the operator sees.** ERROR at m's first answer: "not a messaging node; remove it from the
config" (role `Monitor` or `Undefined`).

**Variants.**

- If SEMP never answers on m, m stays unknown, never a target and never the standby.

Spec: scenarios.md SC14; rules R8, R11, R13; not verified on a broker: U9.

#### SC15 -- SEMP down on the active node only

**Situation.** a1's SEMP service is stopped, its management port is blocked, or its credentials or
certificate are wrong. a1 itself is healthy and serving.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 3 | -- (a failure at once) : ACTIVE* | N : NOT_ACTIVE | Resolved(a1) | -> a1 |
| 6 | -- : UNKNOWN | | Held(a1, until 21) | -> a1 (held) |
| 21 | | | Unresolved(signal-lost) | reset: signal-lost |
| SEMP back at E | A at the rounds after E; ACTIVE at E + 3 to E + 6 | | Resolved(a1) | -> a1 |

**What clients see.** The hold keeps the live a1 in service until 18 to 21 s. After that, new
connections are refused (`signal-lost`) until SEMP is readable and a1 is confirmed again, 3 to 6 s
after SEMP returns. This is the real cost of the 15 s hold.

**What the operator sees.** WARN for probe failures, with their class.

**Variants.**

- The table shows a failure at once (`connect` refused, `auth`, `tls`). A port that drops packets
  gives timeouts instead: the round at 3 is `pending`, a1 keeps its latest `A` there (confirmed
  active, not a suspect), and the timeout counted at 6 is its second miss. The verdict times and
  routes are the same.
- SEMP back at E, up to 15 s: a1's second `A` falls in the round at 18 at the latest and ends the
  hold. No refusal is seen.
- SEMP back at E between 15 and 18 s: the second `A` falls in the round at 21. New connections are
  refused from the deadline (21) until that round is published, at most 2 s (a request has always
  ended by the next tick, so no request still hanging delays the first `A`).
- SEMP back at E between 18 and 21 s: refused from 21 until the round at 24 is published, 3 to
  5 s.
- SEMP back later: refused from 21 until E + 3 to E + 6 s.
- In `dr` mode the VPN routes of a1 end one interval earlier, 15 to 18 s, when its VPN list had no
  answer in the round of the last `A` (SC41).
- SEMP down on the standby a2 only: a2 is unknown after 3 to 6 s. The default route is unaffected;
  `active/standby` routes are refused (`standby-unavailable`).

Spec: scenarios.md SC15; rules R8, R10, R13 rule 5, R14, R24; timing TM2, TM3.

#### SC16 -- SEMP down on both nodes, no broker event

**Situation.** The management network to the site is cut, the SEMP password was rotated on the
brokers, or both certificates expired. The brokers themselves are fine.

**What clients see.** As SC15 for a1, with a2 also unknown. New connections are refused
(`signal-lost`) from 18 to 21 s until SEMP is readable again and the active node is confirmed, 3 to
6 s after SEMP returns. (SEMP back between 15 and 21 s: as SC15.) This is the cost of the hold for
the whole group, `ha` mode included. In `dr` mode, VPN routes are refused from 15 to 18 s when the
VPN list had no answer in the round of the last `A`.

**What the operator sees.** ERROR `semp-outage` with the failure classes.

Spec: scenarios.md SC16; rules R10, R13, R14, R18; timing TM3.

#### SC17 -- Controlled failover while SEMP is down on both nodes

**Situation.** SEMP is lost at 0, the operator releases activity at F, a2 takes over soon after,
and SEMP is back at E. The proxy cannot see the failover.

**What clients see.** a1 is held from 6 until 21, then new connections are refused
(`signal-lost`). New connections after F that reach the held a1 are rejected by the broker.

**Variants.**

- SEMP returns before the hold ends: the held a1 reads `N`, becomes not active, and the hold ends
  at once. a2 has one `A` and is still unknown, so the site is `Unresolved(signal-lost)` until a2
  is confirmed, 3 to 6 s after E.
- SEMP returns after the hold: the route already refuses, and a2 is confirmed 3 to 6 s after E.

Spec: scenarios.md SC17; rules R10, R13 rule 5, R14; timing TM1, TM3.

#### SC18 -- Active node crashes while SEMP is down on both nodes

**Situation.** SEMP is lost at 0, and a1 crashes at C.

**What clients see.** a1 was already not answering, so the verdict times do not change: unknown at
6, held until 21, then refused (`signal-lost`) until SEMP returns at E. The survivor is confirmed
at E + 3 to E + 6. Between C and 21, new connections fail on the dead a1. A survivor whose SEMP is
down does not answer.

Spec: scenarios.md SC18; rules R8, R10, R14; timing TM3.

#### SC19 -- Failover while SEMP is down on the active node only

**Situation.** a1's SEMP does not answer; a2's SEMP does. Before the event, as SC15: a1 is held,
then new connections are refused from 18 to 21 s.

| Event | Outcome |
| --- | --- |
| controlled: a1 releases, a2 takes over at T | a2's `A` confirms it at T + 3 to T + 6 (TM1); `Resolved(a2)` replaces the held a1 or ends the refusal (R13 rule 2, R14) |
| a1 crashes at C | a1 was already `U`: no change in verdicts until a2 takes over at C + K; new connections fail on the dead a1 while it is held, then reset with `signal-lost`; a2 confirmed at C + K + 3 to C + K + 6 |

**What clients see.** As the table says: new connections move to a2 once it is confirmed.

Spec: scenarios.md SC19; rules R13, R14; timing TM1, TM10.

#### SC20 -- Failover while SEMP is down on the standby node only

**Situation.** a2's SEMP does not answer; a1's SEMP does.

| Event | New connection |
| --- | --- |
| steady | -> a1 |
| controlled: a1 releases, a2 takes over | a1 reads `N`: dialled as a suspect and rejected until it is `NOT_ACTIVE` at 3 to 6 s; a2 is `UNKNOWN`, a1 read `N` and is not held -> reset: `signal-lost` until a2's SEMP returns and a2 is confirmed 3 to 6 s later |
| a1 crashes | dial fails from the crash until a1's hold ends (18 to 21 s); then `signal-lost` until a2's SEMP returns and a2 is confirmed |

**What the operator sees.** `/status` shows what a1's HA query says about its mate; it does not
route.

Spec: scenarios.md SC20; rules R13 rule 5, R14, R17.

#### SC21 -- SEMP slow

**Situation.** SEMP answers take 2 to 3 s (more than 2 s, under the 3 s timeout), or a request
times out. A round without a result while a node's request still runs is `pending` for that node:
it counts as "does not answer", but it is not a failure. At the defaults a request has ended by
the next tick, so `pending` comes only in the first slow round.

| SEMP | round t | t + 3 | t + 6 | t + 9 | Effect |
| --- | --- | --- | --- | --- | --- |
| answers of 2 to 3 s from t on, node `ACTIVE` | pending: `U` (first slow round only) | `A` (answer of t) | `A` (answer of t + 3) | `A` | one `U`, then `A` every round, one round late: stays `ACTIVE` |
| answers of 2 to 3 s, node not yet `ACTIVE` (it turns active just before t) | `N` (answer of t - 3) | `A` (answer of t) | `A`: `ACTIVE` | | confirmed 6 to 9 s after it turns active (TM1) |
| the request of t times out, the next answers within 2 s, node `ACTIVE` | pending: `U` | `A` (its own answer; the timeout is not counted) | `A` | `A` | one miss: stays `ACTIVE` |
| the request of t times out, the next answers in 2 to 3 s, node `ACTIVE` | pending: `U` | timeout: `U`, `UNKNOWN` | `A` (answer of t + 3; one `A` of two) | `A`: `ACTIVE` | two misses: `UNKNOWN` for two rounds; a target is held meanwhile (R14), so nothing is refused |
| every request times out, node `ACTIVE` | pending: `U` | timeout: `U`, `UNKNOWN` | timeout | timeout | as SC15 with a port that drops packets; SC22 |

**What clients see.** As the Effect column says. A confirmed node keeps its latest `A` through its
`pending` round, so it is not a suspect for it, and two active nodes give a steady conflict (SC12:
held, then `ha-conflict`), not a flap. A `pending` round is no fresh answer: beside a node that
answers `A` it makes an inconclusive round, in which the node that answered is served at once, and
a conflict is declared one round later when the running answer is `A`. When it ends in a failure
no conflict is declared and the node that answered stays the target (SC71). Inside a run of
conflict rounds a `pending` round is a conflict round like any other, and a failed request does
not break the run either: the node's claim is kept.

**What the operator sees.** The probe duration metric and the `pending` count show it.

**Variants.**

- A request that fails (a timeout after 3 s) is a "does not answer" that resets the rise count. A
  node that dies leaves `ACTIVE` at the tick of its last `A` + 6 s. With answers of 2 to 3 s the
  last `A` counts one round late, the timeout of the request that was running at the death counts
  in the round after it (the node is a suspect for that round), and the next timeout is the second
  miss: a verdict about 3 to 7 s after the death.
- SEMP that alternates failure and `A`: a confirmed node stays `ACTIVE`; a node not yet confirmed
  never rises and its route stays `signal-lost` (accepted). Requests that alternately time out and
  answer within 2 s read `pending`, `A`: such a node does rise.
- Controlled failover with answers of 2 to 3 s (SC4): a1 leaves `ACTIVE` 6 s after the tick of its
  last `A`, 6 to 9 s after the release; a2 is confirmed 6 to 9 s after it takes over; in between
  new connections are refused (`none-active`).
- Start with answers of 2 to 3 s (SC2): the round at 0 is `pending`, the first `A` counts in the
  round at 3 and the second in the round at 6. Warm-up ends with the round at 3, so new
  connections are refused (`signal-lost`) from about 5 s until the round at 6 is published (about
  8 s).

Spec: scenarios.md SC21; rules R2, R3, R8, R10; timing TM1, TM7.

#### SC22 -- SEMP slower than 3 s

**Situation.** Every request times out, as in SC15 (one node) or SC16 (all nodes).

**What clients see.** As SC15 or SC16. The node does not answer in the first round (`pending`),
then the timeout of the request before counts in every round. Each request occupies 3 s and ends
at the next tick, where a new one starts.

Spec: scenarios.md SC22; rules R3, R5.

#### SC23 -- SEMP credentials rotated or account locked

**Situation.** The SEMP credentials were rotated on the brokers, or the account is locked. Every
node answers 401 or 403.

**What clients see.** As SC16. New connections are refused (`signal-lost`) from 18 to 21 s.

**What the operator sees.** ERROR on the first rejection, naming the credential file paths. The
proxy re-reads the files once, then backs off: 3, 6, 12, 24, 48, 60 s, then every 60 s (the cap is
reached after 3 + 6 + 12 + 24 + 48 = 93 s).

**Variants.**

- Fix: write the new credentials into the files, or fix the account on the broker. A changed file,
  or a reload, ends the backoff at once. After a broker-side fix the next attempt comes within
  60 s. The next round reads, and the active node is confirmed 3 to 6 s later (at most 60 s plus 3
  to 6 s).
- Whether the broker locks the account after failures is not stated; the backoff limits attempts.

Spec: scenarios.md SC23; rules R6, R14.

#### SC24 -- SEMP TLS certificate expired

**Situation.** TLS verification of the SEMP connection fails. Each node holds its own certificate,
which is not config-synced, so expiry often hits one node first (as SC15), then all (as SC16).

**What clients see.** As SC15 or SC16. By inference from the fact that a broker holds one server
certificate, clients that use TLS through the proxy see the same certificate (pass-through) and
fail at the same time, whatever the proxy routes.

**What the operator sees.** ERROR naming the CA file and the verified name.

Spec: scenarios.md SC24; rules R5, R14.

#### SC25 -- Removed

The specification removed this scenario on 2026-12-17 together with readiness (its section 1). It
has no behaviour.

Spec: scenarios.md SC25.

#### SC26 -- Removed

The specification removed this scenario on 2026-12-17 together with readiness (its section 1). It
has no behaviour.

Spec: scenarios.md SC26.

#### SC27 -- Two configured nodes reach one broker

**Situation.** Both probe addresses point at a1. Both HA queries report `Primary`, and both nodes
answer `A`.

**What clients see.** A conflict is declared. From a start nothing was served before, so there is
no held target: after warm-up's `starting`, new connections are refused (`ha-conflict`) at once,
and every new connection is reset until the config is fixed.

**What the operator sees.** ERROR.

**Variants.**

- A reload points a2's probe address at a1 while a1 is served: the changed a2 makes a new pair that
  was never seen as active and standby. New connections are refused (`ha-conflict`) at once when a2
  is confirmed, 3 to 6 s after the reload, with no hold. (Before the human's decision on settled
  pairs, a1 was held for `hold` first.)
- Probe addresses of a1 and a2 swapped as a pair: every signal agrees and the proxy dials the
  standby's data address for the active node. Clients are rejected and the proxy cannot see why. No
  signal detects this; the preflight backlog item `OPT-1` could be extended to compare
  `mate-router-name`.

Spec: scenarios.md SC27; rules R13 rule 1, R18, R30.

#### SC28 -- Proxy cut off from one node

**Situation.** a1 is healthy and serving, but the network between the proxy and a1 fails.

**What clients see.** a1 does not answer, with the verdicts of SC6, but a2 never takes over. a1 is
held from 6 s, and new connections are refused (`signal-lost`) from 18 to 21 s for as long as the
path is cut.

**Variants.**

- Only the probe path is cut and the data path works: new connections are served until 18 to 21 s,
  and the refusal after it is an outage the proxy causes (the cost of the hold).
- The data path is cut as well: dials fail from the cut.

Spec: scenarios.md SC28; rules R13, R14.

#### SC29 -- Proxy cut off from every broker

**Situation.** The proxy cannot reach any broker.

**What clients see.** As SC11 for every site: new connections are refused (`signal-lost`) from 18
to 21 s. In `dr` mode the VPN readings end at the same time.

Spec: scenarios.md SC29; rules R14, R29.

#### SC30 -- DNS failure for a node name

**Situation.** The name of a node no longer resolves.

**What clients see.** The last good addresses stay in use: no effect.

**What the operator sees.** WARN.

**Variants.**

- A name never resolved at start: the node has no address, its requests fail, and it stays
  unknown. If it is the active node there is no target (nothing to hold at start), so new
  connections are refused (`signal-lost`) after warm-up. ERROR.
- An address that really changed while DNS fails: requests and dials go to the old address (SC28).

Spec: scenarios.md SC30; rules R5, R13, R26.

### 5.2 DR only

Mode `dr` with two sites, each one standalone broker: site A has a1, site B has b1. The proxy asks
each node who is active and reads every message VPN's `local-status` at each site. The measured
shape: both brokers answer active (`Local Active`), and a VPN reads `Up` at the site where it is
replication-active and `Standby` at the replication-standby site.

Carried over from the HA scenarios, per node: SC2, SC3, SC15 and SC16 (see SC41 to SC43 below), SC21
to SC24, SC27 (role check) and SC28 to SC30. SC4 to SC14 do not apply, because there is no HA pair.
Routes that ask for a standby node are refused (`standby-unavailable`). The examples use two VPNs,
`orders` and `audit`; here `audit` is replicated (unlike the pinned `audit` of the design example).
VPN cells in the tables show `local-status` at A / at B.

#### SC31 -- Steady state, mixed roles

**Situation.** Both brokers answer active. `orders` is replication-active at A and `audit` is
replication-active at B.

| t | a1 | b1 | orders | audit | New orders | New audit |
| --- | --- | --- | --- | --- | --- | --- |
| every round | A : ACTIVE (M9) | A : ACTIVE (M9) | `Up` / `Standby` (M7, M8) | `Standby` / `Up` | -> a1 | -> b1 |

**What clients see.** New `orders` connections are dialled to a1 and new `audit` connections to b1,
in every round.

**Variants.**

- A `#config-sync` entry in the same reply is ignored.

Spec: scenarios.md SC31; rules R19, R20, R21 rule 2.

#### SC32 -- Controlled switchover of one VPN

**Situation.** The operator sets `orders` to standby at A, then (at P) sets it active at B. Both
sites keep answering.

| t | orders | VPN result | New orders |
| --- | --- | --- | --- |
| before | `Up` / `Standby` | site A | -> a1 |
| 0 | A set to standby | | established on a1: dropped by the broker except the replication bridge and clients allowed when standby (F-D5; U14 open) |
| 3 | `Standby` / `Standby` | none-active | reset: none-active, at once |
| P | B set to active | | |
| P + 3 | `Standby` / `Standby` or `Down`, then `Up` (U10) | none-active or vpn-not-up, then site B | reset, then -> b1 from B's first `Up` round |

**What clients see.** New `orders` connections go to a1 until the proxy reads A as `Standby`. From
then they are refused (`none-active`) at once. After B is set active they are refused with
`none-active` or `vpn-not-up` (how long B takes to read `Up` is open, U10), then dialled to b1 from
the first round in which B reads `Up`. Established connections on a1 are dropped by the broker,
except the replication bridge and clients allowed when standby (open, U14). Each step is seen 0 to
3 s after it, 3 to 6 s while SEMP takes 2 to 3 s.

**What the operator sees.** INFO lines for the status change and the target change.

Spec: scenarios.md SC32; rules R20, R21 rules 2 and 4; timing TM5.

#### SC33 -- Switchover of all VPNs

**Situation.** The operator does SC32 for every VPN.

**What clients see.** Each VPN is handled independently. Each VPN's refusal window follows the
operator's order of steps.

Spec: scenarios.md SC33; rules R21.

#### SC34 -- Active site lost, nobody promotes yet; then B is promoted

**Situation.** a1 dies. Nobody promotes B yet. Later the operator promotes B (at P).

| t | a1 | b1 | orders | New orders |
| --- | --- | --- | --- | --- |
| 3 | -- (pending) : ACTIVE | A : ACTIVE | `Up` kept from a1 / `Standby` | -> a1, dial fails |
| 6 | -- (timeout) : UNKNOWN; site A Held(a1, until 21) | A : ACTIVE | `Up` kept / `Standby` | -> a1 (held), dial fails |
| 21 | site A Unresolved(signal-lost); a1's readings end | | `none` / `Standby` -> signal-lost | reset: signal-lost |
| P, after 21 | | B reads `Up` | `none` / `Up` -> site B | -> b1 from the round after P |

**What clients see.** New `orders` connections are dialled to a1 and fail to dial (a dead host
stalls the client until the dial timeout, then `dial-failed`) from the moment a1 dies, and are
held on a1 from 6. At 21 the hold is over and they are refused (`signal-lost`). They are dialled
to b1 from the round after the operator's promotion of B. The DR failover itself is a manual
operator action (F-D6).

**Variants.**

- Promotion while a1 is held (P before 18 to 21 s). a1's `Up` is kept and B's `Up` is current, so
  there is a conflict from the round after P. Site A was served before it, so A is held (R30): new
  orders still go to the dead a1 and fail, until the earlier of the conflict deadline (that round
  + 15 s) and the end of a1's hold and kept reading (21). If the conflict deadline comes first, or
  at 21 itself (B's `Up` seen in the round at 6; a tie gives the conflict reason), new connections
  are refused (`dr-conflict`) from it until the round at 21 is published. If the deadline comes
  later, they are refused (`signal-lost`) from 21. The round at 21 ends a1's reading and the
  conflict with it: new connections are dialled to b1 once that round is published. With P = 10:

  | t | a1 | b1 | orders | New orders |
  | --- | --- | --- | --- | --- |
  | 6 | UNKNOWN; site A Held(a1, until 21) | | `Up` kept / `Standby` | -> a1 (held), dial fails |
  | 12 | | reads `Up` | `Up` kept / `Up`: conflict, site A held until 27 | -> a1 (held), dial fails |
  | 21 | site A Unresolved(signal-lost); a1's readings end | | `none` / `Up` -> site B | reset: signal-lost until the round is published, then -> b1 |

  b1 is served from the same moment as it was before the conflict hold was introduced (H34). Until
  that moment, new orders now fail on a1 instead of being reset (7.5).

Spec: scenarios.md SC34; rules R14, R21 rules 1 to 3, R24, R29, R30; timing TM3, TM5, TM12.

#### SC35 -- Failed site returns still active

**Situation.** After SC34's promotion, a1 boots with `orders` still configured active, while b1
serves it.

| a1 | Site A value | VPN result | New orders |
| --- | --- | --- | --- |
| first answer `A`: `UNKNOWN` (one `A` of two) | `none` (no resolved node) | site B (`Up` at B only) | -> b1 |
| confirmed at its second `A`, one round after the first (3 to 6 s after it can first answer, TM1); VPN not `Up` yet (`Down` or other) `[LAB]` U10 | `not-up` | site B | -> b1 |
| confirmed, VPN reads `Up` (the declaration) | `Up` | `Up` at both: conflict, site B held until the declaration + 15 s | -> b1 (held) |
| the declaration + 15 s | `Up` | dr-conflict | reset: dr-conflict |

**What clients see.** New connections keep going to b1 while a1 boots and is read not `Up`. When
a1 is confirmed and reads the VPN `Up` (the conflict starts at the later of the two: at the
earliest 3 to 6 s after a1 can first answer), there are two outcomes. In the case of the table
the proxy read the confirmed a1 as not `Up` for at least one round (the second row): new
connections are held on b1 until the declaration + 15 s, at the earliest 18 to 21 s after a1 can
first answer, and are then refused (`dr-conflict`) until the operator sets one site to standby; if
A is set to standby within the hold, nothing is refused (SC63). When a1 reads the VPN `Up` already
in the round that confirms it, that row is missing and the outcome depends on what the proxy
published before: after a loss longer than the hold (`orders` was refused with `signal-lost` in
between) new connections are refused (`dr-conflict`) at once, with no hold of site B; after a
promotion while a1 was still held, site B is held as in the table when a1 is confirmed after the
episode of the first conflict has closed (the first round without the conflict at least `hold`
after its last conflict round); before that the old deadline stands (R30 point 1), so site B is
held for the rest of it or not at all (see Variants; 7.6).
Established connections on b1 are untouched; both sites active means proper operation cannot be
guaranteed (F-D6). Both sites are configured active from a1's first answer; counting the conflict
only once both read `Up` is the agent's reading of a decision of the human (open, O5): until then
a1 serves nobody, and b1 is the only site that can.

**What the operator sees.** An ERROR at the declaration naming site B and the deadline.

**Variants.**

- Why site B is held. b1 served before the conflict, and the second row read site A as other than
  `Up` beside it, so site B is held (R30): new orders go to b1 until the declaration + 15 s.
- The hold needs the second row (R30 point 2): one round in which the confirmed a1 reads the VPN
  not `Up` while b1 is dialled. When the VPN already reads `Up` in the round that confirms a1,
  that row is missing and the outcome depends on what the proxy published before.
- After SC34 with no promotion inside the hold, `orders` was refused (`signal-lost`) from 21. That
  ended its run of dial results. The run that began with the promotion never read site A as other
  than `Up`, so the conflict is `dr-conflict` at once at the declaration, with no hold of site B.
  The same holds for a proxy that started while a1 was down.
- After a promotion while a1 was still held (SC34 with P before 21, SC47, SC51) the VPN went from
  the held site A to site B with no refusal published in between. The run that read A `Up` beside
  B `Standby` goes on, and site B is held as in the table when a1 is confirmed after the episode
  of the first conflict has closed (the first round without the conflict at least `hold` after its
  last conflict round); before that the old deadline stands (R30 point 1), so site B is held for
  the rest of it or not at all.
- The exception is a promotion that the proxy read in the first round after a1's last answer (B's
  `Up` seen in the round at 3 of SC34): its conflict deadline, 18, gave one `dr-conflict` round
  before 21, which ended the run.
- Whether a booting broker reads the VPN `Up` before its node is confirmed is not measured (U10),
  so both outcomes must be expected (7.6). The operator sees, for a declaration without a hold, an
  ERROR saying that the pair was not seen as active and standby.

Spec: scenarios.md SC35; rules R10, R13, R21 rules 1 and 2, R30; timing TM1, TM6, TM12; not
verified on a broker: U10 (whether a booting broker reads the VPN `Up` before its node is
confirmed).

#### SC36 -- Promotion before demotion

**Situation.** The operator sets `orders` active at B while A still serves it.

| B `local-status` | VPN result | New orders |
| --- | --- | --- |
| `Standby` or `Down` (activation not done) `[LAB]` U10 | site A | -> a1 |
| `Up` (the declaration, 0 to 3 s after B reads `Up`) | conflict: site A held until the declaration + 15 s | -> a1 (held) |
| A demoted within the hold: `Standby` / `Up` | site B | -> b1 |
| A still `Up` at the deadline | dr-conflict | reset: dr-conflict |

**What clients see.** New connections go to a1 until B reads `Up`. Both sites are configured
active before B reads `Up`, and the proxy serves A until both read `Up` (the agent's reading of a
decision of the human, open O5). b1 is already confirmed, so the conflict starts 0 to 3 s after B
reads `Up`. During the hold new connections go to A, the side being left. They are refused
(`dr-conflict`) 15 to 18 s after B reads `Up`, unless A is demoted before (SC63); then they go to
b1. How long B takes to read `Up` is open (U10).

**Variants.**

- If B read `Standby` before `Up`, the held picture keeps B as the standby site and
  `standby/active` dials b1.
- If B read anything else (`Down`, for example), the picture had no standby site and the
  standby-site routes are refused (`standby-unavailable`).

Spec: scenarios.md SC36; rules R21 rules 1 and 2, R30; timing TM6, TM12; not verified on a broker:
U10.

#### SC37 -- VPN shut down at the active site

**Situation.** A reads `Disabled` (documented, F-R5; not measured, U12) and B reads `Standby`.

**What clients see.** New connections are refused (`vpn-not-up`) at once. After the operator
promotes B, the values are `Disabled` / `Up` and new connections go to site B (b1). `Disabled` is
not `Up`, so it never serves and never counts toward a conflict. Whether the broker drops
established connections on a1 on shutdown is open (U12).

Spec: scenarios.md SC37; rules R20, R21 rules 2 and 4; not verified on a broker: U12.

#### SC38 -- VPN absent at one site

**Situation.** B's complete reply has no `orders`.

**What clients see.** `Up` at A and absent at B: new connections go to site A, with no standby
site (routes to the standby site are refused, `standby-unavailable`). Absent at the active site and
`Standby` at the other: refused (`vpn-not-up`). Absent at both is SC60.

**Variants.**

- A reply that stops before its last page is a failure, not absence.

Spec: scenarios.md SC38; rules R4, R20, R21 rules 2 and 4.

#### SC39 -- VPN not replicated, configured as replicated

**Situation.** A VPN that is not replicated is configured without `pinned_site`. It exists at both
sites and serves at both (`Up` / `Up`, M1).

**What clients see.** New connections are refused (`dr-conflict`), from a start at once and always:
nothing was served before, so nothing is held. The detail says "two active sites, or a VPN not
replicated at either; see `pinned_site`". The fix is to declare `pinned_site` for a VPN that is not
replicated.

**Variants.**

- Such a VPN was served while the other site had no reading (that site's node lost and back, or
  not reachable at the start, for example): it is refused at once as well when both read `Up`,
  because the other site was never read as other than `Up` beside the served one.
- Only when the other site was read as not `Up` before (`Down`, for example) is the served site
  held for `hold` first, then refused (TM12; SC36).
- The same outcome for a replicated VPN at A and a same-named VPN without replication at B.

Spec: scenarios.md SC39; rules R21 rule 1, R22, R30.

#### SC40 -- DMR VPN stays down after promotion

**Situation.** A is `Standby`. B is promoted but its VPN is not up until the cluster syncs (F-D7).
The values read `Standby` / `Down`, then `Standby` / `Up`.

**What clients see.** New connections are refused (`vpn-not-up`) while B reads `Down`, then dialled
to b1 once B reads `Up`. The seconds involved are open (U10).

Spec: scenarios.md SC40; rules R20, R21 rules 2 and 4; not verified on a broker: U10.

#### SC41 -- SEMP lost on the active site's node

**Situation.** The proxy gets no SEMP answer from a1 (b1 answers).

| t | a1 | orders | New orders |
| --- | --- | --- | --- |
| 3 | -- (a failure at once, as SC15) : ACTIVE* | `Up` kept / `Standby` | -> a1 |
| 6 | UNKNOWN; Held(a1, until 21) | `Up` kept / `Standby` | -> a1 (held) |
| 21 | Unresolved(signal-lost); readings end | `none` / `Standby` -> signal-lost | reset: signal-lost |

**What clients see.** New `orders` connections keep going to a1 (held from 6) until 21, then are
refused (`signal-lost`) until SEMP is readable and a1 is confirmed again, 3 to 6 s later (SEMP
back between 15 and 21 s: as SC15). That is the cost of the hold for the VPNs active at A. `audit`
(active at B) is unaffected.

**Variants.**

- When the VPN list had no answer in the round of a1's last `A` (it was `pending` there, in its
  first slow round, or failed), a1's readings end one interval before the hold: the refusal starts
  at 15 to 18 s.

Spec: scenarios.md SC41; rules R14, R19, R21 rule 3, R29; timing TM3.

#### SC42 -- SEMP lost on the standby site's node

**Situation.** The proxy gets no SEMP answer from b1.

**What clients see.** `orders` stays on site A: A reads `Up`, B's `Standby` is kept, then `none` at
18 to 21 s; `Up` at exactly one site either way. `audit` (active at B) behaves as SC41.

**Variants.**

- Blind spot: a switch at B cannot be seen. A controlled switchover (A set standby, B set active)
  gives `Standby` / `Standby` kept, so new connections are refused (`none-active`), then
  `Standby` / `none`, so they are refused (`signal-lost`) until B is readable.
- A promotion of B without demoting A is not seen, and new connections keep going to A.

Spec: scenarios.md SC42; rules R21 rules 2 to 4, R29.

#### SC43 -- SEMP lost on both sites' nodes

**Situation.** The proxy gets no SEMP answer from a1 or b1.

**What clients see.** Every VPN route is refused (`signal-lost`) from 18 to 21 s until SEMP is
readable and the nodes are confirmed again. A DR switch during the outage changes nothing the proxy
can see.

**What the operator sees.** ERROR `semp-outage`.

Spec: scenarios.md SC43; rules R14, R18, R21 rule 3, R29.

### 5.3 HA with DR

Mode `dr` with two HA pairs: site A has a1 and a2, site B has b1 and b2. Every HA scenario applies
per site, and every DR-only scenario applies per VPN, with the site's resolved node in place of the
single node. The entries below add what two HA pairs change.

Steady state over the four nodes:

| | a1 | a2 | b1 | b2 |
| --- | --- | --- | --- | --- |
| P1 : verdict | A : ACTIVE | N : NOT_ACTIVE | A : ACTIVE | N : NOT_ACTIVE |
| `orders` (active at A) | `Up` (reference, M7) | `Down` (assumed) | `Standby` (reference, M8) | `Down` (stated) |
| `audit` (active at B) | `Standby` (reference, M8) | `Down` (stated) | `Up` (reference, M7) | `Down` (assumed) |

Targets for `orders`: `active/active` a1; `active/standby` a2; `standby/active` b1;
`standby/standby` b2. For `audit` the sites swap.

Spec for the setup: scenarios.md 4.3; rules R13, R15, R19, R21 rule 2, R23.

#### SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady

**Situation.** As the controlled HA failover of one pair (SC4), for site A: the operator releases
activity on a1 and a2 takes over at T = 4 s.

| t | a1 | a2 | Site A | `orders` value at A | New orders |
| --- | --- | --- | --- | --- | --- |
| 0 | release | | Resolved(a1) | `Up` (a1) | -> a1 |
| 3 | N / `Down` (assumed) : ACTIVE* | N / `Down` (assumed) : NOT_ACTIVE | Resolved(a1) | `not-up` (a1's own reading) | reset: vpn-not-up |
| 6 | N / `Down` (assumed) : NOT_ACTIVE | A / `Up` : NOT_ACTIVE (one `A` of two) | Unresolved(none-active) | `none` | reset: none-active |
| 9 | NOT_ACTIVE | A / `Up` : ACTIVE | Resolved(a2) | `Up` (a2) | -> a2 |

**What clients see.** New connections are refused (`vpn-not-up`) in the first round after the
release, while a1 is the suspect target (one round). Then they are refused (`none-active`) from the
round in which a1 leaves `ACTIVE` until a2 is confirmed (its readings end with it). From the round
in which a2 is confirmed they go to a2. Whether a1 reads `Down` in the round at 3 (refused, as in
the table) or still reads `Up` (dialled and rejected, see Variants), the client sees the same: a
failed login and a retry (F-T8). Dialling "the node that reads `Up`" would dial a2 one round
earlier.

**Variants.**

- Only with a takeover before the first round after the release is a2 confirmed in the round in
  which a1 leaves, and the `none-active` rounds do not occur.
- If a1 still reads `Up` in the round at 3, it is dialled and rejects the client as a standby
  (F-H10).
- Whether a newly active node reads `Up` in its first `Local Active` round is not known (C4).

Spec: scenarios.md SC44; rules R10, R13, R19, R20, R21 rules 3 and 4, R29; timing TM1, TM2; not
verified on a broker: C4.

#### SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby

**Situation.** As the crash of the active node of one pair (SC6), for site A.

**What clients see.** New `orders` connections fail from the crash until a2 is confirmed, at K + 3
to K + 6 s (K is the real HA takeover time after a crash). Until then they are dialled to a1 and
fail to dial, until a2 is confirmed or a1's hold ends (18 to 21 s), whichever is first. After the
hold they are refused at once (`signal-lost`) if a2 is not confirmed by then. a1's `Up` is kept
while a1 is the resolved node, until the hold ends. From a2's confirmation, a2's own reading is
used, expected `Up`; whether a newly active node reads `Up` at once is open (C4, SC44).

Spec: scenarios.md SC45; rules R14, R19, R29; timing TM1, TM3, TM10; not verified on a broker: C4.

#### SC46 -- HA failover on the standby site (b1 to b2)

**Situation.** Site B's active node b1 releases activity and b2 takes over. b1 after the release is
expected to read `Down` while it is still the resolved node (an inference: the human's statement
covers the settled HA-standby node of the standby site, not the moment of release; C4).

**What clients see.** B's value is `not-up`, then `none` once b1 has left `ACTIVE`, and there is no
standby site until b2 is confirmed (3 to 9 s, as SC44). The default route is unaffected (`Up` at
A). The `standby/*` routes are refused (`standby-unavailable`) in that window (SC57).

Spec: scenarios.md SC46; rules R19, R21 rule 2, R29; not verified on a broker: C4.

#### SC47 -- HA failover and DR switch at the same time

**Situation.** Three cases, each a failover of one pair combined with a DR switch.

| Case | Outcome |
| --- | --- |
| a1 dies and the operator promotes B while a1 is held | A's `Up` is kept, B's `Up` is current -> a conflict (R21 rule 1); site A is held (R30): new orders fail on a1 until the earlier of the conflict deadline and the end of a1's hold, `dr-conflict` between the two only when the conflict deadline comes first, then -> b1 when a1's reading ends (18 to 21 s after the crash), as SC34 |
| the operator sets A standby and B active while B's own HA failover runs | A `Standby`; B's resolved node not reading `Up` (`vpn-not-up`), or B unresolved (B's reason) -> refused until B's new active node is confirmed and reads `Up` |
| A returns still active after the first case | SC35: site B held for `hold`, then `dr-conflict`; the VPN was seen settled before the loss and no refusal was published in between (when one was, `dr-conflict` at once). The full `hold` applies when a1 is confirmed after the episode of the first conflict has closed (the first round without the conflict at least `hold` after its last conflict round); before that the old deadline stands (R30 point 1), so site B is held for the rest of it or not at all |

**What clients see.** As the table states, row by row.

Spec: scenarios.md SC47; rules R21 rules 1 to 4, R29, R30.

#### SC48 -- SEMP lost on the HA-active node of the active site only

**Situation.** The proxy gets no SEMP answer from a1. a2's SEMP answers `N` and its VPN reads
`Down` (assumed).

| Case | New orders |
| --- | --- |
| no HA event | -> a1 (held) until 18 to 21 s, then reset: signal-lost until a1's SEMP returns and a1 is confirmed again |
| HA failover meanwhile | a2's `A` confirms it (TM1); its own reading, expected `Up`, is used; routes follow |

**What clients see.** As the table states. a2's reading is not used for routing, so it cannot stand
in for a1's.

**What the operator sees.** What a2's own answer says about its mate is shown in `/status` only.

Spec: scenarios.md SC48; rules R14, R17, R19, R29.

#### SC49 -- SEMP lost on both nodes of one site, or on all four nodes

**Situation.** No SEMP answer from both nodes of one site, or from all four nodes.

**What clients see.** The site's HA part behaves as SC16 to SC18, and its VPN part as SC41 (active
site), SC42 (standby site) or SC43 (all four nodes).

Spec: scenarios.md SC49; rules R14, R29.

#### SC50 -- No HA-active node at a site

**Situation.** Both nodes of a site read `N` (not active), or both are silent.

**What clients see.**

- Both nodes read `N`: the previous target stays the resolved node as a suspect until it leaves
  `ACTIVE`, at 3 to 6 s. Meanwhile it is dialled while its own VPN reads `Up`, and the connections
  are refused (`vpn-not-up`) once it does not (as SC44). Then the site is `Unresolved(none-active)`,
  its readings end with it, and every VPN active there is refused (`none-active`).
- Both nodes silent: new connections are held until 18 to 21 s (dial failures if the nodes are
  down, SC11), then refused (`signal-lost`) for the same VPNs.
- VPNs active at the other site are unaffected.

Spec: scenarios.md SC50; rules R13 rules 3 and 5, R14, R21 rules 3 and 4, R29.

#### SC51 -- Proxy cut off from one site (A)

**Situation.** The proxy gets no answer from A's nodes.

**What clients see.** New connections for VPNs active at A are held until 18 to 21 s, then refused
(`signal-lost`); their readings end at the same time. VPNs active at B are unaffected. Whether site
A is really lost is the operator's call before promoting B (F-D6). A promotion while A is held is a
conflict in which A, the site served before, is held (R30): new connections keep going to A, which
still serves when only the proxy's path is cut, until the earlier of the conflict deadline and the
end of A's hold. Then, only when the conflict deadline comes first, they are refused
(`dr-conflict`) until A's readings end (else `signal-lost`), then they go to B (SC34).

Spec: scenarios.md SC51; rules R14, R21 rules 1 and 3, R29, R30.

### 5.4 HA with DR on one site only

Mode `dr` with site A an HA pair (a1, a2) and site B one node (b1). Site A behaves as in 5.3 and
site B as in 5.2.

#### SC52 -- Slot availability

**Situation.** Routes ask for a slot: the active or standby node of the active or standby site.

**What clients see.** `active/standby` resolves only while A is the active site of the VPN.
`standby/standby` resolves only while A is the standby site. Otherwise those routes are refused
(`standby-unavailable`). The default route works on either site.

Spec: scenarios.md SC52; rules R15, R21, R23 rows 4 and 6.

#### SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted

**Situation.** As SC34 with the sites swapped: b1 dies, and the operator promotes A.

**What clients see.** As SC34, including the conflict hold if A is promoted while b1 is held: new
connections fail on b1 until the earlier of the conflict deadline and the end of b1's hold, are
refused (`dr-conflict`) between the two only when the conflict deadline comes first, and go to A
once b1's reading ends. After the promotion the default route goes to A's resolved node, and
`active/standby` resolves to A's other node.

Spec: scenarios.md SC53; rules R14, R21, R29, R30.

### 5.5 Several replicas

Several proxy replicas run in front of the same brokers. They are stateless, all active, with one
config. Each replica polls on its own and their rounds are not aligned.

#### SC54 -- Two replicas disagree during a failover

**Situation.** A failover as in SC4 or SC6. One replica confirms the new node up to one interval
(3 s) before the other.

| t after a2 takes over | Replica X | Replica Y | Client via X | Client via Y |
| --- | --- | --- | --- | --- |
| 0 to 3 | as before | as before | as before | as before |
| 3 to 6 (X confirms first) | -> a2 | as before | served | rejected, reset or a failed dial; retries (F-T8) |
| 6 to 9 | -> a2 | -> a2 | served | served |

**What clients see.** In the window a client through Y fails and retries; a retry may land on
either replica. No connection is split and established connections are untouched. The same holds
for DR switches (0 to 3 s apart).

**Variants.**

- A conflict (SC12, SC36) is declared by each replica in its own round, so their refusals start up
  to one interval apart (per replica).
- A replica that started or restarted during the conflict has no held target and refuses at once
  while the others hold (SC65): replicas can differ for up to `hold`.

Spec: scenarios.md SC54; rules R10, R13 (per replica), R30; timing TM1, TM12.

#### SC55 -- One replica's SEMP path broken

**Situation.** Replica Y cannot reach SEMP; the other replicas are fine.

**What clients see.** Y behaves as SC16 (and SC43 in `dr` mode): it refuses every route
(`signal-lost`) from 18 to 21 s while X serves. The front (VIP, Service) keeps Y in rotation,
because the proxy's own readiness (`/readyz`) does not follow broker or signal state. So a share of
new connections is refused until Y's path is fixed.

**What the operator sees.** Y logs the ERROR `semp-outage`.

**Variants.**

- Y's path returns during a conflict after Y's own hold has ended (18 to 21 s): Y's last result was
  a refusal (`signal-lost`), so Y has nothing to hold and refuses with the conflict reason at once,
  while X holds the original target until its own deadline.
- Y's path returns while Y still holds: Y's last result was a dial and Y holds the same target as
  X, from its own declaration.

Spec: scenarios.md SC55; rules R14, R18, R24, R30.

### 5.6 Routes that target a standby node or the standby site

These routes dial a node that is not the active node: the standby node of the active site, or the
node of the standby site.

#### SC56 -- `active/standby`

**Situation.** A route for management pass-through to the HA-standby node of the active site. The
target is the other node of the site, `NOT_ACTIVE`, while the site has a resolved node. In `dr`
mode the VPN result must name an active site; the node's own VPN reading is not checked.

| Event | `active/standby` |
| --- | --- |
| steady | -> a2 |
| `dr` mode: VPN result `dr-conflict`, or no active site | reset with that reason |
| `dr` mode: a DR conflict held (R30) | the held picture: -> a2 as before, until the deadline |
| an HA conflict at site A held (R30): a1 and a2 both `ACTIVE` | reset: `standby-unavailable` (an HA conflict round has no standby node), then `ha-conflict` from the deadline |
| a2 down (SC9) | reset: `standby-unavailable` from 3 to 6 s |
| a2's SEMP unreadable | as a2 down: `UNKNOWN` after 3 to 6 s |
| controlled failover (SC4) | -> a2 while a1 is the suspect target (one round); `none-active` while no node is confirmed; -> a1 once a2 is confirmed |
| a2 confirmed while a1 is still `ACTIVE*` (only when a2's first `A` came in a round in which a1 still answered `A`) | `standby-unavailable` until a1 is `NOT_ACTIVE` (one round), then -> a1 |

**What clients see.** As the table states.

**Variants.**

- In `dr` mode a2 is expected to read `Down` for every VPN (assumed for the active site); that
  reading is not checked.

Spec: scenarios.md SC56; rules R13 rules 1 and 2, R15, R23, R30.

#### SC57 -- `standby/active` and `standby/standby`

**Situation.** `standby/active` goes to the resolved node of the standby site. It needs a VPN result
with an active site, B's value `Standby` (current or kept) and B's site result. P1 decides the
node; its own reading is not checked beyond the site's `Standby`. It also rests on the active
site's hold and kept reading, except during a conflict hold whose held active site is in an HA
conflict (SC69).

**What clients see.**

- With SEMP lost at B, B's `Standby` is kept until 18 to 21 s, then the route is refused
  (`standby-unavailable`). The active site stays served, and every standby-site slot gives
  `standby-unavailable`.
- `standby/standby` goes to B's other node, chosen by P1. It is expected to read `Down` (stated),
  which is not checked.
- During a DR conflict hold the held picture keeps B as the standby site: `standby/active` still
  dials B's resolved node, which now reads `Up`. From the deadline it is refused (`dr-conflict`).

Spec: scenarios.md SC57; rules R15, R21, R23, R29, R30.

### 5.7 Added scenarios

#### SC58 -- Replication bridge down while both sites stay up

**Situation.** The state of the measured pair. The proxy reads neither the bridge nor the
`replication` form: `local-status` still reads `Up` / `Standby` (the measurements were taken in
that state).

**What clients see.** New connections go to the active site, as in SC31.

**What the operator sees.** Nothing about the bridge: the proxy shows nothing about it, broker
monitoring does.

**Variants.**

- Inference: messages published at the active site do not reach the standby site while the bridge
  is down, and a promotion of the unsynced standby site does not have them. That is an operator
  matter (DR failover is manual).

Spec: scenarios.md SC58; rules R20, R21 rule 2.

#### SC59 -- HA mate link or config-sync down, both nodes alive

**Situation.** The two nodes of a pair are alive but cannot reach each other (mate link or
config-sync down). The proxy decides from the nodes' own answers as always.

**What clients see.**

- If the standby stays not active, nothing changes.
- If both nodes read `Local Active`, there is a conflict after 3 to 6 s: new connections are held
  on a1 until 18 to 21 s, then refused (`ha-conflict`) (SC12).

**Variants.**

- What a node reads with the mate link down is not measured (open, U25; C7).
- Inference (role and enablement are config-synced to the HA mate): with config-sync down, a change
  made on one node does not reach the other, and the proxy cannot see it.

Spec: scenarios.md SC59; rules R8, R13 rules 1 and 2, R30; not verified on a broker: U25.

#### SC60 -- The SEMP account cannot see a VPN, or a configured VPN is missing from the reply

**Situation.** A configured VPN is absent from a complete reply, so it reads `not-up`.

**What clients see.** Missing at the serving site: new connections are refused (`vpn-not-up`).
Missing at every site: refused (`vpn-not-up`) as well. The proxy keeps running (the agent's
default, open O5).

**What the operator sees.** For a VPN missing at every site, an ERROR (rate-limited) and a metric
from the first such round, at start as later: "VPN `<name>` is not in the reply of any node; check
the SEMP user's access (U4, U8) and the VPN name". That condition is judged only in a round in
which the resolved node of every site gave a complete VPN list; in any other round it keeps its
previous state.

Spec: scenarios.md SC60; rules R4, R20, R21 rule 4.

#### SC61 -- VPN list fails while `show redundancy` answers

**Situation.** `show redundancy` answers but the VPN list fails or exceeds the timeout (a large or
paged list, a SEMP fault on that command). The node stays confirmed by P1.

**What clients see.** The node's VPN readings are kept and end 21 s after the tick of the last
round with a good reply: 18 to 21 s after the list stops answering, 15 to 18 s if the list had no
answer in its last round before that (`pending`, its first slow round). From then the site's value
is `none` and new connections for the VPNs served there are refused (`signal-lost`), until the list
answers again.

**What the operator sees.** WARN probe failures for the VPN list, then the refusals.

**Variants.**

- A list that stops before its last page is a failure for all its VPNs.
- The mirror case, P1 failing while the VPN list answers, is SC15 / SC41: held, then `signal-lost`
  from 18 to 21 s, because the current readings are used only from a node P1 resolves.

Spec: scenarios.md SC61; rules R4, R19, R21 rule 3, R29; timing TM11.

#### SC62 -- Planned maintenance of an HA pair

**Situation.** One sequence at site A, a1 active: restart the standby, switch activity to a2, then
restart the former active node.

| Step | What the proxy sees | New connections (default route) |
| --- | --- | --- |
| 1 restart the standby a2 | a2 `UNKNOWN` after 3 to 6 s; back to `NOT_ACTIVE` at its first `N` | unaffected; `active/standby` resets with `standby-unavailable` meanwhile |
| 2 switch activity from a1 to a2 | SC4 (`ha`) or SC44 (`dr`) | `ha`: rejected at a1 until 3 to 6 s after the release, then `none-active`; `dr`: `vpn-not-up` for the first round after the release, then `none-active`; a2 confirmed T + 3 to T + 6 s after the release |
| 3 restart the former active a1 | as step 1 for a1 | unaffected |

**What clients see.** Only step 2 affects new connections, for a few seconds. What happens to
established connections on a1 at step 2 is open (U14).

Spec: scenarios.md SC62; rules R10, R13, R15, R19; timing TM1, TM2; not verified on a broker: U14.

### 5.8 The conflict hold

A conflict is the case in which the proxy is told that two sides serve the same thing at once: two
nodes of one site both answer active, or (in `dr` mode) two sites both read a message VPN `Up`. The
brokers decide among themselves who serves, so the proxy treats a conflict as a safety net, not as
a designed way to run. It does not pick a winner. It keeps new connections on the side it served
before, for `hold` (15 s) after the conflict is first seen, and then refuses them with
`ha-conflict` (nodes) or `dr-conflict` (sites). Established connections are never closed by the
proxy (R25).

One hold is granted per conflict episode. An episode opens at the first round of a conflict and
closes when no round has seen the conflict for `hold` and at least `fall` rounds (15 s, five rounds
at the defaults). A conflict that returns inside an open episode keeps the episode's deadline.

The hold is granted only for a pair that the proxy has seen as active and standby in the present
run of served results (H41, 2026-12-20). A conflict of a pair it never saw so, for example a start
with both nodes active, is refused at once.

The scenarios below show: an overlap that clears inside the hold (SC63); a conflict that comes and
goes, with the failover and failback cases around it (SC64); a proxy start or restart during a
conflict (SC65); the cases in which the nodes of a conflict go unread (SC66 to SC68); an HA
conflict and a DR conflict together (SC69); and a configuration reload during a conflict (SC70).

#### SC63 -- An overlap that clears inside the hold

**Situation.** DR, promotion before demotion: the operator sets site B active, and demotes site A
to standby 10 s later, so for a moment `orders` reads `Up` at both sites.

| t | `orders` A / B | VPN result | New orders |
| --- | --- | --- | --- |
| before | `Up` / `Standby` | site A | -> a1 |
| 0 | B set active, reads `Up` | | -> a1 |
| 3 | `Up` / `Up` | conflict declared: site A held until 18 | -> a1 (held) |
| 10 | A set to standby | | -> a1 (held); established on a1 dropped by the broker (F-D5) |
| 12 | `Standby` / `Up` | site B; the episode stays open | -> b1 |
| 24 | | the episode closes: no round has seen the conflict since 9, for `hold` (15 s) and five rounds (12 to 24) | -> b1 |

**What clients see.** New orders go to a1 until 12. From 3 they are held on a1 (the hold would run
until 18). The overlap ends at 12, inside the hold, so from 12 new orders go to b1. No new
connection is refused. The established connections on a1 are dropped by the broker (not by the
proxy) at 10, when A is set to standby (F-D5). Before the conflict hold existed, new orders were
refused with `dr-conflict` from 3 until 12.

**Variants.**

- HA: a failover in which both nodes read `Local Active` for a moment (U11). a2 is confirmed while
  a1 still answers active, so a1 is held. a1 answers not active within the hold, and the site
  resolves to a2 at once (R13 rule 2). Nothing is refused.
- What the brokers do with messages published at both sites during the overlap is not measured
  (C5, U23).

Spec: scenarios.md SC63; rules R13 rules 1 and 2, R21 rules 1 and 2, R30; timing TM6, TM12.

#### SC64 -- A conflict that comes and goes: one hold per episode

**Situation.** a2 claims activity at 0 (as in the plain HA conflict, SC12), answers not active at 9
and 12, and claims again from 15. a1 stays active throughout.

| t | a2 | Site A | New connection |
| --- | --- | --- | --- |
| 6 | A : ACTIVE | conflict declared: Held(a1, until 21) | -> a1 (held) |
| 9 | N : ACTIVE* | Resolved(a1); first round without the conflict | -> a1 |
| 12 | N : NOT_ACTIVE | Resolved(a1); second round without it | -> a1 |
| 15 | A : NOT_ACTIVE (one `A` of two) | Resolved(a1) | -> a1 |
| 18 | A : ACTIVE | the conflict returns in the same episode: Held(a1, until 21) | -> a1 (held) |
| 21 | A : ACTIVE | Unresolved(ha-conflict) | reset: ha-conflict |

**What clients see.** New connections go to a1 throughout. They are held on a1 from 6 to 9 and
again from 18. The conflict returns at 18 inside the same episode, so it gets no new hold: the
deadline stays at 21. At 21 new connections are refused (`ha-conflict`).

The episode closes only when no round has seen the conflict for `hold` (15 s) and at least `fall`
rounds. Had a2 stayed not active, the episode would have closed at 21, 15 s after the last
conflict round at 6. A conflict that no round sees for `hold` between two bursts is a new conflict
and gets a new hold when its pair is seen settled then (as here, where a2 answered not active
beside the dial of a1; SC66 and SC67 show returns that get none). The specification records this
as a known residual of the hold rule (5.2 of the specification).

When a conflict returns before the episode closes, the held target is the target of the result
published last before it returned (at 15 that is a1).

After the deadline every conflict round of the episode refuses. A failed request does not end the
conflict: a node whose latest answer is active keeps its claim for 21 s (SC66 to SC68). A node
that answers not active ends the conflict at once, and a later failure does not bring it back.

**What the operator sees.** ERROR at 6, and again at 18 (the return); each names a1 and the
deadline 21. One WARN at 21. INFO when the episode closes.

**Variants.**

- The same in `dr` mode: `Up` at both sites, then not, then again before the episode closes, keeps
  the deadline (R21 rule 1).
- A normal failover in the tail of the episode. a2 answers not active from 9 and leaves `ACTIVE`
  at 12. a1 crashes after its last active answer at 12. a2 takes over at 16.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 9 | A : ACTIVE | N : ACTIVE* | Resolved(a1) | -> a1 |
  | 12 | A : ACTIVE | N : NOT_ACTIVE | Resolved(a1) | -> a1 |
  | 15 | -- (pending) : ACTIVE | N : NOT_ACTIVE | Resolved(a1) (rule 2) | -> a1, dial fails |
  | 18 | -- (timeout) : UNKNOWN | A : NOT_ACTIVE (one `A` of two) | Held(a1, until 33) (R14): no conflict, a1 has no latest `A` | -> a1 (held), dial fails |
  | 21 | -- : UNKNOWN | A : ACTIVE | Resolved(a2) (rule 2); the episode closes | -> a2 |

  The run ended at 9, so a1's kept claim no longer counts: a2 is served when it is confirmed (as in
  the plain failover, SC6). a1's request to the dead host is still running at 15, so a1 keeps its
  latest active answer for that one round. That is no fresh answer, and the timeout at 18 takes
  the latest active answer away (R3, R13 rule 1). A claim that could bring the conflict back would
  have held the dead a1 and then refused until 33, a1's last active answer + 21 s. Clients dial
  the dead a1 at 15 and 18 (the dial fails), and are served by a2 from 21.
- A takeover while a2 is still `ACTIVE` (before its second not-active answer). a1 crashes after its
  last active answer at 9 and a2 takes over at 10. a2 needs no confirmation, and a1's running
  request at 12 gives no fresh answer.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 9 | A : ACTIVE | N : ACTIVE* | Resolved(a1) | -> a1 |
  | 12 | -- (pending) : ACTIVE | A : ACTIVE (fall run reset) | inconclusive: Resolved(a2) (R13 rule 1, H40) | -> a2 |
  | 15 | -- (timeout) : UNKNOWN (no hold: not the target) | A : ACTIVE | Resolved(a2) (rule 2) | -> a2 |
  | 21 | -- : UNKNOWN | A : ACTIVE | Resolved(a2); the episode closes | -> a2 |

  The inconclusive round counts as a round without the conflict, so the episode (last conflict
  round 6) closes at 21, as in the table of the variant before this one (the normal failover in
  the tail). a2, the node that answered active, is served from the round at 12 (H40). Before H40
  the result of the round before stood there and the round dialled the dead a1. Before H38 the
  round at 12 brought the conflict back: the dead a1 was held until 21 and the site refused until
  30 (a1's last active answer + 21 s). With a1 alive behind a cut path the answers are the same,
  and the conflict does not come back either: that is the cost of H38 (7.4).
- A quick failback with no conflict before (X -> Y -> X). a1 releases activity to a2 at 0. a2's
  host dies at 6.5 and a1 takes activity back at 7. At the defaults a1 has left `ACTIVE` by then
  (its second not-active answer at 6), so no round has two `ACTIVE` nodes.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 3 | N : ACTIVE* | A : NOT_ACTIVE (one `A` of two) | Resolved(a1) (rule 3) | -> a1, rejected |
  | 6 | N : NOT_ACTIVE | A : ACTIVE | Resolved(a2) (rule 2) | -> a2 |
  | 9 | A : NOT_ACTIVE (one `A` of two) | -- (pending) : ACTIVE | Resolved(a2) (rule 2) | -> a2, dial fails |
  | 12 | A : ACTIVE | -- (timeout) : UNKNOWN | Resolved(a1) (rule 2) | -> a1 |

  No episode opens and no round is inconclusive. a1 is served from 12, as before the conflict hold
  existed; the round at 9 dials the dead a2. With a `fall` of 3 or more a1 is still `ACTIVE*` at 6
  and its active answer at 9 resets the fall run: the round at 9 is then inconclusive, and a1, the
  node with the fresh active answer, is served at once (H40). Before H38 such a round met the
  standard test: an episode opened and the dead a2 was held, then the site refused until a2's
  claim ended.

Spec: scenarios.md SC64; rules R10, R13 rules 1 to 3, R30 points 1, 2, 5 and 8; timing TM1, TM12.

#### SC65 -- Proxy start or replica restart during a conflict

**Situation.** Replica X runs and holds a1 (the conflict of SC12) until its deadline at 9. Replica
Y restarts at 0. Nothing is persisted, so Y knows nothing of the conflict.

| t | Replica X | Replica Y | New connection via X | via Y |
| --- | --- | --- | --- | --- |
| 0 to 3 | Held(a1, until 9) | warm-up; the round at 0 gives each node one `A` of two | -> a1 (held) | reset: starting |
| 3 (to 5) | Held(a1, until 9) | the round at 3 confirms both nodes: conflict, nothing to hold; warm-up over: Unresolved(ha-conflict) | -> a1 (held) | reset: ha-conflict |
| 9 | Unresolved(ha-conflict) | Unresolved(ha-conflict) | reset: ha-conflict | reset: ha-conflict |

**What clients see.** Via X: held on a1 until 9, then refused (`ha-conflict`). Via Y: refused with
`starting` during warm-up, then at once with `ha-conflict` when the round at 3 confirms both
nodes, since a proxy that starts during a conflict has no originally active target. The two
replicas can differ for up to `hold`. The human on 2026-12-20: "if beginning state both a1&a2 are
active, this should be refused" (H40).

**Variants.**

- The same in `dr` mode: a start while two sites read a VPN `Up` gives `dr-conflict` at once after
  warm-up (SC39).
- Nodes confirmed one round apart (H41, 2026-12-20: "refuse"). The refusal at once of the table
  rests on both nodes being confirmed in the same round. When one node is confirmed a round before
  the other, that round has one `ACTIVE` node with a latest active answer: it is served, and
  warm-up ends on that dial. The conflict declared in the next round finds a node that was served
  last, but the pair was never seen settled (no round saw the other node answer not active beside
  that dial), so there is no held target and the conflict is refused at once. In `ha` mode from a
  start:

  (A) a2's first answer is late: in the round at 0 a2 is `pending`, or its request fails.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 0 | A : UNKNOWN (one `A` of two) | -- (pending) : UNKNOWN | Unresolved(signal-lost); warm-up | reset: starting |
  | 3 | A : ACTIVE | A : UNKNOWN (one `A` of two) | Resolved(a1) (rule 2); warm-up over; not seen settled | -> a1 |
  | 6 | A : ACTIVE | A : ACTIVE | conflict declared, nothing held: Unresolved(ha-conflict) | reset: ha-conflict |

  (B) a1's second answer is late: both nodes answer active at 0, a1 is `pending` in the round at 3
  (its rise count is kept, R10) and answers active at 6.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 0 | A : UNKNOWN (one `A` of two) | A : UNKNOWN (one `A` of two) | Unresolved(signal-lost); warm-up | reset: starting |
  | 3 | -- (pending) : UNKNOWN (one `A` of two) | A : ACTIVE | Resolved(a2) (rule 2); warm-up over; not seen settled | -> a2 |
  | 6 | A : ACTIVE | A : ACTIVE | conflict declared, nothing held: Unresolved(ha-conflict) | reset: ha-conflict |

  (C) a2 is unreachable at first: its requests fail in the rounds at 0 and 3, and it answers active
  at 6 and 9.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 0 | A : UNKNOWN (one `A` of two) | -- (failure) : UNKNOWN | Unresolved(signal-lost); warm-up | reset: starting |
  | 3 | A : ACTIVE | -- (failure) : UNKNOWN | Resolved(a1) (rule 2); warm-up over; not seen settled | -> a1 |
  | 6 | A : ACTIVE | A : UNKNOWN (one `A` of two) | Resolved(a1); not seen settled | -> a1 |
  | 9 | A : ACTIVE | A : ACTIVE | conflict declared, nothing held: Unresolved(ha-conflict) | reset: ha-conflict |

  Counter-case of (C): a2's request at 0 fails as before, and a2 answers not active once, in the
  round at 3, before its active answers at 6 and 9. Now the pair was seen settled, so the hold is
  granted.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 3 | A : ACTIVE | N : NOT_ACTIVE | Resolved(a1); a2's `N` beside the dial of a1: seen settled | -> a1 |
  | 6 | A : ACTIVE | A : NOT_ACTIVE (one `A` of two) | Resolved(a1) | -> a1 |
  | 9 | A : ACTIVE | A : ACTIVE | conflict declared: Held(a1, until 24), cause ha-conflict | -> a1 (held) |
  | 24 | A : ACTIVE | A : ACTIVE | Unresolved(ha-conflict) | reset: ha-conflict, from 24 by the clock (R24) |

  In (A) and (B) the node confirmed first is served from 3 and refused from 6; before H41 it was
  held from 6 and refused from 21. One round of serving remains, and it is the detection time of
  `rise` 2: a single active answer of the second node is not acted on (R10), so until its second
  one the proxy knows of one active node only. In (C) a1 is served from 3 to 9: a2 first answers
  at 6 and is confirmed at 9, again one round after its first active answer. The round at 3 of (B)
  is not an inconclusive round: a1 is not `ACTIVE` yet. In the counter-case: as in SC12, new
  connections are held on a1 from 9 and refused from 24.

  Operator (A to C): one ERROR at the declaration. Its held target reads "none: refused at once,
  the pair was not seen as active and standby", and it names the deadline of the episode. No WARN
  follows (R30 point 8). In the counter-case: as in SC12, the ERROR names a1 and the deadline 24,
  and one WARN at 24.
- The same variant in `dr` mode (`mode: dr`, one node per site): site A is confirmed a round before
  site B, whose first reading of `orders` is `Up`.

  | t | a1 | b1 | orders A / B | New orders |
  | --- | --- | --- | --- | --- |
  | 0 | A, `Up` : UNKNOWN (one `A` of two) | -- (pending) : UNKNOWN | `none` / `none`; warm-up | reset: starting |
  | 3 | A, `Up` : ACTIVE | A, `Up` : UNKNOWN (one `A` of two) | `Up` / `none` -> site A; warm-up over; not seen settled | -> a1 |
  | 6 | A, `Up` : ACTIVE | A, `Up` : ACTIVE | `Up` / `Up`: conflict declared, nothing held: dr-conflict | reset: dr-conflict |

  No round read site B as other than `Up` beside the dial of site A, so the VPN was not seen
  settled (R21 rule 1, R30 point 2). Counter-case: b1 reads `orders` `Standby` in the rounds at 3
  and 6 and `Up` from 9. The round at 6 has the dial of site A beside a current `Standby` at B, so
  the VPN is seen settled, and the conflict declared at 9 holds site A until 24, then
  `dr-conflict` (as the plain DR conflict, SC36).

Spec: scenarios.md SC65; rules R10, R13 rules 1 and 2, R21 rule 1, R26, R30; timing TM7, TM12.

#### SC66 -- Both nodes of a conflict go unread

**Situation.** During the conflict of SC12, SEMP is lost on both nodes after their last active
answer at 12 (the management network is cut, as in SC16; the requests time out).

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 6 | A : ACTIVE | A : ACTIVE | conflict declared: Held(a1, until 21) | -> a1 (held) |
| 12 | A : ACTIVE | A : ACTIVE | Held(a1, until 21) | -> a1 (held) |
| 15 | -- (pending) : ACTIVE | -- (pending) : ACTIVE | both keep a latest `A` and claim until 33: Held(a1, until 21) | -> a1 (held) |
| 18 | -- (timeout) : UNKNOWN | -- (timeout) : UNKNOWN | both claim until 33: Held(a1, until 21) | -> a1 (held) |
| 21 to 30 | -- : UNKNOWN | -- : UNKNOWN | both still claim: Unresolved(ha-conflict); the previous target is cleared | reset: ha-conflict, from 21 by the clock |
| 33 | -- : UNKNOWN | -- : UNKNOWN | no claim left; no previous target: Unresolved(signal-lost) (R13 rule 5) | reset: signal-lost |

**What clients see.** Held on a1 until 21. Refused with `ha-conflict` from 21 to 33 (the last
active answer + 21 s). Then refused with `signal-lost` until SEMP is readable again. The episode
closes at 45 if no round sees the conflict after 30.

**Variants.**

- SEMP back before 33 while both nodes are still active: the run goes on, refused with
  `ha-conflict`.
- SEMP back later: `signal-lost` until a node is confirmed again (TM1).
- Both nodes confirmed in one round: `ha-conflict` at once, either within the episode past its
  deadline or in a new episode with nothing held, since the result before it was a refusal.
- One node confirmed first: the site resolves to it, and the other's confirmation brings the
  conflict back. It is refused at once while the episode is open. Once the episode has closed (45),
  it is a new conflict: a1 confirmed at 48 and a2 at 54 give a new episode at 54. a2 gave no
  not-active answer since a1 was resolved at 48, so the pair was not seen settled in that run of
  dial results and nothing is held: `ha-conflict` at once (H41; before H41 a1 was held until 69).
  Had a2 answered not active once after 48, a1 would be held until 69.
- An outage of both nodes renews no hold while the episode is open (until `hold` after the last
  conflict round). Later, it is the residual of the hold rule, within the limit set by the "seen
  settled" condition.

Spec: scenarios.md SC66; rules R13 rules 1 and 5, R30 points 2, 3 and 5; timing TM12.

#### SC67 -- The claimer goes unread

**Situation.** During the conflict of SC12, a2's SEMP fails after its last active answer at 9 (its
requests time out). a2 may still be active.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 6 | A : ACTIVE | A : ACTIVE | conflict declared: Held(a1, until 21) | -> a1 (held) |
| 12 | A : ACTIVE | -- (pending) : ACTIVE, claims until 30 | Held(a1, until 21) | -> a1 (held) |
| 15 | A : ACTIVE | -- (timeout) : UNKNOWN, claims until 30 | Held(a1, until 21) | -> a1 (held) |
| 18 | A : ACTIVE | -- : UNKNOWN, claims until 30 | Held(a1, until 21) | -> a1 (held) |
| 21 to 27 | A : ACTIVE | -- : UNKNOWN | Unresolved(ha-conflict) | reset: ha-conflict |
| 30 | A : ACTIVE | -- : UNKNOWN, claim ended | Resolved(a1) | -> a1 |

**What clients see.** Held on a1 until 21. Refused with `ha-conflict` from the deadline (21) until
a2's last active answer + 21 s (30). Served on a1 again from 30.

**Variants.**

- The episode stays open meanwhile and closes at 42 (no conflict round after 27). If a2 is
  confirmed again (two active answers, TM1) by 42, the conflict is back in the same episode and is
  refused at once: a failing SEMP renews no hold while the episode is open.
- a2 confirmed after 42 is a new conflict. a2 gave no not-active answer since a1 was resolved again
  at 30, so the pair was not seen settled in that run of dial results and the conflict is refused
  at once (H41; before H41 a1 was held again for `hold`). Only when a2 answered not active at least
  once after 30 is a1 held again for `hold` (the residual of the hold rule).
- Without the kept claim, a2's failure would hand the site to a1 at once while a2 may still be
  active, and its return would bring a fresh hold.

Spec: scenarios.md SC67; rules R10, R13 rules 1 and 2, R30 points 1 and 5; timing TM12.

#### SC68 -- The held node goes unread

**Situation.** During the conflict of SC12, a1's SEMP fails after its last active answer at 9 (its
requests time out). a1 may be alive behind a cut path, or it may have died during the overlap. a2
keeps answering active.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 6 | A : ACTIVE | A : ACTIVE | conflict declared: Held(a1, until 21) | -> a1 (held) |
| 12 | -- (pending) : ACTIVE, claims until 30 | A : ACTIVE | Held(a1, until 21) | -> a1 (held) |
| 15 | -- (timeout) : UNKNOWN, claims until 30 | A : ACTIVE | Held(a1, until 21) | -> a1 (held) |
| 18 | -- : UNKNOWN, claims until 30 | A : ACTIVE | Held(a1, until 21) | -> a1 (held) |
| 21 to 27 | -- : UNKNOWN | A : ACTIVE | Unresolved(ha-conflict) | reset: ha-conflict |
| 30 | -- : UNKNOWN, claim ended | A : ACTIVE | Resolved(a2) | -> a2 |

**What clients see.** Held on a1 until 21. Refused with `ha-conflict` until a1's last active
answer + 21 s (30). Then served on a2. a1's own hold for a silent node runs from its verdict at 15
to 30, but it bounds nothing: the conflict deadline governs.

If a1 died during the overlap, new connections fail on it until 21 and are refused until 30. That
is the cost of the kept claim (7.5). Before the conflict hold existed, a2 was served from the round
after a1's last active answer (12). A failover is no conflict, also in the tail of an episode: a
failed node gives no fresh answer after its last active answer (H38; SC6, SC64).

**Variants.**

- The cut one round earlier, in the round that would declare the conflict (the cost of H38, 7.4):
  a1's SEMP fails after its active answer at 3, so its request is still running in the round at 6,
  in which a2 is confirmed.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 6 | -- (pending) : ACTIVE | A : ACTIVE | inconclusive: Resolved(a2) (R13 rule 1, H40) | -> a2 |
  | 9 | -- (timeout) : UNKNOWN (no hold: not the target) | A : ACTIVE | Resolved(a2) (rule 2); no conflict | -> a2 |
  | 12 | -- : UNKNOWN | A : ACTIVE | Resolved(a2) | -> a2 |

  a2 is served from 6 (H40) while a1 may still be active behind the cut: no conflict ERROR, no
  hold, no refusal. Before H38 the conflict was declared at 6, a1 held until 21 and the site
  refused until 24 (a1's last active answer + 21 s). If a1's SEMP is back in time for the round at
  9 (active, still `ACTIVE`), both nodes give fresh answers: the conflict is declared at 9 and the
  held target is the node served last, Held(a2, until 24). If a1 is back later, it is `UNKNOWN` and
  needs two active answers: back at 12, the conflict is declared at 15, Held(a2, until 30). From
  the deadline it is refused while both claim.

Spec: scenarios.md SC68; rules R13 rules 1 and 2, R14, R30 points 4 and 5; timing TM12; 5.2 of the
specification.

#### SC69 -- An HA conflict and a DR conflict at once

**Situation.** `mode: dr`; site A has a1 and a2, site B has b1. `orders` is served at A by a1. a2
claims activity at 0 (as in SC12). The operator promotes `orders` at B at 10. a1 and a2 both read
`orders` `Up`.

| t | Site A | `orders` A / B | VPN result | New orders |
| --- | --- | --- | --- | --- |
| before | Resolved(a1) | `Up` / `Standby` | site A | -> a1 |
| 6 | conflict declared: Held(a1, until 21) | `Up` / `Standby` | site A | -> a1 (held) |
| 12 | Held(a1, until 21) | `Up` / `Up` | conflict declared: site A held until 27, B the standby site | -> a1 (held) until 21 |
| 21 | Unresolved(ha-conflict); a1 and a2 read `Up`, so A counts `Up` | `Up` / `Up` | site A held until 27 | reset: ha-conflict (R23 row 5) |
| 27 | Unresolved(ha-conflict) | `Up` / `Up` | dr-conflict | reset: dr-conflict |

**What clients see.** New `orders` connections are held on a1 from 6 until 21. At 21 they are
refused with `ha-conflict`. At 27 the reason changes to `dr-conflict`. The route's deadline at 12
is the earlier of the two holds: 21, with the cause `ha-conflict`.

Without counting site A as `Up` through the nodes of its conflict, A's value would be `none` from
21 and B would be served while A's nodes still serve `orders`: the DR conflict would be lost.

**Variants.**

- `standby/active` routes dial b1 until 21 with the cause `ha-conflict` from 6 to 12 (the hold of
  the active site). From 12 they follow the held picture: b1 until 27, then `dr-conflict`.
- `active/standby` routes need A's standby node, and there is none during the HA conflict. They
  reset with `standby-unavailable` until 21, with `ha-conflict` until 27, then with `dr-conflict`
  (R23 rows 2, 5 and 6).
- A node of A that answers not active ends the HA conflict, and a site that stops reading `Up` ends
  the DR conflict. Each is served at once on that answer.

Spec: scenarios.md SC69; rules R21 rule 1, R23 rows 2, 5, 6 and 8, R24, R30 points 3 and 9; timing
TM12.

#### SC70 -- Reload during a conflict

**Situation.** The operator reloads the configuration while the conflict of SC12 runs: episode
opened at 6, deadline 21. In `dr` mode, the VPN cases assume a VPN pinned at A that reads `Up` at
both sites. Each row is one reload and its effect on new connections.

| Change | Committed at | New connection |
| --- | --- | --- |
| `hold` 15s -> 10s | 10 | deadline 16, the earlier of 21 and 6 + 10: -> a1 (held) until 16, then reset: ha-conflict |
| `hold` 15s -> 5s | 13 | deadline 11, the earlier of 21 and 6 + 5, already past: the re-evaluation publishes Unresolved(ha-conflict) at the commit, not a kept Held(a1, until 11): reset: ha-conflict; the WARN comes with the round at 15 (R30 point 8) |
| `hold` 15s -> 60s | 10 | deadline stays 21: never lengthened |
| `hold` 15s -> 60s | 25 | the deadline 21 has passed and stays passed: reset: ha-conflict |
| a change that touches no node and no pin (a listener's caps, the log level) | 10 | the site keeps the result of the round at 9: -> a1 (held) until 21, then reset: ha-conflict; no cut, no flap |
| during SC67 (a2 unread since its `A` at 9, claim end 30): `hold` 15s -> 60s, then 60s -> 30s | 10, then 20 | a2's claim end stays 30 (9 + 6 + 60 = 75 and 9 + 6 + 30 = 45 are later, and a claim end is never raised); the deadline stays 21; refused from 21, Resolved(a1) at 30 |
| during SC34 with P = 10 (a1 dead after its last current round at 0, its kept `Up` ending at 21; the DR conflict opened at 12, deadline 27): `hold` 15s -> 60s | 15 | a1's reading end stays 21 (0 + 6 + 60 = 66 is later, and the end of a kept reading is never raised); the deadline stays 27; site A's hold of R14 becomes 6 + 60 = 66 (R27), but the route's deadline is the earliest (R24): -> a1 (held), dial fails, until 21, then b1 once the round at 21 is published, as without the reload. Raised to 66, a1's kept `Up` would have kept the conflict and refused the VPN with `dr-conflict` from 27 until 66 |
| a1's host or probe host changed | 10 | a1 is no longer the held target and keeps its claim until its first answer (at most until its claim end, its last `A` + 21 s): reset `ha-conflict` at the commit, not `signal-lost`; then a1's first answer `A` keeps it refused, `N` gives Resolved(a2) |
| a2's host or probe host changed | 10 | the site's inputs changed and both nodes still claim (a2 keeps its claim until its first answer): reset `ha-conflict` at the commit, and the episode keeps no held target; a2's first answer `A` keeps it refused, `N` gives Resolved(a1) |
| a replicated VPN in a DR conflict (episode opened at 6, deadline 21, site A held): the probe host of site B's standby node b2 changed | 10 | site B is computed again and stays Resolved(b1); the VPN rests on each site's resolved node (a1, b1), not on b2, so its inputs are unchanged and it keeps its conflict-held picture: -> a1 (held) until 21, then reset: dr-conflict; the hold is not cut |
| `pinned_site` of the VPN removed | 10 | no episode was open: the commit's re-evaluation gives `dr-conflict` at once; the next round opens the episode with nothing held: `dr-conflict` until one site stops reading `Up` |
| a replicated VPN in a DR conflict (episode opened at 6, deadline 21, site A held): `pinned_site: site-b` set, then removed | 10, then 13 | at 10 the VPN no longer conflicts: -> b1 (pinned), also in the round at 12; at 13 the re-evaluation meets the conflict: reset `dr-conflict` at once, and the episode (open: its last conflict round was 9) keeps no held target; the round at 15 brings the conflict back with nothing held, since the result published last before it was that refusal: `dr-conflict` until one site stops reading `Up`. Without this rule the round at 15 would hold b1 until 21 |

**What clients see.** The general behaviour of a reload during a conflict:

- A reload is not a round. It never starts, continues or breaks a run of conflict rounds, and
  never opens or closes an episode.
- A reload never lengthens an episode's deadline, a claim end or the end of a kept reading. It
  never holds through the operator's own change.
- A reload that changes nothing a site or VPN rests on leaves its hold as it is.
- A site or VPN whose inputs the reload changed is computed again. If that meets a conflict, new
  connections are refused at once, and the episode keeps no held target.
- A conflict that a reload causes but a round detects later (SC27, a probe address pointed at the
  active node) is judged like any other: the changed node makes a pair that was not seen settled,
  so it is refused at once (H41).

Spec: scenarios.md SC70; rules R22, R27, R29, R30 points 2, 5 and 6; timing TM12.

### 5.9 Positive confirmation

When a node is confirmed active and the answer of the node served so far is still running, the
proxy does not wait. Two nodes of a site that are both confirmed active, each with a latest active
answer, but only one of which gave a fresh active answer in this round (the other request is still
running), form an inconclusive round. The node with the fresh active answer is served at once. This
is positive confirmation (H39, H40). The
reason, in the human's words of 2026-12-20 on SC71: "when a2 already answers active state (at 6),
it should dial to a2 already since there is positive confirmation from another node".

It works together with the settings of H39: the SEMP timeout is 3 s and a node is dropped to
`UNKNOWN` after 2 misses (`fall` 2). The subsection has one scenario, with variants for the
operator's `active/standby` routes and for `dr` mode.

#### SC71 -- Target silent while the other node is confirmed, then reads not active

**Situation.** `ha`, steady on a1. a2 answers active in the rounds at 3 and 6. a1's request of the
round at 6 gets no answer and times out, and a1 stays silent. a2 answers not active from the round
at 9. This is the human's case (H40).

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 3 | A : ACTIVE | A : NOT_ACTIVE (one `A` of two) | Resolved(a1) | -> a1 |
| 6 | -- (pending) : ACTIVE (miss 1 of 2) | A : ACTIVE (confirmed; fresh `A`) | inconclusive: Resolved(a2) (R13 rule 1, H40) | -> a2 |
| 9 | -- (timeout) : UNKNOWN (miss 2; no hold: not the target) | N : ACTIVE* (one `N` of two) | Resolved(a2) (rule 3: the suspect is the previous target) | -> a2, rejected |
| 12 | -- : UNKNOWN | N : NOT_ACTIVE | Unresolved(signal-lost) (rule 5) | reset: signal-lost |
| later | -- : UNKNOWN | N : NOT_ACTIVE | Unresolved(signal-lost) | reset: signal-lost |

**What clients see.**

- At 6, a2 is confirmed by its second active answer while a1's answer is still running. The round
  is inconclusive, and the node with the fresh active answer is served at once: new connections go
  to a2. Before H40 the result of the round at 3 stood for this round and a1 was still dialled.
- At 9, a1's timeout is its second miss: `UNKNOWN`. a1 is not the target when it leaves `ACTIVE`
  (the site's last result is `Resolved(a2)`), so no hold starts for it. a2 answers not active for
  the first time: it is a suspect, the only `ACTIVE` node and the previous target, so it is still
  dialled for this round (the fall tolerance) and rejects the client as a standby (F-H10).
- At 12, a2 has answered not active twice: `NOT_ACTIVE`. It answered not active, so it is never
  held. a1 is `UNKNOWN` without a hold. New connections are refused with `signal-lost`. The human:
  "i would like to change 12 onwards to refuse since both sites are not active already". No rule
  beyond the two site rules is needed for this round.
- "only if a2 remains answered but not active, then we try again on a1": a1 is served again only
  when it is confirmed `ACTIVE` again by two active answers (R10), 3 to 6 s after its SEMP answers
  again (TM1). Until then the site stays refused. The same holds for a2.
- Three steps above are the agent's readings of the decision, which the human can overrule (H40):
  at 9 the suspect a2 is dialled because a lone suspect is dialled only when it is the previous
  target; at 9 a1 starts no hold because the hold belongs to the target only; and "we try again
  on a1" is read as "a1 is served again only when it is confirmed active again".

**What the operator sees.** INFO target change to a2 at 6. WARN probe failures for a1. INFO
verdicts (a1 `UNKNOWN` at 9, a2 `NOT_ACTIVE` at 12). The refusals from 12 carry `signal-lost`. No
conflict ERROR.

**Variants.**

- a2 keeps answering active: it is served from 6 with no conflict, no hold and no refusal (SC68,
  the cut one round earlier).
- a1's running answer arrives as active and counts at 9: both nodes give fresh answers, and the
  conflict is declared at 9 with a2, the node served last, held until 24 (SC12, one node slow).
  This is the accepted consequence of serving a2 at 6: the held target is the node served last.
- a1's request of the round at 6 fails at once instead of running: a1 is a suspect, a2 is the only
  `ACTIVE` node with a latest active answer, and the site resolves to a2 (R13 rule 2). The routes
  are the same.
- Both nodes active from the start: refused at once after warm-up (SC65; the human: "if beginning
  state both a1&a2 are active, this should be refused"). SC65 also has the variant of nodes
  confirmed one round apart, refused at once when the second is confirmed (H41).
- `active/standby` routes: there is no standby node at 6 (a1 is still `ACTIVE`) and at 9 (a1 is
  `UNKNOWN`), so they reset with `standby-unavailable` (R15). From 12 they reset with
  `signal-lost` (R23 row 5).
- In `dr` mode (the shape of 5.3; steady: `orders` is `Up` at a1 and `Standby` at b1, and a2, the
  HA-standby node, reads it `Down`) the round at 6 is decided the same way. The value of a VPN at
  the site moves with the result: it is the reading of the resolved node in its own reply (R19), so
  from the inconclusive round it is the newcomer's, and the kept readings of the old target end
  for good (R29). Two cases show what that can cost (7.4).

  (a) The newcomer's VPN does not read `Up` yet: a2 answers active with `orders` `Down` in the
  rounds at 3 and 6 and with `orders` `Up` from 9; a1 is `pending` at 6 and times out at 9.

  | t | a1 | a2 | Site A | `orders` value at A | New orders |
  | --- | --- | --- | --- | --- | --- |
  | 3 | A, Up : ACTIVE | A, Down : NOT_ACTIVE (one `A` of two) | Resolved(a1) | Up (a1) | -> a1 |
  | 6 | -- (pending) : ACTIVE | A, Down : ACTIVE (confirmed) | inconclusive: Resolved(a2) (H40) | not-up (a2's own reading) | reset: vpn-not-up |
  | 9 | -- (timeout) : UNKNOWN | A, Up : ACTIVE | Resolved(a2) (rule 2) | Up (a2) | -> a2 |

  The refusal lasts until a2's VPN list reads `Up` (R21 rule 4), here one round. When a2 has no
  reading at all (its VPN list never answered), the value is `none` and the reset carries
  `signal-lost` (R21 rule 3). Before H40 the result of the round at 3 stood at 6 with a1's `Up`
  kept, and new `orders` connections still went to a1 in that round.

  (b) The old target is back before its VPN list answers: a2 answers active with `orders` `Up` at
  3 and 6, and both requests of a1 (the node status and the VPN list) are `pending` at 6; at 9
  a2's request fails at once while a1 answers active again and its VPN list request times out; that
  list answers at 12.

  | t | a1 | a2 | Site A | `orders` value at A | New orders |
  | --- | --- | --- | --- | --- | --- |
  | 3 | A, Up : ACTIVE | A, Up : NOT_ACTIVE (one `A` of two) | Resolved(a1) | Up (a1) | -> a1 |
  | 6 | -- (pending) : ACTIVE | A, Up : ACTIVE (confirmed) | inconclusive: Resolved(a2) (H40) | Up (a2); a1's kept readings end (R29) | -> a2 |
  | 9 | A, list timeout : ACTIVE | -- (connect) : ACTIVE* | Resolved(a1) (rule 2) | none (a1's kept `Up` ended at 6) | reset: signal-lost |
  | 12 | A, Up : ACTIVE | -- : UNKNOWN (no hold: not the target) | Resolved(a1) | Up (a1) | -> a1 |

  The refusal lasts until a1's VPN list answers again (R21 rule 3), here one round. Before H40 a1
  stayed the resolved node at 6 and its `Up` of the round at 3 was kept until 24, so the round at 9
  still dialled a1. When a1's VPN list answers in the round at 6 (only its node status is
  `pending`), that reading is current there, is not ended, and is kept from 9: nothing is refused.

Spec: scenarios.md SC71; rules R3, R8, R10, R13 rules 1, 3 and 5, R14; timing TM1, TM2. The `dr`
cases: R13 rules 1 and 2, R19, R21 rules 3 and 4, R29.

## 6. How long things take

The figures TM1 to TM12 of the specification (TM4 was removed, so there are eleven). Times are tick
times and the ranges come from where the event falls between two rounds: an event just before a
round shortens each figure by up to 3 s. They assume fast SEMP (answers well under 2 s, as measured
on idle lab brokers) unless the row says otherwise. K is the real HA takeover time after a crash:
documented at about 30 s, "much shorter in practice" (the human), not measured.

| Question | At the defaults | Formula | Shown by |
| --- | --- | --- | --- |
| How long until a node that turns active is confirmed (TM1)? | 3 to 6 s after it turns active with fast SEMP; 6 to 9 s when answers take 2 to 3 s. The 6 to 9 s assume a reply shows the broker's state when the request started; if it shows the state at reply time, about 3 to 7 s | 2 answers "active", in rounds at 3 and 6; with answers of 2 to 3 s each answer counts one round late (R3, R10) | SC4, SC21 |
| How long until a node that stops answering "active" leaves `ACTIVE` (TM2)? | always at the tick of its last "active" answer + 6 s; from the event 3 to 6 s with fast SEMP; with answers of 2 to 3 s about 3 to 7 s for a node that dies and 6 to 9 s for one that answers "not active" | 2 samples "not active" or "no answer" after the last "active" answer, `pending` included | SC6, SC4 |
| How long until new connections stop being held on a silent target (TM3)? | always at the tick of the target's last "active" answer + 21 s; from the event 18 to 21 s with fast SEMP, about 18 to 22 s with answers of 2 to 3 s | the tick of the verdict (TM2) plus 15 s | SC6, SC15 |
| How long until a change of VPN status is seen (TM5)? | 0 to 3 s; 3 to 6 s while SEMP takes 2 to 3 s | the next round; with slow SEMP the request running at the change may report the old status, and the next one counts one round late | SC32 |
| How long until a conflict is declared (TM6)? | `ha-conflict` 3 to 6 s after the second node claims activity (from its first "active" answer for a node still `ACTIVE`); when one node's answer in that round is still running, the round is inconclusive: the node that answered is served at once and the next round decides, one round (3 s) later when the running answer is "active", with the node served last as the held target; when it ends in a failure no conflict is declared and the node that answered stays the target. `dr-conflict` 0 to 3 s after the second site's resolved node reads the VPN `Up`; for a returning node from its confirmation, at the earliest 3 to 6 s after it can first answer | TM1 for the second node, plus one round when the other node's answer is `pending` and ends in `A`; one round for a VPN reading | SC12, SC35, SC71 |
| How long after a start do new connections reach a node (TM7)? | the first route resolves after the round at 3 s (3 to 5 s); warm-up ends with the same round; `starting` lasts 3 to 5 s. With answers of 2 to 3 s the first route resolves after the round at 6 s (about 8 s), and routes are refused with `signal-lost` from the end of warm-up (about 5 s) until then | rounds at 0 and 3 give two "active" answers; two warm-up rounds at 0 and 3; each round closes at most 2 s after its tick | SC2, SC21 |
| How late is a round's result published (TM8)? | up to 2 s after the tick | a round with a silent node closes at tick + 2 s; the hold and kept-reading deadlines are absolute and enforced by the clock | SC6 |
| When does the watchdog act, and how long is a published state valid (TM9)? | 9 s and 12 s | (`fall` + 1) x `interval` and (`fall` + 2) x `interval` (R28) | not shown by a scenario |
| How long do new connections fail in a crash (TM10)? | from the crash until the new node is confirmed, K + 3 to K + 6 s, for any K: dial failures until the new node is confirmed or the hold ends (18 to 21 s), whichever is first; immediate resets (`signal-lost`) from the end of the hold if the new node is not confirmed by then. With K = 30 s, from the crash until 33 to 36 s | TM3 for the change of mode; TM1 counted from the takeover | SC6, SC45 |
| How long until a kept VPN reading ends (TM11)? | 21 s after the tick of the last round with a good reply; 18 to 21 s after the list stops answering; 15 to 18 s when the list had no answer in its last round before that (`pending`, its first slow round) | last good round 0 to 3 s before the event (3 to 6 s when the round before the event had no answer), plus `fall` x `interval` + `hold` | SC61 |
| How long until a conflict is refused (TM12)? | `ha-conflict`: `hold` after the declaration, 18 to 21 s after the second node claims activity with fast SEMP. `dr-conflict`: 15 to 18 s after the second site's resolved node reads `Up`, or for a returning node `hold` after the declaration (at the earliest 18 to 21 s after it can first answer). At once, with nothing held, when nothing was served before or the pair was not seen as active and standby: at a staggered start one round (3 s) after the first node or site is served, and for a returning node whose VPN reads `Up` from its confirmation when the VPN was not seen settled. With `hold: 0s`, at the declaration. An unread node of the conflict keeps it refused until its last "active" answer + 21 s | the tick of the declaring round plus `hold`, in force from the deadline itself; one hold per episode, which closes `hold` after its last conflict round | SC12, SC35, SC65, SC66 to SC68 |

## 7. What these rules cost

Every known cost or awkward case of the present rules, with what clients see and why it was
accepted. In all of them established connections are untouched by the proxy (R25).

### 7.1 The 15 s hold

**Case.** A target that is alive but unread stays in service for 15 s more than the 6 s it takes to
drop a node. This happens when SEMP is lost on the active node, when the probe path is cut while the
data path works, and, through the kept VPN readings (also 21 s), when only the VPN list fails (SC15,
SC28, SC41, SC48, SC61). **Clients.** They are served as before for up to 21 s after the last
"active" answer. **Accepted because** the human kept 15 s knowing that the documented HA takeover
takes about 30 s: "30s is the official documentation, it's much shorter in practice. keep 15s" (H31).

**A crash failover is not a cost of the 15 s.** New connections fail from the crash until the new
node is confirmed, K + 3 to K + 6 s, for any K and any hold. During the hold each dial goes to the
dead node, stalls 5 s and ends with `dial-failed`; after it the proxy resets at once with
`signal-lost`. The hold changes only how a connection fails (TM10; SC6, SC45). K is not measured
(C10, U26).

### 7.2 SEMP is the only role signal

**Case.** Every role decision rests on SEMP v1. A rotated password, an expired certificate, a blocked
SEMP port, a cut management path or a failing VPN list on healthy brokers makes the proxy lose the
node's role (with a failing VPN list alone: its VPN readings, while the node stays confirmed).
**Clients.** New connections are refused with `signal-lost` from 18 to 21 s after the
fault (VPN routes from 15 to 18 s when the VPN list had no answer in the round of the last "active"
answer) until SEMP is readable and the node is confirmed again, 3 to 6 s later. When only one `dr`
site is unreadable, only the VPNs that are active at that site are affected (SC42).
**Accepted because** of H31; the failure class and the `semp-outage` ERROR name the cause (SC15, SC16, SC22 to SC24, SC41, SC43, SC48, SC49, SC55, SC61).
After rejected credentials (`401`, `403`) the proxy also backs off, up to 60 s between attempts. So
once the account is fixed on the broker, recovery takes at most 60 s plus the 3 to 6 s of
confirmation; a changed credential file or a reload ends the backoff at once (R6; agent default,
O5 item 4; SC23).

### 7.3 H39: SEMP must answer within 3 s, and a miss is two rounds

**Case.** The defaults `semp.timeout` 3 s and `fall` 2. An answer slower than 3 s is a failure.
Answers of 2 to 3 s count one round late, so a node that turns active is confirmed after 6 to 9 s
instead of 3 to 6 s. A request that times out and is followed by a slow answer takes a confirmed
node out of `ACTIVE` for two rounds; a target is held meanwhile, so nothing is refused. **Clients.**
No change for a confirmed node while its answers stay under 3 s; a later switch to a new node.
**Accepted because** these are the human's defaults (H39: "each semp call should timeout at 3s. also
make action to act after miss 2 instead.") (SC21, SC22).

**The refusal round in a controlled failover.** With `fall` 2 a target that answers "not active" is
dialled for one more round only (it was two). In `ha` mode the old node is dialled and rejects
clients for one round (until 3 to 6 s after the release); then new connections are refused with
`none-active` until the new node is confirmed, 3 to 6 s after it takes over. In `dr` mode that round
shows `vpn-not-up`, then `none-active`. **Accepted because** it follows from the human's defaults,
which the agent recorded as a consequence of H39 (SC4, SC44, SC62; 5.1 of the specification).

### 7.4 H38 and H40: two active nodes, and SEMP that is unreliable

**Case.** H38: only fresh answers start an HA conflict (both nodes answered "active" in the round). A
real conflict in which one node's SEMP starts failing in the round the conflict would be declared is
not declared while that SEMP keeps failing. **Clients.** The node that still answers is served from
that round, with no conflict ERROR and no refusal. Before H38 the node served before was held and
then refused until 21 s after the failing node's last "active" answer. When the failing node's SEMP
comes back, the conflict is declared then, and the held side is the node served last (SC68).
**Accepted because** of H38 ("yes", to "only a fresh answer can start a conflict"); each failure is
logged and counted. That a running answer which ends in a failure declares nothing is the agent's
detail of H38, which the human can overrule (O5 item 38; 9.1).

**The mirror.** The node whose answer was running answers "active" in the next round, while the SEMP
of the other node, the newcomer that was just switched to, starts failing in that round. When that
request fails at once, nothing is declared and the target goes back to the node that answers: the
newcomer was served for one round. When it hangs, the conflict is declared (the out-of-step test,
O5 item 38) and the node held is the newcomer, although its SEMP now fails. **Clients.** In the
second case new connections reach the newcomer until the deadline, are then refused until 21 s
after its last "active" answer, and then go to the node that answers. **Accepted** as part of the
cost of H38 (5.2 of the specification; O5 item 38).

**Case.** H40: in a round in which one node answers "active" while the answer of the node served
before is still running, the proxy switches to the node that answered. If the other answer then
arrives as "active", the conflict is declared one round later and the held target is the newcomer, not
the originally active node. **Clients.** For up to 15 s new connections reach the node that claimed
second. **Accepted because** the brokers decide among themselves who serves (the human: "the broker
nodes are managing state internally already") and two active nodes at once is not something the
proxy is designed to arbitrate ("this app is not meant to address that scenario") (H40; SC12,
SC71). What it buys: a takeover is served one round earlier.

**The flip.** A known case is never declared: the served node answers fast but every other request
fails at once, while the other node, taking activity, answers out of phase because every other
request of it times out. The target then changes every round between the two nodes. **Clients.**
New connections alternate between the nodes. **Accepted** as part of the cost of H38: each SEMP
failure of the node not served is logged and counted, and the conflict is declared in the first round
in which both nodes answer "active" (H38, H40; O5 item 38).

**The `dr` cases of H40.** The switch moves the VPN's value to the newcomer's own reading and ends the
old target's kept readings. (a) When the newcomer's VPN list does not read `Up` yet, new connections
for that VPN are refused with `vpn-not-up` (`signal-lost` when it has no reading) from the round that
confirms it until its list reads `Up`; before H40 the old target was still dialled in that round
(SC71 case a). (b) When the old target is the only node that answers again before its own VPN list
has answered, new connections for that VPN are refused with `signal-lost` until that list answers;
before H40 its `Up` was kept for 21 s.

### 7.5 H34: what the conflict hold costs

- **The original side is not always the right side.** In the usual DR cause, a promotion while the
  old site still reads `Up`, the side held is the side being left. For up to 15 s a client that
  connects there may have to move again when the old site is demoted. Accepted: "the new issues are
  ok" (H34; SC36).
- **Both sides are active meanwhile.** What the brokers do with clients and with messages published at
  both sites during the overlap is not measured (C5, U23).
- **15 s gives an operator no time to act.** A lasting conflict still ends in refusal, with the ERROR
  at the declaration as the warning (H34 issue 2).
- **The proxy needs memory.** A proxy that starts, or a replica that restarts, during a conflict
  refuses at once, so replicas can differ for up to 15 s (SC54, SC65).
- **After a site loss the original is the dead site.** A promotion within about 21 s of the loss is a
  conflict in which the lost site is held: new connections fail on it, and are refused with
  `dr-conflict` only when the conflict deadline comes before the end of the lost site's kept `Up`,
  until that reading ends (18 to 21 s after the loss); then they go to the promoted site. The same
  moment as before H34, with failures instead of resets before it (SC34, SC47, SC51, SC53).
- **An unread node keeps the conflict for 21 s after its last "active" answer.** If the original node
  dies during an overlap, new connections fail on it until the deadline and are refused until 21 s
  after its last "active" answer; then they go to the survivor (SC68). A failover is not affected,
  also onto a node that is still `ACTIVE`: a failed node gives no fresh answer after its last "active"
  answer, so it never starts a conflict (SC6, SC64).
- **No hysteresis.** After the deadline the result follows the answers: a conflict that ends on an
  answer is served at once, and answers that alternate give alternating dial and refusal (SC12).
- **A silent held side stops early.** For a VPN, when the held site is itself silent, new connections
  stop before the 15 s is over (SC34).
- **A conflict that recurs is held each time.** One hold per episode holds only while the episode
  is open. A conflict that no round sees for 15 s between two bursts is a new conflict and gets a
  new hold of 15 s, when its pair was seen as active and standby in between (R30 point 1; O5 item
  31; SC64).

### 7.6 H41: who is refused at once

**Case.** The hold is given only for a pair that the proxy has seen as one active and one standby in
the present run of dial results. What it buys: a start with both nodes active is refused also when
the nodes are confirmed one round apart; the first is then served for one round (3 s), and the
conflict is refused when the second is confirmed, not 15 s later (SC65). **Clients.** What it costs
is always a refusal that comes earlier, never a dial that lasts longer. Refused at once, with no hold:

- a node that was unreachable for the whole run, never a fresh "not active", and then answers active:
  at a start (SC65 variant C), after a refusal that an outage or a conflict left behind (SC66,
  SC67), and for a node whose identity a reload changed (SC27). A standby that answered "not active"
  even once in the run gives the hold as before, so where the standby answers in every round, nothing
  changes (SC12);
- in `dr` mode, a site that returns still active after a loss longer than the hold, when the VPN
  was refused in between, and reads the VPN `Up` in the round that confirms its node. The promoted
  site, which is the right one, loses new connections 15 s earlier than before H41, until the
  operator sets one site to standby (SC35). Whether a booting broker reads the VPN `Up` before its
  node is confirmed is not measured (U10);
- a VPN that is not replicated and has no `pinned_site`, served while the other site was unread, as
  soon as that site answers (SC39);
- a replica with a different history than the others: one that saw the pair settled holds, one that
  started later refuses (SC54, SC65).

**Accepted because** the human decided the staggered start ("refuse") and accepted the other cases,
which follow from the agent's formalisation, on 2026-12-23 (H41). The ERROR at the declaration
says that the pair was not seen as active and standby; the mark itself is not shown in `/status`.

### 7.7 Several replicas

**Case.** Replicas decide alone, with rounds that are not aligned. **Clients.** During a failover one
replica can switch up to one interval (3 s) before another; a client that reaches the late replica is
rejected, reset or sees a failed dial, and retries. A conflict is declared by each replica in its own
round, so refusals start up to one interval apart; a replica that started during the conflict
refuses while the others hold, for up to 15 s. **Accepted because** replicas are stateless and all
active (H25), no connection is split, and the figure is derived, not measured (SC54, SC55, SC65).

**Case.** One replica's SEMP path is broken while the others read the brokers. **Clients.** That
replica refuses every route from 18 to 21 s on its own while the others serve. The front (VIP,
Service) keeps it in rotation, because the proxy's own readiness (`/readyz`) does not follow broker
or signal state, so a share of new connections is refused until its path is fixed. If its path
returns during a conflict after its own hold has ended, it has nothing to hold and refuses with the
conflict reason at once while the others hold. This is the cost of 7.2 for one replica; its
`semp-outage` ERROR names it (SC55).

### 7.8 Other costs the specification lists

- **A VPN list that fails alone** while `show redundancy` still answers refuses the VPN routes after
  18 to 21 s (15 to 18 s when the list had no answer in its last round before), although the brokers
  serve (SC61; accepted, H31).
- **Promotion during an outage** is the case of 7.5 (SC34, SC47, SC51, SC53).
- **Dial to a dead node** stalls a client for `dial_timeout` (5 s) before `dial-failed`, for as long
  as the hold keeps the dead node as the target (SC6).
- **A hung node** (SC7) fails new connections only as far as its TCP behaviour lets a dial fail,
  which is not known.

What the rules do not cost (5.2 of the specification): an overlap that ends inside the 15 s refuses
nothing (SC63); the hold is not renewed within an episode (SC64); definite "nothing serves" readings
(no node active, a VPN not `Up`, both sites `Standby`) are refused at once.

## 8. Decisions behind this behaviour

Only the decisions of the human that shape what clients or brokers see at run time. Dates are given
where the README gives them. The row text paraphrases the README.

| Decision | Date | The decision | Where it shows |
| --- | --- | --- | --- |
| H2 | | One group per container (one of the four shapes of H16) | whole document |
| H3 | | The DR decision is per Message VPN | R21; SC31, SC33 |
| H4 | | Default target: the active site, the active node; other roles are chosen with `target` on a listener or a route | R23; SC52, SC56, SC57 |
| H5 | | VPNs are identified by port (plain or TLS) and by subdomain via SNI (TLS only) | R23 (routes) |
| H6 | | On a failover established connections are left alone; only new connections follow the new target | R25; SC4, SC6, SC32 |
| H7 | | An undetermined target is held for a short grace, then new connections are refused; two actives were "fail closed at once", changed by H34 | R14, R30; SC6, SC12 |
| H11 | | Hot reload on SIGHUP | R27; SC3, SC70 |
| H15, H37 | 2026-12-17, 2026-12-19 | Client address: in standard mode, the default, the broker sees the proxy address; transparent mode, in which the broker sees the client address, is an opt-in per listener, with a per-listener source allow-list; its topology is active-passive by default and multi-active by configuration | not part of the signal logic; `design.md` |
| H16, H24 | 2026-12-17 | Four shapes (HA only, DR only, HA with DR, HA with DR on one site only); a single broker is refused at load, "min 2 brokers"; a one-node site exists only in `dr` mode | 4.1 to 4.4 of the specification; R12 |
| H21 | 2026-12-17 | Dead-peer timing: "10s, configurable" (`keepalive.user_timeout`) | R25; SC6 |
| H22 | 2026-12-17 | Two active sites: "Refuse new connection (existing connection intact)"; changed in part by H34: refusal starts after the hold | R21 rule 1, R30; SC35, SC36 |
| H23 | 2026-12-17 | Refusal mode: "Accept, then reset"; the listening socket stays open | R25, R23; every refusal |
| H25 | 2026-12-17 | Replicas read one config, are stateless and all active, each polling and deciding alone | SC54, SC55, SC65 |
| H30 | 2026-12-17 | SEMP v1 on every node, credentials mandatory; the role per VPN from `show message-vpn *` (`Up` / `Standby`); the lab reading is "golden" | R1, R8, R20 |
| H31 | 2026-12-17 | A VPN is served only where its `local-status` reads `Up`; "it doesn't matter what Down actually means, the proxy should not serve traffic to it no matter"; one grace of 15 s ("30s is the official documentation, it's much shorter in practice. keep 15s"); readiness is never a role signal ("secondary check or not at all"); dropping it altogether, with the health-check port, is the agent's choice within that (O5 item 20) | R14, R20, R21; SC15, SC37 |
| H32 | 2026-12-17 | `direct-active` and `guaranteed-active` are not used | section 3.1 |
| H34 | 2026-12-18 | The conflict hold, for the HA pair and for two DR sites ("apply to both"): "it will continue to serve existing traffic and new traffic to the originally active node, only after the hold off period, it will stop serving new traffic." | R30; SC12, SC35, SC36, SC63 to SC70 |
| H38 | 2026-12-19 | Only fresh answers start an HA conflict or bring one back; a node whose request is still running cannot | R13 rule 1, R30 point 5; SC12, SC64, SC68 |
| H39 | 2026-12-20 | `semp.timeout` 3 s and `fall` 2: "each semp call should timeout at 3s. also make action to act after miss 2 instead." | R3, R10; every timing; SC21 |
| H40 | 2026-12-20 | Positive confirmation wins over an answer that is still running; "if beginning state both a1&a2 are active, this should be refused"; "solace nodes are not active/active (at least this app is not meant to address that scenario)" | R13 rule 1; SC71, SC12, SC65 |
| H41 | 2026-12-20 | A conflict is held only for a pair seen as active and standby; a staggered start with both nodes active is refused at once ("1: refuse."); the same per VPN across DR sites | R30 point 2, R21 rule 1; SC65 to SC67, SC35, SC39 |

## 9. Open points

The specification states that no decision is open. What follows is what the human can still overrule,
and what is not yet verified on a broker.

### 9.1 Agent defaults the human may overrule

Seven agent defaults have a visible effect (README A11); they are listed first, by their item in the
open points (O5).

| Item | The default | Visible effect |
| --- | --- | --- |
| 10 | Two active sites are judged on the observed status: two sites whose resolved nodes read `Up`; a site configured active that does not read `Up` yet is not counted | the proxy serves the site that reads `Up` until both read `Up` (SC35, SC36) |
| 7 | A definite reading refuses at once, without a hold (a VPN other than `Up`, both sites `Standby`); two actives get the conflict hold instead | no grace for "nothing serves" readings (SC37, SC13) |
| 16 | Role-targeted routes skip only the `Up` gate on their target; `dr-conflict` and "no active site" still apply | role-targeted routes are refused with `dr-conflict` or "no active site" like the default route; during a DR conflict hold they follow the held picture (SC52, SC56, SC57) |
| 8 | Kept readings: when only the VPN list is unreadable, the node's last readings stay for 21 s; a kept `Up` counts in the conflict rule | a promotion within about 21 s of a site loss is a conflict in which the lost site is held (SC34, SC47, SC61) |
| 2 | A request still running does not break the count toward confirming a node | a node whose requests alternately time out and answer is still confirmed; slow SEMP delays confirmation to 6 to 9 s (SC21) |
| 20 | Readiness and the health-check port are dropped | none on any route; the human may restore readiness as a diagnostic |
| 19 | The mate's view is shown and logged, not used for routing | a node's own failing SEMP is not replaced by its mate's report (R17) |

Other agent defaults that can still move a scenario:

- Items 29 to 37 (the details of the conflict hold of H34): the deadline counts from the declaring
  round; "originally active" is the target of the last published round before the conflict; one hold
  per episode; one key for both holds; role-targeted routes follow the held picture; the kept claim
  of 21 s; lower deadlines for a VPN; no hysteresis; reload shortens but never lengthens.
- Item 38 (the detail of H38): an inconclusive round never closes an episode; slow answers out of
  step count in the round after; a running answer that ends in a failure declares nothing.
- The agent's readings of H40 (`design.md` E62; README H40): the conflict hold is kept unchanged as
  the fail-closed net for two nodes that both answer "active"; a lone suspect is dialled only when
  it is the previous target (item 5); the hold of a silent target belongs to the target only and
  is not ended by a suspect (item 7); "we try again on a1" means that a1 is served again only once
  it is confirmed active again, so the site refuses with `signal-lost` meanwhile (SC71).
- Item 39 (the detail of H41; its consequences in 7.6 were accepted by the human on 2026-12-23): the
  pair must have been seen settled in the present run of dial results; every refusal ends the run; a
  changed node identity clears the mark.
- Item 5: a target that answers "not active" is dialled for `fall` - 1 rounds (one at the defaults)
  and only if it is the previous target; items 6 and 9: tie-breaks, and only a `NOT_ACTIVE` node is a
  standby.
- Items 17, 18 and 27: warm-up of two rounds with `starting` for every route; watchdog at 9 s and
  validity of 12 s.
- Items 1, 3, 25: `pending` is not a failure; the round close is derived; the bounds on `interval`
  and `semp.timeout`.
- Item 4: the backoff after rejected credentials, doubling to 60 s.
- Item 14: a configured VPN absent at every site is an ERROR and a metric, not a start failure.
- Items 21, 22, 23, 26 and 28: `pending` counts toward dropping a node; a round without an attempt
  counts as a failure; the answer that ends an exclusion counts as the first sample; a latest `A`
  ignores `pending` rounds; a watchdog sample is a failure, not `pending`.
- Items 11, 12, 13, 15 and 24: the order of reasons when both sites have no value; the pinned VPN;
  `Up` required by construction; the log levels of the cross-checks; the deadlines enforced by the
  clock between rounds.

### 9.2 Not verified on a broker

Nothing was measured on an HA pair, on a monitor node, during a failover or switchover, or with a VPN
down or disabled. The human's statements and the lab measurements M1 to M11 are the design basis;
every capture below is a confirmation and blocks no work (H33).

| Id | What is open | What it could change |
| --- | --- | --- |
| U23 | the four-way picture of `local-status` on a real HA pair with DR (the HA-standby node reading `Down`) | R19 to R21 and the windows of SC32, SC35, SC36, SC40 |
| U10 | how a VPN status moves during activation, and whether a booting broker reads the VPN `Up` before its node is confirmed | the SC35 outcome (hold or `dr-conflict` at once, 7.6); the windows of SC32, SC36 |
| U25 | what the HA-standby node's own-role virtual router reads (`Mate Active` expected) | the later use of the mate's view (R17) |
| U3 | the reply of `show redundancy` after `release-activity` | the released node in a controlled failover (SC4) and the one-node site after a release (R12) |
| U11 | the longest time both HA nodes read `Local Active` in a failover | how often the HA conflict hold is entered in a failover (SC12, SC63) |
| U26, C10 | the real takeover time K; how long SEMP takes, and whether it answers, during an HA failover and a DR activation | `semp.timeout` and the crash figures (TM10) |
| U14 | what the broker does to established connections on a release, a demotion or a VPN shutdown | none for the proxy's rules; for the clients' experience (SC4, SC32, SC37) |
| U5 | what each protocol does when a standby node or a standby VPN rejects a client | what `rejected` looks like to a client |
| U12 | `Disabled` and an absent VPN on a broker | R20 reads them as `not-up` (SC37, SC38) |
| U9 | the reply of a monitor node | the role guard (R11; SC14) |
| U4, U8 | the access level needed for the VPN list; paging of a list above 100 VPNs | R4 |

### 9.3 Measurements still owed

The captures C1 to C10 of the specification (C6 was removed with readiness), all confirmations:

- C1, C2: `show redundancy` and the VPN list on all four nodes of a real HA pair with DR, every second
  through a demotion, an activation and a switch (the four-way picture, U10, U23).
- C3: `Disabled`, `Down` and absent readings (U12, U23).
- C4: both nodes of each site through an HA failover: whether the two requests of a node ever disagree,
  and whether a newly active node reads `Up` in its first `Local Active` second (SC44, SC45, SC46).
- C5: the replicated pair with the bridge up, through a demotion, an activation and a promotion before
  demotion; and, if it can be isolated, what the brokers do with clients and messages while both sites
  read `Up` (the overlap of the conflict hold). The first `local-status` values were read with the
  replication bridge down.
- C7, C10: `show redundancy` every second on both HA nodes through a failover and a release (U25, U3,
  U11, K).
- C8: durations of every SEMP request in those runs (U26). The expectation that the requests of a round
  run in parallel inside 3 s is not a measurement.
- C9: paging of the VPN list on a broker with more than 100 VPNs (U8).
