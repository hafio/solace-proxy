# Signal logic and scenario catalogue

Status: decided logic, 2026-12-17, written by the agent for the human;
revised after two independent reviews; the conflict hold of H34 was
added on 2026-12-18 (R30) and revised the same day after an independent
review of R30; the defaults of H39 (`semp.timeout` 3 s, `fall` 2) and the
rule of H40 (R13 rule 1) were applied on 2026-12-20, with every figure
and scenario recomputed at them, and the limit of H41 on the conflict
hold (R30 point 2) the same day. `design.md` was rewritten from this
document on 2026-12-17 and cites its rule ids; this document is normative
for the decision logic.

## 1. Purpose and how to read it

The proxy sends every new TCP connection to the one broker node that
serves it. To find that node it asks every broker the same questions every
few seconds and turns the answers into a decision. This document states
the questions, the numbered rules that turn answers into decisions, and
walks through the scenarios that matter -- broker events, faults in the
proxy's view of the brokers, DR switches, the four deployment shapes,
several proxy replicas, maintenance -- showing what a new connection gets
at each moment.

D3 (the signal) and D11 (the grace) are answered (H30 to H33). H34
(2026-12-18) changed how a conflict is refused: the originally active
target is held for `resolution.hold` first (R30). H38 (2026-12-19) changed
how an HA conflict starts: only on fresh answers (R13 rule 1; its detail
is O5 item 38, its cost is in 5.2). H39 (2026-12-20) changed two
defaults: `semp.timeout` 3 s and `fall` 2. H40 (2026-12-20) changed what
a round gives in which one node answers active while the other's answer
is still running: the node that answers is served at once (R13 rule 1).
H41 (2026-12-20) limited the conflict hold to a pair that the proxy has
seen as active and standby: a conflict of a pair it has not seen so is
refused at once (R30 point 2; its detail is O5 item 39).
No decision is open; the agent defaults of O5 (6.1) can still be
overruled.

| Item | Status | Rules |
| --- | --- | --- |
| SEMP v1 is asked on every node in every mode, credentials mandatory. It is the only role signal | Decided by the human (H30) | R1, R8, R19 |
| `show redundancy` names the HA-active node; it carries the debounce, `ha-conflict` and the standby slots | Decided (H30; the main session) | R8, R10, R13, R15 |
| The VPN status is `local-status` of `show message-vpn *`, one request; the `replication` form is not asked | Decided (H30, H31; the main session) | R4, R20, R21 |
| A VPN is served only where it reads `Up` (default slot); whatever else it reads (`Down` and the rest), the node is not dialled for it, and the proxy does not interpret why. Standby slots dial nodes that read `Down` or `Standby` by design (R23) | Decided by the human (H31) | R19, R20, R23 |
| One grace, the hold: 15 s. H34 adds the conflict hold under the same key, `resolution.hold` | Decided by the human (H31, H34) | R14, R30 |
| `direct-active` and `guaranteed-active` are not used | Decided by the human (H32) | - |
| Readiness (`/health-check/readiness`) is dropped, with the health-check port: the agent's choice within the human's "secondary check or not at all" (H31), on the evidence kept in 6.1; the human may restore it as a diagnostic | Agent choice (O5) | P3, R7, R9 removed |
| The measurements M1 to M11 and the human's statements are the design basis; every capture is a confirmation during the build, never a blocker | Decided (H30, H33) | 2.5, 6.2 |
| Two actives (H22) are judged on the observed status: two sites whose resolved nodes read `Up`. While a returning or newly promoted site is configured active but does not read `Up` yet, the proxy serves the site that reads `Up`; from the round in which both read `Up` the conflict hold applies (H34, R30): the site that was served keeps new connections for `hold`, then new connections are refused (SC35, SC36). Replaced by H34: "refuses from the round in which both read `Up`" | Agent default (O5); the hold decided by the human (H34) | R21, R30 |
| The hold of a silent target (R14) applies only to a target that went silent. A target that reads `N` is not held: it stays the target as a suspect for up to `fall` - 1 rounds (one round at defaults), leaves `ACTIVE` after `fall` samples (3 to 6 s), then gives `none-active` at once when every node of the site is `NOT_ACTIVE` or `EXCLUDED`, else `signal-lost` (R13 rule 5). A VPN other than `Up` and both sites `Standby` refuse at once; two sites `Up` (and two active nodes) are held by the conflict hold, then refused (H34, R30). When only the VPN list is unreadable, the last readings are kept for up to 21 s (R29), which is not the hold | Agent default (O5) | R13, R14, R21, R29 |
| The mate's view (what a node's `show redundancy` says about its mate) is shown in `/status` and logged, not used for routing in v0.1.0 | Agent default (O5) | R17 |
| A conflict (two active nodes of one site, or two sites reading a VPN `Up`) is not refused at once: the originally active target, the target of the last round published before the conflict, keeps new connections for `resolution.hold` (15 s), then new connections are refused; established connections are left alone. Both for the HA pair and for two DR sites. With no originally active target (a start or restart during the conflict, a refusal before it) the conflict is refused at once. Replaces the "at once" of H22 for conflicts and the "conflicts never hold" of O5 item 7 | Decided by the human (H34, 2026-12-18) | R13, R21, R23, R24, R30 |
| The detail of R30 after its independent review (2026-12-18): an unread node of an HA conflict still counts for 21 s after its last `A` (the kept claim, the mirror of a kept `Up`); an episode closes only after `hold` without the conflict; an HA conflict at a DR site keeps the DR conflict; after the deadline a conflict that ends on an answer is served at once (no hysteresis); a reload can shorten a conflict hold, never lengthen it or open one | Agent defaults (O5 items 30, 31 and 34 to 37; the main session) | R13, R21, R23, R27, R30 |
| Only fresh answers start an HA conflict or bring one back: both nodes answered `A` in the round; a node whose answer is still running cannot. The detail is the agent's: the inconclusive round, which is not a conflict round and never closes an episode (what it gives is H40, next row); slow answers out of step (in the round after an inconclusive one); a running answer that ends in a failure declares nothing (5.2) | Decided by the human (H38); its detail is O5 item 38 | R13 rule 1, R30 points 1 and 5 |
| Positive confirmation wins over an answer that is still running: in an inconclusive round -- two nodes `ACTIVE`, each with a latest `A`, one answer still running -- the node that gave a fresh `A` is served at once; when both answers are running the last result stands. The brokers decide among themselves who serves; two active nodes at once is not a situation the proxy is designed to arbitrate, and the conflict hold stays as the fail-closed net, not as a designed operating mode | Decided by the human (H40, 2026-12-20). Agent readings (`design.md` E62): the conflict hold kept unchanged; rule 3 limited to the previous target; the hold of R14 for the target only and not ended by a suspect | R13 rules 1, 3 and 5, R14, R30 |
| A conflict is held only for a pair that the proxy has seen as active and standby. At a staggered start with both nodes active, where one node is confirmed a round before the other, the first is served for that one round and the conflict is then refused at once, as when both are confirmed in the same round; the same per VPN across DR sites | Decided by the human (H41, 2026-12-20: "refuse"). Its formalisation is the agent's reading (`design.md` E64; O5 item 39): the pair was seen settled in the present run of dial results, per site and per VPN | R21 rule 1, R30 points 2, 3, 6 and 8 |
| Defaults: `probes.semp.timeout` 3 s (was 5 s) and `probes.fall` 2 (was 3). Both stay config keys with their ranges, and the bound of R3 stays; every figure and scenario of this document is recomputed at them | Decided by the human (H39, 2026-12-20) | R3, R10, 3.7, 3.9 |
| Established connections are never closed by a routing change (H6, H22); a route with no target accepts and resets (H23); per-VPN DR decision (H3); four shapes, at least two brokers (H16, H24); replicas stateless and all active (H25) | Decided earlier | R13, R21, R23, R25 |

Considered and not chosen (2026-12-17):

- A second, longer grace (5 minutes) while SEMP is unreadable but the
  broker answers its readiness check: rejected for one grace (H31).
- A grace without limit for as long as readiness says ready: rejected for
  the same reason; readiness cannot see a failover.
- Reading the `replication` form of `show message-vpn` every round, or
  only on demand, to name the configured role: not asked (H31: whatever
  the VPN reads other than `Up`, the proxy does not serve it).
- `direct-active` (or `guaranteed-active`) as the secondary, or as a
  configurable secondary: ruled out by the human (H32).
- Refusing a conflict at once, the reading of H22 until 2026-12-18:
  replaced by the conflict hold (H34, R30).
- Keeping the node served before through an inconclusive round, the
  agent's detail of H38 until 2026-12-20: replaced by H40 (the node that
  answers active is served at once, R13 rule 1).

Reading order: section 2 describes each request, the measurements and what
each request can and cannot tell; section 3 numbers every rule (R1 to R30)
and timing figure (TM1 to TM12); section 4 holds the scenarios (SC1 to
SC71), each citing the rules that decide it; section 5 sums up what the
proxy does, what the 15 s hold costs, and what is left; section 6 lists
the open point and the confirmation captures.

Marks and sources:

- `F-xx` and `U-xx` are facts and lab unknowns in `facts.md`; `F-Rn` are
  documentation facts, `F-Xn` schema facts. U23, U25 and U26 are
  defined in `facts.md` section 6; 6.2 says what each confirms.
- `M1` to `M11` are the measurements of 2.5; `Mn` is `F-Mn` in `facts.md`.
  They are the reference ("take this as golden", the human) and are not
  hedged.
- "Stated" marks a statement of the human that is not yet captured;
  "assumed" marks an assumption of the agent; "inference" marks a
  conclusion of the agent from the cited facts.
- `[LAB]` marks broker behaviour that nothing above settles; a
  confirmation capture in 6.2 covers it. A value followed by `?` is
  expected, not measured.
- Scenario ids carry `SC` so that they do not collide with the source ids
  of `facts.md`.

Quoted statements of the human (2026-12-17): "show message-vpn * should
show the status already - Up / Standby."; "that's why i said to use semp
instead, and readiness as a secondary."; "take this as golden, standby
node on standby site will be down"; the four answers recorded as H31 to
H33 in `README.md`. On 2026-12-18 (H34): "to be clear, if active/standby
becomes active/active, it will continue to serve existing traffic and new
traffic to the originally active node, only after the hold off period, it
will stop serving new traffic."; asked whether that holds for the HA pair
only or also for two DR sites reading `Up`: "apply to both"; told the
five issues of 5.2: "the new issues are ok". On 2026-12-20 (H39, H40):
"each semp call should timeout at 3s. also make action to act after miss
2 instead. in this case, when a2 already answers active state (at 6), it
should dial to a2 already since there is positive confirmation from
another node. only if a2 remains answered but not active, then we try
again on a1. note that if beginning state both a1&a2 are active, this
should be refused."; on the round at 12 of SC71: "i would like to change
12 onwards to refuse since both sites are not active already."; after
the agent's assessment of the conflicts this could introduce: "note
that the broker nodes are managing state internally already - when vpn =
up by any specific node, it means they have determined internally who is
supposed to serve traffic and there after enabled the vpn. solace nodes
are not active/active (at least this app is not meant to address that
scenario)".

## 2. The signals

### 2.1 The requests

| Id | Request | Asked of | Timeout | Reads |
| --- | --- | --- | --- | --- |
| P1 | SEMP v1 `POST /SEMP`, body `<rpc><show><redundancy/></show></rpc>`, management port, Basic auth (F-H7) | every node, every round, every mode | `semp.timeout`, 3 s | `active-standby-role`; activity of the node's own-role virtual router (F-H7, F-H8) |
| P2a | SEMP v1, body `<rpc><show><message-vpn><vpn-name>*</vpn-name></message-vpn></show></rpc>` (F-R5; one reply with every VPN, M1) | every node, every round, `dr` mode | `semp.timeout`, all pages together | per configured VPN: `name`, `local-status`; `down-reason` logged when present, never parsed; `enabled`, `operational`, `locally-configured` recorded, not used |
| P2b | removed 2026-12-17: the `replication` form is not asked (H31) | | | |
| P3 | removed 2026-12-17: readiness is dropped (section 1, 6.1) | | | |

Facts the rules rely on:

- `local-status` is a free string with no enumeration (F-X2). On a
  replicated VPN it reads `Up` on the replication-active broker and
  `Standby` on the replication-standby broker (M7, M8). The documented
  values are `Disabled`, `Down`, `Up` and `Unconfigured` (F-R5).
- `operational` reads `true` on the replication-standby VPN (M8): it is not
  "serving" and is never used.
- The list holds VPNs the proxy is not configured for, such as the system
  VPN `#config-sync` (M8). Only configured names are looked up.
- `show redundancy` carries no replication role: it reads the same on the
  replication-active and the replication-standby broker (M9).
- `redundancy-status` reads `Down` on a healthy standalone broker (M4), so
  it is never used.
- The wildcard `*` was expanded by the broker (M1); the schema neither
  forbids nor promises it (F-X1). The summary form can page through
  `more-cookie`, at most 100 objects per request (F-R4, F-X5); on the lab
  broker five VPNs came back in one reply (M1). VPN names can contain
  spaces (M1); the proxy matches names exactly and never sends a
  configured name to a broker.

### 2.2 What each request tells, per kind of node

| Request | HA-active node | HA-standby node | Monitor node | Standalone broker (one-node site) | Dead or cut-off node |
| --- | --- | --- | --- | --- | --- |
| P1 `show redundancy` | own-role virtual router `Local Active` (F-H7, F-H8) | own-role virtual router another documented value (F-H8); which one `[LAB]` U25 (`Mate Active` expected; F-R2 checks for it) | role `Monitor` or `Undefined`, not settled (F-H7, U9) | role `Primary`, primary virtual router `Local Active`, backup `Shutdown`, `redundancy-status` `Down`, with and without replication and on both replication sides (M4, M9); after `release-activity` `[LAB]` U3 | no answer |
| P2a `local-status` of a replicated VPN | `Up` at the replication-active site, `Standby` at the replication-standby site: measured on a standalone broker; taken as the HA-active reference (human: golden) (M7, M8) | `Down` at the replication-standby site: stated; `Down` at the replication-active site: assumed (an HA-standby node serves no clients, F-H10) | not read | `Up` on the active side (M7); `Standby` on the standby side, with `operational` `true` (M8) | no answer |
| P2a `local-status`, other cases | `Up` on a VPN without replication: measured on a standalone broker; taken as the HA-active reference (human: golden) (M1); `Down`, `Disabled`, `Unconfigured` documented (F-R5), not measured | `Down` for every VPN (stated, assumed as above) | - | `Up` (M1) | - |

What follows:

- P1 is the only request that says which node of a pair is HA-active
  (SEMP v2 has no HA attribute, F-H9). It maps a standalone broker to
  active without a special case (M4, M9).
- P2a says per VPN whether the node serves it (`Up`) and whether it holds
  the replication-standby role (`Standby`) (M7, M8). `Up` does not say
  whether the VPN is replicated: a VPN without replication reads `Up` too
  (M1).
- Readiness is not asked (section 1). It answered 200 on every measured
  broker, active and standby side alike (M5, M10); the human states it
  "returns 200 for all nodes as long as it's ready" (H31); it shows
  neither which node is HA-active, nor that a failover happened, nor a
  replication role.

### 2.3 Role reading: `local-status` only (decided)

Per configured VPN and node, the reading of P2a maps to one value (R20):

| `local-status` | Value | Served |
| --- | --- | --- |
| `Up` (M1, M7) | `Up` | yes |
| `Standby` (M8) | `Standby` | no; marks the replication-standby site |
| `Down`, `Disabled`, `Unconfigured` (F-R5), any other text, or absent from a complete reply | `not-up` | no |
| no reading (R29, R20) | `none` | no; the reason comes from the site |

Over the two sites (R21): `Up` at both -> `dr-conflict`: the site that
was served keeps new connections for `hold`, then they are refused (R30,
H34); `Up` at exactly one site -> that site; `Up` at neither -> refused
at once, with the reason of what was read.

What this reading cannot tell, and what the proxy does about it:

- `Up` at both sites is either a replicated VPN active at both sites or a
  VPN that is not replicated at either (M1). Both end in refusal, after
  the conflict hold when one site was being served (R30); the detail
  names both explanations and points to `pinned_site` (SC39).
- A site configured active that does not read `Up` yet (returning after a
  failure, or promoted before the other site was demoted) is not seen as
  active: the proxy keeps serving the site that reads `Up` until both
  read `Up` (SC35, SC36). This is the agent's reading of H22: the
  conflict, and with it the conflict hold of R30, starts only when both
  sites read `Up` (agent default, O5 item 10).
- Why a VPN does not read `Up` is not interpreted (H31): `Down` on an
  HA-standby node, `Down` for a fault on the HA-active node, `Disabled`
  and an absent VPN all give `not-up` and one reason, `vpn-not-up`, with
  the text and any `down-reason` in the detail.

### 2.4 The four-way picture

For one replicated VPN in the "HA with DR" shape, `local-status` on the
four nodes:

| Node | `local-status` | Basis |
| --- | --- | --- |
| active site, HA-active node | `Up` | measured on a standalone broker (M7, M9); the reference |
| active site, HA-standby node | `Down` | assumed: an HA-standby node serves no clients (F-H10) |
| standby site, HA-active node | `Standby` | measured on a standalone broker (M8, M9); the reference |
| standby site, HA-standby node | `Down` | stated by the human |

When the active site is B, the labels move with it: the HA-standby node
of the replication-active site is "assumed", that of the
replication-standby site "stated".

A target for the default route is the node that P1 resolves as its site's
active node and whose own VPN reads `Up` (R19). The readings of the other
nodes are cross-checks, logged and counted. Two kinds differ in effect:
the first row is a condition the route's own reason code already reports,
so it is a WARN once and an INFO at its end, with a metric, and never an
ERROR; the next two rows are contradictions and escalate:

| Disagreement | Likely meaning | Effect |
| --- | --- | --- |
| P1 `Local Active`, the VPN reads `not-up` (not `Standby`, which is the steady state of the standby site's active node) | the VPN does not serve on the active node (a fault, DMR sync F-D7, a site set active not up yet, a VPN deliberately disabled or absent at one site), or activity moved before the VPN came up | `not-up`: not dialled (R19, R20); the check is logged once as WARN when the state begins and once as INFO when it ends, feeds a metric, and never becomes an ERROR: the route's reason `vpn-not-up` already reports it |
| P1 not `Local Active`, the VPN reads `Up` or `Standby` | the node's two requests straddle a failover, or the stated or assumed `Down` does not hold | not used; WARN; ERROR after `fall` rounds in a row (C1 then confirms) |
| two nodes of one site read `Up` | a split HA pair, or a failover overlap (U11) | routing follows P1 (an HA conflict only when P1 says so: R13, R30) |
| `Up` on the resolved nodes of both sites | two active sites, or a VPN not replicated at either | `dr-conflict` after the conflict hold (R21, R30) |

Does P1 change an outcome of the default route in `dr` mode, compared with
"dial the node that reads `Up`"? (Information for the human.)

| Scenario | P1 and `Up` (decided) | `Up` alone |
| --- | --- | --- |
| steady state; DR switches between confirmed nodes (SC1, SC31 to SC33, SC36 to SC40) | same | same |
| start, reload, a returning site (SC2, SC3, SC35) | target from the second `A` sample (3 to 5 s at start, TM7); a returning site counts from its node's confirmation | target from the first `Up` reading, one round earlier |
| SC44 controlled HA failover | a2 dialled from its second `A` sample, 3 to 6 s after it takes over (TM1); `vpn-not-up`, then `none-active` once a1 has left `ACTIVE`, before | a2 dialled from its first round reading `Up`, one round earlier, if it reads `Up` at once (C4) |
| SC45 crash | as SC6: failures until a2's second `A` sample | the same, one round shorter |
| both nodes `N` (SC13, SC50) | the suspect is dialled while it reads `Up`, `vpn-not-up` once it does not, `none-active` from 3 to 6 s | `vpn-not-up` from the first round in which neither reads `Up` |
| P1 fails while the VPN list answers (the mirror of SC61) | held, then `signal-lost` from 18 to 21 s although the readings are current | served |
| SC12, SC59: two nodes of a site report active | the node served before stays the target for `hold`, then `ha-conflict` (R30) | if both read `Up`: no defined target |
| SC27: two configured nodes reach one broker | `ha-conflict` at once from a start (nothing served before, R30); every new connection reset | both entries return the one broker's `Up`: no defined target, and a pick of the wrong entry dials the wrong data address |
| a node that P1 calls standby reads `Up` (cross-check row 2) | not dialled | dialled |
| SC14: monitor node configured | excluded by the role guard (R11) | excluded only if its VPN list does not read `Up` |

So P1 delays a node that turns active by one answered round (its `rise`
confirmation: 3 s, also with slow SEMP, SC21), and turns a lost P1 into a
refusal after 18 to 21 s even while the VPN list answers. In exchange it
gives a defined, safe result where the VPN readings contradict the HA
state (SC12, SC27, SC59, the cross-checks) and keeps a monitor node out
(SC14). In `ha` mode, and for the standby slots of role-targeted routes,
it is the only signal.

### 2.5 The measurements (M1 to M11)

`Mn` is `F-Mn` in `facts.md` section 5a, checked against the raw captures.
Two kinds of lab broker, version 10.26.0, read-only requests: a standalone
broker (no redundancy, no replication; M1 to M6) and a replicated pair of
standalone brokers (no HA redundancy, one Message VPN replicated between
them; M7 to M11). Nothing was measured on an HA pair, on a monitor node,
during a failover or switchover, or with a VPN down or disabled.

| Id | Broker | Request | Measured |
| --- | --- | --- | --- |
| M1 | standalone | SEMP v1 `show message-vpn`, name `*` | one reply with all five VPNs, no `more-cookie`; `*` expanded; every VPN (none replicated) `enabled` `true`, `operational` `true`, `local-status` `Up`; per VPN `name`, `is-management-message-vpn`, `enabled`, `operational`, `locally-configured`, `local-status`, then counters; no `down-reason` element; names with spaces came back |
| M2 | standalone | same, `replication` form | `*` expanded, one entry per VPN; every VPN `admin-state` `shutdown`, `config-state` `standby`, while serving clients |
| M3 | standalone | SEMP v2 monitor VPN list | every VPN `state` `up`, `replicationEnabled` false, `replicationRole` `standby` |
| M4 | standalone | SEMP v1 `show redundancy` | `config-status` `Shutdown`, `redundancy-status` `Down`, `redundancy-mode` `N/A`, `active-standby-role` `Primary`, `mate-router-name` empty, primary virtual router `Local Active`, backup virtual router `Shutdown` |
| M5 | standalone | health-check port | readiness 200 `{"ready":true}`; `direct-active` and `guaranteed-active` 200, empty body |
| M6 | standalone | durations | SEMP v1 0.15 to 0.26 s; SEMP v2 0.33 s; fresh TLS handshake each, idle broker, few observations |
| M7 | pair, active side | the replicated VPN | SEMP v1 `enabled` `true`, `operational` `true`, `local-status` `Up`; `replication` form `admin-state` `enabled`, `config-state` `active`; SEMP v2 `state` `up`, `replicationEnabled` true, `replicationRole` `active` |
| M8 | pair, standby side | the replicated VPN | SEMP v1 `local-status` `Standby`, `enabled` `true`, `operational` `true`; `replication` form `admin-state` `enabled`, `config-state` `standby`; SEMP v2 `state` `standby`, `replicationEnabled` true, `replicationRole` `standby`; `#config-sync` in the list on this broker only: `local-status` `Up`, `replication` form `n/a` / `n/a`, SEMP v2 `state` `up`, `replicationEnabled` false |
| M9 | pair, both | SEMP v1 `show redundancy` | as M4 on both brokers, own-role virtual router `Local Active`; no replication role; the same on both sides |
| M10 | pair, both | health-check port | readiness 200 `{"ready":true}`; `direct-active` and `guaranteed-active` 200, empty body; on both sides |
| M11 | pair | durations | SEMP v1 0.13 to 0.39 s, once 0.89 s; SEMP v2 0.26 to 0.32 s; fresh TLS handshake each, idle brokers |

At capture time the replication bridge between the two brokers of the pair
read down: remote bridge `connection-state` `down` on the active side,
local bridge `bridge-state` `down` on the standby side (raw capture, main
session). The `local-status` values M7 and M8 were read in that state;
the same values with the bridge up are a confirmation capture (C5). The
`replication` form, SEMP v2 and health-check values are recorded for
completeness; the proxy asks none of them (H31, H32, section 1).

## 3. The rules

### 3.1 Terms

- Node: one broker the config names; at most two per site. The monitor
  node of an HA group is never configured.
- Site: the nodes of one location. A one-node site is a standalone broker
  and exists only in `dr` mode (H24).
- HA-active node: the node whose own-role virtual router reads `Local
  Active` (F-H8). HA-standby node: the other node of a two-node site.
- Round: one set of requests to every node, started on a tick every
  `interval` (3 s). Times in this document are tick times; a round's
  result is published up to 2 s after its tick (R2, TM8).
- Sample: one node's result for one round (R8): `A` (active), `N` (not
  active), `U` (no SEMP answer this round; `pending` when the request
  still runs, R3), `X` (not a messaging node).
