# solace-proxy -- implementation plan

Status: draft v2, 2026-12-16, revised after two review passes (section 9).
Extended on 2026-12-17 with transparent mode and the source allow-list
(H15); that extension had one verification pass, not the two full review
passes (section 9).
The signal logic was redecided on 2026-12-17 (H30 to H33, section 9); its
working text is `scenarios.md`. Brought to 2026-12-19: the conflict hold
(H34, H38), the licence (H35, H36) and the topology in transparent mode
(H37). Brought to 2026-12-20: the probe defaults (H39), positive
confirmation (H40) and the limit of the conflict hold to a pair seen as
active and standby (H41).
The whole plan was reviewed on 2026-12-19 and the findings applied the same
day (section 9).
Build state on 2026-12-23: WO-01 to WO-04 and WO-06 to WO-18 are built,
gated on Linux and committed. Open: LAB-01 (its section 8 drills block
WO-05 part A, WO-22 and WO-23), LAB-02, WO-05, WO-19 (only if a load gate
fails), WO-22, WO-23, LAB-03, WO-20 (its standard-mode parts are in work)
and WO-21. Two steps of section 6 have no record of a run: the `ci.yml`
workflow after each phase, so the suite has not run on Windows, and the
human's `/code-review high` after phases D, E and F.

`solace-proxy` is a Layer 4 pass-through proxy for Solace PubSub+
software brokers. It fronts one group of brokers (HA only, DR only, HA with
DR, or HA with DR where only one site has HA; H16), finds the node that is
currently serving, and sends every new TCP connection there. It never
terminates TLS. It is not called a load balancer because it sends every new
connection to the one serving node and spreads no load, and not a gateway
because it does not read or translate the protocol; in transparent mode
"gateway address" means the network next hop that the brokers route client
networks to (A10), not the product.

## Document map

| File | Content |
| --- | --- |
| `README.md` | Scope, decisions, assumptions, phases, decisions needed (none open), risks |
| `facts.md` | Verified Solace, Go and Linux facts with sources; open unknowns |
| `design.md` | Target design: config, probes, state machine, data plane, reload, security, artifacts, capacity |
| `work-orders.md` | The work orders: inputs, deliverables, tests, gates, agent level |
| `lab-spike.md` | Lab protocol the human runs to capture fixtures and confirm unknowns |
| `scenarios.md` | Signal logic (SEMP v1 the only signal, one 15 s hold, readiness dropped): signals, numbered rules, scenario timelines, the agent defaults left for the human (O5) (2026-12-17; revised 2026-12-18, H34 and R30, 2026-12-19, review fixes, and 2026-12-20, H39 to H41; governs the signal logic). Its readable account for the human's review is `docs/behaviour.md` (2026-12-21), which is brought up to date with every change of a rule or a scenario |
| `licence.md` | The licence of the project (H36): why not the Business Source License, what the custom text does, the text itself (written to `LICENSE` by WO-01), the agent's choices LC1 to LC8, the costs |

A reading copy for the human (the explanation document) is kept outside the
repository and is not a plan file.

## 1. Scope

In scope:

- Modes `ha` (one site, exactly 2 nodes) and `dr` (two sites, 1-2 nodes
  each). At least 2 and at most 4 brokers are queried: a config that names
  a single broker is refused at load (H24). The mode is stated in the config
  and checked against the topology. Four named deployment shapes (H16),
  which are the complete list of valid topologies: HA only (`ha`, one site
  of two nodes); DR only (`dr`, two sites of one node each); HA with DR
  (`dr`, two sites of two nodes each); HA with DR on one site only (`dr`,
  one site of two nodes and one of one).
- Protocols http/https, ws/wss, tcp/tcps. All six are plain TCP pass-through;
  the protocol name only decides whether SNI routing is allowed and labels
  logs and metrics. MQTT and AMQP ride as `tcp`/`tcps`.
- Four-way classification, per Message VPN in `dr` mode: active-site active
  node, active-site standby node, standby-site active node, standby-site
  standby node.
- VPN identification by port (plain or TLS) and by TLS SNI host name (TLS
  only).
- Hot reload, read-only admin endpoint (health, readiness, status, metrics).
- A per-listener source allow-list (`allow_sources`, `design.md` 6.2).
- Transparent mode, opt-in per listener (`upstream_source: client`, Linux,
  `design.md` 6.7): the broker-side connection carries the client's IP
  address as source, so the broker sees the client address. The default
  stays the standard mode: two connections, the broker sees the proxy
  address.
- Container image only, with hand-written hardened examples for Compose,
  Podman quadlet and Kubernetes, plus two transparent-mode sets: a rootful
  Podman quadlet set and a rootful Docker Compose set (H29).
- 5,000 to 50,000 concurrent connections. In standard mode the proxy
  scales out as replicas that read one unchanged config file, hold no
  shared state and are all active, on one host or on several (H25); not in
  transparent mode: its instances do not share one config or one client
  network (A10, H37); active-passive by default, several active instances
  with disjoint client networks by configuration.

Out of scope (v1):

- TLS termination, payload inspection (SMF, MQTT, AMQP, HTTP), Host-header or
  URL-path routing, PROXY protocol in either direction (`facts.md` F-T3).
- More than one group per container. Appliances. Solace Cloud services (the
  proxy needs SEMP v1 on the management port of every node; that access is
  not assumed there).
- Broker-to-broker links (mate link, config-sync, replication bridge) and
  REST delivery points (broker-initiated). These bypass the proxy.
- Closing established connections on failover (decision: leave them).
- Transparent mode outside a rootful Podman quadlet or a rootful Docker
  Compose set on Linux (H29): rootless Podman and Docker, and Kubernetes,
  are not supported for it; keeping the client's source port in
  transparent mode (`OPT-9`); any change to host routing or firewall state
  by the proxy (the host set-up ships as example files that the operator
  applies).

## 2. Decisions taken by the human

