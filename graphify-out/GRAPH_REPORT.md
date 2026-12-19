# Graph Report - solace-proxy  (2026-12-20)

## Corpus Check
- 119 files · ~196,291 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: (none) 15)

## Summary
- 1692 nodes · 5480 edges · 69 communities (65 shown, 4 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 899 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1065c453`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- env
- Work orders
- execute
- 3. The rules
- dev.ps1
- dev.sh
- steps
- with
- Design
- updates
- testing.T
- Facts the design rests on
- solace-proxy -- implementation plan
- Lab spike (LAB-01)
- tag.yml
- The licence of solace-proxy
- outputs
- solace-proxy -- project conventions
- README.md
- github.com/hafio/solace-proxy
- file_test.go
- Recorder
- time.Duration
- net_test.go
- control.go
- archtest_test.go
- ListenerSpec
- wantErr
- Snapshot
- time.Time
- proxy/registry_test.go
- .fill
- RouteOutcome
- NewInitialSnapshot
- testing.T
- t0
- .plan
- testkit/clock_test.go
- registry_test.go
- image
- Target
- Secret
- Node
- relay_test.go
- steps
- binaries
- jobs
- Registry
- AllVerdicts
- ListenerStatus
- TestEnumTexts
- NewError
- registry.go
- AllActivities
- StatusHeader
- fakebroker/main_test.go
- How to add a validated field
- Boundaries
- config
- RouteTables
- start
- go_pkg_strconv
- Backend
- model.NodeID
- RefusalReason
- RouteTable
- Listen
- Error
- TestPeekRecorder

## God Nodes (most connected - your core abstractions)
1. `newRig()` - 36 edges
2. `with` - 33 edges
3. `Snapshot` - 32 edges
4. `newRig()` - 31 edges
5. `Node` - 30 edges
6. `wantErr()` - 29 edges
7. `NewFakeClock()` - 29 edges
8. `newTestRegistry()` - 27 edges
9. `Registry` - 23 edges
10. `TestEnumTexts()` - 23 edges

## Surprising Connections (you probably didn't know these)
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `4.9 Snapshot` --references--> `Snapshot`  [INFERRED]
  docs/plan/design.md → internal/model/snapshot.go
- `4.12 Rule map` --references--> `config`  [INFERRED]
  docs/plan/design.md → tools/fakebroker/config.go
- `Boundaries` --references--> `RouteTable`  [INFERRED]
  docs/architecture.md → internal/proxy/routes.go
- `Boundaries` --references--> `NewRouteTables()`  [INFERRED]
  docs/architecture.md → internal/proxy/routes.go

## Import Cycles
- None detected.

## Communities (69 total, 4 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.05
Nodes (42): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase A -- Foundation, Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane (+34 more)

### Community 2 - "execute"
Cohesion: 0.23
Nodes (9): complain(), execute(), main(), printLine(), TestDiagnosticWriteFailureKeepsExitCode(), TestVersionOutputWriteFailureExitsOne(), TestBuildInfoLong(), TestBuildInfoShort() (+1 more)

### Community 3 - "3. The rules"
Cohesion: 0.06
Nodes (35): 1. Purpose and how to read it, 2.1 The requests, 2.2 What each request tells, per kind of node, 2.3 Role reading: `local-status` only (decided), 2.4 The four-way picture, 2.5 The measurements (M1 to M11), 2. The signals, 3.1 Terms (+27 more)

### Community 4 - "dev.ps1"
Cohesion: 0.14
Nodes (27): Add-LogText(), ConvertTo-Number(), Get-DockerOs(), Get-Log(), Get-Now(), Invoke-Compose(), Invoke-GoTest(), Invoke-Logged() (+19 more)

### Community 5 - "dev.sh"
Cohesion: 0.15
Nodes (31): c(), check_stamp(), compose_task(), docker_os(), expand(), finish(), go_test(), known_task() (+23 more)

### Community 6 - "steps"
Cohesion: 0.06
Nodes (30): NO_COLOR, env, name, runs-on, steps, strategy, jobs, gates (+22 more)

### Community 7 - "with"
Cohesion: 0.07
Nodes (30): with, build-args, cache-from, cache-to, context, exit-code, fetch-depth, file (+22 more)

### Community 8 - "Design"
Cohesion: 0.06
Nodes (33): 10. Security, 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration (+25 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "testing.T"
Cohesion: 0.09
Nodes (31): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestUnimplementedCommandsExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), TestNodeID(), TestNodeIDKeysAMap() (+23 more)

### Community 11 - "Facts the design rests on"
Cohesion: 0.17
Nodes (11): 1. HA activity, 2. Replication (DR), 3. Services, TLS and transport, 4. Go standard library (Go 1.27.5 source), 5. Linux and container runtimes, 5a. Measured on lab brokers, 2026-12-17, 5b. SEMP v1 schema (request and reply XSD, broker 10.26.0), 5c. Documentation research, 2026-12-17 (+3 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.13
Nodes (20): badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret(), noContent(), TestErrorFormat() (+12 more)

### Community 21 - "Recorder"
Cohesion: 0.06
Nodes (45): How to add a metric id, AllProbeKinds(), labelValues(), checkEnum(), CounterDefs(), CounterIDs(), GaugeDefs(), GaugeIDs() (+37 more)

### Community 22 - "time.Duration"
Cohesion: 0.05
Nodes (29): AllFdChecks(), AllLogConnections(), AllProtocols(), AllSempSchemes(), TestKeepaliveUserTimeout(), TestSettingsEnumTexts(), dueAt(), legUserTimeout() (+21 more)

### Community 23 - "net_test.go"
Cohesion: 0.15
Nodes (17): TestBackendCloseDropsConnections(), Accept(), acceptWithin(), Dial(), dialWithin(), Pair(), ReadFull(), readFullWithin() (+9 more)

### Community 24 - "control.go"
Cohesion: 0.15
Nodes (11): AllNodeRoles(), RoleFromText(), TestRoleFromText(), asNet(), TestErrorClassification(), asNet(), TestErrorClassification(), NodeRole (+3 more)

### Community 25 - "archtest_test.go"
Cohesion: 0.12
Nodes (27): checkCase, row, scanResult, How to add a package, The import test, checkCases(), findRoot(), ip() (+19 more)

### Community 26 - "ListenerSpec"
Cohesion: 0.19
Nodes (21): AllSNIActions(), RouteIDs(), TestRouteIDs(), NewRouteTables(), NewRouteTableStore(), routePlainListener(), routeTableFor(), sniRoute() (+13 more)

### Community 27 - "wantErr"
Cohesion: 0.11
Nodes (25): TestAllowSource(), TestAllowSources(), TestBindAddr(), grammars(), hostileValues(), wantErr(), wantHidden(), TestHostileInputInFieldPath() (+17 more)

### Community 28 - "Snapshot"
Cohesion: 0.11
Nodes (15): TestSiteAndVPNViewCloneAreDeep(), CheckView, Episode, Round, RouteView, SiteEpisode, SiteName, SiteView (+7 more)

### Community 29 - "time.Time"
Cohesion: 0.08
Nodes (15): deadWriter, SelfSignedCert(), TestSelfSignedCert(), NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), Clock (+7 more)

### Community 30 - "proxy/registry_test.go"
Cohesion: 0.23
Nodes (24): admit(), ask(), newSignalCtx(), newTestRegistry(), noViolations(), openGauge(), refused(), startWait() (+16 more)

### Community 31 - ".fill"
Cohesion: 0.35
Nodes (11): awaitArmed(), checkCloses(), closedCount(), startCloseAll(), TestRegistryCloseAllClosesWhatIsDueAfterALateTick(), TestRegistryCloseAllSkipsAConnectionThatEndedBeforeItsTurn(), TestRegistryCloseAllSpreadsTheClosesEvenlyOnTheFakeClock(), TestRegistryCloseAllStepHasAFloorAndStaysInsideTheSpread() (+3 more)

### Community 32 - "RouteOutcome"
Cohesion: 0.25
Nodes (3): AllOutcomeKinds(), OutcomeKind, RouteOutcome

### Community 33 - "NewInitialSnapshot"
Cohesion: 0.29
Nodes (6): NewInitialSnapshot(), NewSnapshotHolder(), TestSnapshotHolder(), TestSnapshotHolderConcurrentUse(), TestSnapshotHolderNeverReturnsNil(), SnapshotHolder

### Community 34 - "testing.T"
Cohesion: 0.08
Nodes (42): reply, VPN, rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestHeaderPadding() (+34 more)

### Community 35 - "t0"
Cohesion: 0.20
Nodes (22): NewLogLimiter(), TestLogLimiter(), TestLogLimiterConcurrentUse(), TestLogLimiterPrunesExpiredKeys(), DialOutcome(), RefuseOutcome(), t0(), TestRouteOutcomeAt() (+14 more)

### Community 36 - ".plan"
Cohesion: 0.31
Nodes (8): controlRequest, controlVPN, Bool(), Enum(), TestEnumBoolVersion(), Version(), planVPN(), texts()

### Community 37 - "testkit/clock_test.go"
Cohesion: 0.21
Nodes (20): TestDelayOnADeadConnectionEnds(), New(), TestCloseBeforeStart(), TestHangWithoutHijack(), TestRequestLogIsBounded(), TestScriptCopyAndUpdate(), DefaultStart(), NewFakeClock() (+12 more)

### Community 38 - "registry_test.go"
Cohesion: 0.27
Nodes (14): How to add a validated field, Key(), New(), samples(), TestEveryRuleHasASample(), TestOptional(), TestRegistriesAreIndependent(), TestRegistryDesignMessages() (+6 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "Target"
Cohesion: 0.20
Nodes (7): AllSlots(), DefaultTarget(), TestSlot(), TestTarget(), Selector, Slot, Target

### Community 41 - "Secret"
Cohesion: 0.12
Nodes (11): New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), TestSecretZeroValue(), embeds (+3 more)

### Community 42 - "Node"
Cohesion: 0.05
Nodes (42): Auth, controller, CookieShape, Counts, Failure, Node, Paging, Redundancy (+34 more)

### Community 43 - "relay_test.go"
Cohesion: 0.07
Nodes (70): 9. Admin endpoint, metrics, logs, abort(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern(), read() (+62 more)

### Community 44 - "steps"
Cohesion: 0.39
Nodes (9): steps, steps, steps, steps, id, if, name, run (+1 more)

### Community 45 - "binaries"
Cohesion: 0.25
Nodes (8): if, needs, runs-on, strategy, binaries, target, fail-fast, matrix

### Community 46 - "jobs"
Cohesion: 0.25
Nodes (8): needs, uses, jobs, gates, release, if, needs, runs-on

### Community 47 - "Registry"
Cohesion: 0.09
Nodes (11): syncBuffer, DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), reserve(), SourceKey(), Resolver, ConnInfo, Entry (+3 more)

### Community 48 - "AllVerdicts"
Cohesion: 0.14
Nodes (10): AllVerdicts(), AllVPNValues(), lowerHyphen(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels(), Verdict (+2 more)

### Community 49 - "ListenerStatus"
Cohesion: 0.18
Nodes (8): AllSourceModes(), AllTopologies(), ListenerStatus, ListenerStatusSource, RouteCounters, RouteStatus, SourceMode, Topology

### Community 50 - "TestEnumTexts"
Cohesion: 0.13
Nodes (13): AllByteDirections(), AllConnectionResults(), AllCrossChecks(), AllProbeResults(), AllSiteResultKinds(), FailureClasses(), TestEnumTexts(), TestProbeResultIsFailure() (+5 more)

### Community 51 - "NewError"
Cohesion: 0.15
Nodes (25): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError(), newNameError() (+17 more)

### Community 52 - "registry.go"
Cohesion: 0.22
Nodes (13): bindCheck(), buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile() (+5 more)

### Community 53 - "AllActivities"
Cohesion: 0.60
Nodes (3): AllActivities(), TestActivityKnown(), Activity

### Community 54 - "StatusHeader"
Cohesion: 0.09
Nodes (17): Architecture, Package map, 11. Module boundaries and style, AllModes(), AllReloadResults(), BuildInfo, Dialer, Heartbeat (+9 more)

### Community 55 - "fakebroker/main_test.go"
Cohesion: 0.22
Nodes (16): parseFlags(), ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost() (+8 more)

### Community 56 - "How to add a validated field"
Cohesion: 0.14
Nodes (19): errOf(), Duration(), fmtDuration(), Int(), intValue(), Port(), portValue(), TestDuration() (+11 more)

### Community 57 - "Boundaries"
Cohesion: 0.13
Nodes (28): Boundaries, BrokerText(), cutText(), SNIText(), TestBrokerText(), TestSNIText(), FuzzPeek(), peekSeedHello() (+20 more)

### Community 58 - "config"
Cohesion: 0.25
Nodes (9): backendSpec, config, multiFlag, nodeSpec, BindAddr(), parseBackend(), parseNode(), roles() (+1 more)

### Community 59 - "RouteTables"
Cohesion: 0.43
Nodes (3): routeTablesOrEmpty(), RouteTables, RouteTableStore

### Community 60 - "start"
Cohesion: 0.24
Nodes (9): NewSystemClock(), TestSystemClock(), main(), run(), runUntil(), say(), TestHelpIsNotAnError(), TestRunUsageError() (+1 more)

### Community 61 - "go_pkg_strconv"
Cohesion: 0.47
Nodes (4): AllowSource(), AllowSources(), allowSourceCheck(), allowSourcesCheck()

### Community 62 - "Backend"
Cohesion: 0.15
Nodes (12): Backend, BackendMode, countListener, Announcement(), BackendModes(), NewBackend(), startBackend(), TestAnnounceWriteFailureEndsConnection() (+4 more)

### Community 63 - "model.NodeID"
Cohesion: 0.07
Nodes (23): 16. Engineering defaults chosen by the agent, 4.2 Probe rounds, AllReadingKinds(), AllSamples(), TestNodeViewCloneIsDeep(), TestNodeViewID(), TestRoundResultNode(), TestListenerSpecPortFor() (+15 more)

### Community 64 - "RefusalReason"
Cohesion: 0.25
Nodes (10): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), AllSiteStates(), NodeName, RefusalReason (+2 more)

### Community 66 - "RouteTable"
Cohesion: 0.13
Nodes (8): AllSNIPeekResults(), newRouteTable(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision, RouteRef, RouteTable

### Community 67 - "Listen"
Cohesion: 0.21
Nodes (17): TestDefaultScriptRequiresAuth(), TestReadTimeoutDoesNotCancelADelay(), TestStartAfterClose(), TestNodeServesTLS(), Addr(), Listen(), listen(), TestAcceptWithinTimesOut() (+9 more)

### Community 71 - "TestPeekRecorder"
Cohesion: 0.24
Nodes (3): TestPeekRecorder(), addrConn, peekRecorder

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 346 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Secret` connect `Secret` to `Boundaries`, `file_test.go`, `model.NodeID`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `Entry` connect `Registry` to `control.go`, `proxy/registry_test.go`, `.fill`?**
  _High betweenness centrality (0.011) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.046511627906976744 - nodes in this community are weakly interconnected._
- **Why does `RouteTable` connect `RouteTable` to `time.Duration`, `control.go`, `Boundaries`, `ListenerSpec`, `RouteTables`?**
  _High betweenness centrality (0.011) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05555555555555555 - nodes in this community are weakly interconnected._