- Verdict: the debounced state of a node (R10): `ACTIVE`, `NOT_ACTIVE`,
  `UNKNOWN`, `EXCLUDED`. `ACTIVE*` marks a suspect: `ACTIVE` without a
  latest `A`.
- Latest `A`: the node's latest sample that is not `pending` is `A`. A
  `pending` round neither gives a latest `A` nor takes it away (R13).
- Fresh answers (H38; the detail is O5 item 38): both nodes of a site
  answered `A` in the round (both samples `A`); or, in the round after an
  inconclusive round (R13 rule 1), the node whose answer was then still
  running answered `A` and the other, which answered `A` then, is now
  `pending` (slow answers out of step, R3: the first
  node answered `A` before and after the other's `A`, with only `pending`
  between; agent default). A `pending` sample, a failure or no attempt is
  never a fresh answer. One node's fresh `A` -- its sample in the round
  is `A` -- beside a node that is `pending` is not fresh answers: it
  starts no conflict, and it decides an inconclusive round (R13 rule 1,
  H40).
- Claim (the kept claim): in an unbroken run of conflict rounds of its
  site (R30 point 5), a node claims activity while its latest answer (`A`,
  `N` or `X`) is `A`, until its claim end, the tick of that `A` + `fall *
  interval + hold` (21 s), which a reload can lower but never raise (R30
  point 6), whatever its verdict; the HA mirror of a kept `Up` (R29). It
  sustains a run; it never starts a conflict or brings one back.
- Site result: `Resolved(n)` (node n is the site's active node),
  `Held(n, until)` (n kept as the target during a hold, with its cause:
  `signal-lost` for the hold of a silent target, R14; `ha-conflict` for
  the conflict hold, R30), or `Unresolved(reason)`. The site's resolved
  node is n in either of the first two.
- Reading: what a node's P2a reply says for one VPN. Current when that
  reply answered this round, kept otherwise (R29).
- Value: what a site counts for one VPN (R20): `Up`, `Standby`, `not-up`,
  or `none` (no reading: the site has no resolved node, or its node never
  answered P2a, or its reading ended). `none` is not a status the broker
  sent; unrecognised text is `not-up`.
- Active site of a VPN: the site whose value is `Up` (R21). Standby site:
  the other site, while its value is `Standby`.
- Pinned VPN: a VPN configured with `pinned_site` (3.9), for a VPN that
  is not replicated and lives at one site; it is served only there, and
  only that site's reading routes it (R22).
- Slot: what a route asks for: `active/active` (the default: the active
  site's resolved node), `active/standby`, `standby/active`,
  `standby/standby`, or a node of a named site. In `ha` mode: the site's
  active or standby node.
- Route: a listener, or one SNI route of a listener, selecting one slot.
- Target: the node a route dials for new connections.
- Hold: `resolution.hold`, 15 s, one key for two holds: the hold of a
  silent target (R14), during which a target that went silent stays the
  target, and the conflict hold (R30), during which the originally active
  target of a site or a VPN stays the target through a conflict.
- Conflict episode: the span from the first round of a conflict until no
  round has seen it for `hold` and for at least `fall` rounds (R30 point
  1); it has one deadline, its opening tick + `hold`, which a reload can
  shorten but never lengthen (R30 point 6).
- Refusal: the proxy accepts the connection and resets it at once (H23),
  counted with one reason:
  - `starting`: warm-up, no result yet (R26).
  - `signal-lost`: the target is unread and the hold is over, or there was
    nothing to hold.
  - `none-active`: the answers say no node of the site, or no site, is
    active.
  - `ha-conflict`: two nodes of one site report active, and the conflict
    hold is over or there was nothing to hold (R30).
  - `dr-conflict`: two sites read the VPN `Up`, and the conflict hold is
    over or there was nothing to hold (R30).
  - `vpn-not-up`: the VPN does not read `Up` where it would be served
    (`Down`, `Disabled`, `Unconfigured`, other text, or absent).
  - `standby-unavailable`: the route asks for a standby node or site that
    does not exist now.
  - removed 2026-12-17: `vpn-absent` (now `vpn-not-up`, H31) and
    `vpn-not-replicated` (needed the `replication` form).
- A failed dial (no answer within `limits.dial_timeout`, 5 s, or refused)
  resets the client connection with `dial-failed`; it is not a refusal.
- New connection: a client connection accepted after the moment shown.
  Established connection: one already relayed.

### 3.2 Round and requests

- R1 Requests. Every round, on every node, at the same time: P1; in `dr`
  mode also P2a.
- R2 Round timing. `interval` is at least 2 s (range 2s..60s; agent
  default, O5). A round closes when every request it started, or found
  still running at its tick, has ended, or at tick + (`interval` - 1 s),
  2 s at defaults, whichever comes first; a request that ends at or
  before that moment counts in the round (R3). The bound is derived, not
  a config key (agent default, O5). The result carries the tick time and
  is published at close.
- R3 SEMP in flight. A SEMP request times out after `semp.timeout` (3 s).
  The limit is counted from the tick of the round that started the
  request, and at a tick or a round close that falls on the limit the
  request has ended, with the result `timeout` (`design.md` E63).
  The timeout may not exceed 2 x `interval` - 1 s (5 s at the 3 s
  default): `check-config` and load refuse a larger value, naming both
  keys (agent default, O5). At most one request of each kind per node
  runs at a time; at a tick where one still runs, no new one starts (a
  request that ends exactly at a tick has ended). A round's result for a
  node is the result (an answer or a failure, R5) of the latest request
  of that node that ended at or before the round's close and was not
  counted before. So a round that started a request takes its result if
  it ended by the close; a round in which no new request was started,
  because the previous one still ran, takes that request's result if it
  ended inside the round, otherwise it is `pending`. A round with no
  such result while a request still runs is `pending` for that node: it
  has no SEMP answer (sample `U`, R8), but `pending` is not a failure (no
  WARN, no backoff; counted as `pending` in the probe metric; agent
  default, O5). With the timeout bound a node never has two `pending`
  rounds in a row: a request still running at one close has ended by the
  next, except across a ticker restart on reload (`design.md` E38), where
  a request in flight can leave a node `pending` until its timeout. At
  the defaults the timeout equals `interval`: every request has ended by
  the next tick, a new one starts at every tick, and `pending` comes only
  in a round whose own request is still running at its close while the
  request of the round before was counted in time (R10). For
  the debounce a `pending` sample counts toward the fall run but does not
  break the rise run (R10). An answer used is at most 2 x `interval` -
  1 s old (5 s at defaults) at the close of the round that uses it,
  counted from the start of its request.
- R4 VPN replies. P2a is read to its last page by following `more-cookie`
  (F-R4), names de-duplicated across pages; all pages run under one
  `semp.timeout`. A reply that stops before its last page is a failure
  for every VPN of that node. A configured VPN missing from a complete
  reply reads as absent (`not-up`, R20). Names not configured, such as
  `#config-sync` (M8), are ignored. A configured VPN absent from the
  complete replies of every site is an ERROR (rate-limited) and a metric
  from the first such round on, at start as later; the proxy keeps
  running (agent default, O5). The "absent at every site" condition is
  judged only in a round in which the resolved node of every site the
  VPN is read at (both sites, or the pinned site of a pinned VPN) gave a
  complete VPN list; in any other round it keeps its previous state
  (`design.md` E23). The `more-cookie` of a paged reply is the only
  broker-supplied content that goes into a request: before it is sent
  back to the same node it is decoded, checked against an allow-list
  (root `rpc` with one `show` of one `message-vpn`; below it only the
  name and paging elements of the request schema, as short plain text;
  size limit) and re-encoded, and a cookie that fails the check ends the
  request as a failure of class `parse` (`design.md` 4.1, E21). The two
  initial request bodies are constants.
- R5 SEMP answered or failed. A reply is an answer only when it is HTTP
  200, carries `execute-result code="ok"` (F-H7), parses within the 4 MiB
  body limit and holds the expected fields (P1: `active-standby-role`;
  the own-role virtual-router activity is required only when the role is
  `Primary` or `Backup`; any other role is an answer and gives `X`, R8).
  Every other outcome is a failure, classed for logs and metrics:
  `timeout`, `connect` (refused, unreachable, no address), `tls`
  (handshake or verification), `auth` (401, 403), `redirect` (refused),
  `http` (other status), `execute` (HTTP 200 with an `execute-result`
  code other than `ok`), `parse`. `pending` (R3) is not a failure
  class.
- R6 Rejected credentials. An `auth` failure counts like any failure. In
  addition: one ERROR naming the credential file paths (never their
  content); the files are re-read at once; and SEMP to that node, both
  requests, backs off from that first rejection (a rejection on either
  request backs off both; the account is per node): the next attempt is at
  the next tick (`interval`), and each further rejection doubles the wait,
  up to a cap of 60 s (3, 6, 12, 24, 48, 60 s; SC23; `design.md` 4.1). The
  backoff ends on the first success, when a credential file changes, or on
  any reload (SIGHUP or a changed config file), whether or not a file
  changed (agent default, O5). A changed credential file is noticed without
  a reload: during backoff the two credential files are hashed at each tick,
  and a changed hash ends the backoff at once (`design.md` E22). Why 60 s:
  while SEMP is rejected the routes are already refused (after 18 to 21 s),
  so after the operator has fixed the account on the broker the outage would
  otherwise last until the next attempt, up to 5 minutes with a 5-minute
  cap; with a 60 s cap it lasts at most 60 s plus the confirmation, and a
  reload ends it at once. One failed login a minute does not lock an account
  or flood a log. A round without an attempt for that node counts as a
  failure for the debounce (`U`).
- R7 removed 2026-12-17 with readiness (section 1).

### 3.3 Node

- R8 Sample per node per round, first match:

  | P1 (SEMP) this round | Sample |
  | --- | --- |
  | answered, `active-standby-role` not `Primary` or `Backup` | `X` (R11) |
  | answered, own-role virtual router `Local Active` | `A` |
  | answered, another activity | `N` |
  | no answer: `pending` (R3), a failure (R5) or no attempt (R6) | `U`; the failure class is its detail |

- R9 removed 2026-12-17 with readiness (section 1).
- R10 Debounce. Every node starts `UNKNOWN`.
  - Rise: `rise` (2) samples `A`, with nothing between them but `pending`
    samples (R3), set `ACTIVE`. An `N`, an `X`, or any other `U` (a
    failure, or no attempt) resets the count (agent default, O5).
  - Fall: from `ACTIVE`, `fall` (2) consecutive samples that are `N` or
    `U`, `pending` included, leave it: to `NOT_ACTIVE` when any of them
    was `N`, else to `UNKNOWN`.
  - Outside `ACTIVE`, an `N` sets `NOT_ACTIVE` at once, and `fall`
    consecutive `U` samples, `pending` included, set `UNKNOWN`.
  - A node leaving `EXCLUDED` (R11) becomes `UNKNOWN`, and the answer
    that ends the exclusion counts as its first sample.
  - Slow SEMP (SC21). At the defaults a round closes 2 s after its tick
    (R2) and a request ends within the 3 s timeout, at or before the next
    tick, so a request starts at every tick (R3). A round's sample is
    then the result of its own request when that ended within 2 s; else
    the result of the request of the round before, when that one took
    more than 2 s and so was not counted yet (one round late); else
    `pending`. So `pending` comes only in the first slow round, after a
    round whose request was counted in time, and never twice in a row.
    Answers that take more than 2 s, under the 3 s timeout, give that one
    `pending` and then count one round late, every round: a confirmed
    node stays `ACTIVE` (one miss of two), and a node that turns active
    is confirmed after 6 to 9 s (TM1). A request that times out is a
    failed `U` in the next round, unless that round's own request answers
    within 2 s: that answer is then the latest result, and the timeout is
    not counted as a sample. After answers counted in time, the round of
    the timed-out request is `pending`, so one timed-out request is one
    miss when the next request answers within 2 s, and two misses -- the
    node leaves `ACTIVE` -- when the next one is slow or times out too. A
    node whose requests all time out reads `pending` once, then `timeout`
    every round. An answer cannot take more than 3 s, so the alternation
    of `pending` and `A` that answers slower than one round gave no
    longer occurs at the defaults; it needs a `semp.timeout` set above
    `interval`, which the bound of R3 allows. In every case a node that
    stops answering `A` leaves `ACTIVE` at the tick of its last `A` +
    `fall` x `interval` (6 s) (TM2).
  - SEMP that alternates failure and `A`: a confirmed node stays `ACTIVE`
    (never two non-`A` samples in a row); a node not yet `ACTIVE` never
    rises, and a route that needs it stays `signal-lost`. Requests that
    alternately time out and answer within 2 s are not this case: they
    read `pending`, `A`, `pending`, `A` (the timeouts are not counted as
    samples), and `pending` does not break the rise run, so such a node
    rises at its second `A`. This is defined behaviour and accepted
    (agent default, O5).
- R11 Role guard. An `X` sample marks the node `EXCLUDED` until an answer
  shows `Primary` or `Backup`. An excluded node is never a target and never
  a standby. A standalone broker reports `Primary` (M4, M9) and passes.
- R12 One-node site. Read like any node: P1 maps a standalone broker to
  active (M4), with or without replication and on either replication side
  (M9). It has no standby node. Still open: its P1 reply after
  `release-activity` (U3).

### 3.4 Site

- R13 Site result, first match:
  1. Two nodes `ACTIVE`, each with a latest `A` (3.1), on fresh answers
     (3.1, H38) -- the standard test, by which a conflict starts and comes
     back; or, in an unbroken run of conflict rounds (the site's last
     published round was one, a reload's re-evaluation not counting, R30
     points 5 and 6), two nodes that claim activity (3.1) -> the conflict
     hold of R30: `Held(n, until)` with the cause `ha-conflict` while the
     site has a held target n and the round's tick is before the episode's
     deadline, which is `until`; else `Unresolved(ha-conflict)` (H34). Two
     nodes `ACTIVE`, each with a latest `A`, outside a run and without
     fresh answers -- an inconclusive round: a node's answer is still
     running, as only `pending` leaves a latest `A` without an `A` in the
     round -> positive confirmation wins over an answer that is still
     running (H40). When exactly one of the two gave a fresh `A` in this
     round (its sample is `A`; the other is `pending`), the site result is
     `Resolved` of the node with the fresh `A`, at once. When neither did
     (both are `pending`), the site result published last stands for this
     round, deadlines included (a `Held` keeps its `until`, E35); that
     takes two `pending` rounds in a row for one of the nodes, so it
     occurs only across a ticker restart on reload and with a `fall` of 3
     or more (R3, R10). In practice the node with the fresh `A` is the
     newcomer, confirmed in this round or back from a suspect, and the
     node whose answer is running is the node served before: in the round
     before it was the site's only `ACTIVE` node with a latest `A` (rule
     2). So new connections switch to the newcomer in the round that
     confirms it, without waiting for the silent node's answer (SC71;
     SC12, SC64, SC68). The reason (H40): the brokers decide among
     themselves who serves, and a node that answers active has been given
     activity; two active nodes at once is not a situation the proxy is
     designed to arbitrate, and R30 stays as the fail-closed net for it,
     not as a designed operating mode. The accepted consequence: if the
     silent node's answer then arrives as `A`, the conflict is declared
     in the next round, and the held target of R30 is the node served
     last, which is now the fresh answerer and no longer the node served
     before the switch (SC12); it is held because the pair was seen
     settled before the switch, which the switch does not undo (R30
     point 2, H41). An
     inconclusive round is not a conflict round: it opens, continues and
     re-times no episode, and it counts as a round without the conflict
     but never closes an episode; the close waits for the next round (R30
     point 1). The next round decides (except across a ticker restart on
     reload with a `fall` of 3 or more, where a request in flight can
     leave a node `pending` until its timeout and still `ACTIVE`, R3): the
     running answer has ended, so either both nodes
     give fresh answers or one of them no longer has a latest `A`. So a
     real conflict is declared one round later when the running answer is
     `A`: on both samples `A`, or, when the node that answered before is
     itself `pending` then, by the out-of-step test of 3.1, so two slow
     nodes out of step end in a declared conflict, not in a flip between
     them; when the other node's request fails then, rule 2 serves the
     node that answers. When the running answer ends in a
     failure no conflict is declared and rule 2 keeps the node that
     answered (5.2; O5 item 38). This rule is first match:
     every case of two nodes `ACTIVE` with a latest `A` ends here, and
     while it matches, rules 2 to 5 are not consulted and the hold of R14
     bounds nothing (R14).
  2. One node `ACTIVE` with a latest `A` (the only one; two end in rule 1)
     -> `Resolved(it)`. A second node `ACTIVE` without a latest `A` beside
     it is a suspect on its way out and does not count (SC12, SC56, SC63;
     agent default, O5); in an unbroken run of conflict rounds, a node that
     claims activity is never passed over this way (rule 1, R30).
  3. One node `ACTIVE` without a latest `A` (a suspect), no other `ACTIVE`,
     and it is the previous target -> `Resolved(it)`. This is the fall
     tolerance: a target that reads `N` is still dialled for up to `fall`
     - 1 rounds, one round at defaults (agent default, O5). A lone suspect
     that is not the previous target is passed over, and the result falls
     to rule 5 (agent default, `design.md` E62).
  4. Two nodes `ACTIVE`, neither with a latest `A` -> the previous target
     if it is one of them, else `Unresolved(signal-lost)` (agent default,
     O5).
  5. No node `ACTIVE`, or only a suspect that rule 3 passed over: if the
     previous target is `UNKNOWN` and its hold runs (R14) -> `Held(it, end
     of hold)`; else if every node is `NOT_ACTIVE` or `EXCLUDED` ->
     `Unresolved(none-active)`, at once, no hold; else
     `Unresolved(signal-lost)`. A suspect that was passed over is still
     `ACTIVE`, so with it the result is `Held` or `signal-lost`, never
     `none-active`.
- R14 The hold of a silent target (`resolution.hold`, 15 s; the one grace of
  H31, whose key also times the conflict hold of R30). It starts when the
  target leaves `ACTIVE` to `UNKNOWN` (every sample of the fall window was
  `U`), and is counted from the tick of the round that carried that verdict:
  it ends at that tick + `hold`, whenever the round is published. It
  belongs to the target only: a node that is not the target (the previous
  target of R13, the node of the site's last `Resolved` or `Held` result,
  `design.md` E33) when it leaves `ACTIVE` for `UNKNOWN` starts no hold
  (SC71: a1 at 9; agent default, `design.md` E62). It ends
  earlier when the target answers `N` (it becomes `NOT_ACTIVE`), when
  another node of the site is confirmed `ACTIVE`, that is `ACTIVE` with a
  latest `A` (a suspect does not end it; E62), or when the target is
  confirmed `ACTIVE` again; while its site is in a run of conflict rounds
  (R30 point 5), another node's being `ACTIVE` does not end it. At its end:
  `Unresolved(signal-lost)`, in force for new connections from the deadline
  itself (R24). It applies only to a target that went silent: a target that
  reads `N` is never held (R13 rules 3 and 5), a conflict is held by R30,
  not by this rule (in an HA conflict this hold bounds nothing, R13 rule 1;
  a hold that ended at or before the declaring round bounds nothing either;
  for a VPN the held site's own running hold still bounds the conflict
  hold, R30 point 4), and a VPN that reads other than `Up` is refused at
  once (R21). Keeping VPN
  readings when only the VPN list is unreadable is R29, not the hold (agent
  default, O5).
- R15 Standby node: the other node of the site, `NOT_ACTIVE`, while the site
  has a `Resolved` or `Held` node. `UNKNOWN` and `EXCLUDED` nodes are not
  standby (agent default, O5). A site in an HA conflict round (R13 rule 1),
  held or refused, has no standby node (R30 point 7).
- R16 removed 2026-12-17: the role grace (one grace, H31); kept VPN
  readings are R29.
- R29 Kept readings. A node's readings are current in a round when its P2a
  answered in that round. Otherwise its last readings stay in force while
  the node is its site's resolved node (Resolved, a suspect included, or
  Held), and until their end: the tick of the last round in which they
  were current + `fall * interval + hold` (21 s), stored in that round
  with the values in force then, which a reload can lower to the new
  formula but never raise (R27, `design.md` E38); then, or when the node
  stops being the resolved node, the site's value is `none`; its kept
  readings then end for good and are not in force again if it becomes the
  resolved node again; while the site is in an HA conflict the end waits
  for the first result outside the conflict. With a silent
  node they end with the hold (TM3; a reload that raises `hold` lengthens
  that hold, R27, but not the readings, SC70) when P1's last `A` and the
  last good VPN list fell in the same round; when the VPN list had no
  answer in the round of P1's last `A` (it was `pending` there, in its
  first slow round, or failed), its last good round is one interval
  earlier, so the readings, and the VPN route with them, end one
  interval before the hold: 15 to 18 s after the event instead of 18 to
  21 s. With only the VPN list unreadable they end at TM11. A kept `Up`
  counts as `Up` in R21 for as long as it is kept (agent default, O5). A
  node of an HA conflict keeps its readings in the same way for R21 rule 1,
  whether or not it is the resolved node (R30 point 9).
- R17 The mate's view. What a node's P1 reply says about its mate (its
  own-role virtual router, for example `Mate Active`, F-H8) is shown in
  `/status` and logged; it is not used for routing in v0.1.0. Using it as
  a stand-in sample for a node whose SEMP fails is a later change, after
  capture C7 (U25) (agent default, O5).
- R18 Consistency checks (logs and metrics only): SEMP failing on every
  node -> one ERROR `semp-outage`, with the failure classes; two nodes of
  a site reporting the same `active-standby-role` -> ERROR "two
  configured nodes answer as one broker"; the cross-checks of 2.4:
  "`show redundancy` says `Local Active`, the VPN reads `not-up`" (a
  `Standby` reading does not count) is logged once as WARN when the state
  begins and once as INFO when it ends, feeds a metric, and never
  escalates to ERROR, because the route's reason `vpn-not-up` already
  reports it; the real contradictions (`show redundancy` says not active
  while a VPN reads `Up` or `Standby`; two nodes of one site read `Up`)
  are a WARN, then an ERROR after `fall` rounds in a row;
  `redundancy-status` is never used (M4, M9).

### 3.5 VPN value

- R19 Where values come from. The value of a VPN at a site is the reading of
  the site's resolved node in its own reply (R29): current or kept. The
  default route (default slot) dials a node only if P1 resolves it as its
  site's active node and its own VPN reads `Up`; the standby slots dial
  nodes that read `Down` or `Standby` by design (R23). Readings of the other
  nodes are not used for routing, except that a node of an HA conflict keeps
  a DR conflict alive (R21 rule 1); they are shown in `/status` and feed the
  cross-checks of 2.4. On a one-node site the resolved node is its only node
  (M4, M9).
- R20 Value of one reading: `Up` -> `Up`; `Standby` -> `Standby`; `Down`,
  `Disabled`, `Unconfigured`, any other text, or absent from a complete
  reply -> `not-up` (the text and any `down-reason` go to the detail,
  never parsed). No reading -> `none`. `operational` is never used (M8).
- R21 VPN result over the two sites, first match (a value kept by R29
  counts like a current one):
  1. `Up` at both sites, current or kept. A site whose result is
     `Unresolved(ha-conflict)`, or `Held` by R30, while its conflict episode
     is open, counts as `Up` here when a node of its conflict reads the VPN
     `Up`, current or kept for at most 21 s after the tick of its last
     current round (R29; R30 point 9) -> the conflict hold of R30: while the
     VPN has a held picture and the round's tick is before the episode's
     deadline, the held active site and standby site, marked conflict-held,
     with the deadline; else `dr-conflict` (H34). The hold is granted only
     if the VPN was seen settled in its present run of dial results (R30
     point 2, H41): some round whose result for that VPN was a dial at
     one site while the other site's value came from a current reading of
     that round (not a kept one, not `none`) that is not `Up`. Otherwise
     `Up` at both sites is `dr-conflict` at once. The detail says "two
     active sites, or a VPN not replicated at either; see `pinned_site`",
     names any value that is kept and, while held, the held site and the
     deadline.
  2. `Up` at exactly one site -> that site is the active site; the other
     is the standby site when its value is `Standby`.
  3. No `Up`, and a site's value is `none` -> the reason of that site: its
     site result's reason when it is `Unresolved`, else `signal-lost` (a
     resolved node without a reading). When both sites are `none` with
     different reasons, the first in the order `ha-conflict`,
     `signal-lost`, `none-active`; the detail names both (agent default,
     O5). When the other site's value is `not-up`, the result is still
     the `none` site's reason, and the detail names the `not-up` reading
     too.
  4. No `Up`: `Standby` at both sites -> `none-active`; else `vpn-not-up`.
     At once, no hold.

  Removed 2026-12-17: the rule that preferred a current `Up` over a kept
  one. It let a real two-actives state be served, and flap, in every round
  in which one site's VPN list was pending or failed.
