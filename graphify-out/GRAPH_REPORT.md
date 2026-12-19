# Graph Report - solace-proxy  (2026-12-20)

## Corpus Check
- 142 files · ~221,632 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: (none) 15)

## Summary
- 2006 nodes · 7397 edges · 87 communities (75 shown, 12 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1179 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `acb5e020`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- env
- Work orders
- How to add a validated field
- 3. The rules
- dev.ps1
- dev.sh
- steps
- with
- Design
- updates
- asNet
- Facts the design rests on
- solace-proxy -- implementation plan
- Lab spike (LAB-01)
- testing.T
- The licence of solace-proxy
- outputs
- solace-proxy -- project conventions
- README.md
- github.com/hafio/solace-proxy
- file_test.go
- testkit.Recorder
- time.Duration
- Registry
- control.go
- archtest_test.go
- Boundaries
- runner
- Snapshot
- .Now
- env
- Prober
- ListenerStatus
- NewInitialSnapshot
- testkit.FakeClock
- t0
- tag.yml
- NewFakeClock
- registry_test.go
- image
- Target
- NodeSpec
- Error
- relay_test.go
- steps
- binaries
- jobs
- proxy/registry_test.go
- AllVerdicts
- How to add a metric id
- TestEnumTexts
- NewError
- registry.go
- Node
- StatusHeader
- Clock
- grammars
- Boundaries
- config
- RouteOutcome
- fakebroker/main_test.go
- testing.T
- Backend
- model.NodeID
- RefusalReason
- time.Time
- RouteTable
- net.go
- NewHeartbeat
- 11. Module boundaries and style
- wantErr
- TestPeekRecorder
- solace-proxy/main_test.go
- execResult
- requestResult
- .C
- fakeTB
- model.RouteID
- multiFlag
- VPNEntry
- TestPeekStandardLibraryParsing
- RoleFromText
- connectError
- resolveError
- tlsError

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 59 edges
2. `newRig()` - 41 edges
3. `newRig()` - 36 edges
4. `Prober` - 34 edges
5. `with` - 33 edges
6. `newTestRegistry()` - 32 edges
7. `NewFakeClock()` - 31 edges
8. `newTestRelayer()` - 30 edges
9. `env` - 29 edges
10. `wantErr()` - 29 edges

## Surprising Connections (you probably didn't know these)
- `Package map` --references--> `BuildInfo`  [INFERRED]
  docs/architecture.md → internal/model/buildinfo.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `4. Go standard library (Go 1.27.5 source)` --references--> `ServerName()`  [INFERRED]
  docs/plan/facts.md → internal/validate/names.go
- `How to add a package` --references--> `checkCases()`  [INFERRED]
  docs/architecture.md → internal/archtest/archtest_test.go
- `16. Engineering defaults chosen by the agent` --references--> `backoff`  [INFERRED]
  docs/plan/design.md → internal/probe/runner.go

## Import Cycles
- None detected.

## Communities (87 total, 12 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.05
Nodes (42): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase A -- Foundation, Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane (+34 more)

### Community 2 - "How to add a validated field"
Cohesion: 0.33
Nodes (6): AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), allowSourceCheck(), allowSourcesCheck()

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
Nodes (36): 10. Security, 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration (+28 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "asNet"
Cohesion: 0.33
Nodes (5): asNet(), TestErrorClassification(), TestResetBeforeHalfCloseIsENOTCONN(), asNet(), TestErrorClassification()

### Community 11 - "Facts the design rests on"
Cohesion: 0.17
Nodes (11): 1. HA activity, 2. Replication (DR), 3. Services, TLS and transport, 4. Go standard library (Go 1.27.5 source), 5. Linux and container runtimes, 5a. Measured on lab brokers, 2026-12-17, 5b. SEMP v1 schema (request and reply XSD, broker 10.26.0), 5c. Documentation research, 2026-12-17 (+3 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "testing.T"
Cohesion: 0.05
Nodes (71): NewVPN(), TestNodeID(), TestNodeIDKeysAMap(), TestRouteIDString(), TestHistogramBuckets(), TestMetricDefCheck(), TestMetricKindString(), TestDefaultPeerAddr() (+63 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.06
Nodes (34): newCredStore(), badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret(), noContent() (+26 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.15
Nodes (10): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), CounterID, GaugeID, HistogramID (+2 more)

### Community 22 - "time.Duration"
Cohesion: 0.16
Nodes (3): legUserTimeout(), SetUserTimeout(), systemClock

### Community 23 - "Registry"
Cohesion: 0.07
Nodes (16): syncBuffer, DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), newFakeResolver(), listenerLimit(), reserve(), SourceKey(), fakeResolver (+8 more)

### Community 24 - "control.go"
Cohesion: 0.19
Nodes (5): stringEnum, deadlineError, denyAll, nodeChanged, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.11
Nodes (29): checkCase, row, scanResult, Architecture, How to add a package, Package map, The import test, checkCases() (+21 more)

### Community 26 - "Boundaries"
Cohesion: 0.19
Nodes (20): Boundaries, RouteIDs(), TestListenerSpecPortFor(), TestRouteIDs(), newRouteTable(), NewRouteTables(), routePlainListener(), routeTableFor() (+12 more)

### Community 27 - "runner"
Cohesion: 0.16
Nodes (11): AllModes(), kindIndex(), kinds(), Mode, ProbeKind, endEvent, flight, nodeState (+3 more)

### Community 28 - "Snapshot"
Cohesion: 0.13
Nodes (12): TestSiteAndVPNViewCloneAreDeep(), CheckView, Episode, SiteEpisode, SiteName, SiteView, SnapshotData, VPNEpisode (+4 more)

### Community 29 - ".Now"
Cohesion: 0.18
Nodes (7): TestHeartbeatKeepsTheMonotonicReading(), NewLogLimiter(), TestLogLimiter(), TestLogLimiterConcurrentUse(), TestLogLimiterPrunesExpiredKeys(), logLimiter, stepClock

### Community 30 - "env"
Cohesion: 0.09
Nodes (7): AllSempSchemes(), TestR6BackoffEnds(), newSinkBuf(), RoundResult, countBeat, env, sinkBuf

### Community 31 - "Prober"
Cohesion: 0.12
Nodes (15): loadCAPool(), lookup(), TestCAFileIsADirectory(), TestDepsValidateNamesTheField(), TestLifecycleAfterClose(), withDeadline(), TestCAFileErrors(), New() (+7 more)

### Community 32 - "ListenerStatus"
Cohesion: 0.20
Nodes (6): AllSourceModes(), AllTopologies(), ListenerStatus, ListenerStatusSource, SourceMode, Topology

### Community 33 - "NewInitialSnapshot"
Cohesion: 0.33
Nodes (6): NewInitialSnapshot(), NewSnapshotHolder(), TestSnapshotHolder(), TestSnapshotHolderConcurrentUse(), TestSnapshotHolderNeverReturnsNil(), SnapshotHolder

### Community 34 - "testkit.FakeClock"
Cohesion: 0.26
Nodes (4): drain(), entry, fakeTicker, fakeTimer

### Community 35 - "t0"
Cohesion: 0.25
Nodes (18): DialOutcome(), RefuseOutcome(), t0(), TestRouteOutcomeAt(), TestRouteOutcomeConstructors(), TestRouteOutcomeDeadlineCause(), TestRouteOutcomeState(), TestVPNResultState() (+10 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.12
Nodes (28): SelfSignedCert(), TestDelayOnADeadConnectionEnds(), New(), TestCloseBeforeStart(), TestHangWithoutHijack(), TestRequestLogIsBounded(), TestSelfSignedCert(), TestBrokerTextCertificateName() (+20 more)

### Community 38 - "registry_test.go"
Cohesion: 0.22
Nodes (15): How to add a validated field, Key(), TestKey(), New(), samples(), TestEveryRuleHasASample(), TestOptional(), TestRegistriesAreIndependent() (+7 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "Target"
Cohesion: 0.20
Nodes (7): AllSlots(), DefaultTarget(), TestSlot(), TestTarget(), Selector, Slot, Target

### Community 41 - "NodeSpec"
Cohesion: 0.17
Nodes (15): BrokerText(), TestBrokerText(), checkCookie(), cookieLeaf(), TestSmallTypesAndErrors(), newFailure(), parseFailure(), statusFailure() (+7 more)

### Community 43 - "relay_test.go"
Cohesion: 0.06
Nodes (90): 16. Engineering defaults chosen by the agent, TestKeepaliveUserTimeout(), abort(), attached(), awaitArmed(), closeWrite(), newNotifyClock(), newRig() (+82 more)

### Community 44 - "steps"
Cohesion: 0.39
Nodes (9): steps, steps, steps, steps, id, if, name, run (+1 more)

### Community 45 - "binaries"
Cohesion: 0.25
Nodes (8): if, needs, runs-on, strategy, binaries, target, fail-fast, matrix

### Community 46 - "jobs"
Cohesion: 0.25
Nodes (8): needs, uses, jobs, gates, release, if, needs, runs-on

### Community 47 - "proxy/registry_test.go"
Cohesion: 0.15
Nodes (40): dueAt(), admit(), ask(), checkCloses(), closedCount(), newSignalCtx(), newTestRegistry(), noViolations() (+32 more)

### Community 48 - "AllVerdicts"
Cohesion: 0.25
Nodes (5): AllVerdicts(), lowerHyphen(), TestVerdictLabel(), verdictLabels(), Verdict

### Community 49 - "How to add a metric id"
Cohesion: 0.16
Nodes (20): How to add a metric id, labelValues(), CounterDefs(), CounterIDs(), GaugeDefs(), GaugeIDs(), HistogramDefs(), HistogramIDs() (+12 more)

### Community 50 - "TestEnumTexts"
Cohesion: 0.07
Nodes (22): AllActivities(), AllByteDirections(), AllConnectionResults(), AllCrossChecks(), AllOutcomeKinds(), AllProbeKinds(), AllReadingKinds(), AllSamples() (+14 more)

### Community 51 - "NewError"
Cohesion: 0.13
Nodes (30): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError(), newNameError() (+22 more)

### Community 52 - "registry.go"
Cohesion: 0.24
Nodes (12): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), sniHostCheck() (+4 more)

### Community 53 - "Node"
Cohesion: 0.05
Nodes (49): Auth, controller, controlRequest, controlVPN, CookieShape, countListener, Counts, Failure (+41 more)

### Community 54 - "StatusHeader"
Cohesion: 0.18
Nodes (7): AllReloadResults(), Readiness, ReadinessSource, ReloadResult, ReloadStatus, StatusHeader, StatusSource

### Community 55 - "Clock"
Cohesion: 0.14
Nodes (8): newTLSConfig(), stateOf(), Clock, ProbeSpec, SempSpec, addrCache, nodeClient, tlsConfig()

### Community 56 - "grammars"
Cohesion: 0.13
Nodes (21): errOf(), Duration(), fmtDuration(), Int(), intValue(), Port(), portValue(), TestDuration() (+13 more)

### Community 57 - "Boundaries"
Cohesion: 0.13
Nodes (25): cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheckFixture() (+17 more)

### Community 58 - "config"
Cohesion: 0.25
Nodes (11): backendSpec, config, nodeSpec, BindAddr(), TestBindAddr(), Bool(), Enum(), bindCheck() (+3 more)

### Community 59 - "RouteOutcome"
Cohesion: 0.16
Nodes (10): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), NodeName, RefusalReason, RouteOutcome (+2 more)

### Community 60 - "fakebroker/main_test.go"
Cohesion: 0.08
Nodes (38): complain(), execute(), main(), printLine(), TestDiagnosticWriteFailureKeepsExitCode(), TestVersionOutputWriteFailureExitsOne(), TestBuildInfoLong(), TestBuildInfoShort() (+30 more)

### Community 61 - "testing.T"
Cohesion: 0.08
Nodes (40): result, rig, rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestHeaderPadding() (+32 more)

### Community 62 - "Backend"
Cohesion: 0.17
Nodes (8): Backend, BackendMode, Announcement(), BackendModes(), NewBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart(), TestBackendModesList()

### Community 63 - "model.NodeID"
Cohesion: 0.10
Nodes (9): TestNodeViewCloneIsDeep(), TestNodeViewID(), TestRoundResultNode(), MateView, NodeClass, NodeSample, NodeView, Sample (+1 more)

### Community 64 - "RefusalReason"
Cohesion: 0.10
Nodes (15): checkEnum(), AllDialErrorReasons(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid(), TestStateTexts() (+7 more)

### Community 65 - "time.Time"
Cohesion: 0.14
Nodes (7): deadWriter, peekCheck(), Reading, VPNSiteValue, VPNValue, schedule, peekScriptConn

### Community 66 - "RouteTable"
Cohesion: 0.13
Nodes (11): NewRouteTableStore(), routeTablesOrEmpty(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision, RouteRef (+3 more)

### Community 67 - "net.go"
Cohesion: 0.14
Nodes (32): startBackend(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), TestDefaultScriptRequiresAuth(), TestReadTimeoutDoesNotCancelADelay(), TestStartAfterClose(), TestNodeServesTLS() (+24 more)

### Community 68 - "NewHeartbeat"
Cohesion: 0.18
Nodes (5): NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), heartbeat, HeartbeatSource

### Community 69 - "11. Module boundaries and style"
Cohesion: 0.10
Nodes (16): 11. Module boundaries and style, AllFdChecks(), AllLogConnections(), AllProtocols(), AllSNIActions(), TestSettingsEnumTexts(), DialControl, Dialer (+8 more)

### Community 70 - "wantErr"
Cohesion: 0.18
Nodes (16): hostileValues(), wantErr(), wantHidden(), TestHostileInputInFieldPath(), TestHostileInputInLists(), TestHostileInputIsRefusedByEveryGrammar(), TestHost(), TestName() (+8 more)

### Community 71 - "TestPeekRecorder"
Cohesion: 0.24
Nodes (3): TestPeekRecorder(), addrConn, peekRecorder

### Community 72 - "solace-proxy/main_test.go"
Cohesion: 0.33
Nodes (7): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestUnimplementedCommandsExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), brokenWriter

### Community 73 - "execResult"
Cohesion: 0.22
Nodes (9): reply, execResult, p1Doc, p2aDoc, redundancyXML, replyDoc, routerStatus, vpnListXML (+1 more)

### Community 74 - "requestResult"
Cohesion: 0.28
Nodes (7): AllProbeResults(), FailureClasses(), TestProbeResultIsFailure(), NodeResult, P1Outcome, ProbeResult, requestResult

### Community 77 - "model.RouteID"
Cohesion: 0.27
Nodes (3): RouteCounters, RouteStatus, RouteView

### Community 81 - "VPNEntry"
Cohesion: 0.32
Nodes (7): TestDuplicateNodeAndVPNInSettings(), newVPNAcc(), newVPNSet(), VPNEntry, VPNSpec, vpnAcc, vpnSet

### Community 82 - "TestPeekStandardLibraryParsing"
Cohesion: 0.60
Nodes (6): peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing()

### Community 83 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 370 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **12 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Design` connect `Design` to `relay_test.go`, `11. Module boundaries and style`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `env` connect `env` to `testing.T`, `proxy/registry_test.go`, `Clock`, `Registry`, `control.go`, `Snapshot`, `Prober`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.046511627906976744 - nodes in this community are weakly interconnected._
- **Why does `11. Module boundaries and style` connect `11. Module boundaries and style` to `ListenerStatus`, `NewHeartbeat`, `Design`, `NodeSpec`, `relay_test.go`, `StatusHeader`, `Clock`, `Boundaries`, `fakebroker/main_test.go`, `env`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05555555555555555 - nodes in this community are weakly interconnected._