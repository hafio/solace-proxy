# Graph Report - solace-proxy  (2026-12-20)

## Corpus Check
- 120 files · ~200,622 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: (none) 15)

## Summary
- 1729 nodes · 5679 edges · 83 communities (72 shown, 11 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 982 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `4498aa77`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- env
- Work orders
- 11. Module boundaries and style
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
- How to add a metric id
- The licence of solace-proxy
- outputs
- solace-proxy -- project conventions
- README.md
- github.com/hafio/solace-proxy
- file_test.go
- testkit.Recorder
- time.Duration
- net_test.go
- control.go
- archtest_test.go
- ListenerSpec
- names.go
- Snapshot
- time.Time
- proxy/registry_test.go
- .fill
- RouteOutcome
- Snapshot
- newRig
- t0
- .plan
- testkit/clock_test.go
- registry_test.go
- image
- Target
- Secret
- reply.go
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
- Node
- StatusHeader
- fakebroker/main_test.go
- How to add a validated field
- Boundaries
- config
- RouteTables
- start
- parse
- Backend
- model.NodeID
- RefusalReason
- time.Time
- RouteTable
- Listen
- numbers.go
- TestSettingsEnumTexts
- grammars
- TestPeekRecorder
- solace-proxy/main_test.go
- rig
- startWait
- Failure
- fakeTB
- AllVPNStates
- multiFlag
- AllDialErrorReasons
- BrokerText

## God Nodes (most connected - your core abstractions)
1. `newRig()` - 41 edges
2. `newRig()` - 36 edges
3. `with` - 33 edges
4. `newTestRegistry()` - 32 edges
5. `Snapshot` - 32 edges
6. `newTestRelayer()` - 30 edges
7. `Node` - 30 edges
8. `NewFakeClock()` - 30 edges
9. `wantErr()` - 29 edges
10. `newNotifyClock()` - 27 edges

## Surprising Connections (you probably didn't know these)
- `4.2 Probe rounds` --references--> `RoundResult`  [INFERRED]
  docs/plan/design.md → internal/model/round.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `4.9 Snapshot` --references--> `Snapshot`  [INFERRED]
  docs/plan/design.md → internal/model/snapshot.go
- `4.12 Rule map` --references--> `config`  [INFERRED]
  docs/plan/design.md → tools/fakebroker/config.go
- `Boundaries` --references--> `Relayer`  [INFERRED]
  docs/architecture.md → internal/proxy/relay.go

## Import Cycles
- None detected.

## Communities (83 total, 11 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.05
Nodes (42): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase A -- Foundation, Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane (+34 more)

### Community 2 - "11. Module boundaries and style"
Cohesion: 0.16
Nodes (12): Architecture, Boundaries, Package map, 11. Module boundaries and style, TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue(), BuildInfo (+4 more)

### Community 3 - "3. The rules"
Cohesion: 0.06
Nodes (35): 1. Purpose and how to read it, 2.1 The requests, 2.2 What each request tells, per kind of node, 2.3 Role reading: `local-status` only (decided), 2.4 The four-way picture, 2.5 The measurements (M1 to M11), 2. The signals, 3.1 Terms (+27 more)

### Community 4 - "dev.ps1"
Cohesion: 0.14
Nodes (27): Add-LogText(), ConvertTo-Number(), Get-DockerOs(), Get-Log(), Get-Now(), Invoke-Compose(), Invoke-GoTest(), Invoke-Logged() (+19 more)

### Community 5 - "dev.sh"
Cohesion: 0.10
Nodes (39): concurrency, cancel-in-progress, group, name, on, push, permissions, tags (+31 more)

### Community 6 - "steps"
Cohesion: 0.06
Nodes (30): NO_COLOR, env, name, runs-on, steps, strategy, jobs, gates (+22 more)

### Community 7 - "with"
Cohesion: 0.07
Nodes (30): with, build-args, cache-from, cache-to, context, exit-code, fetch-depth, file (+22 more)

### Community 8 - "Design"
Cohesion: 0.06
Nodes (34): 10. Security, 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration (+26 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "testing.T"
Cohesion: 0.08
Nodes (35): checkEnum(), TestNodeID(), TestNodeIDKeysAMap(), TestRouteIDString(), TestHistogramBuckets(), TestMetricDefCheck(), TestMetricKindString(), AllRefusalReasons() (+27 more)

### Community 11 - "Facts the design rests on"
Cohesion: 0.18
Nodes (10): 1. HA activity, 2. Replication (DR), 3. Services, TLS and transport, 5. Linux and container runtimes, 5a. Measured on lab brokers, 2026-12-17, 5b. SEMP v1 schema (request and reply XSD, broker 10.26.0), 5c. Documentation research, 2026-12-17, 6. Lab unknowns (confirmed by captures) (+2 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "How to add a metric id"
Cohesion: 0.15
Nodes (20): How to add a metric id, labelValues(), CounterDefs(), CounterIDs(), GaugeDefs(), GaugeIDs(), HistogramDefs(), HistogramIDs() (+12 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.11
Nodes (21): badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret(), noContent(), TestErrorFormat() (+13 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.16
Nodes (10): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), CounterID, GaugeID, HistogramID (+2 more)

### Community 22 - "time.Duration"
Cohesion: 0.08
Nodes (18): TestKeepaliveUserTimeout(), KeepAliveConfig(), legUserTimeout(), SetUserTimeout(), TestKeepAliveConfigCarriesTheLeg(), drain(), DialControl, DialSpec (+10 more)

### Community 23 - "net_test.go"
Cohesion: 0.20
Nodes (18): startBackend(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), Accept(), acceptWithin(), Dial(), dialWithin() (+10 more)

### Community 24 - "control.go"
Cohesion: 0.17
Nodes (7): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole, SnapshotSource, stringEnum, peekFault

### Community 25 - "archtest_test.go"
Cohesion: 0.12
Nodes (27): checkCase, row, scanResult, How to add a package, The import test, checkCases(), findRoot(), ip() (+19 more)

### Community 26 - "ListenerSpec"
Cohesion: 0.19
Nodes (21): AllSNIActions(), RouteIDs(), TestRouteIDs(), NewRouteTables(), routePlainListener(), routeTableFor(), sniRoute(), sniRouteListener() (+13 more)

### Community 27 - "names.go"
Cohesion: 0.15
Nodes (20): 4. Go standard library (Go 1.27.5 source), isDigit(), allDigits(), Host(), host(), isHexNumber(), labelRule(), ServerName() (+12 more)

### Community 28 - "Snapshot"
Cohesion: 0.10
Nodes (18): AllReadingKinds(), TestSiteAndVPNViewCloneAreDeep(), CheckView, Episode, P2aOutcome, Reading, ReadingKind, SiteEpisode (+10 more)

### Community 29 - "time.Time"
Cohesion: 0.12
Nodes (11): SelfSignedCert(), TestSelfSignedCert(), NewHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), Clock, Heartbeat, heartbeat (+3 more)

### Community 30 - "proxy/registry_test.go"
Cohesion: 0.25
Nodes (26): SourceKey(), admit(), ask(), newTestRegistry(), noViolations(), openGauge(), refused(), TestRegistryAdmitWithoutACloseFunctionPanics() (+18 more)

### Community 31 - ".fill"
Cohesion: 0.22
Nodes (15): awaitArmed(), dueAt(), checkCloses(), closedCount(), startCloseAll(), TestDueAtIsExactAndDoesNotOverflow(), TestRegistryCloseAllClosesWhatIsDueAfterALateTick(), TestRegistryCloseAllOf20000ConnectionsFinishesAtTheSpread() (+7 more)

### Community 32 - "RouteOutcome"
Cohesion: 0.14
Nodes (6): AllOutcomeKinds(), OutcomeKind, RouteCounters, RouteOutcome, RouteState, RouteStatus

### Community 33 - "Snapshot"
Cohesion: 0.13
Nodes (12): NewInitialSnapshot(), NewSnapshotHolder(), TestSnapshotHolder(), TestSnapshotHolderConcurrentUse(), TestSnapshotHolderNeverReturnsNil(), NodeClass, Round, RouteView (+4 more)

### Community 34 - "newRig"
Cohesion: 0.11
Nodes (21): rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestGzipReply(), TestHeaderPadding(), TestOutOfRangeStatusAnswers500(), TestRawBody(), TestRequestRecordKeepsNoCredential() (+13 more)

### Community 35 - "t0"
Cohesion: 0.18
Nodes (23): TestHeartbeat(), NewLogLimiter(), TestLogLimiter(), TestLogLimiterConcurrentUse(), TestLogLimiterPrunesExpiredKeys(), DialOutcome(), RefuseOutcome(), t0() (+15 more)

### Community 36 - ".plan"
Cohesion: 0.15
Nodes (15): controlRequest, controlVPN, Redundancy, TestNewRedundancyF_M4(), TestRedundancyReplies(), DefaultScript(), NewRedundancy(), NewVPN() (+7 more)

### Community 37 - "testkit/clock_test.go"
Cohesion: 0.21
Nodes (20): TestDelayOnADeadConnectionEnds(), New(), TestCloseBeforeStart(), TestHangWithoutHijack(), TestRequestLogIsBounded(), TestScriptCopyAndUpdate(), DefaultStart(), NewFakeClock() (+12 more)

### Community 38 - "registry_test.go"
Cohesion: 0.17
Nodes (21): How to add a validated field, AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), Key(), wantErr(), allowSourceCheck() (+13 more)

### Community 39 - "image"
Cohesion: 0.25
Nodes (8): if, needs, outputs, permissions, runs-on, image, ref, packages

### Community 40 - "Target"
Cohesion: 0.20
Nodes (7): AllSlots(), DefaultTarget(), TestSlot(), TestTarget(), Selector, Slot, Target

### Community 41 - "Secret"
Cohesion: 0.12
Nodes (11): New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), TestSecretZeroValue(), embeds (+3 more)

### Community 42 - "reply.go"
Cohesion: 0.14
Nodes (20): Auth, CookieShape, Paging, Script, VPN, boolText(), cookieXML(), elem() (+12 more)

### Community 43 - "relay_test.go"
Cohesion: 0.07
Nodes (84): 9. Admin endpoint, metrics, logs, abort(), attached(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern() (+76 more)

### Community 44 - "steps"
Cohesion: 0.39
Nodes (9): steps, steps, steps, steps, id, if, name, run (+1 more)

### Community 45 - "binaries"
Cohesion: 0.18
Nodes (11): if, needs, permissions, runs-on, strategy, binaries, target, contents (+3 more)

### Community 46 - "jobs"
Cohesion: 0.25
Nodes (8): needs, uses, jobs, gates, release, if, needs, runs-on

### Community 47 - "Registry"
Cohesion: 0.08
Nodes (13): syncBuffer, DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), listenerLimit(), reserve(), Resolver, Admission, ConnInfo (+5 more)

### Community 48 - "AllVerdicts"
Cohesion: 0.25
Nodes (5): AllVerdicts(), lowerHyphen(), TestVerdictLabel(), verdictLabels(), Verdict

### Community 49 - "ListenerStatus"
Cohesion: 0.22
Nodes (5): AllSourceModes(), ListenerStatus, ListenerStatusSource, Protocol, SourceMode

### Community 50 - "TestEnumTexts"
Cohesion: 0.08
Nodes (20): AllActivities(), AllByteDirections(), AllConnectionResults(), AllCrossChecks(), AllProbeKinds(), AllSamples(), AllSiteResultKinds(), AllSNIPeekResults() (+12 more)

### Community 51 - "NewError"
Cohesion: 0.16
Nodes (18): cleanField(), echoName(), echoSafe(), isLower(), isUpper(), NewError(), newNameError(), safeByte() (+10 more)

### Community 52 - "registry.go"
Cohesion: 0.24
Nodes (11): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), Check (+3 more)