- R22 Pinned VPN (`pinned_site`, carried over from `design.md` 4.6): the
  active site is the pinned site and no conflict is possible; its value
  there must be `Up`, else `vpn-not-up` (`none` -> R21 rule 3). The other
  site's readings of the VPN are shown in `/status` but not used for
  routing, and the cross-checks of 2.4 apply to the pinned site only. A
  standby slot that the pinned site can never provide (`standby/*`, and
  `active/standby` when the pinned site has one node) is a load error;
  otherwise a missing standby node gives `standby-unavailable` (R23 row 6)
  (`design.md` E30).

### 3.6 Connections

- R23 Route outcome, first match:

  | # | Condition | New connection |
  | --- | --- | --- |
  | 1 | warm-up (R26), or the route's VPN was added by a reload and no round has been published since (R27), and the route's outcome is not a dial (rows 2 to 6 would refuse it) | reset: `starting`, whatever the reason of those rows |
  | 2 | VPN result `dr-conflict` | reset: `dr-conflict` |
  | 3 | VPN result has no active site (R21 rules 3, 4) | reset: that reason |
  | 4 | the slot needs the standby site and there is none | reset: `standby-unavailable` |
  | 5 | the chosen site's result is `Unresolved(r)` | reset: `r` |
  | 6 | the slot needs the standby node and there is none (R15) | reset: `standby-unavailable` |
  | 7 | `Resolved(n)` | dial `n`; with a kept reading, until it ends (R29), and during a VPN conflict hold until its deadline (R30), whichever is first (R24) |
  | 8 | `Held(n, until)` | dial `n` until `until` (R14 or R30), the end of its kept reading or the deadline of a VPN conflict hold, whichever is first (R24); a `standby/*` slot also carries the `until` of a `Held` active site (see below) |

  Row 1 applies to every route and is judged per route: during warm-up
  every route whose outcome is not a dial resets with `starting`,
  whatever its reason would otherwise be (`dr-conflict`, `vpn-not-up`,
  ...); a route that already resolves to a dial is served. After warm-up
  the real reason is used (agent default, O5). Rows 2 and 3 apply to every
  slot bound to a VPN, the standby slots included: the active site must
  be known to know which site is the standby. A `standby/*` slot also
  carries the `until` of a `Held` active site, and a kept result whose
  active site's value is not `Up` refuses every slot with `signal-lost`
  until the next round; exception: a conflict-held result whose held
  active site is in an HA conflict (R30 point 9). A `standby/*` slot does
  not dial either once the kept reading of the standby site has ended:
  `signal-lost` until the next round, then `standby-unavailable`; exception:
  a conflict-held result whose standby site is in an HA conflict. In `dr`
  mode row 5 is
  reached by a VPN-bound slot only during a DR conflict hold whose held
  site is `Unresolved(ha-conflict)` (R21 rule 1, R30 point 9): the route
  resets with `ha-conflict`; otherwise a site whose value is `Up` or
  `Standby` has a resolved node. Row 5 applies to `ha` mode and to
  named-site routes.
  The `Up` gate of R19 on the target node itself applies to the default
  slot only: the standby slots exist to reach nodes that do not serve the
  VPN (`design.md` 5). In rows 7 and 8 a standby slot dials not the
  site's resolved node but its own node: `active/standby` and
  `standby/standby` the standby node of R15, `standby/active` the
  standby site's resolved node; their own VPN reading is not checked
  (agent default, O5). The row 8 deadline still applies to them, since a
  standby node exists only while its site has a resolved node. In `ha`
  mode, and for a route that names a site (it carries no VPN), rows 1 and
  5 to 8 apply. During a VPN conflict hold (R30) the VPN result is the
  held picture, so rows 2 and 3 do not apply and every slot, the standby
  slots included, follows that picture; from the deadline row 2 applies.
  The default slot still dials only a node whose own reading is `Up`
  (R19): when the held active site counts `Up` only through the other
  node of its HA conflict (R21 rule 1), the route resets with
  `ha-conflict`. During an HA conflict hold the site is `Held` by R30
  (rows 5 to 8) and has no standby node (row 6).
- R24 Deadlines. Every new connection compares with the clock the
  deadlines its route rests on: the hold of a silent target (R14), the
  conflict hold (R30) and the end of a kept reading (R29); a slot of a VPN
  rests on the VPN's active site whatever site it dials. A route past
  one of them resets even before the next round is published, with the
  cause of the deadline that passed: `signal-lost` for R14 and R29,
  `ha-conflict` or `dr-conflict` for R30; on a tie the conflict reason
  (agent default, O5 item 29; `design.md` E42).
- R25 Refusal and established connections. A refusal accepts and resets at
  once (H23). The proxy never closes an established connection because of a
  routing change or a conflict, during the conflict hold or after it (H6,
  H22, H34). A broker may close it (F-D5, U14); a dead peer is closed by
  keepalive and the user timeout (H21).
- R26 Warm-up. For the first `max(rise, fall)` rounds (two) a route whose
  outcome is not a dial resets with `starting` (R23 row 1); the proxy
  reports ready (`/readyz`) when warm-up ends (agent default, O5). Before
  the first round is published every route resets with `starting`; the
  validity backstop of R28 applies from the first publication on. Warm-up
  counts published rounds, watchdog rounds included (`design.md` E32).
- R27 Reload. Unchanged nodes keep their state. A node whose identity (site,
  name, host, probe host, schemes, ports; `design.md` E29) changed starts
  `UNKNOWN` with no previous target: a route that pointed at it resets with
  `signal-lost` at once and is never held -- with `ha-conflict` instead
  while its site is in a run of conflict rounds and it and the other node
  both claim activity (R30 points 5 and 6). A changed `hold` applies to a
  hold of R14 that still runs at the commit, judged with the `hold` in force
  until then (start plus the new value; one that has run out by the clock
  has ended and is not revived), and can shorten an open
  conflict episode's deadline, never lengthen it; a changed `fall`,
  `interval` or `hold` can lower a node's claim end and the end of a kept
  reading (R29), never raise them; episode state is kept across a reload,
  and a held node whose identity changed is no longer a held target (R30
  point 6). A changed credential file is re-read; any reload ends every
  SEMP backoff (R6). On commit every route of the new table is re-evaluated
  against the kept state and published at once, without waiting for the
  next round. The re-evaluation is not a round. A site or VPN whose inputs
  the reload did not change keeps the result of the last round, a running
  conflict hold with its deadline included; one whose inputs changed and
  that meets a conflict is refused at once, whether or not an episode is
  open (R30 point 6). A site or VPN that is computed again also loses the
  mark of R30 point 2: a later conflict of the changed pair is held only
  once the pair was seen settled again (H41). A VPN added by the reload
  has the value `none`; its
  routes reset with `starting` until the first round after the reload has
  been published, then follow the rules (`signal-lost` if it still has no
  reading). A route added over an existing VPN follows R23 at once. A
  reload never re-enters warm-up (R26). A reload committed before the first
  round takes effect in full, `pinned_site` included. A changed `interval`, `rise`,
  `fall` or `semp.timeout` is applied as `design.md` 7 states (E38).
- R28 Backstops. If no round result arrives within `(fall + 1) * interval`
  (9 s), a watchdog feeds rounds in which every node is `U`; every
  published state is valid for `(fall + 2) * interval` (12 s), after which
  every route resets with `signal-lost` (`design.md` 4.2, 4.9; agent
  default, O5). A reload that raises the product raises the end of the
  running state with it, counted from its publication; it never lowers it
  and never revives a state that has run out (E38). The sample the watchdog sets for a node whose round did
  not complete counts as a failed `U`: it resets a rise run and counts
  toward a fall run; it is not `pending`.