| # | Topic | Decision |
| --- | --- | --- |
| H1 | Build | Custom Go proxy: static binary, L4 pass-through, built-in poller and role state machine |
| H2 | Scope | One group per container (one of the four shapes of H16) |
| H3 | DR decision | Per Message VPN |
| H4 | Default target | Active site, active node. Other roles: design in this plan, built as a later work order |
| H5 | VPN identification | Port per VPN (plain or TLS) and subdomain via SNI (TLS only) |
| H6 | Failover | Leave established connections alone; only new connections follow the new target |
| H7 | Undetermined target | Hold the last known target for a short grace, then fail closed. Two actives: fail closed at once (changed by H34: held for the hold, then fail closed) |
| H8 | Artifacts | Podman quadlet, Compose file, Kubernetes manifests -- static example files, edited by hand |
| H9 | Executor | Different agent levels per task (section 6) |
| H10 | Scale | 5,000 to 50,000 concurrent connections |
| H11 | Reload | Hot reload on SIGHUP |
| H12 | HA signal | Both health check and SEMP, in a primary / secondary relationship. Superseded 2026-12-17 by H30 to H32: SEMP v1 is the only role signal |
| H13 | Repo | `hafio/solace-proxy`; module `github.com/hafio/solace-proxy`; image `ghcr.io/hafio/solace-proxy` |
| H14 | Lab | A real DR environment and local container brokers are both available |
| H15 | Client address (2026-12-17) | PROXY protocol was tested against a lab broker and is rejected (`facts.md` F-T3); it is not an option. Transparent mode is added as an opt-in per listener; the standard mode (two connections, the broker sees the proxy address) stays the default. A per-listener source allow-list is added as well. Both are in scope for v0.1.0 ("build both"). The topology of transparent mode is decided by H37 (2026-12-19) |
| H16 | Deployment shapes (2026-12-17) | Four shapes are supported and named: HA only (`mode: ha`, one site, two nodes); DR only (`mode: dr`, two sites, one node each: a replicated pair of brokers without HA redundancy); HA with DR (`mode: dr`, two sites, two nodes each); HA with DR on one site only (`mode: dr`, two sites, one of two nodes and one of one). These four are the complete list of valid topologies (H24: a single broker is refused). The product is called a proxy |
| H17 | init-devops and registry (D5, 2026-12-17) | "Yes", as recommended: init-devops in Automatic mode, graphify wiring yes, the GHCR package private until v1.0.0. The licence part of D5 was not answered then. Update 2026-12-17: H26 answers the rest of D5; the package is now public (this replaces "private until v1.0.0") and the licence is chosen; the init-devops and graphify parts stand |
| H18 | CI scan (D6, 2026-12-17) | "Yes", both points as recommended: the image half of `scan` runs only on a Linux daemon, settled in the dev scripts in WO-02; the missing version-against-tag check is raised with the skill |
| H19 | Windows gate (D10, 2026-12-17) | "No": no Windows machine is available. The human starts the `ci.yml` workflow by hand after each phase (it runs both legs); both scripts still vet for both operating systems |
| H20 | Agent tiers (D4, 2026-12-17) | "Judge the type of work and assign the appropriate agent": the agent judges the type of work and assigns the tier; the table in section 6 stands as that judgement and may be adjusted by the agent per work order, the change stated in the work order. This is the sign-off for tiers that are not Sonnet (T1, T3). "Sonnet for everything" is not chosen |
| H21 | Dead-peer timing (D12, 2026-12-17) | "10s, configurable": the default of `keepalive.user_timeout` is `10s` (it was `auto`, 30 s). The key stays configurable (a duration, `auto`, or `0` for off); the keepalive defaults (15 s, 5 s, 3) are unchanged. The human may revisit it after load gate L7 |
| H22 | Two active sites (D2, 2026-12-17) | "Refuse new connection (existing connection intact)", as recommended: H7 is kept. While two sites are active for a VPN the proxy refuses new connections for that VPN until the operator sets one site to standby; established connections are left alone. The runbook step stays, and `OPT-3` stays as backlog. Changed in part by H34 (2026-12-18): the refusal starts after the hold, not at once; "established connections are left alone" stays |
| H23 | Refusal mode (D8, 2026-12-17) | "Accept, then reset", as recommended: while a listener or route has no target the proxy accepts the TCP connection and resets it at once; the listening socket is never closed for that reason (`OPT-6` stays backlog, not chosen). Lab unknown U7 stays: what each client API sees is still measured, but it no longer decides the mode |
| H24 | Minimum two brokers (2026-12-17) | "Refuse a single broker config (min 2 brokers)": a config that names only one broker in total is refused at load, with a message that names the fix. `mode: ha` requires exactly one site of exactly two nodes; `mode: dr` is unchanged (two sites of one or two nodes each, so at least two brokers). The four shapes of H16 are the complete list of valid topologies; a one-node site exists only in `dr` mode. This is a human decision, not a D answer |
| H25 | Scale out (D1, 2026-12-17) | "cap each instance to 20k as per recommended. allow for replicas reading single config, stateless all-active instances, can be deployed across multiple hosts". Option a, as recommended: default cap 20,000 per instance, scale out with room for one instance down (four instances for 50,000, each with its own source address); the fewer-larger-instances alternative (a widened port range) is not chosen. Three requirements on standard mode, each stated in the design and kept true: every replica reads the same config file unchanged, so the config is instance-agnostic (`design.md` 3); instances are stateless and all active, with no shared state, no leader and no coordination, each polling the brokers and deciding alone (`design.md` 14); replicas can run on several hosts, each host with its own source address toward the brokers, while replicas behind one host's bridge share that host's port budget (`design.md` 14, F-L3). Not in transparent mode: its instances do not share one config or one client network (A10; its topology is decided by H37) |
| H26 | Licence and package visibility (D5, 2026-12-17) | "perform init-devops, setup graphify, license BSL, public is fine". BSL meant the Business Source License 1.1 (SPDX id `BUSL-1.1`), which is source-available and not an open-source licence. init-devops Automatic and graphify yes stand (H17). The GHCR package is public (this replaces "private until v1.0.0" in H17). The licence part of this answer (the Business Source License 1.1 and its four parameters, D15) is replaced by H36 (2026-12-19); the rest of H26 stands |
| H27 | Metrics library (D7, 2026-12-17) | "A": option a, as recommended: `prometheus/client_golang`, pinned to an exact version (v1.25.0, `design.md` 10). The hand-written exposition is not chosen |
| H28 | Kubernetes reload (D9, 2026-12-17) | "auto poll", as recommended: on Kubernetes the proxy polls the config file for changes (`reload.watch_interval`, set to 10s in the Kubernetes example and 0 elsewhere; `design.md` 7). The mechanism is unchanged; the alternative (no polling, a rolling restart on every config change) is not chosen |
| H29 | Transparent-mode runtimes (D14, 2026-12-17) | "podman rootful, can docker do the same too? ok to exclude k8"; told that Docker needs root inside the container, the human chose "Also Docker Compose as root". Transparent mode ships two example sets: the rootful Podman quadlet set (`deploy/quadlet-transparent/`, unchanged, two posture exceptions) and a new rootful Docker Compose set (`deploy/compose-transparent/`, three posture exceptions: `NET_RAW` added, host networking, user 0). Kubernetes is excluded and documented as not supported; rootless Podman and rootless Docker cannot work. The lab unknown for the Docker set is U22 |
| H30 | HA and DR signal (D3, 2026-12-17) | "healthcheck port can only determine HA active/standby. will need SEMP to determine DR active/standby. to simplify, use SEMPv1", then "that's why i said to use semp instead, and readiness as a secondary": SEMP v1 first on every node; `/health-check/readiness` as the secondary, a liveness and readiness check, not a role signal ("i think we should use /health-check/readiness instead"); readiness as the secondary is superseded by H31. This replaces the order of H12 and A1 (health check first). SEMP credentials are mandatory in every mode ("Mandatory everywhere"). The replication role per VPN is read with SEMP v1 `show message-vpn *` ("should show the status already - Up / Standby"): `local-status` `Up` / `Standby`, measured on a replicated pair of standalone lab brokers on 2026-12-17, which the human set as the reference ("take this as golden, standby node on standby site will be down"): on the HA-standby node a VPN reads `Down` (stated for the standby site; assumed by the agent for the active site); captures on a real HA pair are confirmations, not blockers. `show redundancy` stays mandatory in every mode (`scenarios.md` 2.4). D11 was left open here and is answered by H31. Working text: `scenarios.md` |
| H31 | Signal details and grace (D3, D11, 2026-12-17) | "to note, /readiness returns 200 for all nodes as long as it's ready (so this should only be used as secondary check or not at all). for SEMP, it doesn't matter what Down actually means, the proxy should not serve traffic to it no matter. reduce grace to 15s"; told that a documented HA takeover takes about 30 s (`facts.md` F-H10), so a 15 s hold ends before it: "30s is the official documentation, it's much shorter in practice. keep 15s". There is one grace, the hold, 15 s (D11 closed). A VPN is served only on a node where its `local-status` reads `Up`; whatever else it reads, the node is not dialled for it and the proxy does not interpret why. The role is read from `local-status` of `show message-vpn *` alone; the `replication` form is not asked. Readiness is never a role signal; it is dropped, with the health-check port: the agent's choice within the human's "secondary check or not at all", because no routing outcome depends on it (`scenarios.md` section 1, 6.1); the human may restore it as a diagnostic. Accepted, established connections untouched: SEMP unreadable on healthy brokers refuses new connections after 21 to 24 s (default changed by H39: 18 to 21 s) until it is readable (`scenarios.md` 5.2). In a crash failover the length of the hold changes nothing for clients: new connections fail from the crash until the new node is confirmed, first because the dial goes to the dead node, then because the proxy refuses |
| H32 | `direct-active` (D3, 2026-12-17) | "direct active not allowed for now.": `direct-active` and `guaranteed-active` are not used and not configurable. A9 is superseded |
| H33 | Lab measurements of the signals before the build (2026-12-17) | The human asked "do you need to measure in lab?"; the agent answered no and the human did not object: for the signal logic, the human's statements and the measurements on lab brokers (`facts.md` F-M1 to F-M11) are the design basis, and every remaining signal capture (`scenarios.md` 6.2) is a confirmation during the build, never a blocker for a work order. Scope: the signals only. The transparent-mode drills (U15 to U19, U22; H29) and the load gates keep their stop conditions |
| H34 | Conflict hold (2026-12-18) | "to be clear, if active/standby becomes active/active, it will continue to serve existing traffic and new traffic to the originally active node, only after the hold off period, it will stop serving new traffic."; asked whether this applies to the HA pair only or also to two DR sites reading `Up`: "apply to both". A conflict (two nodes of a site both active, or a VPN reading `Up` at both sites) is no longer refused at once: the target that was served just before stays the target for `resolution.hold` (15 s), then new connections are refused with `ha-conflict` or `dr-conflict`; established connections are never touched. This replaces the "at once" of H22 and the "conflicts never hold" part of the agent default O5 item 7. The human was told five consequences and answered "the new issues are ok": the originally active side is not always the right side (in the usual DR cause, a promotion while the old site still reads `Up`, it is the side being left), bounded by the hold; 15 s absorbs overlaps but gives an operator no time, so a lasting conflict still ends in refusal; a proxy that starts, or a replica that restarts, during a conflict has no original and refuses at once, so replicas can differ for up to the hold; one hold per conflict episode: a conflict that comes and goes within `hold` is held once, an episode closes only after the conflict has been gone for a full `hold` (15 s, at least five rounds), and a conflict that returns after `hold` or more of absence is a new conflict and gets a new hold (`scenarios.md` R30 point 1, O5 item 31); after a site loss with a promotion inside about 24 s (default changed by H39: 21 s) the original is the lost site, as before. Cost added by the review of R30 (the kept claim): an unread node of an HA conflict keeps counting as active for 24 s (default changed by H39: 21 s) after its last "active" answer, so if the original node dies during an overlap the survivor is served only from 24 s (now 21 s) after that answer, where before H34 it was served from the next round (about 3 s); a failover, also in the tail of an episode and also onto a node still active, opens no episode and is not affected, because only fresh answers start a conflict (H38; `scenarios.md` R13 rule 1, SC64, SC6). The rule is `scenarios.md` R30; the agent's own choices in it are O5 items 29 to 37 |
| H35 | Licensor of the licence (D15 in part, 2026-12-19) | "D15, Solace Professional Services is the licensor." The Licensor is Solace Professional Services. To confirm by the human before the first release (WO-21): whether that is the name the copyright is held under (the Licensor is the copyright owner, so the licence normally names the registered company and not a unit of it; A12). Stands under H36, which replaced the licence text the same day; D15 is answered by H35 and H36 |
| H36 | Custom licence (D15, 2026-12-19) | "switch to draft version, do your best". Context: the human asked for a licence without the time limit of the Business Source License ("which license that does not have this time limit?", "can you help modify BSL to remove the time-limit?"); the agent answered that the Business Source License may not be edited that way and drafted a custom text (`licence.md`); the human then said the words above. The licence is no longer the Business Source License 1.1 (`BUSL-1.1`). It is the custom "solace-proxy Non-Production License 1.0", whose full text is the `LICENSE` block of `licence.md` section 3; SPDX expression `LicenseRef-solace-proxy-NonProduction-1.0`. Source-available, not open source. Non-production use is free; production use only by a separate written agreement with the Licensor; it never changes to another licence. This replaces the licence part of H26 only; the rest of H26 stands (init-devops Automatic, graphify yes, GHCR package public). H35 stands. The text was written by the agent and no lawyer has read it; `licence.md` section 4 lists the agent's eight choices LC1 to LC8 (separate from the 39 agent defaults of O5). The human can replace the text with one from legal any time before the first release (WO-21); nothing blocks on that. D15 is answered by H35 and H36; the Additional Use Grant, the Change Date and the Change License no longer exist |
| H37 | Topology in transparent mode (D13, 2026-12-19) | "both build, default to active passive, configurable to multi-active". Context: the human asked why several transparent instances need disjoint client networks; the agent explained that the constraint comes from IP routing on the broker host (one next hop per destination network), that it is not coded in the proxy and cannot be removed by it, that standard mode (the default, `upstream_source: proxy`) has no such constraint, and that the proxy code is the same in both topologies. Both topologies are delivered. Active-passive is the default and the form of the shipped example sets: one active instance plus a standby that takes over the gateway address (VRRP or similar, outside the proxy). Multi-active is reached by configuration: several active instances, each with its own disjoint client networks. D13 is answered; no decision is open. A10 is restated as fact. Not chosen: active-passive only; multi-active only; dropping transparent mode from v0.1.0 and relying on the proxy's connection log for the client address. The agent's choices TC1 to TC7 (one key `transparent.topology`, one validation rule, same behaviour otherwise, visibility, one config file per instance in multi-active, no shipped VRRP file, one multi-active lab drill) are in `design.md` (E47, 6.7); the human can overrule any of them |
| H38 | Fresh answers start a conflict (2026-12-19) | Asked whether to accept the residual or fix it, the human first asked "when you say node, is it solace nodes? shouldn't the query always be to all nodes, so whoever answers first will give definitely answer?"; the agent explained that every node is queried every round, that an answer is definite only about the node that gave it, that the residual comes from a dead node whose last "active" answer still counts while its request hangs, and proposed "only a fresh answer can start a conflict"; the human answered "yes". Decided by the human: only fresh answers start an HA conflict or bring one back (both nodes answered "active" in the round); a node whose request is still running cannot. Its detail is the agent's (`scenarios.md` O5 item 38): in such an inconclusive round the site's last result stands (changed by H40: the node that answered "active" in that round is served at once) and the next round decides, and the round never closes an episode; with answers slower than one round and out of step, the round after an inconclusive one counts; a running answer that ends in a failure declares nothing. This replaces the residual that the agent had accepted on 2026-12-19 (a takeover by a node still active from a recent claim, held and refused for up to 24 s; default changed by H39); the cost of the kept claim (O5 item 34: the original node dies during a real overlap) stays, accepted under H34. A real conflict is declared one round (3 s) later when the running answer is "active"; when it ends in a failure no conflict is declared and R13 rule 2 serves the other node (`scenarios.md` 5.2; the cost of H38 in the risks table). The rule is `scenarios.md` 3.1 and R13 rule 1 (`design.md` E48); `probes.rise` stays 2..10 as a floor |
| H39 | Probe defaults (2026-12-20) | "each semp call should timeout at 3s. also make action to act after miss 2 instead." Decided by the human: the default of `probes.semp.timeout` is 3 s (was 5 s) and the default of `probes.fall` is 2 (was 3). Both stay config keys with their ranges (`semp.timeout` 1s..30s, `fall` 1..10), and the bound of `scenarios.md` R3 (`semp.timeout` at most 2 x `interval` - 1 s) stays. The derived figures follow (`scenarios.md` 3.7, TM1 to TM12): a node that stops answering "active" leaves `ACTIVE` 6 s after its last such answer (was 9 s); the hold of a silent target and a kept VPN reading end 21 s after it (was 24 s), so SEMP unreadable on healthy brokers refuses new connections after 18 to 21 s (was 21 to 24 s); the watchdog acts after 9 s and a published state is valid for 12 s (were 12 s and 15 s); warm-up is two rounds (was three), so `starting` lasts 3 to 5 s (was 3 to 8 s). With the timeout equal to the interval a request has ended by the next tick: a request still running is seen only in its first slow round, answers of 2 to 3 s count one round late, and a slower answer is a timeout. Consequences recorded by the agent (`scenarios.md` R10, SC4, SC21): a target that reads "not active" is dialled for one more round only (was two), so a controlled failover shows `none-active` until the new node is confirmed; one timed-out request followed by a slow answer takes a confirmed node out of `ACTIVE` for two rounds, during which a target is held, so nothing is refused. Every scenario and figure of the plan was recomputed at these defaults (`design.md` E62); rows above that quote 5 s, 9 s, 21 to 24 s or 24 s state the defaults of their date |
| H40 | Positive confirmation (2026-12-20) | On the case of H39 (`scenarios.md` SC71: steady on a1; a2 answers "active" at 3 and 6 while a1's request of 6 gets no answer; a2 answers "not active" from 9): "in this case, when a2 already answers active state (at 6), it should dial to a2 already since there is positive confirmation from another node. only if a2 remains answered but not active, then we try again on a1. note that if beginning state both a1&a2 are active, this should be refused."; on the round at 12 of that case: "i would like to change 12 onwards to refuse since both sites are not active already."; after the agent's assessment of the conflicts this could introduce: "note that the broker nodes are managing state internally already - when vpn = up by any specific node, it means they have determined internally who is supposed to serve traffic and there after enabled the vpn. solace nodes are not active/active (at least this app is not meant to address that scenario)". Decided by the human: positive confirmation wins over an answer that is still running. The brokers decide among themselves who serves; a node that answers "active" has been given activity; two active nodes at once is not a situation the proxy is designed to arbitrate. In an inconclusive round (H38: two nodes `ACTIVE`, each with a latest "active" answer, one answer still running) the node that answered "active" in that round is served at once; when neither answered in it, the result published last stands as before. Everything else about such a round stays: it is no conflict round, opens, continues and re-times no episode and never closes one, and the out-of-step test still applies to the round after it, so two slow nodes out of step end in a declared conflict, not in a flip. Accepted consequence: if the silent node's answer then arrives as "active", the conflict is declared in the next round and the held target is the node served last, now the node that answered first, not the node served before the switch. This replaces the agent's detail (a) of H38 (`scenarios.md` O5 item 38). The agent's readings, which the human can overrule (`design.md` E62): the conflict hold (`scenarios.md` R30) stays unchanged as the fail-closed net, not a designed operating mode (two nodes with fresh "active" answers: the node served last is held for `hold`, then `ha-conflict`; at a start nothing was served before, so the conflict is refused at once, SC65; the case of two nodes confirmed one round apart at a start is H41); R13 rule 3 dials a lone suspect only when it is the previous target; the hold of R14 belongs to the target only and is not ended by a suspect; "we try again on a1" means that a1 is served again only when it is confirmed active again, so from the round at 12 the site refuses with `signal-lost` by the existing rule 5. The rule is `scenarios.md` R13 rules 1, 3 and 5 and R14; the case is SC71 |
| H41 | Conflict hold only for a pair seen as active and standby (2026-12-20) | The review of H40 found a case that H40's sentence "if beginning state both a1&a2 are active, this should be refused" did not settle: a start with both nodes active in which one node is confirmed a round before the other. The first was served, then held for `hold` and only then refused (18 s of new connections at the defaults). The agent asked: "Staggered start with both nodes active: refuse at once (my recommendation) or keep the 15 s hold (SC65 variant)", with the reason "the second node was never seen as not active", and said that it covers two HA nodes, and the same per VPN across DR sites. The human answered: "1: refuse." Decided by the human: a conflict whose second side the proxy never saw as not active is refused at once, with no hold; the same per VPN across DR sites. The formalisation is the agent's, accepted by the human on 2026-12-23 (`design.md` E64; `scenarios.md` R30 point 2, R21 rule 1, O5 item 39): the conflict hold is granted only if the pair was seen settled in the present run of dial results. For a site: some round had a dial result while another node of the site answered "not active" in that round; the run begins with the first resolved result after a start, after a change of the site's nodes or after a refusal, and ends with a refusal. For a VPN: some round served it at one site while the other site had a current reading other than `Up`. What follows (`scenarios.md` SC65, 5.2): at a staggered start the first node is served for one round (3 s), the detection time of `rise` 2, and the conflict is refused when the second is confirmed, 15 s earlier than before; in the accepted case of H40 the pair was seen settled, so the node that answered first is still held; a standby that answered "not active" even once gives the hold as before. Consequences the human did not see when answering, recorded by the agent and accepted on 2026-12-23: a node that was unreachable for the whole run and then answers "active" is refused at once too (SC65 variant C, SC66, SC67, and SC27 after a reload that changes a node); and in `dr` mode a site that returns still active after a loss longer than the hold (the VPN was refused in between) and reads the VPN `Up` in the round that confirms its node gives `dr-conflict` at once, with no hold of the promoted site (SC35; the risks table) |
| H42 | Node names unique across the group (2026-12-20) | The human: "unique, solace requires router-name to be unique". A node name is unique among all nodes of the group, in both sites, not only inside its site. The rule is in `design.md` 3 (names); WO-06 enforces it at load |
| H43 | Panic line rate-limited per listener (2026-12-20) | The human agreed to the agent's recommendation. The ERROR line of a connection path that panicked is written at most once per listener and minute; the panics in between still end only their own connection, are counted, and the next line carries the count (`design.md` E65) |
| H44 | SEMP logins and connections are reused (2026-12-23) | The human: "also make sure the app is reusing cookies where possible so we are not opening new semp connections every poll". Decided by the human: the prober keeps its HTTP connection to each node and the broker's session cookie between polls. Replaces the agent default E20 (a fresh connection and a Basic login per request), which opened a broker session on every poll; a broker has a limited number of them (`facts.md`, section 3). The details are the agent's (`design.md` 4.1, E20). On the same day the human agreed that a reload extends the validity of the running state (`design.md` 4.9, E38) and accepted the consequences of H41 |


## 3. Assumptions (stated, not yet confirmed)

| # | Assumption | Effect if wrong |
| --- | --- | --- |
| A1 | Superseded 2026-12-17 by H30 and H31 (SEMP v1 is the only role signal; readiness never decides). Was: H12 means: the health-check service is the primary HA signal; SEMP v1 `show redundancy` is the secondary, used only when the primary gives no answer. A definite primary answer always wins; disagreement is logged and counted. The order is configurable | Resolver precedence changes (`design.md` 4.3) |
| A2 | H7's hold applies only when the signal of the current target is lost: the node goes silent (no SEMP answer). A definite reading is never held (`scenarios.md` R13, R14, R21): a VPN that reads other than `Up` and both sites `Standby` refuse at once; two sites `Up` and two active nodes are held by the conflict hold, then refused (R30, H34); a target that reads `N` stays the target as a suspect for up to `fall` - 1 rounds (one at defaults), leaves `ACTIVE` after `fall` samples (3 to 6 s), then gives `none-active` at once | Hold logic changes (`design.md` 4) |
| A3 | Broker state is read with a read-only SEMP account in every mode (credentials mandatory, H30); credentials and CA arrive as mounted files. Whether a non-admin read-only account sees every Message VPN in `show message-vpn *` is unknown U4 / U8; `scenarios.md` SC60 says what the proxy does when a VPN is missing from the reply (it reads `vpn-not-up`, with an ERROR) | Secret handling changes; a VPN the account cannot see is never served |
| A4 | In standard mode, proxy redundancy is N stateless, all-active instances that read one config file, behind an external VIP, DNS name or Kubernetes Service that is outside the proxy (H25), each with its own source address toward the brokers (transparent mode: A10) | Capacity plan changes (`design.md` 14) |
| A5 | Software brokers only; the SEMP v1 management port of every node (8080 plain, 1943 TLS) is reachable from the proxy with the credentials of A3. No other broker service is asked | A node whose SEMP does not answer reads `U`; after the fall window and the 15 s hold new connections are refused (`scenarios.md` 5.2) |
| A6 | Every broker server certificate covers the names clients dial (the proxy names, including per-VPN subdomains) | TLS clients fail name validation; nothing the proxy can fix |
| A7 | The proxy never needs a privileged port inside the container; low ports are published by the runtime (the transparent sets use host networking and publish nothing: an operator-owned host nft redirect instead, `design.md` 13) | Config refuses bind ports below 1024 |
| A8 | Work lands in this repo with one commit per work order, made by the human, or by the agent only on the human's explicit request; pushes, pulls, fetches and tags are always the human's, and the agent never creates a tag | None |
| A9 | Superseded 2026-12-17 by H32 (`direct-active` is not allowed). Was: the default health-check path is `direct-active`: the proxy looks for the HA-active node whatever its message-spool state. `guaranteed-active` is an opt-in that refuses every new connection of the group while that spool is down | One default changes (`design.md` 4.3) |
| A10 | Transparent mode (H15, H37): for a given client network exactly one proxy instance can be on a broker's return path. This is a property of IP routing, not of the proxy: the broker replies to the client address and the broker host picks the next hop by destination address only. H37 delivers both topologies. Active-passive is the default: one active instance plus a standby that takes over the gateway address (VRRP or similar, outside the proxy) serves every broker of the group; in `dr` mode the brokers of both sites, which needs an L3 path from the remote site's brokers back to that gateway; a takeover drops every connection. Multi-active is configured with `transparent.topology: multi-active`: several active instances with disjoint client networks, each listed in that instance's `allow_sources`, no takeover. Transparent mode is therefore not replica-style all-active: its instances do not share one config or one client network, unlike standard mode (H25) | Gate L9 and the capacity plan change (`design.md` 6.7, 14); the operator's routes must match the topology |
| A11 | The 39 agent defaults of `scenarios.md` 6.1 (O5) are built as written unless the human overrules one. Seven have a visible effect (items 10, 7, 16, 8, 2, 20, 19): item 10, H22 is judged on the observed status, that is two sites whose resolved nodes read `Up` (a site configured active that does not read `Up` yet is not counted); item 7, a definite reading refuses at once, without a hold (a VPN other than `Up`, both sites `Standby`); two actives are held by the conflict hold instead (items 29 to 37); item 16, role-targeted routes skip only the `Up` gate on their target node (`dr-conflict` and "no active site" still apply); item 8, a site lost and the other promoted within about 21 s is a conflict in which the lost site is held (failures on it, then, only when the conflict deadline comes first, `dr-conflict`) until the lost site's kept `Up` ends; item 2, a request still running does not break the count toward confirming a new active node, so a node whose requests alternately time out and answer is still confirmed (slow SEMP, answers of 2 to 3 s, delays the confirmation to 6 to 9 s); item 20, readiness and the health-check port are dropped; item 19, the mate's view is shown and logged, not used for routing. Items 29 to 37 give the details of the conflict hold of H34: the deadline counts from the declaring round's tick; "originally active" is the target of the last published round before the conflict, and with none the conflict is refused at once; one hold per episode, which closes only after a full `hold` without the conflict (item 31); one key, `resolution.hold`, for both holds; role-targeted routes follow the held picture. After the review of R30: item 34, the kept claim (inside a run of conflict rounds an unread node's last "active" answer keeps counting for 21 s, so a survivor is served only 21 s after the original's last answer, see the risks table; it never starts a conflict, which needs fresh answers from both nodes, H38); item 35, a VPN's conflict hold never outlives the held site's own deadlines, while for an HA pair the conflict deadline governs; item 36, no hysteresis after the deadline; item 37, a reload can shorten a running conflict hold, never lengthen it, a claim or a kept `Up`; a reload that changes nothing the conflict rests on leaves the hold as it is, and one that changes the nodes or the pin behind a conflict refuses it at once. Item 38 gives the detail of H38: an inconclusive round never closes an episode (what it gives is the human's since H40: the node that answered "active" is served at once); slow answers out of step count in the round after; a running answer that ends in a failure declares nothing, so a real conflict can go undeclared while one node's SEMP fails (see the risks table). Items 5 and 7 were narrowed on 2026-12-20 (`design.md` E62): a lone suspect is dialled only when it is the previous target, and the hold of a silent target belongs to the target only and is not ended by a suspect. Item 39 gives the detail of H41 (`design.md` E64): the pair must have been seen settled in the present run of dial results, a run that every refusal ends, so a node unread since the last refusal, a node changed by a reload and a site that returns reading `Up` at once after a refusal give no hold (see the risks table) | The named rule changes in `design.md` 4 and in the tests of WO-11 and WO-16 |
| A12 | The Licensor is written as "Solace Professional Services", as the human gave it (H35). If the copyright is held under the company's registered name, the human corrects it before the first release. The licence text is the agent's draft (`licence.md`), built as written unless the human replaces it (H36) | The copyright notice and the `LICENSE` file name the wrong owner; the agent changes the name in the `LICENSE` block of `licence.md` section 3 and in the file. A replacement text from legal changes `LICENSE` and the release notes only |