### Community 53 - "Node"
Cohesion: 0.17
Nodes (11): controller, Counts, Node, Request, abort(), credentialOK(), newRequest(), respond() (+3 more)

### Community 54 - "StatusHeader"
Cohesion: 0.14
Nodes (9): AllModes(), AllReloadResults(), Mode, Readiness, ReadinessSource, ReloadResult, ReloadStatus, StatusHeader (+1 more)

### Community 55 - "fakebroker/main_test.go"
Cohesion: 0.22
Nodes (16): parseFlags(), ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost() (+8 more)

### Community 56 - "How to add a validated field"
Cohesion: 0.20
Nodes (12): errOf(), Duration(), fmtDuration(), TestDuration(), TestDurationZeroForms(), TestFmtDuration(), TestInt(), TestIntUnbounded() (+4 more)

### Community 57 - "Boundaries"
Cohesion: 0.15
Nodes (23): SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck(), peekCheckFixture() (+15 more)

### Community 58 - "config"
Cohesion: 0.29
Nodes (10): backendSpec, config, nodeSpec, BindAddr(), TestBindAddr(), Name(), bindCheck(), parseBackend() (+2 more)

### Community 59 - "RouteTables"
Cohesion: 0.67
Nodes (4): NewRouteTableStore(), routeTablesOrEmpty(), RouteTables, RouteTableStore