- R29 Kept readings: stated in 3.4, after R16 and before R17.
- R30 The conflict hold (H34). A conflict -- two nodes of one site that
  report active (R13 rule 1, `ha-conflict`) or two sites that read a VPN
  `Up` (R21 rule 1, `dr-conflict`) -- is not refused at once: the
  originally active target keeps new connections for `resolution.hold`
  (15 s), then new connections are refused (H34). Established connections
  are never closed (R25). This rule is a safety net, not a designed
  operating mode (H40): the brokers decide among themselves who serves, a
  node that answers active has been given activity, and two active nodes
  at once is not a situation the proxy is designed to arbitrate. When two
  nodes give fresh `A` answers all the same, the proxy fails closed: the
  node served last is held for `hold`, then `ha-conflict`; with nothing
  served before, as at a start, the conflict is refused at once (SC65).
  The hold is for a pair that the proxy has seen as active and standby:
  a conflict of a pair it has not seen so is refused at once too (H41,
  point 2).
  It is judged per site for an HA conflict and per
  VPN for a DR conflict:
  1. Episode. An episode opens at the tick of the first conflict round when
     none is open; its deadline is that tick + `hold`. It closes in the
     first published round without the conflict whose tick is at least
     `hold` after the tick of its last conflict round, once at least `fall`
     rounds without the conflict have been published since that round (15 s,
     five rounds, at defaults). An HA conflict starts, and returns inside an
     open episode, only by the standard test of R13 rule 1 (two nodes
     `ACTIVE`, each with a latest `A`, on fresh answers, H38); the kept
     claim only sustains an unbroken run (point 5). An inconclusive round
     counts as a round without the conflict but never closes an episode;
     the close waits for the next round (O5 item 38). A conflict that
     returns while the episode is open keeps the episode's deadline. What
     this guarantees: one hold per episode, so a conflict that comes and goes
     within `hold` is held once. What it does not: a conflict that no round
     sees for `hold` between two bursts is a new conflict and gets a new
     hold (O5 item 31), when its pair is seen settled then (point 2).
  2. Held target. The target of the result published last before the run of
     conflict rounds, on two conditions: that result was a dial, and the
     pair -- the two nodes of the site, or the two sites of the VPN -- was
     seen settled in the present run of dial results (H41, `design.md`
     E64). The target is, for a site, the node n of its `Resolved(n)` or
     `Held(n, until)`; for a VPN its active site together with its standby
     site (R21 rule 2), the whole previous picture, so the standby-site
     slots keep their site. For a conflict that returns while the episode
     is open: the result published last before it returned (a reload's
     re-evaluation included), which the normal rules decided between the
     runs, so the held side can move within one episode (O5 item 30); the
     two conditions apply to a return as to an opening.
     Seen settled, for a site: some round of the run had a dial result
     (`Resolved` or `Held`) while another node of the site gave a fresh
     `N` in that round -- an `N` sample of that round; not an `X`, a
     failure or a running answer, and not the `N` of the dialled node
     itself. The run of dial results begins with the first `Resolved`
     after a start, after a change of the site's identity (a reload that
     adds, removes or changes a node of the site, point 6), or after an
     `Unresolved` result, and it ends with an `Unresolved` result of any
     reason. For a VPN: some round whose result for that VPN was a dial at
     one site -- a result that names an active site: R21 rule 2, a held
     picture, or R22 -- while the other site's value came from a current
     reading of that round (not a kept one, not `none`) that is not `Up`.
     Its run begins with the first such result after a start, after a
     reload that computes the VPN again (point 6), or after a refusal,
     and ends with a result that names no active site, a refusal of any
     reason. The condition is about the pair, not about the rival or the
     target: once seen, it holds through `Held` results, through an H40
     switch (R13 rule 1) and through any other change of the target
     inside the run. A watchdog round (R28) has no answers and no current
     readings, and a reload's re-evaluation is not a round (point 6):
     neither makes a pair seen settled.
     There is no held target when no round was published yet, when that
     result was a refusal of any reason (a reload's re-evaluation
     included, point 6), when the pair was not seen settled in the run,
     when the VPN was added by a reload (R27), or when the held node's
     identity changed on reload. A reload's re-evaluation
     that computes the site or VPN again and refuses the conflict clears
     the held target of an open episode; one that publishes a kept hold
     past its lowered deadline as `Unresolved` does not (point 6). This is
     deliberately narrower than the previous target of R13 rules 3 to 5
     (`design.md` E33), which survives `Unresolved` results: a conflict is
     held only for a target that was being served when it began, in a
     pair that the proxy has seen as active and standby. What the second
     condition gives: when two nodes are confirmed one round apart at a
     start, the first is served for one round and the conflict that the
     second's confirmation declares is refused at once (SC65); a node
     that was unreachable for the whole run, never a fresh `N`, and then
     answers active is refused at once too (SC65 variant C, SC66, SC67,
     and SC27 for a node changed by a reload), and so is a site whose
     first current reading of the VPN beside the other site's dial is
     `Up` (SC35, SC39); a standby that answered `N` even once in the run,
     or a site read once as other than `Up`, gives the hold as before, so
     nothing changes where the standby answers in every round (SC12,
     SC36).
  3. Result. In a conflict round whose tick is before the deadline, with a
     held target: the site result is `Held(n, until)` with the cause
     `ha-conflict` (R13 rule 1); the VPN result is the held picture,
     marked conflict-held, with the deadline. Otherwise -- no held target,
     or the tick at or after the deadline -- `Unresolved(ha-conflict)` or
     `dr-conflict`, at once. A conflict round of a pair that was not seen
     settled before it (point 2) is never a dial. Between rounds the
     deadlines are enforced per
     new connection by the clock (R24). A conflict that ends on an answer
     (a node of the conflict reads `N`, or a site's current reading is
     other than `Up`) is served at once by the normal rules, also after
     the deadline: answers that alternate give alternating dial and
     refusal, as before H34 (no hysteresis; O5 item 36).
  4. Lower deadlines. For a VPN the held picture keeps every other rule:
     R23 rows 5 to 8 on the held site, that site's own hold of R14 when its
     node went silent, and the end of a kept reading (R29). The conflict
     hold never outlives them, so new connections can be refused before
     the deadline when the held site is itself silent (SC34; O5 item 35).
     For a site the conflict deadline governs: while R13 rule 1 matches,
     `until` is the deadline and the hold of R14 bounds nothing (R14); a
     held node that goes silent keeps the conflict going for as long as it
     and the other node claim (point 5; SC68). The hold also ends with the
     conflict: a round without the conflict follows the normal rules (for
     example the other site once a lost site's kept `Up` has ended).
  5. The kept claim. In an unbroken run of conflict rounds of a site --
     from the round in which the standard test of R13 rule 1 declares or
     brings back the conflict, while every round published since was a
     conflict round (a reload's re-evaluation is not a round, point 6) -- a
     node claims activity while its latest answer (`A`, `N` or `X`;
     failures, rounds without an attempt and `pending` are passed over) is
     `A` and its claim end, that `A`'s tick + `fall * interval + hold` (21
     s; point 6 for a reload), is after the round's tick, whatever its
     verdict (`ACTIVE`, `UNKNOWN`, or not confirmed again after a reload):
     the HA mirror of a kept `Up` (R29). Two claiming nodes keep the run
     going (R13 rule 1). The claim only sustains a run: once a round
     without the conflict is published, a claim alone never brings the
     conflict back (point 1). A node that reads `N` stops claiming at once,
     and a later failure does not bring the claim back. A node whose
     identity changed on a reload during the run keeps the claim it had
     until its first answer, never beyond its claim end. An
     `Unresolved(ha-conflict)` result clears the site's previous target
     until the next `Resolved`, so R13 rules 3 to 5 cannot hand the old
     node out again (`design.md` E33; conservative, intended). So after the
     deadline no rule dials a node of the conflict while both claim; an
     unread node keeps the run going until its claim end, and an SEMP
     failure renews no hold while the episode is open (until `hold` after
     the last conflict round); later, the residual of point 1, which
     point 2 bounds: a node that gave no `N` since the refusal gives no
     new hold (SC66 to SC68). A failed node never starts a conflict or
     brings one back,
     whatever the other node's verdict and whatever `rise`, also in the
     tail of an open episode: after its last `A` it is `pending` for one
     round at most and then fails (never two `pending` rounds in a row,
     R3, except across a ticker restart on reload, `design.md` E38, where
     a request in flight can leave a node `pending` until its timeout), so
     it gives no fresh answer again (R13 rule 1, H38). A takeover answered
     by a node that is `ACTIVE` while the failed node's request is
     `pending` makes an inconclusive round, in which the node that
     answered `A` is served at once (R13 rule 1, H40); once the failed
     node's request has failed, R13 rule 2 keeps the node that answered
     (SC64, SC71). Two fresh `A`
     in one round mean that each node was active when its request started
     (TM1). With answers counted one round late (R3) the two starts can be
     one interval apart, so a node still `ACTIVE` that takes over between
     the other's late reply and the next tick (up to 1 s with answers of 2
     to 3 s) meets the test. After a crash this needs a takeover within
     that second; after a controlled release the conflict ends at the
     releasing node's next answer. Were a reply to reflect a state later
     than its request's start, a node that turns active would still not be
     confirmed by an `A` in the round of the failed node's last `A`
     (`rise` >= 2, 3.9). The cost: if the original node dies during an
     overlap, the survivor is served only from 21 s after the dead node's
     last `A` (SC68; O5 item 34); a real conflict whose running answer
     ends in a failure is not declared (5.2; O5 item 38).
  6. One key and reload. `resolution.hold` times this hold and the hold of
     R14; `hold: 0s` turns both off: a conflict is then refused in the round
     that declares it, its episode closes after `fall` rounds without it,
     and the kept claim (point 5) still lasts `fall * interval` (6 s) after
     a node's last `A`, where before H34 an unread node ended the conflict
     in the next round. A reload keeps episode state while the site or VPN
     exists. A changed `hold` can shorten an open episode's deadline, never
     lengthen it: the new deadline is the earlier of the current one and the
     opening tick + the new `hold`, and a deadline that has passed stays
     passed. Nor does a reload lengthen a running claim: each node keeps its
     claim end, set at each `A` to that `A`'s tick + `fall * interval +
     hold` with the values in force at that tick; a reload that changes
     `fall`, `interval` or `hold` lowers it to the `A`'s tick + the new
     `fall * interval + hold` when that is earlier, and never raises it;
     the end of a kept reading follows the same rule (R29). A reload's
     re-evaluation (R27) is not a round: it never starts, continues or
     breaks a run of conflict rounds, never opens or closes an episode, and
     counts neither as a round with the conflict nor as one without it;
     only a changed `hold` moves an episode's deadline, and only earlier.
     It has no samples of its own and judges no fresh answers: a site it
     computes again has a node that is new, changed (`UNKNOWN`) or gone, so
     outside a run it never has two nodes `ACTIVE` with a latest `A` (R13
     rule 1). A site or VPN whose inputs the reload did not change (for a
     site its nodes and their identity; for a VPN the resolved node of each
     site and its identity, the nodes of an HA conflict at either site
     (point 9), and its `pinned_site`) keeps the result the last round left
     it, a `Held` or a conflict-held picture with its deadline included (a
     changed `hold` applies to the deadlines as R27 states; a kept `Held`
     or conflict-held picture whose deadline is then at or before the
     commit is published as `Unresolved` with the reason of its cause, or
     for a VPN refused with it, as `design.md` E35 does for a round): an
     unrelated reload never cuts a running conflict hold short or makes it
     flap. A site or VPN whose inputs changed is computed again; when that
     meets a conflict it is refused at once, whether or not an episode is
     open, and an open episode keeps no held target until a return sets one
     (point 2): for example a node of the site whose identity changed while
     both nodes claim (point 5), or `pinned_site` removed while both sites
     read the VPN `Up`. The next round then applies this rule as written; with
     no episode open it opens one with nothing held. The mark of point 2
     follows the same split: a site or VPN that keeps its result keeps
     its mark, and a kept hold that is published as a refusal past its
     lowered deadline ends the run of dial results and clears it; a site
     or VPN that is computed again loses it, since it is no longer the
     pair that was seen, whatever the re-evaluation gives. A
     re-evaluation never sets the mark: the next round in which the other
     node answers `N`, or the other site has a current reading other than
     `Up`, beside a dial sets it again. A reload never opens
     an episode, lengthens an episode's deadline, a claim or a kept
     reading, or holds through the operator's own change (R27; SC70; O5
     item 37).
  7. Standby slots. An HA conflict round, held or refused, leaves the site
     without a standby node (R15), so during the hold a slot that needs one
     resets with `standby-unavailable` (R23 row 6). During a DR conflict
     hold the slots follow the held picture. A pinned VPN never conflicts
     (R22).
  8. Visibility. An ERROR at the opening of an episode and at each return
     of the conflict within it, naming the held target and the deadline, or
     saying that nothing is held, and, when a target was being served but
     the pair was not seen settled (point 2), that this is the reason, so
     that the missing hold is explained: the held target then reads
     "none: refused at once, the pair was not seen as active and standby";
     one WARN per episode, in the first
     conflict round whose tick is at or after the deadline in which the
     episode has a held target (also when the conflict was absent at the
     deadline and returns later, and when only a return set the held
     target); one INFO when the episode closes; `/status` shows the hold
     with its cause and deadline (`design.md` 9, E43).
  9. HA and DR at once. A site in an HA conflict keeps a DR conflict
     alive: R21 rule 1 counts it `Up` when a node of its conflict reads the
     VPN `Up`. During a DR conflict hold whose held site is
     `Unresolved(ha-conflict)`, the route resets with `ha-conflict` (R23
     row 5; SC69).
  Figures: TM6 (declared) and TM12 (refused). Agent defaults within H34,
  H38 and H41: O5 items 29 to 39.

### 3.7 Timing defaults and derived figures

Defaults: `interval` 3 s (at least 2 s); `rise` 2 (at least 2); `fall` 2; `hold`
15 s; `semp.timeout` 3 s (at most 2 x `interval` - 1 s); `limits.dial_timeout`
5 s; round close `interval` - 1 s = 2 s (R2). `fall` 2 and `semp.timeout`
3 s are the human's (H39, 2026-12-20; they were 3 and 5 s).

Convention: t = 0 is the event, taken just after a round, so rounds fall at
3, 6, 9 and so on. An event just before a round shortens each figure by up
to 3 s; that is the range given. Times are tick times (R2, R14). Figures
assume fast SEMP (answers well under 2 s, as measured: M6, M11) unless
they say otherwise.

| Id | Figure | Value | Derivation |
| --- | --- | --- | --- |
| TM1 | A node that turns active is confirmed | 3 to 6 s after it turns active with fast SEMP; 6 to 9 s with answers of 2 to 3 s (more than 2 s, under the 3 s timeout) | two `A` samples: rounds at 3 and 6; with 2 to 3 s every answer counts one round late (R3, R10, SC21). The 6 to 9 s assume that a reply reflects the broker's state when the request started; if it reflects the state at reply time, about 3 to 7 s |
| TM2 | A node that stops answering `A` leaves `ACTIVE` | always at the tick of its last `A` + `fall` x `interval` (6 s); from the event 3 to 6 s with fast SEMP; with answers of 2 to 3 s about 3 to 7 s for a node that dies and 6 to 9 s for one that answers `N` (each answer counts one round late) | two `N` or `U` samples after the last `A` (`pending` included): rounds at 3 and 6 |
| TM3 | The hold ends (R14) | always at the tick of the target's last `A` + 21 s; from the event 18 to 21 s with fast SEMP, about 18 to 22 s with answers of 2 to 3 s | the tick of the verdict (TM2) plus 15 s |
| TM4 | removed 2026-12-17: the role grace ends (one grace, H31) | | |
| TM5 | A VPN status change is seen | 0 to 3 s; 3 to 6 s while SEMP takes 2 to 3 s | next round; with slow SEMP the request running at the change may report the old status, and the next one, started at the following tick, counts one round late (R3) |
| TM6 | Conflict declared | `ha-conflict` 3 to 6 s after the second node claims activity (TM1; from its first `A` for a node still `ACTIVE`, which needs no confirmation); when one node's answer in that round is still running the round is inconclusive: the node that answered `A` is served at once (H40) and the next round decides (R13 rule 1, R3; SC12): the conflict is declared one round (3 s) later when the running answer is `A`, with the node served last as the held target; when it ends in a failure no conflict is declared and R13 rule 2 keeps the node that answered (SC71, 5.2); `dr-conflict` 0 to 3 s after the second site's resolved node reads `Up`, or, for a returning node, from its confirmation: at the earliest 3 to 6 s after it can first answer (SC35) | TM1 for the second node, plus one round when the other node's answer is `pending` then and ends in `A` (fresh answers, H38); one round for a VPN reading |
| TM7 | Start | first route resolved after the round at 3 s (3 to 5 s); warm-up ends with the same round (3 to 5 s); `starting` lasts 3 to 5 s; with answers of 2 to 3 s the first route resolves after the round at 6 s (about 8 s), and routes reset with `signal-lost` from the end of warm-up (about 5 s) until then (SC21) | rounds at 0 and 3 give two `A`; two warm-up rounds at 0 and 3; each round closes at most 2 s after its tick (TM8) |
| TM8 | Publication lag | up to 2 s after the tick | a round with a silent node closes at tick + 2 s (R2); the hold and kept-reading deadlines are absolute (R24) |
| TM9 | Backstops | 9 s, 12 s | R28 |
| TM10 | Failure window of new connections in a crash (5.2) | from the crash until the new node is confirmed, K + 3 to K + 6 s, for any K: dial failures until the new node is confirmed or the hold ends (18 to 21 s), whichever is first; immediate resets (`signal-lost`) from the end of the hold if the new node is not confirmed by then | TM3 for the change of mode; TM1 counted from the takeover |
| TM11 | A kept VPN reading ends (R29) | 21 s after the tick of the last round with a good reply; 18 to 21 s after the list stops answering; 15 to 18 s when the list had no answer in its last round before that (`pending`, its first slow round) (R29) | last good round 0 to 3 s before the event (3 to 6 s when the round before the event had no answer), plus `fall * interval + hold` = 21 s |
| TM12 | Conflict refused (R30) | `ha-conflict` `hold` after the declaration (TM6): 18 to 21 s after the second node claims activity with fast SEMP; with slow SEMP, TM1's confirmation time plus at most one round (when the running answer is `A`), plus `hold`; when the running answer ends in a failure no conflict is declared and R13 rule 2 keeps the node that answered (5.2); `dr-conflict` 15 to 18 s after the second site's resolved node reads `Up`, or, for a returning node, `hold` after the declaration (TM6; at the earliest 18 to 21 s after it can first answer); at once (TM6) when there is no held target: nothing was served before, or the pair was not seen settled (R30 point 2, H41) -- at a staggered start one round (3 s) after the first node or site is served (SC65), and for a returning node whose VPN reads `Up` from its confirmation when the VPN was not seen settled (SC35); at TM6 with `hold: 0s`; an unread node of the conflict keeps it refused until its last `A` + 21 s (SC66 to SC68) | the tick of the declaring round (TM6) plus `hold`, in force from the deadline itself (R24); one hold per episode, which closes `hold` after its last conflict round (R30 points 1 and 5) |

K is the real HA takeover time after a crash. It is documented at about
30 s (F-H10); the human states it is "much shorter in practice" (H31); it
is not measured (C10, U26). With K = 30 s new connections fail from the
crash until 33 to 36 s.

### 3.8 Load

Per replica and round: `ha` mode 2 SEMP requests; `dr` mode with four
nodes 8 SEMP requests (P1 and P2a). Each replica polls on its own (H25).
With SEMP v1 measured at 0.13 to 0.39 s, once 0.89 s, on idle brokers (M6,
M11), the requests of a round are expected to run in parallel and fit
well inside 3 s; that is an expectation, not a measurement.

### 3.9 Config keys these rules use

- `probes.interval` 3s, range 2s..60s (R2; the minimum was 1s).
- `probes.rise` 2, range 2..10 (R10; the minimum was 1). Since H38 a
  failed node's `pending` round never starts a conflict at any `rise` (R13
  rule 1); `rise` >= 2 stays as a floor: a node that turns active is
  confirmed only in a round after its first `A`, so even a reply that
  reflected a state later than its request (TM1) cannot put a dead node's
  last `A` and a new node's confirmation in one round (R30 point 5). `1`
  is refused by `check-config` and load, naming the key. `probes.fall` 2,
  range 1..10 (R10; the default was 3, H39).
- `probes.semp` is required in every mode with both credential files
  (H30); its `enabled` key goes. New `probes.semp.timeout` (3s, 1s..30s,
  and at most 2 x `probes.interval` - 1 s; may be above `interval`;
  `check-config` and load refuse a larger value, naming both keys, R3;
  the default was 5s, H39).
  With `interval: 2s` the bound is 3 s, which the default timeout of 3s
  meets; a larger timeout is refused at load with an error naming both
  keys and both values.
- `resolution.hold` 15s (range 0..10m): the hold of a silent target
  (R14) and the conflict hold (R30); `0s` turns both off. A reload can
  shorten an open conflict episode's deadline, never lengthen it (R30
  point 6).
- `vpns[].pinned_site` (optional, a declared site; R22), as in
  `design.md` 3.
- Removed: `probes.timeout`, `probes.ha_signal`, the whole
  `probes.health_check` block with the health-check port (readiness is
  dropped, section 1), the `direct-active` and `guaranteed-active` paths
  (H32), `resolution.dr_role_hold` (H31), and `resolution.require_vpn_up`
  (agent default: `Up` is required by construction, R19). The round close
  of R2 is derived from `interval` and has no key.
- `check-config` refuses a config without the SEMP block or either
  credential file key in any mode; with `--files` it also refuses a
  credential file that does not exist or cannot be read (without the flag
  it may run where the secrets are not mounted). It prints, per mode, the
  requests asked per node and the derived figures (round close, time to
  leave `ACTIVE`, end of the hold, refusal of a conflict).

## 4. Scenario catalogue

Notation:

- Node cell: `P1 : verdict`. In tables that also show a VPN reading per
  node: `P1 / local-status : verdict`. P1: `A` (`Local Active`), `N`
  (another activity), `--` (no answer: a failure or `pending`), `401`,
  `TLS` (failure kind), `X` (role not Primary or Backup).
- VPN cell: `local-status` at site A / at site B, or the value (R20).
- New connection: `-> a1` (dialled to a1); `(held)` (route `Held`, R23);
  `dial fails` (a failed dial, 3.1: a dead host stalls the client for
  `dial_timeout`, 5 s, then `dial-failed`); `rejected` (the broker
  refuses the client: a standby node rejects clients, F-H10, a standby
  VPN rejects logins, F-D5; exact behaviour per protocol U5); `reset:
  reason` (refusal, R25).
- Established connections are untouched by the proxy unless a row says
  otherwise (R25).
- K: the real HA takeover time after a crash (TM10).

### 4.1 HA only (`mode: ha`; site A: a1 primary, a2 backup)

There is no VPN reading in `ha` mode.

SC1 Steady state. a1 is HA-active, a2 standby.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| every round | A : ACTIVE | N : NOT_ACTIVE | Resolved(a1), standby a2 | -> a1 |

- Operator: nothing. Rules: R8, R13 rule 2, R15.

SC2 Proxy start, no memory.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| before round 0 closes | - | - | none | reset: starting |
| 0 | A : UNKNOWN (one `A` of two) | N : NOT_ACTIVE (an `N` sets it at once) | none | reset: starting |
| 3 (to 5) | A : ACTIVE | NOT_ACTIVE | Resolved(a1) | -> a1; warm-up over, proxy ready |

- Active node dead at start: nothing to hold -> reset: `signal-lost` after
  warm-up until a node is confirmed.
- SEMP failing at start: both nodes stay `UNKNOWN` -> reset: `signal-lost`
  after warm-up until SEMP answers; then TM1.
- SEMP taking 2 to 3 s at start: SC21.
- Rules: R10, R13, R26; TM7.

SC3 Config reload.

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

- Listening sockets with an unchanged bind stay open; established
  connections stay. Rules: R27, R30.

SC4 Controlled failover: the operator releases activity on a1 at 0 (or a
redundancy switch); a2 takes over at T (not stated in the facts; capture
`ha-during-release`). Shown with T = 4 s.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 0 | release | | Resolved(a1) | -> a1 |
| 3 | N : ACTIVE* | N : NOT_ACTIVE | Resolved(a1) (fall tolerance) | -> a1, rejected |
| 6 | N : NOT_ACTIVE | A : NOT_ACTIVE (one `A` of two) | Unresolved(none-active) | reset: none-active |
| 9 | NOT_ACTIVE | A : ACTIVE | Resolved(a2) | -> a2 |

- a2 is confirmed 3 to 6 s after it takes over (TM1), that is T + 3 to
  T + 6 s after the release.
- a1 reads `N`, so it is not held: it stays the target as a suspect for
  one round, until 3 to 6 s after the release (R13 rule 3), and rejects
  new connections as a standby (F-H10). If a2 is not confirmed when a1
  leaves `ACTIVE`, the route resets with `none-active` from then until a2
  is confirmed (R13 rule 5), here from 6 to 9. Only with a takeover
  before the first round after the release is a2 confirmed in the round
  in which a1 leaves, and nothing is refused.
- Established on a1: whether the broker closes them on release is U14.
- Operator: INFO lines for verdicts, site result and target change.
- Rules: R10, R13 rules 2, 3 and 5; TM1, TM2. Unverified: U3, U14.

SC5 Activity given back to a1: SC4 with a1 and a2 swapped. Rules: R10,
R13; TM1, TM2.

SC6 Active node crashes; its host gives no TCP answer. a2 takes over at K.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 3 | -- (pending) : ACTIVE | N : NOT_ACTIVE | Resolved(a1) | -> a1, dial fails (from the crash at 0) |
| 6 | -- (timeout) : UNKNOWN | N | Held(a1, until 21) | -> a1 (held), dial fails |
| 21 | | | Unresolved(signal-lost) | reset: signal-lost |
| K + 3 | | A : NOT_ACTIVE (one `A` of two) | | as the row before |
| K + 6 | | A : ACTIVE | Resolved(a2) | -> a2 |

- New connections fail from the crash until a2 is confirmed (K + 3 to
  K + 6 s), for any K (TM10). Until the hold ends each dial goes to the
  dead a1, stalls for `dial_timeout` (5 s) and ends with `dial-failed`;
  after it the proxy resets at once with `signal-lost`. When a2 is
  confirmed before 18 to 21 s it ends the hold, and the `signal-lost` row
  does not occur. The hold changes only how a connection fails (5.2).
- a1's SEMP requests to a dead host run to the 3 s timeout: the round at
  3 is `pending`, and every round after it counts the timeout of the
  request before, both `U` (R3, R8), so a1 leaves `ACTIVE` at 6 (R10).
  The `pending` round at 3 keeps a1's latest `A` (3.1) and the timeout at
  6 is the second miss, so a1 is never a suspect. Rounds with a
  silent node close 2 s after their tick (TM8).
- Host up but broker process dead: SEMP gets `connect` refused at once, so
  a1 is a suspect at 3; same verdict times; dials fail at once instead
  of after 5 s.
- Established on a1: closed by keepalive and the user timeout (H21; U21).
- Operator: WARN probe failures; INFO hold start, target change; metric
  `dial_errors_total`.
- Rules: R3, R8, R10, R13 rule 5, R14; TM2, TM3, TM10.

SC7 Active node hangs: TCP may still be accepted, no reply. Same verdict
timeline as SC6 (`timeout` and `pending` are both `U`). Whether a hung
broker still accepts TCP connects, and whether its established connections
stay open at TCP level, is not known; the client APIs' keepalive (F-T7)
finds a dead session. Whether the broker's HA takes over a hung node is not
stated in the facts `[LAB]`; if it does not, new connections reach the
hung node until 18 to 21 s and reset with `signal-lost` after, until the
operator acts. Rules: R10, R13, R14; TM2, TM3.

SC8 Message spool down on the active node: P1 carries no spool field
(F-H7), so the activity is expected to stay `Local Active` `[LAB]`
(capture `ha-spool-down`) and nothing changes. Inference from F-H2 (the
broker's own Guaranteed check fails while the spool is down): Guaranteed
messaging on a1 fails at the broker; what still works is not stated.
Whether the broker fails over on a spool fault is not stated. Operator:
broker alarms; the proxy does not report the spool. Rules: R8.

SC9 Standby node down: a2 `--` -> `UNKNOWN` after two rounds (3 to 6 s).
The default route is unaffected; `active/standby` routes reset with
`standby-unavailable` (SC56). Operator: WARN, INFO. Rules: R10, R15.

SC10 Failed node returns as standby (after SC6): a1 boots and P1 answers
`N` (role `Primary`, activity not `Local Active`) -> `NOT_ACTIVE` at its
first answer (R10). a1 is the standby node again. No route change. Rules:
R10, R15.

SC11 Both nodes down.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 3 | -- (pending) : ACTIVE | -- (pending) : NOT_ACTIVE | Resolved(a1) | -> a1, dial fails |
| 6 | -- (timeout) : UNKNOWN | -- (timeout) : UNKNOWN | Held(a1, until 21) | -> a1 (held), dial fails |
| 21 | | | Unresolved(signal-lost) | reset: signal-lost |

- A node that returns active is confirmed after two `A` samples (TM1).
- Rules: R13 rule 5, R14; TM3.

SC12 Both nodes report active (a2 takes activity while a1 keeps it; the
quorum rule is designed to prevent this, F-H10).

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 0 | | a2 claims activity | Resolved(a1) | -> a1 |
| 3 | A : ACTIVE | A : NOT_ACTIVE (one `A` of two) | Resolved(a1) | -> a1 |
| 6 | A : ACTIVE | A : ACTIVE | conflict declared: Held(a1, until 21), cause ha-conflict | -> a1 (held) |
| 21 | A : ACTIVE | A : ACTIVE | Unresolved(ha-conflict) | reset: ha-conflict, from 21 by the clock (R24) |
| when a2 reports `N` | A : ACTIVE | N : ACTIVE* | Resolved(a1) at once | -> a1 |

- a1 served the site before the conflict, so it is held (R30, H34): new
  connections reach a1 until 18 to 21 s after a2 claims activity
  (TM12), then reset with `ha-conflict`. If a2 reports `N` before the
  deadline, nothing is refused (SC63); a conflict that returns before the
  episode closes keeps the deadline (SC64). If a2's SEMP fails instead of
  reporting `N`, a2 still counts for 21 s after its last `A` (SC67).
- `active/standby` routes: an HA conflict round has no standby node, so from
  6 they reset with `standby-unavailable` during the hold, then
  `ha-conflict` (R15, R30).
- One node slow (SC21): when the round at 6, in which a2 is confirmed, is
  a1's first slow round (its answer takes more than 2 s for the first
  time), a1 is `pending` in it. Only fresh answers declare a conflict
  (R13 rule 1, H38), so the round is inconclusive, and the node that
  answered `A` is served at once (H40).

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 6 | -- (pending) : ACTIVE | A : ACTIVE | inconclusive: Resolved(a2) (R13 rule 1, H40) | -> a2 |
  | 9 | A : ACTIVE | A : ACTIVE | conflict declared: Held(a2, until 24) | -> a2 (held) |
  | 24 | | | Unresolved(ha-conflict) | reset: ha-conflict |

  Declared one round later than with fast SEMP (TM6, TM12), and the held
  target is a2, the node served last, no longer a1 (the accepted
  consequence of H40, R13 rule 1). A node that is steadily slow (every
  answer 2 to 3 s) is `pending` only in its first slow round and counts
  one round late after it, so with a steadily slow a1 the conflict is
  declared at 6 as in the table above, with a1 held. Out of step: when
  the round at 9 is a2's own first slow round, a2 is `pending` in it
  while a1 answers `A`; the round at 9 follows the inconclusive round at
  6 and has fresh answers (a1 answered `A` at 3 and 9, around a2's `A`
  at 6; 3.1): conflict declared at 9, Held(a2, until 24), not a flip
  back to a1. When the running answer ends in a failure no conflict is
  declared and R13 rule 2 keeps the node that answered (5.2; SC68,
  SC71).
- Established connections on both nodes: untouched (H7, H22, H34).
- Operator: ERROR at 6 naming the held a1 and the deadline 21; a WARN at
  21 when the refusal starts (R30); fix the HA pair.
- Rules: R13 rules 1 and 2, R30; TM6, TM12. Unverified: U11.

SC13 Neither node reports active (activity released and no takeover, or
redundancy shut on both): a1 reads `N` at 3 and stays the target for
that round as a suspect (R13 rule 3: new connections go to a1 and are
rejected); it is not held; it becomes `NOT_ACTIVE` at 6, and from then
the route resets
with `none-active`. In `dr` mode the suspect is dialled while its own VPN
reads `Up` and gives `vpn-not-up` once it does not (as SC44); when it
leaves, its readings end (R29) and the VPN result takes the site's
reason, `none-active` (R21 rule 3). Rules: R10, R13 rules 3 and 5, R14,
R21 rules 3 and 4, R29.

SC14 Monitor node configured by mistake (the config names a1 and the
monitor m; the real backup is not configured).

| t | a1 | m | Site A | New connection |
| --- | --- | --- | --- | --- |
| first round | A : ACTIVE | X : EXCLUDED | Resolved(a1), no standby | -> a1 |
| after a1 fails over to the unconfigured backup | N : NOT_ACTIVE after two rounds | EXCLUDED | Unresolved(none-active) | reset: none-active |

- The `X` row of R8 comes first, so a monitor never counts as active.
- Operator: ERROR at m's first P1 answer: "not a messaging node; remove it
  from the config" (role `Monitor` or `Undefined`, F-H7, U9).
- If SEMP never answers on m: m stays `UNKNOWN`, never a target and never
  the standby.
- Rules: R8, R11, R13.

#### 4.1.2 Signal faults with healthy brokers

SC15 SEMP down on the active node only (its SEMP service stopped, its
management port blocked, its credentials or certificate wrong).

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 3 | -- (a failure at once) : ACTIVE* | N : NOT_ACTIVE | Resolved(a1) | -> a1 |
| 6 | -- : UNKNOWN | | Held(a1, until 21) | -> a1 (held) |
| 21 | | | Unresolved(signal-lost) | reset: signal-lost |
| SEMP back at E | A at the rounds after E; ACTIVE at E + 3 to E + 6 | | Resolved(a1) | -> a1 |

- The hold keeps the live a1 in service until 18 to 21 s. After that,
  new connections are refused until SEMP is readable and a1 is confirmed
  again, 3 to 6 s after SEMP returns. This is the real cost of the 15 s
  (5.2).
- The table shows a failure at once (`connect` refused, `auth`, `tls`). A
  port that drops packets gives timeouts instead: the round at 3 is
  `pending`, a1 keeps its latest `A` there (`ACTIVE`, not a suspect), and
  the timeout counted at 6 is its second miss; same verdict times and
  routes (R3, R10).
- SEMP back at E (t = 0 just after a round): with E up to 15 s, a1's
  second `A` falls in the round at 18 at the latest and ends the hold:
  no refusal is seen. With E between 15 and 18 s the second `A` falls in
  the round at 21: refused from the deadline (21) until that round is
  published, at most 2 s (a request has always ended by the next tick,
  so no request still hanging delays the first `A`, R3). With E
  between 18 and 21 s: refused from 21 until the round at 24 is
  published, 3 to 5 s. Later: refused from 21 until E + 3 to E + 6 s.
- In `dr` mode the VPN routes of a1 end one interval earlier, 15 to
  18 s, when its VPN list had no answer in the round of the last `A`
  (R29, SC41).
- SEMP down on the standby a2 only: a2 `UNKNOWN` after 3 to 6 s; the
  default route is unaffected; `active/standby` resets with
  `standby-unavailable`.
- Operator: WARN probe failures with their class.
- Rules: R8, R10, R13 rule 5, R14, R24; TM2, TM3.

SC16 SEMP down on both nodes, no broker event (management network to the
site cut, SEMP password rotated on the brokers, both certificates
expired): as SC15 for a1, with a2 also `UNKNOWN`. Reset: `signal-lost`
from 18 to 21 s (VPN routes in `dr` mode from 15 to 18 s when the VPN
list had no answer in the round of the last `A`, R29) until SEMP is
readable again and the active node is confirmed, 3 to 6 s after SEMP
returns (SEMP back between 15 and 21 s:
as SC15). This is the cost of 5.2 for the whole group, `ha` mode
included. Operator: ERROR `semp-outage` (R18) with the failure classes.
Rules: R10, R13, R14, R18; TM3.

SC17 Controlled failover while SEMP is down on both nodes (SEMP lost at 0,
release at F, takeover soon after, SEMP back at E): the proxy cannot see
the failover. a1 is held from 6 until 21, then the route resets with
`signal-lost`; new connections after F that reach the held a1 are
rejected. When SEMP returns before the hold ends, the held a1 reads `N`:
it becomes `NOT_ACTIVE` and the hold ends at once (R14); a2 has one `A`
and is still `UNKNOWN`, so the site is `Unresolved(signal-lost)` (R13
rule 5) until a2 is confirmed, 3 to 6 s after E. When SEMP returns after
the hold, the route already refuses and a2 is confirmed 3 to 6 s after
E. Rules: R10, R13 rule 5, R14; TM1, TM3.

SC18 Active node crashes while SEMP is down on both nodes (SEMP lost at 0,
crash at C): a1 was already `U` (SEMP failing); its samples stay `U`, so
the verdict times do not change: `UNKNOWN` at 6, held until 21, then
`signal-lost` until SEMP returns at E; the survivor is confirmed at E + 3
to E + 6. Between C and 21 new connections fail on the dead a1. A
survivor whose SEMP is down is `U` (R8). Rules: R8, R10, R14; TM3.

SC19 Failover while SEMP is down on the active node only (a1 `--`, a2's
SEMP answers): before the event, as SC15 (held, then refusing from 18 to
21 s).

| Event | Outcome |
| --- | --- |
| controlled: a1 releases, a2 takes over at T | a2's `A` confirms it at T + 3 to T + 6 (TM1); `Resolved(a2)` replaces the held a1 or ends the refusal (R13 rule 2, R14) |
| a1 crashes at C | a1 was already `U`: no change in verdicts until a2 takes over at C + K; new connections fail on the dead a1 while it is held, then reset with `signal-lost`; a2 confirmed at C + K + 3 to C + K + 6 |

- Rules: R13, R14; TM1, TM10.

SC20 Failover while SEMP is down on the standby node only (a2 `--`, a1's
SEMP answers).

| Event | New connection |
| --- | --- |
| steady | -> a1 |
| controlled: a1 releases, a2 takes over | a1 reads `N`: dialled as a suspect and rejected until it is `NOT_ACTIVE` at 3 to 6 s; a2 is `UNKNOWN`, a1 read `N` and is not held -> reset: `signal-lost` until a2's SEMP returns and a2 is confirmed 3 to 6 s later |
| a1 crashes | dial fails from the crash until a1's hold ends (18 to 21 s); then `signal-lost` until a2's SEMP returns and a2 is confirmed |

- `/status` shows what a1's P1 says about its mate (R17); it does not
  route.
- Rules: R13 rule 5, R14, R17.

SC21 SEMP slow: answers take 2 to 3 s (more than 2 s, under the 3 s
timeout), or a request times out. A round without a result while a
node's request still runs is `pending` for it (R3): sample `U`, not a
failure. At the defaults a request has ended by the next tick, so
`pending` comes only in the first slow round (R3, R10).

| SEMP | round t | t + 3 | t + 6 | t + 9 | Effect |
| --- | --- | --- | --- | --- | --- |
| answers of 2 to 3 s from t on, node `ACTIVE` | pending: `U` (first slow round only) | `A` (answer of t) | `A` (answer of t + 3) | `A` | one `U`, then `A` every round, one round late: stays `ACTIVE` |
| answers of 2 to 3 s, node not yet `ACTIVE` (it turns active just before t) | `N` (answer of t - 3) | `A` (answer of t) | `A`: `ACTIVE` | | confirmed 6 to 9 s after it turns active (TM1) |
| the request of t times out, the next answers within 2 s, node `ACTIVE` | pending: `U` | `A` (its own answer; the timeout is not counted) | `A` | `A` | one miss: stays `ACTIVE` |
| the request of t times out, the next answers in 2 to 3 s, node `ACTIVE` | pending: `U` | timeout: `U`, `UNKNOWN` | `A` (answer of t + 3; one `A` of two) | `A`: `ACTIVE` | two misses: `UNKNOWN` for two rounds; a target is held meanwhile (R14), so nothing is refused |
| every request times out, node `ACTIVE` | pending: `U` | timeout: `U`, `UNKNOWN` | timeout | timeout | as SC15 with a port that drops packets; SC22 |

- An `ACTIVE` node keeps a latest `A` (3.1) through its `pending`
  round, so it is not a suspect for it, and two active nodes give a
  steady conflict (SC12: held, then `ha-conflict`), not a flap. A
  `pending` round is no fresh answer (R13 rule 1; SC12): beside a node
  that answers `A` it makes an inconclusive round, in which the node
  that answered is served at once (H40), and a conflict is declared one
  round later when the running answer is `A`; when it ends in a failure
  no conflict is declared and R13 rule 2 keeps the node that answered
  (5.2; SC71). Inside a run of conflict rounds a `pending` round is a
  conflict round like any other, and a failed request does not break the
  run either: the node's claim is kept (R30 point 5).
- A request that fails (a timeout after 3 s) is a `U` that resets the
  rise count. A node that dies leaves `ACTIVE` at the tick of its last
  `A` + 6 s (TM2): with answers of 2 to 3 s the last `A` counts one
  round late, the timeout of the request that was running at the death
  counts in the round after it (the node is a suspect for that round)
  and the next timeout is the second miss: a verdict about 3 to 7 s
  after the death.
- SEMP that alternates failure and `A`: a confirmed node stays `ACTIVE`;
  a node not yet `ACTIVE` never rises and its route stays `signal-lost`
  (R10; accepted). Requests that alternately time out and answer within
  2 s read `pending`, `A`: such a node does rise (R10).
- Controlled failover with answers of 2 to 3 s (SC4): a1 leaves `ACTIVE`
  6 s after the tick of its last `A`, 6 to 9 s after the release; a2 is
  confirmed 6 to 9 s after it takes over; in between the route resets
  with `none-active`.
- Start with answers of 2 to 3 s (SC2): the round at 0 is `pending`, the
  first `A` counts in the round at 3 and the second in the round at 6;
  warm-up ends with the round at 3, so routes reset with `signal-lost`
  from about 5 s until the round at 6 is published (about 8 s).
- The probe duration metric and the `pending` count show it.
- Rules: R2, R3, R8, R10; TM1, TM7.

SC22 SEMP slower than 3 s: every request times out, as in SC15 (one
node) or SC16 (all): `pending` in the first round, then the timeout of
the request before in every round. Each request occupies 3 s and ends at
the next tick, where a new one starts. Rules: R3, R5.

SC23 SEMP credentials rotated on the brokers, or the account locked: every
node answers 401 or 403 -> SC16, plus: ERROR on the first rejection
naming the credential file paths; re-read once; backoff 3, 6, 12, 24, 48,
60 s, then every 60 s (the cap is reached after 3 + 6 + 12 + 24 + 48 =
93 s). The routes are refused from 18 to 21 s. Fix: write the new
credentials into the files, or fix the account on the broker. A changed
file, or a reload, ends the backoff at once; after a broker-side fix the
next attempt comes within 60 s. The next round reads, and the active node
is confirmed 3 to 6 s later (at most 60 s plus 3 to 6 s). Whether the
broker locks the account after failures is not stated; the backoff
limits attempts. Rules: R6, R14.

SC24 SEMP TLS certificate expired: TLS verification fails -> ERROR naming
the CA file and the verified name. Each node holds its own certificate,
not config-synced (F-T4), so expiry often hits one node first (SC15), then
all (SC16). Inference from F-T4 (a broker holds one server certificate):
clients that use TLS through the proxy see the same certificate
(pass-through) and fail at the same time, whatever the proxy routes.
Rules: R5, R14.

SC25 removed 2026-12-17 with readiness (section 1).

SC26 removed 2026-12-17 with readiness (section 1).

SC27 Two configured nodes reach one broker (both probe addresses point at
a1): both P1 answers report `Primary` -> ERROR (R18); both sample `A` -> a
conflict at TM6. From a start nothing was served before, so there is no held
target: `ha-conflict` at once (after warm-up's `starting`), every new
connection reset until the config is fixed (R30). If a reload points a2's
probe address at a1 while a1 is served, the changed a2 makes a new pair,
which was never seen as active and standby: `ha-conflict` at once when a2
is confirmed, 3 to 6 s after the reload, with no hold (R30 points 2 and 6,
H41; before H41 a1 was held for `hold` first).
Probe addresses of a1 and a2 swapped as a pair: every signal agrees
and the proxy dials the standby's data address for the active node; clients
are rejected and the proxy cannot see why. No signal detects this; the
preflight backlog item `OPT-1` could be extended to compare
`mate-router-name`. Rules: R13 rule 1, R18, R30.

SC28 Proxy cut off from one node (a1 healthy and serving; the network
between the proxy and a1 fails): a1 `--`, verdicts as SC6, but a2 never
takes over: held from 6 s, reset: `signal-lost` from 18 to 21 s for as
long as the path is cut. If only the probe path is cut and the data path
works, new connections are served until 18 to 21 s and the refusal after
it is an outage the proxy causes (the cost of 5.2); with the data path
cut as well, dials fail from the cut. Rules: R13, R14.

SC29 Proxy cut off from every broker: SC11 for every site: reset:
`signal-lost` from 18 to 21 s; in `dr` mode the VPN readings end at the
same time (R29). Rules: R14, R29.

SC30 DNS failure for a node name: the last good addresses stay in use
(`design.md` 4.1): no effect; WARN. A name never resolved at start: the
node has no address, its requests fail, it stays `UNKNOWN`; if it is the
active node there is no target (nothing to hold at start) -> reset:
`signal-lost` after warm-up; ERROR. An address that really changed while
DNS fails: requests and dials go to the old address -> SC28. Rules: R5,
R13, R26.

### 4.2 DR only (`mode: dr`; site A: a1; site B: b1; standalone brokers)

The measured shape: P1 reads `Local Active` on both brokers (M9);
`local-status` reads `Up` at the replication-active site and `Standby` at
the replication-standby site (M7, M8).

Carried over from 4.1, per node: SC2, SC3, SC15 and SC16 (see SC41 to
SC43), SC21 to SC24, SC27 (role check), SC28 to SC30. SC4 to SC14 do not
apply: there is no HA pair. Routes that ask for a standby node reset with
`standby-unavailable`. VPNs: `orders` and `audit` (names for the
examples; here `audit` is replicated, unlike the pinned `audit` of the
`design.md` 3 example). VPN cells show `local-status` at A / B.

SC31 Steady state, mixed roles.

| t | a1 | b1 | orders | audit | New orders | New audit |
| --- | --- | --- | --- | --- | --- | --- |
| every round | A : ACTIVE (M9) | A : ACTIVE (M9) | `Up` / `Standby` (M7, M8) | `Standby` / `Up` | -> a1 | -> b1 |

- `#config-sync` in the same reply is ignored (M8, R4).
- Rules: R19, R20, R21 rule 2.