What H7 becomes in the design, stated so it can be overruled:

- The time from the last good probe to refusal is `fall * interval + hold`
  (21 s at defaults, H31, H39), because debounce runs before the hold.
- Two actives inside one site are declared in the first round in which
  both are active and both answered "active" in that round (H38; with
  slow answers out of step, the round after). A node
  that turns active counts only once confirmed after `rise` consecutive
  rounds (3 to 6 s at the default `rise` 2, TM1); a node still active, one
  that stopped answering "active" fewer than `fall` rounds before, needs
  no confirmation. A node whose answer is still running gives no fresh
  answer, so a crash failover is not taken for a conflict; the round is
  inconclusive, the node that answered "active" in it is served at once
  (H40) and the next round decides:
  a real conflict is declared one round (3 s) later when the running
  answer is "active", with the node served last held; when it ends in a
  failure no conflict is declared
  and R13 rule 2 keeps the node that answered (`scenarios.md` R13 rule 1,
  TM6, 5.2, SC12, SC64, SC68, SC71; O5 item 38). `rise` is at least 2
  (range 2..10, `scenarios.md` 3.9) as a floor. Two active sites for a
  VPN are declared from one round. A declared
  conflict is held: the target served just before keeps new connections
  for `hold`, then they are refused (H34, `scenarios.md` R30). It is held
  only for a pair that the proxy has seen as active and standby since its
  last refusal: one round with the other node answering "not active", or
  the other site reading the VPN as other than `Up`, beside the served
  one. Otherwise it is refused at once, as at a start with both nodes
  active, also when they are confirmed one round apart (H41, `scenarios.md`
  R30 point 2, SC65). This is a
  fail-closed net, not a designed operating mode: the brokers decide among
  themselves who serves (H40).