### Community 60 - "start"
Cohesion: 0.16
Nodes (15): complain(), execute(), main(), printLine(), TestDiagnosticWriteFailureKeepsExitCode(), TestVersionOutputWriteFailureExitsOne(), NewSystemClock(), TestSystemClock() (+7 more)

### Community 61 - "parse"
Cohesion: 0.17
Nodes (17): reply, TestCookiesAreBoundToTheirNode(), TestPagingLimitCookies(), parse(), vpn(), TestFailures(), TestVPNReplies(), cookieOf() (+9 more)

### Community 62 - "Backend"
Cohesion: 0.13
Nodes (10): Backend, BackendMode, countListener, stack, Announcement(), BackendModes(), NewBackend(), TestAnnounceWriteFailureEndsConnection() (+2 more)

### Community 63 - "model.NodeID"
Cohesion: 0.08
Nodes (18): 16. Engineering defaults chosen by the agent, AllProbeResults(), FailureClasses(), TestProbeResultIsFailure(), TestNodeViewCloneIsDeep(), TestNodeViewID(), TestRoundResultNode(), TestListenerSpecPortFor() (+10 more)

### Community 64 - "RefusalReason"
Cohesion: 0.25
Nodes (10): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), AllSiteStates(), NodeName, RefusalReason (+2 more)