SC32 Controlled switchover of one VPN (F-D6): the operator sets `orders`
to standby at A, then active at B at P.

| t | orders | VPN result | New orders |
| --- | --- | --- | --- |
| before | `Up` / `Standby` | site A | -> a1 |
| 0 | A set to standby | | established on a1: dropped by the broker except the replication bridge and clients allowed when standby (F-D5; U14 open) |
| 3 | `Standby` / `Standby` | none-active | reset: none-active, at once |
| P | B set to active | | |
| P + 3 | `Standby` / `Standby` or `Down`, then `Up` (U10) | none-active or vpn-not-up, then site B | reset, then -> b1 from B's first `Up` round |

- Each step is seen 0 to 3 s after it, 3 to 6 s while SEMP takes 2 to
  3 s (TM5).
- Operator: INFO status and target changes.
- Rules: R20, R21 rules 2 and 4; TM5.

SC33 Switchover of all VPNs: SC32 for each VPN, independently; each VPN's
refusal window follows the operator's order of steps. Rules: R21.

SC34 Active site lost (a1 dies), nobody promotes yet; then the operator
promotes B at P.

| t | a1 | b1 | orders | New orders |
| --- | --- | --- | --- | --- |
| 3 | -- (pending) : ACTIVE | A : ACTIVE | `Up` kept from a1 / `Standby` | -> a1, dial fails |
| 6 | -- (timeout) : UNKNOWN; site A Held(a1, until 21) | A : ACTIVE | `Up` kept / `Standby` | -> a1 (held), dial fails |
| 21 | site A Unresolved(signal-lost); a1's readings end | | `none` / `Standby` -> signal-lost | reset: signal-lost |
| P, after 21 | | B reads `Up` | `none` / `Up` -> site B | -> b1 from the round after P |

- Promotion while a1 is held (P before 18 to 21 s): a1's `Up` is kept and
  B's `Up` is current -> a conflict from the round after P (TM6). Site A
  was served before it, so A is held (R30): new orders still go to the
  dead a1 and fail, until the earlier of the conflict deadline (that
  round + 15 s, TM12) and the end of a1's hold and kept reading (21). If
  the conflict deadline comes first, or at 21 itself (B's `Up` seen in
  the round at 6; a tie gives the conflict reason, R24), reset:
  `dr-conflict` from it until the round at 21 is published; if it comes
  later, reset: `signal-lost` from 21 (R24). The round at 21 ends a1's
  reading and the conflict with it: -> b1 once it is published.
  With P = 10:

  | t | a1 | b1 | orders | New orders |
  | --- | --- | --- | --- | --- |
  | 6 | UNKNOWN; site A Held(a1, until 21) | | `Up` kept / `Standby` | -> a1 (held), dial fails |
  | 12 | | reads `Up` | `Up` kept / `Up`: conflict, site A held until 27 | -> a1 (held), dial fails |
  | 21 | site A Unresolved(signal-lost); a1's readings end | | `none` / `Up` -> site B | reset: signal-lost until the round is published, then -> b1 |

  b1 is served from the same moment as before H34; before it, new orders
  fail on a1 instead of being reset (H34, 5.2).
- The DR failover itself is a manual operator action (F-D6).
- Rules: R14, R21 rules 1 to 3, R24, R29, R30; TM3, TM5, TM12.

SC35 Failed site returns still active (after SC34's promotion). a1 boots
with `orders` still configured active; b1 serves it.

| a1 | Site A value | VPN result | New orders |
| --- | --- | --- | --- |
| first answer `A`: `UNKNOWN` (one `A` of two) | `none` (no resolved node) | site B (`Up` at B only) | -> b1 |
| confirmed at its second `A`, one round after the first (3 to 6 s after it can first answer, TM1); VPN not `Up` yet (`Down` or other) `[LAB]` U10 | `not-up` | site B | -> b1 |
| confirmed, VPN reads `Up` (the declaration) | `Up` | `Up` at both: conflict, site B held until the declaration + 15 s | -> b1 (held) |
| the declaration + 15 s | `Up` | dr-conflict | reset: dr-conflict |

- The conflict starts at the later of a1's confirmation and its first
  `Up` reading: at the earliest 3 to 6 s after a1 can first answer (TM6).
  Both sites are configured active from a1's first answer; counting the
  conflict only once both read `Up` is the agent's reading of H22 (O5):
  until then a1 serves nobody, and b1 is the only site that can.
- b1 served before the conflict, and the second row read site A as other
  than `Up` beside it, so site B is held (R30): new orders go to
  b1 until the declaration + 15 s, at the earliest 18 to 21 s after a1
  can first answer (TM12); then refused until the operator sets one site to
  standby (H22, H34). If A is set to standby within the hold, nothing is
  refused (SC63). Established connections on b1: untouched; both sites
  active means proper operation cannot be guaranteed (F-D6). Operator:
  ERROR at the declaration naming site B and the deadline.
- The hold needs the second row (R30 point 2, H41): one round in which
  the confirmed a1 reads the VPN not `Up` while b1 is dialled. When the
  VPN already reads `Up` in the round that confirms a1, that row is
  missing and the outcome depends on what the proxy published before.
  After SC34 with no promotion inside the hold, `orders` was refused
  with `signal-lost` from 21: that ended its run of dial results, the
  run that began with the promotion never read site A as other than
  `Up`, and the conflict is `dr-conflict` at once at the declaration,
  with no hold of site B; the same for a proxy that started while a1
  was down. After a promotion while a1 was still held (SC34 with P
  before 21, SC47, SC51) the VPN went from the held site A to site B
  with no refusal published in between, so the run that read A `Up`
  beside B `Standby` goes on, and site B is held as in the table when a1
  is confirmed after the episode of the first conflict has closed (the
  first round without the conflict at least `hold` after its last
  conflict round); before that the old deadline stands (R30 point 1), so
  site B is held for the rest of it or not at all. The
  exception is a promotion that the proxy read in the first round after
  a1's last answer (B's `Up` seen in the round at 3 of SC34): its
  conflict deadline, 18, gave one `dr-conflict` round before 21, which
  ended the run.
  Whether a booting broker reads the VPN `Up` before its node is
  confirmed is not measured (U10), so both outcomes must be expected
  (5.2). Operator: the ERROR of a declaration without a hold says that
  the pair was not seen as active and standby.
- Rules: R10, R13, R21 rules 1 and 2, R30; TM1, TM6, TM12.

SC36 Promotion before demotion: the operator sets `orders` active at B
while A still serves it.

| B `local-status` | VPN result | New orders |
| --- | --- | --- |
| `Standby` or `Down` (activation not done) `[LAB]` U10 | site A | -> a1 |
| `Up` (the declaration, 0 to 3 s after B reads `Up`) | conflict: site A held until the declaration + 15 s | -> a1 (held) |
| A demoted within the hold: `Standby` / `Up` | site B | -> b1 |
| A still `Up` at the deadline | dr-conflict | reset: dr-conflict |

- As in SC35, both sites are configured active before B reads `Up`; the
  proxy serves A until both read `Up` (agent's reading of H22, O5). b1 is
  already confirmed, so the conflict starts 0 to 3 s after B reads `Up`
  (TM6), and new orders are refused 15 to 18 s after B reads `Up` (TM12)
  unless A is demoted before (SC63). How long B takes is U10.
- During the hold new orders go to A, the side being left (H34, 5.2).
  If B read `Standby` before `Up`, the held picture keeps B as the standby
  site and `standby/active` dials b1; if B read anything else (`Down`,
  for example), the picture had no standby site and the standby-site
  slots reset with `standby-unavailable` (R23 row 4, R30).
- Rules: R21 rules 1 and 2, R30; TM6, TM12.

SC37 VPN shut down at the active site: A reads `Disabled` (documented,
F-R5; not measured, U12) / B `Standby` -> reset: `vpn-not-up`, at once.
After the operator promotes B: `Disabled` / `Up` -> site B. `Disabled` is
not `Up`, so by R20 and R21 it never serves and never counts toward a
conflict. Established on a1: whether the broker drops them on shutdown is
U12. Rules: R20, R21 rules 2 and 4.

SC38 VPN absent at one site: B's complete reply has no `orders` -> `Up` /
absent -> site A, no standby site (routes to the standby site reset with
`standby-unavailable`). Absent at the active site, `Standby` at the other
-> `vpn-not-up`. Absent at both: SC60. A reply that stops before its last
page is a failure, not absence (R4). Rules: R4, R20, R21 rules 2 and 4.

SC39 VPN not replicated, configured as replicated (no `pinned_site`): the
VPN exists at both sites and serves at both (`Up` / `Up`, M1) -> reset:
`dr-conflict`, from a start at once and always: nothing was served
before, so nothing is held (R30). If such a VPN was served while the
other site had no reading (that site's node lost and back, or not
reachable at the start, for example), it is refused at once as well when
both read `Up`: the other site was never read as other than `Up` beside
the served one (R30 point 2, H41). Only when the other site was read as
not `Up` before (`Down`, for example) is the served site held for `hold`
first, then refused (TM12; SC36).
The detail says "two active sites, or
a VPN not replicated at either; see `pinned_site`". The same for a
replicated VPN at A and a same-named VPN without replication at B. Fix:
declare `pinned_site` for a VPN that is not replicated (R22). Rules: R21
rule 1, R22, R30.

SC40 DMR VPN stays down after promotion (F-D7): A `Standby`, B promoted but
its VPN not up until cluster sync: `Standby` / `Down` -> `vpn-not-up`,
then `Standby` / `Up` -> b1. The seconds involved are U10. Rules: R20, R21
rules 2 and 4.

SC41 SEMP lost on the active site's node (a1 `--`; b1 answers).

| t | a1 | orders | New orders |
| --- | --- | --- | --- |
| 3 | -- (a failure at once, as SC15) : ACTIVE* | `Up` kept / `Standby` | -> a1 |
| 6 | UNKNOWN; Held(a1, until 21) | `Up` kept / `Standby` | -> a1 (held) |
| 21 | Unresolved(signal-lost); readings end | `none` / `Standby` -> signal-lost | reset: signal-lost |

- The cost of 5.2 for the VPNs active at A: refused until SEMP is
  readable and a1 is confirmed again, 3 to 6 s later (SEMP back between
  15 and 21 s: as SC15). `audit` (active at B) is unaffected.
- When the VPN list had no answer in the round of a1's last `A` (it was
  `pending` there, in its first slow round, or failed), a1's readings
  end one interval before the hold: the refusal starts at 15 to 18 s
  (R29, TM11).
- Rules: R14, R19, R21 rule 3, R29; TM3.

SC42 SEMP lost on the standby site's node (b1 `--`): `orders` stays on
site A (A reads `Up`; B's `Standby` is kept, then `none` at 18 to 21 s;
`Up` at exactly one site either way). `audit` (active at B) behaves as
SC41. Blind spot: a switch at B cannot be seen. A controlled switchover (A
set standby, B set active) gives `Standby` / `Standby` kept ->
`none-active`, then `Standby` / `none` -> `signal-lost` until B is
readable. A promotion of B without demoting A is not seen, and new
connections keep going to A. Rules: R21 rules 2 to 4, R29.

SC43 SEMP lost on both sites' nodes: every VPN route resets with
`signal-lost` from 18 to 21 s until SEMP is readable and the nodes are
confirmed again (5.2). A DR switch during the outage changes nothing the
proxy can see. Operator: ERROR `semp-outage`. Rules: R14, R18, R21 rule
3, R29.

### 4.3 HA with DR (`mode: dr`; site A: a1, a2; site B: b1, b2)

Carried over: every scenario of 4.1 per site; every scenario of 4.2 per
VPN, with the site's resolved node in place of the single node. The cases
below add what two HA pairs change.

Steady state over the four nodes (2.4):

| | a1 | a2 | b1 | b2 |
| --- | --- | --- | --- | --- |
| P1 : verdict | A : ACTIVE | N : NOT_ACTIVE | A : ACTIVE | N : NOT_ACTIVE |
| `orders` (active at A) | `Up` (reference, M7) | `Down` (assumed) | `Standby` (reference, M8) | `Down` (stated) |
| `audit` (active at B) | `Standby` (reference, M8) | `Down` (stated) | `Up` (reference, M7) | `Down` (assumed) |

Targets for `orders`: `active/active` a1; `active/standby` a2;
`standby/active` b1; `standby/standby` b2. For `audit` the sites swap.
Rules: R13, R15, R19, R21 rule 2, R23.

SC44 Controlled HA failover on the active site (a1 to a2), DR steady:
as SC4 for site A, with a2 taking over at T = 4 s.