- There is one grace, the hold, 15 s (H31); it applies only while the
  target is unread (`scenarios.md` R14).
- A round closes at its tick + `interval` - 1 s, so `interval` has a minimum
  of 2 s (`scenarios.md` R2, 3.9).
- Nothing is remembered across a restart. Routes refuse with reason
  `starting` until the first verdicts exist (3 to 5 s, `scenarios.md` TM7).

## 4. Architecture at a glance

```
                 clients (SMF, WS, REST, MQTT, AMQP; plain or TLS)
                              |
              VIP / DNS / Service (outside this project)
                              |
   +--------------------------+---------------------------+
   |                    solace-proxy                      |
   |                                                      |
   |  listeners --> route lookup --> dial --> relay       |   data plane
   |  (port or SNI)      |           (splice on Linux)    |
   |                     | reads snapshot (atomic)        |
   |                 +---+----+                           |
   |                 | state  |<--- round results --+     |   control plane
   |                 | store  |                     |     |
   |                 +---+----+              +------+---+ |
   |                     |                   |  probes  | |
   |   admin: healthz, readyz, status,       +------+---+ |
   |          metrics                               |     |
   +------------------------------------------------+-----+
                                                    |
        SEMP v1 only, 8080/1943
                                                    |
      site A: node a1, node a2          site B: node b1, node b2
```