### Community 66 - "RouteTable"
Cohesion: 0.15
Nodes (7): newRouteTable(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision, RouteRef, RouteTable

### Community 67 - "Listen"
Cohesion: 0.21
Nodes (17): TestDefaultScriptRequiresAuth(), TestReadTimeoutDoesNotCancelADelay(), TestStartAfterClose(), TestNodeServesTLS(), Addr(), Listen(), listen(), TestAcceptWithinTimesOut() (+9 more)

### Community 68 - "numbers.go"
Cohesion: 0.24
Nodes (11): Bool(), Enum(), Int(), intValue(), Port(), portValue(), TestEnumBoolVersion(), TestPort() (+3 more)

### Community 69 - "TestSettingsEnumTexts"
Cohesion: 0.17
Nodes (9): AllFdChecks(), AllLogConnections(), AllProtocols(), AllSempSchemes(), TestSettingsEnumTexts(), FdCheck, LimitsSpec, LogConnections (+1 more)

### Community 70 - "grammars"
Cohesion: 0.26
Nodes (9): grammars(), hostileValues(), wantHidden(), TestHostileInputInFieldPath(), TestHostileInputInLists(), TestHostileInputIsRefusedByEveryGrammar(), TestFilePathEchoesOnlySafeValues(), grammar (+1 more)

### Community 71 - "TestPeekRecorder"
Cohesion: 0.24
Nodes (3): TestPeekRecorder(), addrConn, peekRecorder

### Community 72 - "solace-proxy/main_test.go"
Cohesion: 0.33
Nodes (7): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestUnimplementedCommandsExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), brokenWriter

### Community 74 - "startWait"
Cohesion: 0.53
Nodes (3): newSignalCtx(), startWait(), signalCtx

### Community 77 - "AllVPNStates"
Cohesion: 0.67
Nodes (3): TestVPNStatesExcludeRouteOnlyReasons(), AllVPNStates(), VPNState

### Community 82 - "BrokerText"
Cohesion: 0.67
Nodes (3): BrokerText(), cutText(), TestBrokerText()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 347 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **11 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Design` connect `Design` to `11. Module boundaries and style`, `relay_test.go`, `model.NodeID`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `11. Module boundaries and style` connect `11. Module boundaries and style` to `ListenerSpec`, `TestSettingsEnumTexts`, `Design`, `ListenerStatus`, `time.Duration`, `StatusHeader`, `control.go`, `config`, `time.Time`, `model.NodeID`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.046511627906976744 - nodes in this community are weakly interconnected._
- **Why does `Registry` connect `Registry` to `control.go`, `testing.T`, `startWait`, `time.Time`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05555555555555555 - nodes in this community are weakly interconnected._