| t | a1 | a2 | Site A | `orders` value at A | New orders |
| --- | --- | --- | --- | --- | --- |
| 0 | release | | Resolved(a1) | `Up` (a1) | -> a1 |
| 3 | N / `Down` (assumed) : ACTIVE* | N / `Down` (assumed) : NOT_ACTIVE | Resolved(a1) | `not-up` (a1's own reading) | reset: vpn-not-up |
| 6 | N / `Down` (assumed) : NOT_ACTIVE | A / `Up` : NOT_ACTIVE (one `A` of two) | Unresolved(none-active) | `none` | reset: none-active |
| 9 | NOT_ACTIVE | A / `Up` : ACTIVE | Resolved(a2) | `Up` (a2) | -> a2 |

- `vpn-not-up` from the first round after the release while a1 is the
  suspect target (one round); then `none-active` from the round in which
  a1 leaves `ACTIVE` until a2 is confirmed (its readings end with it,
  R29, R21 rule 3). Only with a takeover before the first round after
  the release is a2 confirmed in the round in which a1 leaves, and the
  `none-active` rounds do not occur. If a1 still reads `Up` in the round
  at 3, it is dialled and
  rejects as a standby (F-H10); whether a newly active node reads `Up` in
  its first `Local Active` round is not known (C4).
- Same in either case for the client: a failed login and a retry (F-T8).
  "Dial the node that reads `Up`" would dial a2 one round earlier (2.4).
- Rules: R10, R13, R19, R20, R21 rules 3 and 4, R29; TM1, TM2.

SC45 Uncontrolled HA failover on the active site (a1 crashes), B standby:
as SC6 for site A. New `orders` fail from the crash until a2 is confirmed
at K + 3 to K + 6 s: dial failures from the crash until a2 is confirmed
or a1's hold ends (18 to 21 s), whichever is first; resets after the
hold if a2 is not confirmed by then (TM10).
a1's `Up` is kept while a1 is the resolved node, until the hold ends
(R29). From its confirmation a2's own reading is used, expected `Up`;
whether a newly active node reads `Up` at once is C4 (SC44). Rules: R14,
R19, R29; TM1, TM3, TM10.

SC46 HA failover on the standby site (b1 to b2): b1 after the release is
expected to read `Down` while it is still the resolved node (inference:
the human's statement covers the settled HA-standby node of the standby
site, not the moment of release; C4). B's value is then `not-up`, and
`none` once b1 has left `ACTIVE`, and
there is no standby site until b2 is confirmed (3 to 9 s, as SC44). The
default route is unaffected (`Up` at A); `standby/*` routes reset with
`standby-unavailable` in that window (SC57). Rules: R19, R21 rule 2, R29.

SC47 HA failover and DR switch at the same time.

| Case | Outcome |
| --- | --- |
| a1 dies and the operator promotes B while a1 is held | A's `Up` is kept, B's `Up` is current -> a conflict (R21 rule 1); site A is held (R30): new orders fail on a1 until the earlier of the conflict deadline and the end of a1's hold, `dr-conflict` between the two only when the conflict deadline comes first, then -> b1 when a1's reading ends (18 to 21 s after the crash), as SC34 |
| the operator sets A standby and B active while B's own HA failover runs | A `Standby`; B's resolved node not reading `Up` (`vpn-not-up`), or B unresolved (B's reason) -> refused until B's new active node is confirmed and reads `Up` |
| A returns still active after the first case | SC35: site B held for `hold`, then `dr-conflict`; the VPN was seen settled before the loss and no refusal was published in between (when one was, `dr-conflict` at once: R30 point 2, H41). The full `hold` applies when a1 is confirmed after the episode of the first conflict has closed (the first round without the conflict at least `hold` after its last conflict round); before that the old deadline stands (R30 point 1), so site B is held for the rest of it or not at all |

Rules: R21 rules 1 to 4, R29, R30.

SC48 SEMP lost on the HA-active node of the active site only (a1 `--`;
a2's SEMP answers `N`, its VPN reads `Down`, assumed).

| Case | New orders |
| --- | --- |
| no HA event | -> a1 (held) until 18 to 21 s, then reset: signal-lost until a1's SEMP returns and a1 is confirmed again |
| HA failover meanwhile | a2's `A` confirms it (TM1); its own reading, expected `Up`, is used; routes follow |

- a2's reading is not used for routing (R19), so it cannot stand in for
  a1's; what a2's P1 says about its mate is shown in `/status` only
  (R17).
- Rules: R14, R17, R19, R29.

SC49 SEMP lost on both nodes of one site, or on all four nodes: the site's
HA part behaves as SC16 to SC18, its VPN part as SC41 (active site), SC42
(standby site) or SC43 (all). Rules: R14, R29.

SC50 No HA-active node at a site. Both nodes read `N`: the previous target
stays the resolved node as a suspect until it leaves `ACTIVE` at 3 to 6 s;
meanwhile it is dialled while its own VPN reads `Up`, and gives
`vpn-not-up` once it does not (as SC44). Then the site is
`Unresolved(none-active)`, its readings end with it (R29), and every VPN
active there resets with `none-active` (R21 rule 3). Both nodes silent:
held until 18 to 21 s (dial failures if the nodes are down, SC11), then
`signal-lost` for the same VPNs. VPNs active at the other site are
unaffected. Rules: R13 rules 3 and 5, R14, R21 rules 3 and 4, R29.

SC51 Proxy cut off from one site (A): A's nodes `--` -> held until 18 to 21
s, then reset: `signal-lost` for VPNs active at A; their readings end at the
same time (R29). VPNs active at B are unaffected. Whether site A is really
lost is the operator's call before promoting B (F-D6); a promotion while A
is held is a conflict in which A, the site served before, is held (R30): new
connections keep going to A, which still serves when only the proxy's path
is cut, until the earlier of the conflict deadline and the end of A's hold;
then, only when the conflict deadline comes first, `dr-conflict` until A's
readings end (else `signal-lost`), then B (SC34). Rules: R14, R21 rules 1
and 3, R29, R30.

### 4.4 HA with DR on one site only (`mode: dr`; site A: a1, a2; site B: b1)

Carried over: site A as in 4.3, site B as in 4.2.

SC52 Slot availability: `active/standby` resolves only while A is the
active site of the VPN; `standby/standby` only while A is the standby
site; otherwise those routes reset with `standby-unavailable`
(`design.md` 5). The default route works on either site. Rules: R15, R21,
R23 rows 4 and 6.

SC53 VPN active on B (the one-node site); b1 is lost; the operator promotes
A: SC34 with the sites swapped, including the conflict hold if A is promoted
while b1 is held (new connections fail on b1 until the earlier of the
conflict deadline and the end of b1's hold, are refused with `dr-conflict`
between the two only when the conflict deadline comes first, and go to A
once b1's reading ends). After the promotion the default route goes to A's
resolved node, and `active/standby` resolves to A's other node. Rules: R14,
R21, R29, R30.

### 4.5 Several replicas (stateless, all active, one config; H25)

SC54 Two replicas disagree during a failover (SC4 or SC6). Each replica
polls on its own and their rounds are not aligned, so one confirms the new
node up to one interval (3 s) before the other (`design.md` 14).

| t after a2 takes over | Replica X | Replica Y | Client via X | Client via Y |
| --- | --- | --- | --- | --- |
| 0 to 3 | as before | as before | as before | as before |
| 3 to 6 (X confirms first) | -> a2 | as before | served | rejected, reset or a failed dial; retries (F-T8) |
| 6 to 9 | -> a2 | -> a2 | served | served |

- No connection is split; established connections are untouched; a retry
  may land on either replica. The same for DR switches (0 to 3 s apart).
- A conflict (SC12, SC36) is declared by each replica in its own round, so
  their refusals start up to one interval apart (TM12 per replica). A
  replica that started or restarted during the conflict has no held
  target and refuses at once while the others hold (SC65): replicas can
  differ for up to `hold`.
- Rules: R10, R13 (per replica), R30; TM1, TM12.

SC55 One replica's SEMP path broken (replica Y), the others fine: Y behaves
as SC16 (and SC43 in `dr` mode) and resets every route from 18 to 21 s while
X serves. The front (VIP, Service) keeps Y in rotation: the proxy's own
readiness (`/readyz`) does not follow broker or signal state (`design.md`
E11), so a share of new connections is refused until Y's path is fixed. If
Y's path returns during a conflict after Y's own hold has ended (18 to 21
s), Y's last result was a refusal (`signal-lost`), so Y has nothing to hold
and refuses with the conflict reason at once, while X holds the original
target until its own deadline (R30); if it returns while Y still holds, Y's
last result was a dial and Y holds the same target as X, from its own
declaration. Operator: Y's ERROR `semp-outage`. Rules: R14, R18, R24, R30.

### 4.6 Routes that target a standby node or the standby site

SC56 `active/standby` (management pass-through to the HA-standby node of
the active site); target = the other node, `NOT_ACTIVE`, while the site has
a resolved node (R15). In `dr` mode the VPN result must name an active
site; the node's own VPN reading is not checked (R23).

| Event | `active/standby` |
| --- | --- |
| steady | -> a2 |
| `dr` mode: VPN result `dr-conflict`, or no active site | reset with that reason (R23 rows 2 and 3) |
| `dr` mode: a DR conflict held (R30) | the held picture: -> a2 as before, until the deadline |
| an HA conflict at site A held (R30): a1 and a2 both `ACTIVE` | reset: `standby-unavailable` (an HA conflict round has no standby node, R15, R30 point 7), then `ha-conflict` from the deadline |
| a2 down (SC9) | reset: `standby-unavailable` from 3 to 6 s |
| a2's SEMP unreadable | as a2 down: `UNKNOWN` after 3 to 6 s |
| controlled failover (SC4) | -> a2 while a1 is the suspect target (one round); `none-active` while no node is confirmed (R23 row 5); -> a1 once a2 is confirmed |
| a2 confirmed while a1 is still `ACTIVE*` (only when a2's first `A` came in a round in which a1 still answered `A`) | `standby-unavailable` until a1 is `NOT_ACTIVE` (one round), then -> a1 |

- In `dr` mode a2 is expected to read `Down` for every VPN (assumed for
  the active site, 2.4); that reading is not checked.
- Rules: R13 rules 1 and 2, R15, R23, R30.

SC57 `standby/active` (to the resolved node of the standby site): needs a
VPN result with an active site (R23 rows 2 and 3), B's value `Standby`
(current or kept; row 4) and B's site result. P1 decides the node; its
own reading is not checked beyond the site's `Standby`; it also rests on the active site's hold and kept reading (R23, R24). With SEMP lost at
B, B's `Standby` is kept until 18 to 21 s, then the route resets with
`standby-unavailable`; the active site stays served (R21 rule 2), and
every standby-site slot gives `standby-unavailable`. `standby/standby`
goes to B's other node, chosen by P1 (R15); it is expected to read `Down`
(stated), which is not checked. During a DR conflict hold (R30) the held
picture keeps B as the standby site: `standby/active` still dials B's
resolved node, which now reads `Up`; from the deadline, `dr-conflict`.
Rules: R15, R21, R23, R29, R30.

### 4.7 Added scenarios (2026-12-17)

SC58 Replication bridge down while both sites stay up -- the state of the
measured pair (2.5). The proxy reads neither the bridge nor the
`replication` form: `local-status` still reads `Up` / `Standby` (M7, M8 were
measured in that state), so new connections go to the active site as in
SC31. Inference: messages published at the active site do not reach the
standby site while the bridge is down, and a promotion of the unsynced
standby site does not have them. That is an operator matter (F-D6: DR
failover is manual); the proxy shows nothing about it, broker monitoring
does. Rules: R20, R21 rule 2.

SC59 HA mate link or config-sync down, both nodes alive. P1 decides as
always: if the standby stays not active, nothing changes; if both nodes
read `Local Active`, a conflict after 3 to 6 s, a1 held until 18 to 21 s,
then `ha-conflict` (SC12, R30). What a node
reads with the mate link down is `[LAB]` U25 (C7). Inference from F-D2
(role and enablement are config-synced to the HA mate): with config-sync
down, a change made on one node does not reach the other, and the proxy
cannot see it. Rules: R8, R13 rules 1 and 2, R30.

SC60 The SEMP account cannot see a VPN, or a configured VPN is missing from
the reply. The VPN is absent from a complete reply and reads `not-up`
(R20). Missing at the serving site -> `vpn-not-up`; missing at every site
-> `vpn-not-up`, and an ERROR (rate-limited) with a metric from the first
such round, at start as later: "VPN `<name>` is not in the reply of any
node; check the SEMP user's access (U4, U8) and the VPN name". That
condition is judged only in a round in which the resolved node of every
site gave a complete VPN list; in any other round it keeps its previous
state (`design.md` E23). The proxy keeps running (agent default, O5).
Rules: R4, R20, R21 rule 4.

SC61 `show redundancy` answers but the VPN list fails or exceeds the
timeout (a large or paged list, a SEMP fault on that command). The node
stays confirmed by P1; its VPN readings are kept and end 21 s after the
tick of the last round with a good reply: 18 to 21 s after the list stops
answering, 15 to 18 s if the list had no answer in its last round before
that (`pending`, its first slow round) (TM11); from then the site's value
is `none` -> reset:
`signal-lost` for the VPNs served there, until the list answers again. A
list that stops before its last page is a failure for all its VPNs (R4).
The mirror case, P1 failing while the VPN list answers, is SC15 / SC41:
held, then `signal-lost` from 18 to 21 s, because the current readings
are used only from a node P1 resolves (R19). Operator: WARN probe
failures for the VPN list, then the refusals. Rules: R4, R19, R21 rule 3,
R29; TM11.

SC62 Planned maintenance of an HA pair, as one sequence (site A, a1
active):

| Step | What the proxy sees | New connections (default route) |
| --- | --- | --- |
| 1 restart the standby a2 | a2 `UNKNOWN` after 3 to 6 s; back to `NOT_ACTIVE` at its first `N` | unaffected; `active/standby` resets with `standby-unavailable` meanwhile |
| 2 switch activity from a1 to a2 | SC4 (`ha`) or SC44 (`dr`) | `ha`: rejected at a1 until 3 to 6 s after the release, then `none-active`; `dr`: `vpn-not-up` for the first round after the release, then `none-active`; a2 confirmed T + 3 to T + 6 s after the release |
| 3 restart the former active a1 | as step 1 for a1 | unaffected |

- Only step 2 affects new connections, for a few seconds. Established
  connections on a1 at step 2: U14.
- Rules: R10, R13, R15, R19; TM1, TM2.

### 4.8 The conflict hold (2026-12-18, H34)

SC63 An overlap that clears inside the hold. DR: promotion before
demotion (SC36), with the demotion 10 s after B is set active.

| t | `orders` A / B | VPN result | New orders |
| --- | --- | --- | --- |
| before | `Up` / `Standby` | site A | -> a1 |
| 0 | B set active, reads `Up` | | -> a1 |
| 3 | `Up` / `Up` | conflict declared: site A held until 18 | -> a1 (held) |
| 10 | A set to standby | | -> a1 (held); established on a1 dropped by the broker (F-D5) |
| 12 | `Standby` / `Up` | site B; the episode stays open | -> b1 |
| 24 | | the episode closes: no round has seen the conflict since 9, for `hold` (15 s) and five rounds (12 to 24) | -> b1 |

- No new connection is refused: the overlap ends inside the hold. Before
  H34 new orders were refused with `dr-conflict` from 3 until 12.
- HA: a failover in which both nodes read `Local Active` for a moment
  (U11): a2 is confirmed while a1 still answers `A`, a1 is held; a1
  reports `N` within the hold and the site resolves to a2 at once (R13
  rule 2). Nothing is refused.
- What the brokers do with messages published at both sites during the
  overlap is not measured (C5, U23).
- Rules: R13 rules 1 and 2, R21 rules 1 and 2, R30; TM6, TM12.

SC64 A conflict that comes and goes: one hold per episode. a2 claims
activity at 0 (as SC12), reports `N` at 9 and 12, and claims again from
15.

| t | a2 | Site A | New connection |
| --- | --- | --- | --- |
| 6 | A : ACTIVE | conflict declared: Held(a1, until 21) | -> a1 (held) |
| 9 | N : ACTIVE* | Resolved(a1); first round without the conflict | -> a1 |
| 12 | N : NOT_ACTIVE | Resolved(a1); second round without it | -> a1 |
| 15 | A : NOT_ACTIVE (one `A` of two) | Resolved(a1) | -> a1 |
| 18 | A : ACTIVE | the conflict returns in the same episode: Held(a1, until 21) | -> a1 (held) |
| 21 | A : ACTIVE | Unresolved(ha-conflict) | reset: ha-conflict |

- A conflict that returns before the episode closes keeps the episode's
  deadline; the held target is the target of the result published last
  before it returned (15: a1). The episode closes only when no round has
  seen the conflict for `hold` (15 s) and at least `fall` rounds: had a2
  stayed `N`, at 21, 15 s after the last conflict round at 6. A conflict
  that no round sees for `hold` between bursts is a new conflict and gets
  a new hold: the residual of R30 point 1 (5.2).
- After the deadline every conflict round of the episode refuses. A
  failed request does not end the conflict: a node whose latest answer is
  `A` keeps its claim for 21 s (R30 point 5; SC66 to SC68); a node that
  reads `N` ends it at once, and a later failure does not bring it back.
- The same for a VPN in `dr` mode (R21 rule 1): `Up` at both, then not,
  then again before the episode closes keeps the deadline.
- A normal failover in the tail of the episode: a2 reports `N` from 9 and
  leaves `ACTIVE` at 12; a1 crashes after its last `A` at 12; a2 takes
  over at 16.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 9 | A : ACTIVE | N : ACTIVE* | Resolved(a1) | -> a1 |
  | 12 | A : ACTIVE | N : NOT_ACTIVE | Resolved(a1) | -> a1 |
  | 15 | -- (pending) : ACTIVE | N : NOT_ACTIVE | Resolved(a1) (rule 2) | -> a1, dial fails |
  | 18 | -- (timeout) : UNKNOWN | A : NOT_ACTIVE (one `A` of two) | Held(a1, until 33) (R14): no conflict, a1 has no latest `A` | -> a1 (held), dial fails |
  | 21 | -- : UNKNOWN | A : ACTIVE | Resolved(a2) (rule 2); the episode closes | -> a2 |

  The run ended at 9, so a1's kept claim no longer counts: a2 is served
  when it is confirmed (TM1), as in SC6. a1's request to the dead host
  is `pending` at 15, so a1 keeps its latest `A` for that one round; it
  is no fresh answer, and the timeout at 18 takes the latest `A` away
  (R3, R13 rule 1). A claim that could bring the conflict back would have
  held the dead a1 and then refused until 33, a1's last `A` + 21 s (R30
  points 1 and 5).
- A takeover while a2 is still `ACTIVE` (before its second `N`): a1
  crashes after its last `A` at 9 and a2 takes over at 10. a2 needs no
  confirmation, and a1's `pending` round at 12 gives no fresh answer.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 9 | A : ACTIVE | N : ACTIVE* | Resolved(a1) | -> a1 |
  | 12 | -- (pending) : ACTIVE | A : ACTIVE (fall run reset) | inconclusive: Resolved(a2) (R13 rule 1, H40) | -> a2 |
  | 15 | -- (timeout) : UNKNOWN (no hold: not the target) | A : ACTIVE | Resolved(a2) (rule 2) | -> a2 |
  | 21 | -- : UNKNOWN | A : ACTIVE | Resolved(a2); the episode closes | -> a2 |

  The inconclusive round counts as a round without the conflict, so the
  episode (last conflict round 6) closes at 21 as in the table above.
  a2, the node that answered `A`, is served from the round at 12 (H40);
  before H40 the result of the round before stood there and the round
  dialled the dead a1. Before H38 the round at 12 brought the conflict
  back: the dead a1 was held until 21 and the site refused until 30
  (a1's last `A` + 21 s). With a1 alive behind a cut path the samples
  are the same, and the conflict does not come back either: the cost of
  H38 (5.2).
- A quick failback with no conflict before (X -> Y -> X): a1 releases
  activity to a2 at 0; a2's host dies at 6.5 and a1 takes activity back
  at 7. At the defaults a1 has left `ACTIVE` by then (its second `N` at
  6), so no round has two `ACTIVE` nodes.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 3 | N : ACTIVE* | A : NOT_ACTIVE (one `A` of two) | Resolved(a1) (rule 3) | -> a1, rejected |
  | 6 | N : NOT_ACTIVE | A : ACTIVE | Resolved(a2) (rule 2) | -> a2 |
  | 9 | A : NOT_ACTIVE (one `A` of two) | -- (pending) : ACTIVE | Resolved(a2) (rule 2) | -> a2, dial fails |
  | 12 | A : ACTIVE | -- (timeout) : UNKNOWN | Resolved(a1) (rule 2) | -> a1 |

  No episode opens and no round is inconclusive. a1 is served from 12,
  as before H34; the round at 9 dials the dead a2. With a `fall` of 3 or
  more a1 is still `ACTIVE*` at 6 and its `A` at 9 resets the fall run:
  the round at 9 is then inconclusive, and a1, the node with the fresh
  `A`, is served at once (H40). Before H38 such a round met the standard
  test: an episode opened and the dead a2 was held, then the site
  refused until a2's claim ended.
- Operator: ERROR at 6 and again at 18 (the return; each names a1 and the
  deadline 21); one WARN at 21; INFO when the episode closes (R30 point 8).
- Rules: R10, R13 rules 1 to 3, R30 points 1, 2, 5 and 8; TM1, TM12.

SC65 Proxy start or replica restart during a conflict. Replica X runs and
holds a1 (SC12) until its deadline at 9; replica Y restarts at 0.

| t | Replica X | Replica Y | New connection via X | via Y |
| --- | --- | --- | --- | --- |
| 0 to 3 | Held(a1, until 9) | warm-up; the round at 0 gives each node one `A` of two | -> a1 (held) | reset: starting |
| 3 (to 5) | Held(a1, until 9) | the round at 3 confirms both nodes: conflict, nothing to hold; warm-up over: Unresolved(ha-conflict) | -> a1 (held) | reset: ha-conflict |
| 9 | Unresolved(ha-conflict) | Unresolved(ha-conflict) | reset: ha-conflict | reset: ha-conflict |

- Nothing is persisted (`design.md` 4.7): a proxy that starts during a
  conflict has no originally active target and refuses at once after
  warm-up. Replicas can differ for up to `hold` (H34 issue 3, 5.2). The
  human on 2026-12-20: "if beginning state both a1&a2 are active, this
  should be refused" (H40).
- The same in `dr` mode: a start while two sites read a VPN `Up` gives
  `dr-conflict` at once after warm-up (SC39).
- Variant: nodes confirmed one round apart (H41, 2026-12-20: "refuse").
  The refusal at once of the table rests on both nodes being confirmed
  in the same round. When one node is confirmed a round before the
  other, that round has one `ACTIVE` node with a latest `A`: R13 rule 2
  resolves it and warm-up ends on a dial. The conflict declared in the
  next round finds a node that was served last, but the pair was never
  seen settled -- no round saw the other node answer `N` beside that
  dial -- so there is no held target (R30 point 2) and the conflict is
  refused at once. In `ha` mode from a start:

  (A) a2's first answer is late: in the round at 0 a2 is `pending`, or
  its request fails.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 0 | A : UNKNOWN (one `A` of two) | -- (pending) : UNKNOWN | Unresolved(signal-lost); warm-up | reset: starting |
  | 3 | A : ACTIVE | A : UNKNOWN (one `A` of two) | Resolved(a1) (rule 2); warm-up over; not seen settled | -> a1 |
  | 6 | A : ACTIVE | A : ACTIVE | conflict declared, nothing held: Unresolved(ha-conflict) | reset: ha-conflict |

  (B) a1's second answer is late: both nodes answer `A` at 0, a1 is
  `pending` in the round at 3 (its rise count is kept, R10) and answers
  `A` at 6.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 0 | A : UNKNOWN (one `A` of two) | A : UNKNOWN (one `A` of two) | Unresolved(signal-lost); warm-up | reset: starting |
  | 3 | -- (pending) : UNKNOWN (one `A` of two) | A : ACTIVE | Resolved(a2) (rule 2); warm-up over; not seen settled | -> a2 |
  | 6 | A : ACTIVE | A : ACTIVE | conflict declared, nothing held: Unresolved(ha-conflict) | reset: ha-conflict |

  (C) a2 is unreachable at first: its requests fail in the rounds at 0
  and 3, and it answers `A` at 6 and 9.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 0 | A : UNKNOWN (one `A` of two) | -- (failure) : UNKNOWN | Unresolved(signal-lost); warm-up | reset: starting |
  | 3 | A : ACTIVE | -- (failure) : UNKNOWN | Resolved(a1) (rule 2); warm-up over; not seen settled | -> a1 |
  | 6 | A : ACTIVE | A : UNKNOWN (one `A` of two) | Resolved(a1); not seen settled | -> a1 |
  | 9 | A : ACTIVE | A : ACTIVE | conflict declared, nothing held: Unresolved(ha-conflict) | reset: ha-conflict |

  The counter-case of (C): a2's request at 0 fails as before, and a2
  answers `N` once, in the round at 3, before its `A` at 6 and 9.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 3 | A : ACTIVE | N : NOT_ACTIVE | Resolved(a1); a2's `N` beside the dial of a1: seen settled | -> a1 |
  | 6 | A : ACTIVE | A : NOT_ACTIVE (one `A` of two) | Resolved(a1) | -> a1 |
  | 9 | A : ACTIVE | A : ACTIVE | conflict declared: Held(a1, until 24), cause ha-conflict | -> a1 (held) |
  | 24 | A : ACTIVE | A : ACTIVE | Unresolved(ha-conflict) | reset: ha-conflict, from 24 by the clock (R24) |

  In (A) and (B) the node confirmed first is served from 3 and refused
  from 6; before H41 it was held from 6 and refused from 21. One round
  of serving remains, and it is the detection time of `rise` 2: a single
  `A` of the second node is not acted on (R10), so until its second `A`
  the proxy knows of one active node only. In (C) a1 is served from 3
  to 9: a2 first answers at 6 and is confirmed at 9, again one round
  after its first `A`. The round at 3 of (B) is not an
  inconclusive round: a1 is not `ACTIVE` yet. Operator: one ERROR at the
  declaration; its held target reads "none: refused at once, the pair
  was not seen as active and standby", and it names the deadline of the
  episode; no WARN follows (R30 point 8). In the counter-case: as SC12,
  the ERROR names a1 and the deadline 24, and one WARN at 24.
- The same variant in `dr` mode (`mode: dr`, one node per site): site A
  is confirmed a round before site B, whose first reading of `orders` is
  `Up`.

  | t | a1 | b1 | orders A / B | New orders |
  | --- | --- | --- | --- | --- |
  | 0 | A, `Up` : UNKNOWN (one `A` of two) | -- (pending) : UNKNOWN | `none` / `none`; warm-up | reset: starting |
  | 3 | A, `Up` : ACTIVE | A, `Up` : UNKNOWN (one `A` of two) | `Up` / `none` -> site A; warm-up over; not seen settled | -> a1 |
  | 6 | A, `Up` : ACTIVE | A, `Up` : ACTIVE | `Up` / `Up`: conflict declared, nothing held: dr-conflict | reset: dr-conflict |

  No round read site B as other than `Up` beside the dial of site A, so
  the VPN was not seen settled (R21 rule 1, R30 point 2). The
  counter-case: b1 reads `orders` `Standby` in the rounds at 3 and 6 and
  `Up` from 9. The round at 6 has the dial of site A beside a current
  `Standby` at B, the VPN is seen settled, and the conflict declared at
  9 holds site A until 24, then `dr-conflict` (as SC36).
- Rules: R10, R13 rules 1 and 2, R21 rule 1, R26, R30; TM7, TM12.

SC66 Both nodes of a conflict go unread: during the conflict of SC12, SEMP
is lost on both nodes after their last `A` at 12 (the management network
cut, as SC16; the requests time out).

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 6 | A : ACTIVE | A : ACTIVE | conflict declared: Held(a1, until 21) | -> a1 (held) |
| 12 | A : ACTIVE | A : ACTIVE | Held(a1, until 21) | -> a1 (held) |
| 15 | -- (pending) : ACTIVE | -- (pending) : ACTIVE | both keep a latest `A` and claim until 33: Held(a1, until 21) | -> a1 (held) |
| 18 | -- (timeout) : UNKNOWN | -- (timeout) : UNKNOWN | both claim until 33: Held(a1, until 21) | -> a1 (held) |
| 21 to 30 | -- : UNKNOWN | -- : UNKNOWN | both still claim: Unresolved(ha-conflict); the previous target is cleared | reset: ha-conflict, from 21 by the clock |
| 33 | -- : UNKNOWN | -- : UNKNOWN | no claim left; no previous target: Unresolved(signal-lost) (R13 rule 5) | reset: signal-lost |

- Held to the deadline, `ha-conflict` from 21 to 33 (the last `A` + 21 s),
  then `signal-lost` until SEMP is readable again. The episode closes at
  45 if no round sees the conflict after 30.
- SEMP back before 33 while both nodes are still active: the run goes on,
  refused with `ha-conflict`. Back later: `signal-lost` until a node is
  confirmed again (TM1). Both confirmed in one round: `ha-conflict` at
  once, within the episode past its deadline or in a new episode with
  nothing held, since the result before it was a refusal (R30 point 2).
  One confirmed first: `Resolved` to it, and the other's confirmation
  brings the conflict back, refused at once while the episode is open; once
  it has closed (45), it is a new conflict: a1 confirmed at 48 and a2 at
  54 give a new episode at 54. a2 gave no `N` since a1 was resolved at
  48, so the pair was not seen settled in that run of dial results and
  nothing is held: `ha-conflict` at once (R30 point 2, H41; before H41 a1
  was held until 69). Had a2 answered `N` once after 48, a1 would be
  held until 69. An outage of both nodes renews no hold while the
  episode is open (until `hold` after the last conflict round); later,
  the residual of R30 point 1 within the limit of point 2.
- Rules: R13 rules 1 and 5, R30 points 2, 3 and 5; TM12.

SC67 The claimer goes unread: during the conflict of SC12, a2's SEMP fails
after its last `A` at 9 (its requests time out); a2 may still be active.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 6 | A : ACTIVE | A : ACTIVE | conflict declared: Held(a1, until 21) | -> a1 (held) |
| 12 | A : ACTIVE | -- (pending) : ACTIVE, claims until 30 | Held(a1, until 21) | -> a1 (held) |
| 15 | A : ACTIVE | -- (timeout) : UNKNOWN, claims until 30 | Held(a1, until 21) | -> a1 (held) |
| 18 | A : ACTIVE | -- : UNKNOWN, claims until 30 | Held(a1, until 21) | -> a1 (held) |
| 21 to 27 | A : ACTIVE | -- : UNKNOWN | Unresolved(ha-conflict) | reset: ha-conflict |
| 30 | A : ACTIVE | -- : UNKNOWN, claim ended | Resolved(a1) | -> a1 |

- Refused from the deadline until a2's last `A` + 21 s; the episode stays
  open meanwhile and closes at 42 (no conflict round after 27). If a2 is
  confirmed again (two `A`, TM1) by 42, the conflict is back in the same
  episode by the standard test and refused at once: a failing SEMP renews no
  hold while the episode is open. Confirmed after 42: a new conflict. a2
  gave no `N` since a1 was resolved again at 30, so the pair was not
  seen settled in that run of dial results and the conflict is refused
  at once (R30 point 2, H41; before H41 a1 was held again for `hold`).
  Only when a2 answered `N` at least once after 30 is a1 held again for
  `hold` (the residual of R30 point 1).
- Without the kept claim a2's failure would hand the site to a1 at once
  while a2 may still be active, and its return would bring a fresh hold.
- Rules: R10, R13 rules 1 and 2, R30 points 1 and 5; TM12.

SC68 The held node goes unread: during the conflict of SC12, a1's SEMP
fails after its last `A` at 9 (its requests time out: a1 may be alive
behind a cut path, or it died during the overlap); a2 keeps answering `A`.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 6 | A : ACTIVE | A : ACTIVE | conflict declared: Held(a1, until 21) | -> a1 (held) |
| 12 | -- (pending) : ACTIVE, claims until 30 | A : ACTIVE | Held(a1, until 21) | -> a1 (held) |
| 15 | -- (timeout) : UNKNOWN, claims until 30 | A : ACTIVE | Held(a1, until 21) | -> a1 (held) |
| 18 | -- : UNKNOWN, claims until 30 | A : ACTIVE | Held(a1, until 21) | -> a1 (held) |
| 21 to 27 | -- : UNKNOWN | A : ACTIVE | Unresolved(ha-conflict) | reset: ha-conflict |
| 30 | -- : UNKNOWN, claim ended | A : ACTIVE | Resolved(a2) | -> a2 |

- Held to the deadline, refused until a1's last `A` + 21 s, then a2. a1's
  own hold of R14 runs from its verdict at 15 to 30 (a2's being `ACTIVE`
  does not end it during the run) but bounds nothing: the conflict
  deadline governs (R13 rule 1, R14).
- If a1 died during the overlap, new connections fail on it until 21 and are
  refused until 30: the cost of the kept claim (5.2, O5 item 34). Before
  H34, a2 was served from the round after a1's last `A` (12). A failover
  is no conflict, also in the tail of an episode: a failed node gives no
  fresh answer after its last `A` (R13 rule 1, H38; SC6, SC64).
- The cut one round earlier, in the round that would declare the conflict
  (the cost of H38, 5.2): a1's SEMP fails after its `A` at 3, so its
  request is still running in the round at 6, in which a2 is confirmed.

  | t | a1 | a2 | Site A | New connection |
  | --- | --- | --- | --- | --- |
  | 6 | -- (pending) : ACTIVE | A : ACTIVE | inconclusive: Resolved(a2) (R13 rule 1, H40) | -> a2 |
  | 9 | -- (timeout) : UNKNOWN (no hold: not the target) | A : ACTIVE | Resolved(a2) (rule 2); no conflict | -> a2 |
  | 12 | -- : UNKNOWN | A : ACTIVE | Resolved(a2) | -> a2 |

  a2 is served from 6 (H40) while a1 may still be active behind the cut:
  no conflict ERROR, no hold, no refusal. Before H38 the conflict was
  declared at 6, a1 held until 21 and the site refused until 24 (a1's
  last `A` + 21 s). If a1's SEMP is back in time for the round at 9
  (`A`, still `ACTIVE`), both nodes give fresh answers: the conflict is
  declared at 9 and the held target is the node served last, Held(a2,
  until 24). Back later, a1 is `UNKNOWN` and needs two `A`: back at 12,
  the conflict is declared at 15, Held(a2, until 30). From the deadline
  it is refused while both claim.
- Rules: R13 rules 1 and 2, R14, R30 points 4 and 5; TM12; 5.2.

SC69 An HA conflict and a DR conflict at once (`mode: dr`; site A: a1, a2;
site B: b1). `orders` is served at A by a1; a2 claims activity at 0 as in
SC12; the operator promotes `orders` at B at 10; a1 and a2 both read
`orders` `Up`.

| t | Site A | `orders` A / B | VPN result | New orders |
| --- | --- | --- | --- | --- |
| before | Resolved(a1) | `Up` / `Standby` | site A | -> a1 |
| 6 | conflict declared: Held(a1, until 21) | `Up` / `Standby` | site A | -> a1 (held) |
| 12 | Held(a1, until 21) | `Up` / `Up` | conflict declared: site A held until 27, B the standby site | -> a1 (held) until 21 |
| 21 | Unresolved(ha-conflict); a1 and a2 read `Up`, so A counts `Up` | `Up` / `Up` | site A held until 27 | reset: ha-conflict (R23 row 5) |
| 27 | Unresolved(ha-conflict) | `Up` / `Up` | dr-conflict | reset: dr-conflict |

- The route's deadline at 12 is the earlier of the two holds: 21, with
  the cause `ha-conflict` (R24).
- Without counting site A as `Up` through the nodes of its conflict, A's
  value would be `none` from 21 and B would be served while A's nodes
  still serve `orders`: the DR conflict would be lost (R21 rule 1).
- `standby/active` dials b1 until 21 with the cause `ha-conflict` from 6 to
  12 (the hold of the active site, R24); from 12 it follows the held
  picture: b1 until 27, then `dr-conflict`. `active/standby` needs A's standby node: none during the
  HA conflict, so `standby-unavailable` until 21, `ha-conflict` until 27,
  then `dr-conflict` (R23 rows 2, 5 and 6).
- A node of A that reads `N` ends the HA conflict, and a site that stops
  reading `Up` ends the DR conflict; each is served at once on that
  answer (R30 point 3).
- Rules: R21 rule 1, R23 rows 2, 5, 6 and 8, R24, R30 points 3 and 9;
  TM12.

SC70 Reload during a conflict (R27, R30 point 6): the conflict of SC12,
episode opened at 6, deadline 21; in `dr` mode a VPN pinned at A that
reads `Up` at both sites.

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

- The re-evaluation is not a round: it never starts, continues or breaks a
  run and never opens or closes an episode. A reload never lengthens an
  episode's deadline, a claim end or the end of a kept reading, or holds
  through the operator's own change; one that changes nothing a site or
  VPN rests on leaves its hold as it is. A conflict that a reload causes
  but a round detects later (SC27, a probe address pointed at the active
  node) is judged like any other: the changed node makes a pair that
  was not seen settled, so it is refused at once (R30 points 2 and 6,
  H41).
- Rules: R22, R27, R29, R30 points 2, 5 and 6; TM12.

### 4.9 Positive confirmation (2026-12-20, H39, H40)

SC71 Target silent while the other node is confirmed, then reads not
active (the human's case, H40). `ha`, steady on a1. a2 answers `A` in
the rounds at 3 and 6; a1's request of the round at 6 gets no answer and
times out, and a1 stays silent; a2 answers `N` from the round at 9.

| t | a1 | a2 | Site A | New connection |
| --- | --- | --- | --- | --- |
| 3 | A : ACTIVE | A : NOT_ACTIVE (one `A` of two) | Resolved(a1) | -> a1 |
| 6 | -- (pending) : ACTIVE (miss 1 of 2) | A : ACTIVE (confirmed; fresh `A`) | inconclusive: Resolved(a2) (R13 rule 1, H40) | -> a2 |
| 9 | -- (timeout) : UNKNOWN (miss 2; no hold: not the target) | N : ACTIVE* (one `N` of two) | Resolved(a2) (rule 3: the suspect is the previous target) | -> a2, rejected |
| 12 | -- : UNKNOWN | N : NOT_ACTIVE | Unresolved(signal-lost) (rule 5) | reset: signal-lost |
| later | -- : UNKNOWN | N : NOT_ACTIVE | Unresolved(signal-lost) | reset: signal-lost |

- At 6 a2 is confirmed by its second `A` while a1's answer is still
  running: the round is inconclusive, and the node with the fresh `A` is
  served at once (R13 rule 1, H40). The human: "when a2 already answers
  active state (at 6), it should dial to a2 already since there is
  positive confirmation from another node". Before H40 the result of the
  round at 3 stood for this round and a1 was still dialled.
- At 9 a1's timeout is its second miss: `UNKNOWN`. a1 is not the target
  when it leaves `ACTIVE` (the site's last result is `Resolved(a2)`), so
  no hold starts for it (R14). a2 reads `N` for the first time: it is a
  suspect, the only `ACTIVE` node and the previous target, so it is
  still dialled for this round (R13 rule 3, the fall tolerance) and
  rejects as a standby (F-H10).
- At 12 a2 has read `N` twice: `NOT_ACTIVE`. It read `N`, so it is never
  held (R14); a1 is `UNKNOWN` without a hold: `Unresolved(signal-lost)`
  (R13 rule 5). The human: "i would like to change 12 onwards to refuse
  since both sites are not active already". No rule beyond R13 and R14
  is needed for this round.
- "only if a2 remains answered but not active, then we try again on a1":
  a1 is served again only when it is confirmed `ACTIVE` again by two `A`
  answers (R10), 3 to 6 s after its SEMP answers again (TM1); until then
  the site stays refused. The same holds for a2.
- Variants. a2 keeps answering `A`: it is served from 6 with no
  conflict, no hold and no refusal (SC68, the cut one round earlier).
  a1's running answer arrives as `A` and counts at 9: both nodes give
  fresh answers, and the conflict is declared at 9 with a2, the node
  served last, held until 24 (SC12, one node slow). a1's request of the
  round at 6 fails at once instead of running: a1 is a suspect, a2 is
  the only `ACTIVE` node with a latest `A`, and R13 rule 2 gives
  `Resolved(a2)`: the same routes.
- Both nodes active from the start: refused at once after warm-up
  (SC65; the human: "if beginning state both a1&a2 are active, this
  should be refused"); SC65 also has the variant of nodes confirmed one
  round apart, refused at once when the second is confirmed (H41).
- `active/standby` routes: no standby node at 6 (a1 is still `ACTIVE`)
  and at 9 (a1 is `UNKNOWN`), so they reset with `standby-unavailable`
  (R15); from 12 with `signal-lost` (R23 row 5).
- In `dr` mode (the shape of 4.3; steady: `orders` is `Up` at a1 and
  `Standby` at b1, and a2, the HA-standby node, reads it `Down`) the
  round at 6 is decided the same way, and the value of a VPN at the
  site moves with the result: it is the reading of the resolved node in
  its own reply (R19), so from the inconclusive round it is the
  newcomer's, and the kept readings of the old target end for good
  (R29). Two cases show what that can cost (5.2).

  (a) The newcomer's VPN does not read `Up` yet: a2 answers `A` with
  `orders` `Down` in the rounds at 3 and 6 and with `orders` `Up` from
  9; a1 is `pending` at 6 and times out at 9.

  | t | a1 | a2 | Site A | `orders` value at A | New orders |
  | --- | --- | --- | --- | --- | --- |
  | 3 | A, Up : ACTIVE | A, Down : NOT_ACTIVE (one `A` of two) | Resolved(a1) | Up (a1) | -> a1 |
  | 6 | -- (pending) : ACTIVE | A, Down : ACTIVE (confirmed) | inconclusive: Resolved(a2) (H40) | not-up (a2's own reading) | reset: vpn-not-up |
  | 9 | -- (timeout) : UNKNOWN | A, Up : ACTIVE | Resolved(a2) (rule 2) | Up (a2) | -> a2 |

  The refusal lasts until a2's VPN list reads `Up` (R21 rule 4), here
  one round. When a2 has no reading at all (its VPN list never
  answered), the value is `none` and the reset carries `signal-lost`
  (R21 rule 3). Before H40 the result of the round at 3 stood at 6 with
  a1's `Up` kept, and new `orders` connections still went to a1 in that
  round.

  (b) The old target is back before its VPN list answers: a2 answers
  `A` with `orders` `Up` at 3 and 6, and both requests of a1 (P1 and
  the VPN list) are `pending` at 6; at 9 a2's request fails at once
  while a1 answers `A` again and its VPN list request times out; that
  list answers at 12.

  | t | a1 | a2 | Site A | `orders` value at A | New orders |
  | --- | --- | --- | --- | --- | --- |
  | 3 | A, Up : ACTIVE | A, Up : NOT_ACTIVE (one `A` of two) | Resolved(a1) | Up (a1) | -> a1 |
  | 6 | -- (pending) : ACTIVE | A, Up : ACTIVE (confirmed) | inconclusive: Resolved(a2) (H40) | Up (a2); a1's kept readings end (R29) | -> a2 |
  | 9 | A, list timeout : ACTIVE | -- (connect) : ACTIVE* | Resolved(a1) (rule 2) | none (a1's kept `Up` ended at 6) | reset: signal-lost |
  | 12 | A, Up : ACTIVE | -- : UNKNOWN (no hold: not the target) | Resolved(a1) | Up (a1) | -> a1 |

  The refusal lasts until a1's VPN list answers again (R21 rule 3),
  here one round. Before H40 a1 stayed the resolved node at 6 and its
  `Up` of the round at 3 was kept until 24, so the round at 9 still
  dialled a1. When a1's VPN list answers in the round at 6 (only its P1
  is `pending`), that reading is current there, is not ended, and is
  kept from 9: nothing is refused.
- Operator: INFO target change to a2 at 6; WARN probe failures for a1;
  INFO verdicts (a1 `UNKNOWN` at 9, a2 `NOT_ACTIVE` at 12); the refusals
  from 12 carry `signal-lost`; no conflict ERROR.
- Rules: R3, R8, R10, R13 rules 1, 3 and 5, R14; TM1, TM2. The `dr`
  cases: R13 rules 1 and 2, R19, R21 rules 3 and 4, R29.

## 5. What the scenarios show

### 5.1 What the proxy does, per class of scenario

| Class | Scenarios | New connections | Established |
| --- | --- | --- | --- |
| steady state | SC1, SC31, 4.3 steady | to the node P1 resolves as active and whose VPN reads `Up` | untouched |
| faults neither request shows | SC8, SC58 | no change | untouched |
| start, reload | SC2, SC3 | `starting` for 3 to 5 s; a changed target node is never held | untouched |
| controlled HA failover, maintenance | SC4, SC5, SC44, SC62 | `ha`: the old node is dialled and rejects for one round (until 3 to 6 s after the release), then `none-active` until the new node is confirmed; `dr`: `vpn-not-up` for that round, then `none-active`; the new node 3 to 6 s after it takes over | broker decides (U14) |
| crash of the active node | SC6, SC7, SC45 | fail from the crash until the new node is confirmed (TM10): dial failures until the new node is confirmed or the hold ends (18 to 21 s), resets after; SC7 (a hung node): fails only as far as the hung node's TCP behaviour lets a dial fail, which is not known | closed by keepalive (H21) |
| standby node lost or back | SC9, SC10, SC46 | default route unaffected; standby slots `standby-unavailable` | untouched |
| nodes silent, proxy cut off | SC11, SC28, SC29, SC50 (both silent), SC51 | held until 18 to 21 s (dial failures if the nodes are down), then `signal-lost` | keepalive if the nodes are down |
| two active nodes | SC12, SC27, SC59 | the node served before stays the target until 18 to 21 s after the second node claims activity (TM12), then `ha-conflict`; at once when nothing was served before (SC27 from a start) or the pair was never seen as active and standby (H41: nodes confirmed one round apart at a start, SC65; a node changed by a reload, SC27; a node unread since the last refusal, SC66, SC67); when one node's answer is still running in the round that confirms the other, the node that answered is served at once, and it is the held target if the conflict is declared in the next round (H40, SC12); a node of the conflict that goes unread keeps it until 21 s after its last `A` (SC66 to SC68) | untouched |
| no active node | SC13, SC14, SC50 (both `N`) | the suspect is dialled for one round, until 3 to 6 s (`vpn-not-up` in `dr` mode once its VPN is not `Up`), then `none-active` | untouched |
| SEMP unreadable on healthy brokers | SC15, SC16, SC22, SC23, SC24, SC41, SC42, SC43, SC48, SC49, SC61 | held, then `signal-lost` from 18 to 21 s until SEMP is readable and the node is confirmed again, 3 to 6 s later | untouched |
| failover while SEMP is unreadable | SC17 to SC20 | as the line above; a failover is seen only through a node whose SEMP answers | as the event |
| slow SEMP | SC21 | no change for a confirmed node while its answers stay under the 3 s timeout (2 to 3 s: one `pending`, then one round late); a node that turns active is confirmed after 6 to 9 s instead of 3 to 6 s; a request that times out and is followed by a slow answer takes a confirmed node out of `ACTIVE` for two rounds, during which a target is held | untouched |
| DNS failure | SC30 | no change with a last good address; else as a node cut off | as the event |
| DR switchover, promotion | SC32, SC33, SC34, SC40, SC47, SC53 | `none-active` or `vpn-not-up` at once until the new site reads `Up`; a lost site is held, then `signal-lost`; a promotion while the lost site's `Up` is kept is a conflict in which the lost site is held: failures on it, then, only when the conflict deadline comes first, `dr-conflict`, until its reading ends, then the promoted site, at the same time as before H34 | the broker drops clients of a demoted VPN (F-D5, U14) |
| two sites `Up` | SC35, SC36 | the site served before is held from the round that declares the conflict, in which both sites' resolved nodes read `Up` (agent default, O5 item 10); refused with `dr-conflict` 15 to 18 s after the second site reads `Up` (TM12); before that the `Up` site is served; `dr-conflict` at once, with no hold, when the other site was never read as other than `Up` beside the served one (H41: a returning node that reads `Up` from its confirmation after a refusal, SC35; sites confirmed one round apart at a start, SC65) | untouched |
| VPN not replicated, no `pinned_site` | SC39 | `dr-conflict` at once from a start, until `pinned_site` is set; at once too when it appears while one site is served and the other was unread (H41); held for `hold` first only when the other site was read as not `Up` before | untouched |
| conflict episodes | SC63 to SC70 | an overlap that ends inside the hold is not refused; one hold per episode, which closes `hold` after its last conflict round; a start during a conflict refuses at once, also when the nodes or sites are confirmed one round apart (H41); an unread node keeps the conflict until 21 s after its last `A`; an HA conflict at a DR site keeps the DR conflict; a reload can shorten a hold, never lengthen it | untouched |
| positive confirmation | SC71 | a node that answers active while the target's answer is still running is served at once (H40); when it then reads not active while the old target stays silent, it is dialled for one more round, then `signal-lost` until a node is confirmed again | untouched |
| VPN not `Up`, absent | SC37, SC38, SC60 | `vpn-not-up` at once | broker decides (U12) |
| replicas | SC54, SC55 | may differ by one interval; a replica with a broken SEMP path refuses on its own; during a conflict a replica without a held target refuses while the others hold, for up to `hold` | untouched |
| role-targeted routes | SC52, SC56, SC57 | P1 picks the standby node; `dr-conflict` and "no active site" apply; during a DR conflict hold they follow the held picture, during an HA conflict hold the site has no standby node; the node's own VPN reading is not checked | untouched |
| removed | SC25, SC26 | removed with readiness | - |

### 5.2 What the 15 s hold costs, and what it does not

The hold keeps a target that is alive but unread in service for 15 s more
than the fall window: SEMP lost on the active node (SC15, SC41, SC48), a
probe path cut while the data path works (SC28). The keeping of readings
(R29) does the same, for the same 21 s, when only the VPN list fails
(SC61).

Crash failover: not a cost of the 15 s. New connections fail from the
crash until the new node is confirmed, K + 3 to K + 6 s (TM10), for any K
and any hold: during the hold each dial goes to the dead node, stalls for
`dial_timeout` (5 s) and ends with `dial-failed`; after it, the proxy
resets at once with `signal-lost`. The hold changes only how a connection
fails. K is documented at about 30 s (F-H10) and "much shorter in
practice" per the human; it is not measured (C10). Scenarios: SC6, SC7
(if HA takes over), SC19 (crash row), SC45, SC54 (per replica).

SEMP unreadable on healthy brokers: the real cost. Rotated password,
expired certificate, SEMP port blocked, management or probe path cut, VPN
list failing: new connections are refused from 18 to 21 s after the fault
(VPN routes from 15 to 18 s when the VPN list had no answer in the round
of the last `A`, R29) until SEMP
is readable and the node is confirmed again, 3 to 6 s later
(SEMP back between 15 and 21 s: SC15). Scenarios: SC15, SC16, SC22,
SC23, SC24, SC28 (probe path only), SC41, SC43, SC48, SC49, SC55, SC61,
and SC42 only for the VPNs active at the unreadable site; SC20 for a
failover onto an unreadable node; the mirror of SC61 (P1 failing while
the VPN list answers).

Promotion during an outage: when a site is lost and the other site is
promoted while the lost site's last `Up` is still kept (until its hold
ends, 18 to 21 s after the loss), both sites read `Up` (agent default, O5
item 10): a conflict in which the lost site, the one served before, is
held (R30). New connections fail on it until the earlier of the conflict
deadline and the end of its hold, are refused with `dr-conflict` between
the two only when the conflict deadline comes first, and go to the
promoted site once its reading ends (SC34, SC47,
SC51, SC53): the same moment as before H34, with failures instead of
resets before it (H34 issue 5).

The conflict hold (H34, R30). What it costs:

- For up to `hold` after a conflict is declared (TM12) new connections
  still reach the originally active side. In the usual DR cause, a
  promotion while the old site still reads `Up` (SC36), that is the side
  being left: a client that connects there may have to move again when
  the old site is demoted (F-D5). The original side is not always the
  right side; `hold` bounds how long (H34 issue 1).
- Both sides are active meanwhile. What the brokers do with clients and
  with messages published at both sites during the overlap is not
  measured (C5, U23).
- 15 s absorbs a short overlap but gives an operator no time to act: a
  lasting conflict still ends in refusal (issue 2), with the ERROR at
  the declaration as the warning.
- "Originally active" needs memory: a proxy that starts, or a replica that
  restarts, during a conflict refuses at once, so replicas can differ for
  up to `hold` (SC54, SC65; issue 3). Since H41 the memory has a second
  part, the pair seen as active and standby (the cost of H41, below).
- After a site loss, the original is the dead site (issue 5, above).
- An unread node of an HA conflict keeps the conflict for 21 s after its
  last `A` (the kept claim, R30 point 5): if the original node dies during
  an overlap, new connections fail on it until the deadline and are refused
  until 21 s after its last `A`, then go to the survivor (SC68); before H34
  the survivor was served from the round after that `A` (3 s). A failover
  is not affected, onto a node that is not `ACTIVE` or onto one still
  `ACTIVE` (a takeover in the tail of an episode, a quick failback after a
  release): a failed node gives no fresh answer after its last `A`, so it
  never starts a conflict or brings one back (R13 rule 1, H38; SC6,
  SC64). A takeover answered by a node still `ACTIVE` while the failed
  node's request is `pending` gives one inconclusive round, in which the
  node that answered is served at once (H40; SC64, SC71).
- The cost of H38 (O5 item 38). A real conflict in which one node's SEMP
  starts failing in the round the conflict would be declared (its request
  still running then) is not declared while that SEMP keeps failing. The
  node that still answers is served from that round (H40), with no
  conflict ERROR and no refusal. Before H38 the node served before was
  held for `hold` and refused until 21 s after the failing node's last
  `A` (SC68, one round earlier). The mirror: the node whose answer was
  running answers `A` in the next round while the other node's SEMP
  starts failing then. When that request fails at once, nothing is
  declared and R13 rule 2 goes back to the node that answers: the
  newcomer was served for one round. When it hangs, the newcomer is
  `pending`, the out-of-step test declares the conflict (3.1), and the
  held target is the newcomer, the node served last, although its SEMP
  now fails: held to the deadline, refused until its claim ends (its
  last `A` + 21 s), then the node that answers (as SC68 with the nodes
  swapped). When the failing node's SEMP comes back, the conflict is
  declared then, and the held side is the node served last, the one that
  kept answering (SC68: Held(a2, until 30)). A conflict that would
  return inside an episode is the same. A known case is never declared:
  the served node answers fast but every other request fails at once
  (`A` at 0, 6, 12, ..., failures at 3, 9, 15, ...) while the other
  node, taking activity, answers out of phase because every other
  request of it times out (`A` at 3, 9, ..., `pending` at 6, 12, ...):
  from its confirmation at 9 the rounds alternate between `Resolved` of
  the second node (rule 2) and an inconclusive round that serves the
  first node, the one with the fresh `A` (H40), so the target changes
  every round. Otherwise a real conflict is declared one round later
  when the running answer is `A` (TM6).
- The cost of H40 (R13 rule 1). In an inconclusive round the node that
  answers `A` is served at once, before the answer of the node served
  before is known. If that answer then arrives as `A`, the conflict is
  declared one round later and the held target is the newcomer: for up
  to `hold` new connections reach the node that claimed second, not the
  originally active one (SC12, one node slow). The human accepts it: the
  brokers decide among themselves who serves, a node that answers active
  has been given activity, and two active nodes at once is not a
  situation the proxy is designed to arbitrate; the conflict hold is the
  fail-closed net for it. What it buys: a takeover answered while the
  old target's request is still running is served one round earlier
  (SC64, SC68, SC71). In `dr` mode the switch also moves the VPN's
  value to the newcomer's own reading and ends the old target's kept
  readings (R19, R29; SC71, the `dr` cases), which can cost two things:
  - when the newcomer's VPN list does not read `Up` yet, new connections
    of that VPN are refused with `vpn-not-up` (`signal-lost` when it has
    no reading) from the round that confirms it until its list reads
    `Up`; before H40 the old target was still dialled in that round;
  - when the old target is the only node that answers again before its
    own VPN list has answered, new connections of that VPN are refused
    with `signal-lost` until that list answers; before H40 its `Up` was
    kept for 21 s.
- The cost of H41 (R30 point 2). A conflict is held only for a pair that
  the proxy has seen settled in the present run of dial results: one
  node served beside a fresh `N` of the other, or one site served beside
  a current reading other than `Up` at the other. What it buys: a start
  with both nodes active is refused also when the nodes are confirmed
  one round apart. The first is then served for that one round, the
  detection time of `rise` 2, and not for 18 s more (SC65). What it
  costs is always a refusal that comes earlier, never a dial that lasts
  longer:
  - a node that was unreachable for the whole run, never a fresh `N`,
    and then answers active is refused at once, with no hold: at a
    start (SC65 variant C), after a refusal that an outage or a
    conflict left behind (SC66, SC67), and for a node whose identity a
    reload changed (SC27). A standby that answered `N` even once in the
    run gives the hold as before, so where the standby answers in every
    round nothing changes (SC12);
  - in `dr` mode a site that returns still active after a loss (SC35)
    is held against only when the proxy read it as other than `Up`
    beside the promoted site for at least one round, or when no refusal
    was published since the two sites were last seen settled (a
    promotion while the lost site was still held, when the conflict
    deadline did not come before the end of its kept `Up`: SC34 with P
    before 21, SC47, SC51). After a loss longer than the hold the VPN was
    refused with `signal-lost` before the promotion, and a returning
    node whose VPN reads `Up` in the round that confirms it then gives
    `dr-conflict` at once: the promoted site, which is the right one,
    loses new connections 15 s earlier than before H41, until the
    operator sets one site to standby. Whether a booting broker reads
    the VPN `Up` before its node is confirmed is not measured (U10);
  - a VPN that is not replicated and has no `pinned_site`, served while
    the other site was unread, is refused at once when that site
    answers (SC39);
  - the hold depends on what a replica saw before, so replicas with
    different histories differ: one that saw the pair settled holds for
    `hold` while one that started later refuses (as SC54, SC65; issue
    3);
  - the mark is not shown in `/status`: the ERROR of the declaration is
    where an operator reads why nothing is held (R30 point 8).
- After the deadline the result follows the answers: a conflict that ends
  on an answer is served at once, so answers that alternate give
  alternating dial and refusal, as before H34 (no hysteresis, O5 item
  36).
- When the held side is itself silent, new connections stop before the
  hold-off period ends (O5 item 35; SC34).

What it does not cost:

- An overlap that ends inside the hold (promotion before demotion with
  the demotion within 15 s, an HA failover overlap, U11) refuses nothing,
  where before H34 it refused from the declaration until the overlap
  ended (SC63).
- The hold is not renewed within an episode: a conflict that returns
  before the episode closes keeps its deadline (SC64), an SEMP failure
  keeps the claim instead of ending the conflict (SC66 to SC68), a reload
  can only shorten the hold (SC70), and the lower deadlines (R14, R29)
  still end a VPN's hold early (issue 4). What is not guaranteed: a
  conflict that no round sees for `hold` between bursts is a new conflict
  and gets a new hold (R30 point 1), when its pair was seen settled
  again in between (R30 point 2).
- Established connections are untouched, as before.
- Definite "nothing serves" readings are still refused at once (R13 rule
  5, R21 rules 3 and 4).

In all of these, established connections are untouched by the proxy (R25).

### 5.3 What is left open

No decision is open; the agent defaults of O5 in 6.1 can still be
overruled. Everything else is decided, the conflict hold included (H34;
the human accepted its five issues, 5.2) and how an HA conflict starts
(H38, R13 rule 1; its cost in 5.2, its detail O5 item 38), what an
inconclusive round gives (H40), which conflicts are held at all (H41;
its detail O5 item 39) and the defaults of H39; every capture
in 6.2 is a confirmation (H33), among them what the brokers do during a
two-actives overlap (C5).

## 6. Open points and captures

### 6.1 Open points

O1 removed 2026-12-17: the grace is decided, one hold of 15 s (H31).

O2 removed 2026-12-17: the role reading is decided, `local-status` only
(H31).

O3 removed 2026-12-17: `direct-active` is not allowed (H32).

O4 removed 2026-12-17: the mate's view is shown, not used for routing in
v0.1.0 (R17; O5 item 19).

O5 Agent defaults the human may overrule:

1. `pending` (R3): a request still running at round close gives `U` but
   is not a failure. The 3 s SEMP timeout itself is the human's figure
   (H39).
2. `pending` does not break the rise run (R10): a node whose requests
   alternately time out and answer reads `pending`, `A`, `pending`, `A`
   and is confirmed at its second `A` (SC21); so is a node whose answers
   take longer than one round, where `semp.timeout` is set above
   `interval`. If it did break the run, such a node would never be
   confirmed.
3. Round close at tick + (`interval` - 1 s), derived, no key (R2).
4. After rejected credentials: one re-read of the credential files, then
   a backoff from `interval` doubling to a cap of 60 s; any reload ends
   every SEMP backoff, and a changed credential file ends it at once
   (R6). Recovery after a broker-side fix takes at most 60 s plus 3 to
   6 s for the confirmation; after a reload or a credential-file change
   it is at once, plus the confirmation.
5. Fall tolerance (R13 rule 3): a target that reads `N` stays the target
   as a suspect for up to `fall` - 1 rounds, one round at defaults (H39),
   and is dialled meanwhile (SC4, SC13). Only the previous target: a
   lone suspect that is not the previous target is passed over (`design.md`
   E62).
6. Tie-breaks (R13 rules 2 and 4): a confirmed node with a latest `A` wins
   over a suspect; between two suspects the previous target stays. In an
   unbroken run of conflict rounds, a node that claims activity (item 34) is
   not a suspect: two claiming nodes keep the conflict (R13 rule 1).
7. The hold of a silent target (R14) applies only to a target that went
   silent, counted from the tick of its verdict. A node that is not the
   target when it goes silent starts no hold, and only a node `ACTIVE`
   with a latest `A` ends a running one (SC71; `design.md` E62). A target
   that reads `N`
   is never held (item 5, then `none-active` at once if every node of the
   site is `NOT_ACTIVE` or `EXCLUDED`, else `signal-lost`, R13 rule 5); a
   VPN other than `Up` and both sites `Standby` refuse at once (R21). Two
   actives are held by the conflict hold (R30, H34; items 29 to 37), not
   by this hold.
8. Kept readings (R29), separate from the hold: when only the VPN list is
   unreadable, the resolved node's last readings stay for at most 21 s
   after the last round in which they were current; a kept `Up` counts in
   the conflict rule.
9. Only a `NOT_ACTIVE` node is a standby (R15).
10. H22 judged on the observed status: two sites whose resolved nodes
    read `Up`; a site configured active that does not read `Up` yet is
    not counted (R21; SC35, SC36).
11. Reason order when both sites have no value (R21 rule 3):
    `ha-conflict`, `signal-lost`, `none-active`.
12. Pinned VPN (R22, `vpns[].pinned_site`), carried over from `design.md`
    3 and 4.6.
13. `resolution.require_vpn_up` removed: `Up` is required by
    construction (R19).
14. A configured VPN absent at every site is an ERROR and a metric, not a
    start failure (R4, SC60).
15. A cross-check contradiction (not active while a VPN reads `Up` or
    `Standby`; two nodes of a site read `Up`) is a WARN, an ERROR after
    `fall` rounds in a row. The check "`Local Active`, the VPN reads
    `not-up`" is one WARN at its start, one INFO at its end and a
    metric, never an ERROR (2.4, R18).
16. Role-targeted slots (R23): `dr-conflict` and "no active site" apply
    to them; only the `Up` gate on the target node itself is skipped.
    During a DR conflict hold they follow the held picture; during an HA
    conflict hold a slot that needs the site's standby node gives
    `standby-unavailable` (item 33).
17. Warm-up of two rounds with `starting`, for every route (R26).
18. Backstops: watchdog after 9 s, published state valid for 12 s (R28).
19. The mate's view is shown in `/status` and logged, not used for
    routing in v0.1.0; using it as a stand-in sample is a later change
    after capture C7 (R17).
20. Readiness and the health-check port are dropped (section 1); the
    human may restore readiness as a diagnostic.
21. `pending` counts toward the fall run (R10).
22. A round without an attempt (backoff, R6) counts as `U` and resets the
    rise run (R6, R10).
23. The answer that ends an exclusion counts as the node's first sample
    (R10).
24. The deadlines -- the hold of R14, the conflict hold of R30 and the
    end of a kept reading -- are enforced by the clock between rounds,
    each with the reason of its cause: `signal-lost` for R14 and R29,
    `ha-conflict` or `dr-conflict` for R30 (R24, item 29).
25. Bounds: `interval` at least 2 s (R2); `semp.timeout` at most
    2 x `interval` - 1 s, refused at `check-config` and load (R3). They
    make two `pending` rounds in a row impossible (except across a ticker
    restart on reload, R3); without them a node answering `A` in 9 s
    would give `pending`, `pending`, fall out of `ACTIVE` on
    `pending` alone, and flap.
26. "Latest `A`" ignores `pending` rounds (3.1, R13); without this, a
    real two-active pair with one node `pending` (its first slow round;
    every other round where `semp.timeout` is above `interval`) would
    drop from `ha-conflict` to `Resolved` for that round (SC12, SC21).
27. During warm-up every route whose outcome is not a dial resets with
    `starting`, whatever its reason would otherwise be (`dr-conflict`,
    `vpn-not-up`, ...); a route that already resolves to a dial is served;
    after warm-up the real reason is used (R23 row 1, R26).
28. The sample the watchdog sets for a node whose round did not complete
    is a failed `U`: it resets a rise run and counts toward a fall run; it
    is not `pending` (R28).
29. The conflict hold is counted from the tick of the round that declares
    the conflict (TM6): new connections are refused from that tick +
    `hold` (TM12; R30), also between rounds, with `ha-conflict` or
    `dr-conflict`; when the hold of R14 or a kept reading ends at the same
    moment, with the conflict reason (R24).
30. "Originally active" is the target of the last published result before
    the conflict, if it was a dial; with none (a start, a refusal before, a
    reload's re-evaluation that refused, a VPN added by a reload, a changed
    node identity) the conflict is refused at once. Since H41 the pair
    must also have been seen settled in the present run of dial results
    (R30 point 2; item 39). This is narrower than
    the previous target of R13 rules 3 to 5, which survives `Unresolved`
    results. A conflict that returns inside an open episode, by the standard
    test of R13 rule 1, holds the side served by the result published last
    before it returned (a reload's re-evaluation included), which the
    normal rules decided between the runs, so the held side can move within
    one episode (R30 points 1 and 2).
31. One hold per episode: an episode closes in the first round without
    the conflict that comes at least `hold` after its last conflict
    round, once at least `fall` rounds without it were published (15 s,
    five rounds, at defaults); a conflict that returns before that keeps
    the episode's deadline. Residual: a conflict that no round sees for
    `hold` between bursts is a new conflict and gets a new hold, so a
    conflict that recurs at longer intervals is held each time (R30
    point 1), when its pair was seen settled in between (item 39).
32. One key, `resolution.hold`, for both holds (R14, R30); `hold: 0s`
    turns both off, and a conflict is then refused when it is declared.
33. The conflict hold keeps the VPN's whole previous picture, active and
    standby site, so role-targeted routes are held too; during an HA
    conflict hold the site has no standby node, so a slot that needs one
    gives `standby-unavailable` (R30).
34. The kept claim (R30 point 5): in an unbroken run of conflict rounds, a
    node claims activity while its latest answer is `A` and its claim end,
    that `A`'s tick + `fall * interval + hold` (21 s), is after the round's
    tick, whatever its verdict; failures, rounds without an attempt and
    `pending` do not end the claim, and a node that reads `N` stops
    claiming at once. The claim only sustains a run: after a round without
    the conflict, the conflict returns only by the standard test of R13
    rule 1, on fresh answers (H38), so a failover in the tail of an
    episode, also onto a node still `ACTIVE`, is no conflict: a failed node
    gives no fresh answer after its last `A` (SC64). A refused conflict
    clears the site's previous target until the next `Resolved`. So after
    the deadline no rule dials a node of the conflict while both claim, and
    an SEMP failure renews no hold while the episode is open (until `hold`
    after the last conflict round); later, the residual of item 31. Cost:
    an unread node keeps the conflict until 21 s after its last `A`; if the
    original node dies during an overlap, the survivor is served from then
    (SC68), where before H34 it was served from the round after the last
    `A` (3 s).
35. Lower deadlines (R30 point 4): for a VPN the conflict hold never
    outlives the held site's own deadlines (its hold of R14, the end of its
    kept reading, R29), so when the held site is itself silent new
    connections can stop before the hold-off period ends (SC34); for a site
    (HA) the conflict deadline governs, and the hold of R14 bounds nothing
    (R13 rule 1, R14; SC68).
36. No hysteresis after the deadline: a conflict that ends on an answer
    (a node of the conflict reads `N`, or a site's current reading is
    other than `Up`) is served at once by the normal rules, also after
    the deadline, so answers that alternate give alternating dial and
    refusal, as before H34 (R30 point 3).
37. Reload (R27, R30 point 6): a changed `hold` can shorten an open
    episode's deadline (to the earlier of the current one and the opening
    tick + the new `hold`), never lengthen it, and a deadline that has
    passed stays passed. Each node keeps a claim end, set at each `A` with
    the values in force then, and its readings an end for when they are
    kept, set in each round in which they are current (R29); a changed
    `fall`, `interval` or `hold` lowers both to the new formula when that
    is earlier, never raises them. The re-evaluation is not a round: it
    never starts, continues or breaks a run, and never opens or closes an
    episode. A site or VPN whose inputs the reload did not change (for a
    site its nodes and their identity; for a VPN the resolved node of each
    site and its identity, the nodes of an HA conflict at either site, and
    its `pinned_site`) keeps the result the last round left it, a running
    conflict hold with its deadline included (published as `Unresolved`,
    or for a VPN refused, when the reload moved its deadline to or before
    the commit); one whose inputs changed and that meets a conflict is
    refused at once, whether or not an episode is open, and an open
    episode keeps no held target until a return sets one; with no episode
    open, the next conflict round opens one with nothing held. A reload
    never opens an episode, keeps a kept `Up` longer, or holds through the
    operator's own change (SC70).
38. The detail of H38 (agent defaults; the human decided that only fresh
    answers start an HA conflict or bring one back, R13 rule 1). (a) The
    inconclusive round counts as a
    round without the conflict, but never closes an episode: the close
    waits for the next round (R13 rule 1, R30 point 1). What it gives is
    no longer the agent's: until 2026-12-20 it kept the result published
    last; the human decided the other option (H40): the node with the
    fresh `A` is resolved at once, which makes it the originally active
    side if the silent node turns out to be alive and the conflict is
    declared in the next round (SC12). The result published last stands
    only when neither node gave a fresh `A`. (b) The
    out-of-step case of 3.1: in the round after an inconclusive round, the
    node whose answer was then running answers `A` while the other, which
    answered `A` then, is `pending`. The other option: no such clause, so
    two slow nodes out of step are never declared (SC12). (c) A running
    answer that ends in a failure declares nothing: R13 rule 2 keeps the
    node that still answers, with no ERROR and no refusal (5.2, SC68,
    SC71). A
    known case is never declared: the served node answers fast but every
    other request fails at once (`A` at 0, 6, 12, ..., failures at 3, 9,
    15, ...) while the other takes activity and answers out of phase,
    every other request of it timing out (`A` at 3, 9, ..., `pending` at
    6, 12, ...), so from its
    confirmation at 9 the rounds alternate between `Resolved` of the
    second node (rule 2) and an inconclusive round that serves the first
    node, the one with the fresh `A` (H40): the target changes every
    round.
    The other option: let a failure after a `pending` round still count
    the node's last `A` for that round, which brings the quick-failback
    residual back (SC64). Two fresh `A` mean that each node was active
    when its request started; with answers counted one round late the two
    starts can be one interval apart, so a node still `ACTIVE` that takes
    over within about 1 s of the other's late reply meets the test (R30
    point 5).
39. The detail of H41 (agent readings, `design.md` E64; the human decided
    that a staggered start with both nodes active is refused at once,
    and the same per VPN across DR sites). (a) The condition is a mark
    of the pair, "seen settled in the present run of dial results" (R30
    point 2), not a comparison with the rival node: in the accepted case
    of H40 the fresh answerer is still held, since the pair was seen
    settled before the switch. (b) What sets it: for a site only a fresh
    `N` of the other node beside a dial; for a VPN only a current
    reading other than `Up` at the other site beside a dial. A kept
    reading, `none`, an `X`, a failure, a running answer and the dialled
    node's own `N` do not. (c) Every `Unresolved` result, and every
    refusal of a VPN, of any reason ends the run and clears the mark, so
    a node unread since the refusal gives no hold (SC66, SC67) and a
    site that returns reading `Up` at once after a `signal-lost` refusal
    gives none (SC35). The other option: a mark that survives refusals,
    as the previous target does, which would hold for a pair seen long
    ago and bring SC35 back to a hold in every case. (d) A conflict that
    returns inside an open episode needs the mark as an opening does.
    (e) Reload: a site or VPN that is computed again loses the mark, so
    a change of either node's identity clears it, not only a change of
    the dialled node; one that keeps its result keeps it; a
    re-evaluation never sets it (R30 point 6; SC27). (f) A pinned VPN
    never conflicts; its mark is set like any other and cleared when
    the pin is removed, since the VPN is computed again. (g) The mark is
    not in the snapshot or in `/status`; the ERROR of the declaration
    says when it is the reason that nothing is held (R30 point 8).

O6 removed 2026-12-17: readiness is dropped (section 1). The evidence:
under the rules of section 3 readiness changed no target, no refusal, no
reason code and no time in any scenario -- every SEMP failure is `U`
whatever readiness says, a SEMP answer was never overridden, and the
mate's view does not route. It only set a detail: "SEMP unreadable,
broker ready" against "broker not reachable". The SEMP failure class
already tells the common faults apart:

| SEMP class | Tells | Readiness would add |
| --- | --- | --- |
| `auth` (401, 403) | the management service answers; credentials rejected | nothing |
| `tls` | the port answers; certificate or name wrong | nothing |
| `http`, `parse`, `redirect` | the service answers; reply unusable | nothing |
| `connect` refused | host reachable, nothing listens on the SEMP port: SEMP off, wrong port, or broker process down | broker alive or not |
| `timeout`, `pending` | no answer: host down, path cut, firewall, or a hung broker | broker alive or not |

Restored as a diagnostic, it would add that distinction to the detail and
a metric, at the cost of one more port per node, one request per node
per round and a config block; routing would not change.

### 6.2 Captures

All captures confirm the design basis during the build; none blocks a
work order (H33).

The lab unknowns U23, U25 and U26 are defined in `facts.md` section 6.
Here they confirm: U23 confirms R19 to R21 (the four-way picture of 2.4
and the windows of SC32, SC35, SC36, SC40); U25 confirms R17 (needed only
for the later change that uses the mate's view); U26 confirms
`semp.timeout` and TM10. U24 was removed 2026-12-17 with readiness.

Removed 2026-12-17: U27 (paging of the `replication` form; that form is
not asked; paging of the summary form is U8 in `facts.md`).

Also open from `facts.md`: U3 second half (P1 after `release-activity`),
U4 (access level for the VPN list), U5, U8, U9, U10, U11, U12, U14.

Request forms (placeholders only; `<node>` and `<semp-port>` from the lab
config, credentials from files):

```
POST https://<node>:<semp-port>/SEMP   (Basic auth from the credential files)
  P1   <rpc><show><redundancy/></show></rpc>
  P2a  <rpc><show><message-vpn><vpn-name>*</vpn-name></message-vpn></show></rpc>
  next page: send the content of the reply's <more-cookie> as the next request
```

| # | Requests | Node kind | Broker state (`lab-spike.md` label) | Record |
| --- | --- | --- | --- | --- |
| C1 | P1, P2a | all four nodes of a real HA pair with DR | `dr-steady`, `dr-mixed` | every configured VPN's `local-status` and `down-reason` if present; does the four-way picture of 2.4 hold (U23) |
| C2 | P1, P2a every 1 s | all four nodes | `dr-during-demotion`, `dr-both-standby`, `dr-during-activation`, `dr-switched` | the sequence of `local-status` per site and its timing (U10, U23) |
| C3 | P2a | the active site's HA-active node | `dr-vpn-shutdown`, a VPN absent at one site, a DMR VPN right after promotion | `Disabled`, `Down`, absent (U12, U23) |
| C4 | P1, P2a every 1 s | both nodes of each site | `dr-site-ha-failover` | any second in which P1 and the VPN reading of one node disagree (2.4); does a newly active node read `Up` in its first `Local Active` second (SC44, SC45); what a released node reads at once (SC46) |
| C5 | P2a every 1 s | the replicated pair of standalone brokers (steady state done: M7 to M10) | `sa-repl` with the replication bridge up; a demotion then an activation; promotion before demotion | `local-status` with the bridge up (as M7, M8?); the sequence and timing of SC32 and SC36 (U10, U23); if the drill can be isolated, what the brokers do with clients and with messages published at both sites while both read `Up` (the overlap of the conflict hold, R30, SC63) |
| C6 | removed 2026-12-17 with readiness | | | |
| C7 | P1 every 1 s | both nodes | `ha-steady`, `ha-during-failover`, `ha-after-failover`, `ha-during-release`; optionally a new `ha-mate-link-down` | own-role virtual router activity on each node (U25); the release reply (U3) |
| C8 | durations of every SEMP request in the 1 s runs of C2, C4, C7 and C10 | all | every "during" state | p50, p99, maximum; any request without an answer (U26) |
| C9 | P2a with a small `count` and `num-elements` (a capture-tool request; the proxy never sends one) | one node | a broker with more than 100 VPNs, or the largest available | `more-cookie` behaviour and the cookie's shape (U8). Paging was never observed on the lab brokers (one reply, no cookie, up to five VPNs, M1). The proxy's cookie check is an allow-list derived from the schema (F-X1, F-X2 and the request schema; `design.md` 4.1, E21); this capture confirms the real cookie's shape, and widening the list is a one-line change |
| C10 | P1 every 1 s | both nodes | `ha-during-failover`, `ha-during-release` | the longest time both nodes read `Local Active` (U11); the takeover time K (TM10, U26) |

The lab capture tool (`WO-04`) records each exchange with a timestamp and
a duration. It asks exactly the two requests the proxy asks (P1 and P2a);
for the paging capture (C9) only it can add `count` and `num-elements` to
the P2a request, which the proxy itself never does.