Packages (import direction is one way; `app` is the only composition root;
the allowed imports are in `design.md` 11 and enforced by a test):

| Package | Role |
| --- | --- |
| `cmd/solace-proxy` | Flags and subcommands: `run`, `check-config`, `healthcheck`, `version`; holds the stamped version |
| `internal/model` | Shared types and seams: ids, roles, round results, snapshot, settings structs, metric recorder, clock |
| `internal/validate` | Central validation gate: every operator value is checked here |
| `internal/secret` | Masked secret type and file loader |
| `internal/config` | YAML schema, strict parse, defaults, semantic checks, diff |
| `internal/probe` | SEMP v1 prober (`show redundancy` in every mode, `show message-vpn *` in `dr` mode); round runner; watchdog; DNS task |
| `internal/state` | Debounce, resolver, four-slot role map, hold timers, snapshots |
| `internal/proxy` | Listeners, accept path, source allow-list, SNI peek, dial (transparent dial on Linux), relay, registry, drain |
| `internal/admin` | Admin HTTP: `/healthz`, `/readyz`, `/status`, `/metrics` |
| `internal/metrics` | Metric definitions behind an injected registry |
| `internal/sysinfo` | Self-checks (fd limit, port range, pipes, transparent capability); Linux and stub files |
| `internal/app` | Wiring, lifecycle, signals, reload, shutdown |
| `internal/fakebroker` | Fake broker used by tests and by `tools/fakebroker` |
| `internal/testkit`, `internal/archtest`, `internal/integration` | Test helpers, the import-rule test, the integration suite |
| `tools/labcapture`, `tools/loadgen`, `tools/fakebroker` | Lab capture, load generator, local fake broker |
| `deploy/` | Static Compose, quadlet and Kubernetes examples, the two transparent sets (quadlet and Compose) with their host set-up files, the dev stack, posture tests |

## 5. Phases and work orders

Detail for each work order is in `work-orders.md`. Tiers are defined in
section 6.

| Phase | ID | Title | Tier | Depends on |
| --- | --- | --- | --- | --- |
| A Foundation | WO-01 | Repo skeleton | T2 | - |
| | WO-02 | Dev scripts and CI through init-devops | T2 | WO-01 |
| | WO-03 | Shared model, validation gate, secret type | T2 | WO-02 |
| B Lab spike | WO-04 | Lab capture tool | T2 | WO-03 |
| | LAB-01 | Lab protocol run: part A transparent-mode drills and client checks (gates WO-22 and WO-23); part B signal confirmations (gates nothing, H33) | human | WO-04 |
| | WO-05 | Lab findings and design delta: part A (transparent drills and client findings) gates WO-22 and WO-23; part B (signal confirmations) gates nothing (H33) | T1 | LAB-01 |
| C Configuration | WO-06 | Config schema, strict parse, `check-config` | T2 | WO-03 |
| D Data plane | WO-07 | Relay, registry, limits | T1 | WO-03 |
| | WO-08a | SNI peek and route tables | T1 | WO-03 |
| | WO-08b | Listeners, accept path, dial | T1 | WO-07, WO-08a |
| E Control plane | WO-09 | Fake broker | T2 | WO-03 |
| | WO-10 | Probes | T2 | WO-09 |
| | WO-11 | State store and resolver | T1 | WO-03 |
| F Integration | WO-12 | Metrics, admin endpoint, logging | T2 | WO-03 |
| | WO-13a | App wiring, startup, self-checks | T1 | WO-06..WO-12 |
| | WO-13b | Shutdown and drain | T1 | WO-13a |
| | WO-14 | Hot reload | T1 | WO-13b |
| | WO-15 | Integration suite | T2 | WO-12, WO-14 |
| G Roles | WO-16 | Role-targeted listeners | T1 | WO-15 |
| H Artifacts | WO-17a | Image, Compose example, dev stack | T2 | WO-14; `LICENSE` file (WO-01) |
| | WO-17b | Quadlet and Kubernetes examples, deployment doc | T2 | WO-17a |
| I Scale | WO-18 | Load generator and capacity gates | T2 | WO-15, WO-17a |
| | LAB-02 | Load gates run | human | WO-18 |
| | WO-19 | Tuning from measurements (only if a gate fails) | T1 | LAB-02 |
| J Transparent mode | WO-22 | Transparent dial, capability self-check, status and metrics | T1 | WO-15, WO-05 part A (U15 to U19) |
| | WO-23 | Transparent quadlet and Compose sets, host set-up files, posture test, docs | T2 | WO-17b, WO-18, WO-22 (WO-05 part A through it) |
| | LAB-03 | Transparent-mode lab run and load gate L9 | human | WO-22, WO-23, WO-18 |
| K Release | WO-20 | Docs completion and audit | T2 | all above |
| | WO-21 | Critical review, fixes, release proposal | T1 | WO-20 |

Parallel work: after WO-03 the chains B, C, D, E and WO-12 are independent.
WO-08a carries a test that runs against the ClientHello fixtures (WO-05
part A), and WO-10 and WO-11 carry fixture tests that confirm the signal
logic (WO-05 part B); those tests skip until WO-05 delivers the fixtures,
and no work order waits for them. No signal capture blocks a work order (H33):
WO-10 and WO-11 are built from F-M1 to F-M11 and `scenarios.md`. The `forward
-transparent` mode of WO-04 lets LAB-01 prove the transparent host recipe
and the brokers' return route (U15 to U19) before WO-22 is built; the two
container postures (U17, U22) are proved with throwaway units.

Optional backlog (not scheduled): `OPT-1` preflight `doctor` subcommand (cert
SAN coverage, SEMP access, broker virtual-hostname cross-check); `OPT-2` lab
Compose stack with real broker containers; `OPT-3` `on_conflict:
keep_current`; `OPT-4` more source addresses or a lazy-buffer copy path if
measurements ask for it; `OPT-5` accept and strip an inbound PROXY header;
`OPT-6` close the listening socket while a port-per-VPN listener has no
target; `OPT-7` source allow-lists per SNI route; `OPT-8` a source deny
list; `OPT-9` transparent mode that keeps the client's source port
(HAProxy `usesrc client`; it can upset connection tracking).

## 6. Who does what

- The agent edits files, reads code and logs, and names the gate to run.
- The human runs every gate, every `go get` / `go mod tidy`, every image
  build, every tool run, every lab and load run, every git command that
  touches a remote, and creates every tag.
- Gate hand-off: the human answers "gate done" (the agent then reads
  `scripts/logs/<task>.log`) or pastes the footer line and the failing
  excerpt. The agent fixes only what the log shows, and stops to ask after
  three failed rounds on the same failure. A red gate is never committed.
- One work order is one commit, made by the human, or by the agent only on
  the human's explicit request. Pushes, pulls, fetches and tags are always
  the human's; the agent never creates a tag.
- Standard gate after each work order: `./scripts/dev.sh all cov scan` on
  Linux (the invocation CI runs). No Windows machine is available (H19): the
  PowerShell twin, `pwsh ./scripts/dev.ps1 all cov scan`, runs in CI only,
  and the human starts the `ci.yml` workflow by hand after each phase (it
  runs both legs). While iterating, a single task such as
  `./scripts/dev.sh test` is enough.
- The coverage floor is the last passing total in `scripts/logs/cov.log`. A
  lower total needs added tests or a stated reason in the change.

Agent levels (decision H9):

| Tier | Model | Effort | Used for |
| --- | --- | --- | --- |
| T1 | Fable 5.2 (`claude-fable-5-2`); Opus 5.5 is an acceptable substitute | high; xhigh for WO-11 | Concurrency, the state machine, reload, the data path, design deltas, review triage |
| T2 | Sonnet 5.5 (`claude-sonnet-5-5`) | high; medium for WO-01 and WO-09 | Well-specified libraries, probes, admin, artifacts, tools, docs |
| T3 | Haiku 5.5 (`claude-haiku-5-5`) | default | Mechanical sweeps inside WO-20 only (ASCII check, link check) |

T2 may always replace T3. T1 may always replace T2. Any subagent or workflow
that an executing agent starts runs on Sonnet unless the human says
otherwise.

The tiers stand as the agent's judgement of the type of work (H20, which is
also the sign-off the house rule needs for T1 and T3). The agent may adjust
the tier of a work order when the work turns out lighter or heavier, and
states the change in that work order.

Review: after phases D, E and F, and after WO-22, the human runs
`/code-review high` in a T1 session before the next phase starts. WO-21
runs `/critical-review`.

## 7. Needs a decision

None open. D13, the last one, is answered (H37, 2026-12-19); the agent's
choices that the human can still overrule are listed in `design.md` E47
(TC1 to TC7), `licence.md` section 4 (LC1 to LC8) and `scenarios.md` 6.1 (O5).

D3 and D11 are answered (H30 to H33). `scenarios.md` governs the signal
logic. No decision is open there; the agent defaults of O5 (6.1) can still
be overruled (see A11).

No decision blocks any work order (D13 is answered, H37; D15 is answered,
H36; the `LICENSE` file of WO-01 waits for nothing). WO-10 and WO-11 build the signal logic from `scenarios.md` and `design.md`
section 4; no signal capture blocks them (H33).

Answered on 2026-12-17, and D13 and D15 on 2026-12-19 (the ids are never
renumbered; each answer is a row in section 2):

| # | Answer | Recorded as |
| --- | --- | --- |
| D1 | Cap 20,000 per instance, scale out (four instances for 50,000); replicas read one config, are stateless and all active, and can run on several hosts | H25 |
| D2 | Refuse new connections, established ones intact (H7 kept) | H22 |
| D3 | SEMP v1 is the only role signal; the VPN status is `local-status` of `show message-vpn *` alone; a VPN is served only where it reads `Up`; readiness is never a role signal; `direct-active` is not allowed; captures confirm, never block. A1 and A9 are superseded; A2 is restated by `scenarios.md` R13 and R14 | H30, H31, H32, H33 |
| D4 | The agent judges the type of work and assigns the tier | H20 |
| D5 | Automatic mode, graphify yes, GHCR package public (replaces private until v1.0.0); the licence part (Business Source License 1.1, H26) is replaced by H36, see D15 | H17, H26, H36 |
| D6 | Both points as recommended | H18 |
| D7 | `prometheus/client_golang`, pinned to an exact version | H27 |
| D8 | Accept, then reset; the listening socket stays open | H23 |
| D9 | Kubernetes polls the config file (`reload.watch_interval`) | H28 |
| D10 | No Windows machine; `ci.yml` started by hand after each phase | H19 |
| D11 | One grace, the hold, 15 s | H31 |
| D12 | `user_timeout` default 10s, configurable | H21 |
| D13 | Topology in transparent mode (asked 2026-12-17; A10). Both topologies are built: active-passive by default (one active instance plus a standby that takes over the gateway address, outside the proxy), multi-active by configuration (`transparent.topology`; several active instances with disjoint client networks). Options not chosen: active-passive only; multi-active only; dropping transparent mode from v0.1.0 and relying on the connection log for the client address | H37 |
| D14 | Two transparent sets: rootful Podman quadlet and rootful Docker Compose (as root); Kubernetes excluded | H29 |
| D15 | The licence and its parameters (asked 2026-12-17). The Licensor is Solace Professional Services (H35). The licence is the custom "solace-proxy Non-Production License 1.0" (`licence.md`; SPDX `LicenseRef-solace-proxy-NonProduction-1.0`): non-production use free, production use only by written agreement, never converting. The Additional Use Grant, the Change Date and the Change License no longer exist. Options not chosen: the Business Source License 1.1 with grant "None" and a four-year Change Date; a grant allowing production use; the PolyForm licences (`licence.md` section 1) | H35, H36 |

## 8. Top risks

| Risk | Mitigation |
| --- | --- |
| SNI is documented only for the Java APIs (JCSMP, JMS). Other client APIs may not send it | LAB-01 measures every client API in use (U6). Clients without SNI use port-per-VPN listeners |
| Broker certificates do not cover the proxy names | Deployment prerequisite in the docs; `OPT-1` checks it |
| Unknown broker behaviour in edge states (`local-status` on the four nodes of a real HA pair with DR and during activation, monitor-node replies, standby behaviour per protocol, the real HA takeover time) | The human's statements and F-M1 to F-M11 are the design basis; the captures of `scenarios.md` 6.2 (U3, U4, U8 to U12, U23, U25, U26) and the client checks of `lab-spike.md` section 5 (U5, U6, U7, U14) confirm during the build and block no work order (H33) |
| Every role decision rests on SEMP v1: any loss of the SEMP path (a management-network cut with the data path intact, a rotated SEMP password, an expired certificate) refuses new connections after 18 to 21 s until SEMP is readable and the node is confirmed again; a slow SEMP delays the confirmation of a new active node (answers of 2 to 3 s: 6 to 9 s; normal: 3 to 6 s; an answer slower than the 3 s timeout is a failure; `scenarios.md` TM1, SC21) | Accepted (H31); established connections are untouched; the failure class and the `semp-outage` ERROR name the cause (`scenarios.md` 5.2, R5, R18) |
| A DR promotion within about 21 s of a site loss is a conflict in which the lost site is held: new connections fail on it, then, only when the conflict deadline comes first, are refused with `dr-conflict`, until the lost site's kept `Up` reading ends (18 to 21 s after the loss) | Accepted (H22, H34, `scenarios.md` O5 items 8 and 10); after that the VPN goes to the promoted site; established connections are untouched (`scenarios.md` 5.2, SC34, SC47, SC51, SC53) |
| The originally active side of a conflict is not always the right side: in the usual DR cause, a promotion while the old site still reads `Up`, it is the side being left, and new connections go there for up to `hold` (15 s). What the brokers do with clients and messages during the overlap is not measured. If the original node dies during the overlap, the survivor is served only from 21 s after its last "active" answer (the kept claim, `scenarios.md` R30 point 5, SC68); a takeover after the original node died outside an overlap is not affected, as only fresh answers start a conflict (H38; `scenarios.md` SC64, 5.2) | Accepted (H34: "the new issues are ok"); bounded by `hold`, and by 21 s for the kept claim; an overlap that ends inside it refuses nothing; captured as C5 and U23 (`scenarios.md` 5.2, SC63) |
| The cost of H38: a real conflict in which one node's SEMP starts failing in the round the conflict would be declared (its request still running then) is not declared while that SEMP keeps failing. The node that still answers is served from that round (H40), with no conflict ERROR and no refusal. Before H38 the node served before was held for `hold` and refused until 21 s after the failing node's last `A` (`scenarios.md` SC68, one round earlier). The mirror, the other node's SEMP starting to fail in the round after: a failure at once goes back to the node that answers; a request that hangs declares the conflict by the out-of-step test, with the node that answered first held although its SEMP now fails. When the failing node's SEMP comes back, the conflict is declared then, and the held side is the node served last, the one that kept answering. A known case is never declared: the served node answers fast but every other request fails at once while the other node, taking activity, answers "active" out of phase because every other request of it times out; the target then changes every round (H40) | Accepted as the cost of H38, decided 2026-12-19 (`scenarios.md` 5.2, SC68, O5 item 38); each SEMP failure of the node not served is logged and counted, and the conflict is declared in the first round in which both nodes answer "active"; established connections are untouched |
| The cost of H40: in a round in which one node answers "active" while the answer of the node served before is still running, new connections switch to the node that answered, before the other answer is known. If that answer then arrives as "active", the conflict is declared one round later and the held side is the node that answered first, the newcomer, not the originally active node, for up to `hold` | Accepted by the human, decided 2026-12-20 (H40): the brokers decide among themselves who serves, and two active nodes at once is not a situation the proxy is designed to arbitrate; the conflict hold stays as the fail-closed net; a takeover answered while the old target's request is still running is served one round earlier (`scenarios.md` R13 rule 1, 5.2, SC12, SC71); established connections are untouched |
| The cost of H41: the conflict hold is given only for a pair that the proxy has seen as active and standby since its last refusal, so some conflicts that were held for `hold` (15 s) are now refused at once: a node that was unreachable since the last refusal, or since the start, and then answers "active" beside the served node; a node whose identity a reload changed; and in `dr` mode a site that returns still active after a loss longer than the hold and reads the VPN `Up` in the round that confirms its node, where the promoted site, the right one, loses new connections 15 s earlier, until the operator sets one site to standby. Replicas with different histories differ: one that saw the pair settled holds, one that started later refuses | Decided by the human for the staggered start (H41); the other cases follow from the agent's formalisation, which the human accepted on 2026-12-23 (`design.md` E64). Every such case is a refusal that comes earlier, never a dial that lasts longer; established connections are untouched; the ERROR at the declaration says that the pair was not seen as active and standby; a standby that answers "not active" in every round, the normal state, always gives the hold. Whether a booting broker reads the VPN `Up` before its node is confirmed is not measured (U10; `scenarios.md` SC35, SC65 to SC67, 5.2) |
| A proxy that starts, or a replica that restarts, during a conflict has no originally active target and refuses at once, so replicas can differ for up to `hold` | Accepted (H34); nothing is persisted (`design.md` 4.7); the ERROR at the declaration and `/status` show which replica holds (`scenarios.md` SC54, SC65, 5.2) |
| A failing VPN list alone, while `show redundancy` still answers, refuses the VPN routes after 18 to 21 s (15 to 18 s when the list had no answer in its last round before the fault), although the brokers serve | Accepted (H31); the last readings of the resolved node are kept for at most 21 s (R29); the failure class and the ERROR name the cause (`scenarios.md` SC61, R29) |
| Source ports in standard mode (live connections plus 60 s of TIME_WAIT), fd limit (6 per connection with splice), conntrack table on NAT hosts | Self-checks that fail loud, documented budgets and sizing rule, load gates L1 to L9 |
| In standard mode the broker sees the proxy address for every client; in both modes it depends on the proxy to notice a dead client | Documented; the connection log maps client address to upstream local address; keepalive and user timeout on both legs (D12); transparent mode (H15) where the broker must see the client address |
| Transparent mode widens the container posture: `NET_RAW` is added and host networking is used (and, in the Compose set, the user is root), so the process can originate packets with any source address, open raw and packet sockets, reach host loopback services and bind any host port of 1024 or above | Opt-in per listener; two shipped sets only: the rootful Podman quadlet (user 65532, `NET_RAW` alone; provided U17 holds) and the rootful Docker Compose set (user 0, `NET_RAW` alone; provided U22 holds), each with no new privileges, read-only root and every other capability dropped; a failed unknown stops only its own set (WO-23), and the question returns to the human; each set has its own posture table and forbidden list, while the standard sets keep forbidding all three exceptions (`design.md` 13); a wildcard admin bind refused by config; loopback and link-local clients reset; threat rows in `design.md` 10 |
| Transparent mode allows one instance per client network on the brokers' return path (A10, H37). Active-passive: a takeover drops every connection, and one instance carries the whole load | A standby takes over the gateway address; the per-instance cap is raised because the source-port ceiling no longer binds (`design.md` 14); load gate L9 measures both, including a takeover |
| Multi-active transparent mode: a wrong route on a broker, or a client sent to the wrong instance, breaks its connections (the broker replies to another instance, which resets them); the rule TC2 refuses only sources outside the instance's `allow_sources` | Each instance lists its own client networks in `allow_sources` (required by the config load, `design.md` E47); deployment doc prerequisites (WO-23); drill in LAB-03; the symptom is documented; if the drill fails, multi-active is marked not verified and the question returns to the human |
| Multi-active transparent mode has no takeover: when an instance fails, its client networks are down until the operator changes the brokers' routes and the clients' direction. Capacities do not pool and no instance is spare | Documented (`design.md` 6.7, 14, WO-23); the operator can run active-passive instead (the default) |
| Transparent mode depends on the return route: a broker that answers a client directly (on-link client, missing route through the proxy host) breaks every transparent connection of that client, seen as dial timeouts | Hard prerequisite checked in LAB-01 (U19) and LAB-03; a log hint on transparent dial timeouts; troubleshooting in `docs/operations.md`; fail closed, no silent fallback (`design.md` E16) |
| The proxy cannot verify that a client logs into the VPN its port or SNI name stands for | The broker still enforces: a standby VPN rejects logins (sourced for SMF; measured per protocol in LAB-01). Documented as an operator contract |
| A rolling restart of the proxy drops every connection through that instance | Spread closes on shutdown, PodDisruptionBudget, sizing for one instance down, runbook |
| Replicas are all active and decide alone, so two of them can disagree for about one probe interval during a failover (`design.md` 14) | A stale route ends in a broker-side rejection (`design.md` 1), the client retries, no connection is split and established connections are untouched; the figure is derived, not measured |
| Windows leg of CI on a Linux-only product | Portable code, build-tagged Linux files, D6, D10 |
| The licence is a custom text that no lawyer has read and that has not been tested anywhere; GitHub and licence scanners show an unknown licence ("Other"); each customer's legal team reads an unfamiliar text | Accepted by the human (H36); replaceable by a text from legal any time before the first release (WO-21); `licence.md` section 4 lists what a lawyer should look at first |
| The line between production and non-production is defined only as far as clause 1 of the licence text (`licence.md` section 3) goes: a disaster-recovery or standby environment counts as production (LC3); a pre-production stage with copied live traffic, a paid proof of concept and a demonstration to an end customer are not settled | Accepted by the human (H36); replaceable before the first release; the human can change LC3 or add cases in `licence.md` |

## 9. Review record

Draft v1 was read by five review agents, one per lens (Solace domain, state
machine, data plane and scale, security and posture, executability). The
review raised 68 findings: 3 blockers, 37 major, 28 minor. Four more agents
checked the first four lenses (31 findings confirmed, 22 confirmed in part,
none rejected). The executability lens had no second check; its three blockers
were checked against the init-devops skill files and hold. The findings are
folded into v2. A second pass over v2 (four auditors, each checked by a
verifier) raised 27 more findings (1 blocker, 8 major, 18 minor), none
rejected; those are applied as well. When the findings were written up for
the human, every entry was checked against the plan text once more; that
check found one leftover ambiguity (a `vpn` together with a named site),
now settled in `design.md` 3, 4.6 and 5 and tested in WO-16. Three proposals
of the first review were not taken as written:

- "Five instances for 50,000": the rule `peak / (N - 1) <= cap` gives four.
- "User timeout 120 s with keepalive at 30 s": the kernel lets the user
  timeout override keepalive (`facts.md` F-L14), so the two cannot differ
  that way. See D12.
- "Wait briefly before resetting at a handshake cap": replaced by peek slots
  per listener and dial slots per node, which remove the starvation.

On 2026-12-17 the plan was extended with transparent mode and the source
allow-list (H15, A10, D13, D14, `design.md` 6.2 and 6.7, WO-22, WO-23,
LAB-03, facts F-G16 to F-G18 and F-L16 to F-L27); that extension has not
been through the two review passes above. A verification pass by two
review agents on 2026-12-17 raised 12 design findings (5 major, 7 minor)
and 15 executability findings (7 major, 8 minor), no blockers; all are
applied.

On 2026-12-17 the four deployment shapes were named (H16); no design
behaviour changed. Coverage for the shapes without two HA pairs was added:
`config-dr-single.yaml` and `config-dr-mixed.yaml` (WO-06), one-node-site
tests (WO-10, WO-11, WO-15, WO-16), lab L-SA now required for DR only and
the new unknown U20 (`facts.md`, `lab-spike.md`, WO-05), and the shape names
in the docs lines of WO-17b and WO-20.

On 2026-12-17 the human answered D2, D4, D5 (except the licence), D6, D10
and D12 (H17 to H22); D1, D3, D7, D9, D11, D13, D14 and the licence of
D5 stayed open then. The 10 s default of `user_timeout` (H21) was carried through
`design.md` 3, 6.4, 14 and E7 and added the unknown U21 (`facts.md`,
`lab-spike.md`, WO-05, LAB-02); these edits have not been through a review
pass.

On 2026-12-17 the human answered D8 ("accept, then reset", H23) and decided
that a config naming a single broker is refused (H24); both are carried
through `design.md` 2, 3, 4.7 and 5 and the work orders WO-06, WO-10, WO-11
and WO-16, and have not been through a review pass. Still open then: D1, D3, D7,
D9, D11, D13, D14 and the licence part of D5.

On 2026-12-17, in a later round, the human answered D1, D5 (the licence and
the package visibility), D7, D9 and D14 (H25 to H29) and left D13 open then (a
fuller explanation was asked for). The answers are carried through
`design.md` 3, 7, 8, 9, 10, 13, 14 and 15, the work orders WO-01, WO-02,
WO-05, WO-12, WO-14, WO-17a, WO-17b, WO-18, WO-20, WO-21, WO-22, WO-23,
LAB-02, LAB-03 and the definition of done, `facts.md` and `lab-spike.md`.
New ids: H25 to H29; D15 (the four parameters of the Business Source
License 1.1, which only the human can give); U22 (rootful Docker with the
keys of the Compose transparent set). Still open then: D3, D11, D13 and D15; D3
and D11 (the signal logic) were deliberately not touched. These edits have
not been through a review pass.

On 2026-12-17, in a further round, the human set the signal order (H30:
SEMP v1 first, `/health-check/readiness` as the secondary, SEMP mandatory
in every mode, the VPN role from `show message-vpn *`), and `scenarios.md`
was written as the working text for the rest of D3 and for D11, using
read-only measurements on a standalone lab broker and on a replicated pair
of standalone lab brokers; `design.md`, `facts.md`, `work-orders.md` and
`lab-spike.md` are not yet updated, and `scenarios.md` has not been
through a review pass.

On 2026-12-17, in a further round, the human answered D3 and D11 (H31 to
H33: one hold of 15 s, a VPN served only where it reads `Up`, readiness
never a role signal, `direct-active` not allowed, captures as
confirmations), and `scenarios.md` was revised to the decided logic with
the findings of an independent review; `design.md`, `facts.md`,
`work-orders.md` and `lab-spike.md` are not yet updated.

On 2026-12-17 the signal logic was redecided (H30 to H33): SEMP v1 is the
only signal, one hold of 15 s, readiness dropped, `direct-active` not
allowed. `scenarios.md` was written and reviewed three times by independent
agents, with all findings applied; `design.md`, `work-orders.md`,
`lab-spike.md`, `facts.md` and this file were then brought in line. On
2026-12-17 the rewritten documents had one review pass by two independent
agents (`design.md` against `scenarios.md`: no blocker, 4 major, 13 minor,
15 implementer questions; the other documents: no blocker, 6 major, 22
minor), all applied the same day; the applied corrections themselves were
not reviewed again.

On 2026-12-18 the human decided H34 (the conflict hold: two actives are held
for `hold`, then refused; for the HA pair and for two DR sites). The design
author applied it to `scenarios.md` and `design.md` the same day, and the
companions (this file, `work-orders.md`, `lab-spike.md`, the explanation
document) were aligned the same day. An independent review of R30 raised 12
findings (4 blockers, 4 major, 4 minor); the design author applied all of
them to `scenarios.md` and `design.md` the same day, and the companions were
aligned again. A verification pass by the same reviewer closed all twelve and
raised five new points (1 major, 4 minor), no blocker; the design author
applied them the same day. That last round was not reviewed again.

On 2026-12-19 the human named the Licensor of the licence (H35: Solace
Professional Services). D15 stays open for the Additional Use Grant, the
Change Date and the Change License; the agent added the limits the licence
text sets and a recommendation for each to D15. Later on 2026-12-19 the
human switched the licence to the custom text of `licence.md` (H36); D15 is
answered, and D13 was then the only open decision; the companion edits were not
reviewed. Later on 2026-12-19 the human answered D13 (H37: both topologies,
active-passive by default, multi-active by configuration); no decision is
open. The agent carried it through `design.md` (3, 6.7, 7, 14, E47), the work
orders, `lab-spike.md`, `facts.md` and the explanation document; these edits
were not reviewed. On 2026-12-19 an independent review of the whole plan by
four agents raised 8 major and 33 minor findings, no blocker; the design
author applied the eleven conflict-hold findings the same day (the `rise`
minimum became 2; one residual accepted and documented), and the remaining
findings were applied by a companion agent the same day. A verification
pass by the conflict-hold reviewer closed all eleven of its findings and
raised six new points (1 major, 2 minor, 3 low), all wording; the design
author applied them the same day. That last round was not reviewed again.
Later on 2026-12-19 the human decided H38 (only fresh answers start or
bring back an HA conflict), replacing the residual accepted earlier that
day; the design author applied it to `scenarios.md`, `design.md`,
`work-orders.md` and this file the same day. A verification found the
rule complete and safe against failed nodes and raised eight points (1
major, 2 minor, 5 low); the major one was that the cost of H38 was not
written down (`scenarios.md` 5.2). The design author applied all eight the
same day; that last round was not reviewed again.

On 2026-12-20 the human decided H39 (the defaults `semp.timeout` 3 s and
`fall` 2) and H40 (positive confirmation: in an inconclusive round the
node that answers "active" is served at once). The agent applied both the
same day to `scenarios.md` (R3, R10, R13, R14, the figures of 3.7, every
scenario recomputed, and the new SC71), `design.md` (E62),
`work-orders.md`, `docs/architecture.md` and this file, with its own
readings recorded in E62 (the conflict hold kept as the fail-closed net;
R13 rule 3 for the previous target only; the hold of R14 for the target
only). These edits were not reviewed.

The same day a review of the H40 change in the state store found the
staggered start (two active nodes confirmed one round apart: served, held
for `hold`, then refused), and the human decided H41: refused at once.
The agent applied it to `scenarios.md` (R21 rule 1, R30 points 2, 3, 6
and 8, SC27, SC35, SC39, SC65 to SC67, SC70, TM12, 5.1, 5.2, O5 item 39),
`design.md` (4.5, 4.6, 4.10, 7, 9, 15, E64), `work-orders.md`,
`docs/architecture.md` and this file, with its formalisation and
readings recorded in E64. These edits were not reviewed.
