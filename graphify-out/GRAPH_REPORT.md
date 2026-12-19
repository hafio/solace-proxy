# Graph Report - solace-proxy  (2026-12-20)

## Corpus Check
- 155 files · ~237,903 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: (none) 15)

## Summary
- 2215 nodes · 8710 edges · 95 communities (82 shown, 13 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1399 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `fb64c2d4`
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
- 4. Control plane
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
- NewRecorder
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
- ListenerSpec
- net.TCPConn
- Listener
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
- .Handle
- SetLegOptions
- BrokerText
- NewError
- registry.go
- Node
- StatusHeader
- Stopper
- grammars
- Boundaries
- config.go
- NodeName
- fakebroker/main_test.go
- testing.T
- Secret
- model.NodeID
- RefusalReason
- newPathRig
- RouteTable
- net.go
- Clock
- net.Conn
- wantErr
- model.RouteOutcome
- solace-proxy/main_test.go
- execResult
- TestEnumTexts
- Design
- fakeTB
- model.Snapshot
- model.NodeID
- RouteTables
- DialOutcome
- RoleFromText
- connectError
- resolveError
- tlsError
- NewRedundancy
- dialRequest
- plainListener
- 6. Data plane
- logBuffer
- creds.go
- beatSignal
- NewRelayer

## God Nodes (most connected - your core abstractions)
1. `newPathRig()` - 63 edges
2. `newEnv()` - 59 edges
3. `newRig()` - 41 edges
4. `NewFakeClock()` - 38 edges
5. `newRig()` - 36 edges
6. `Prober` - 34 edges
7. `with` - 33 edges
8. `pathRig` - 32 edges
9. `newNotifyClock()` - 32 edges
10. `newTestRelayer()` - 32 edges

## Surprising Connections (you probably didn't know these)
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `Boundaries` --references--> `StartListener()`  [INFERRED]
  docs/architecture.md → internal/proxy/listener.go
- `16. Engineering defaults chosen by the agent` --references--> `direction`  [INFERRED]
  docs/plan/design.md → internal/proxy/relay.go
- `9. Admin endpoint, metrics, logs` --references--> `direction`  [INFERRED]
  docs/plan/design.md → internal/proxy/relay.go
- `Boundaries` --references--> `Stopper`  [INFERRED]
  docs/architecture.md → internal/proxy/relay.go

## Import Cycles
- None detected.

## Communities (95 total, 13 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.05
Nodes (42): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase A -- Foundation, Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane (+34 more)

### Community 2 - "How to add a validated field"
Cohesion: 0.21
Nodes (8): AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), TestBindAddr(), TestFilePath(), allowSourceCheck(), allowSourcesCheck()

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

### Community 8 - "4. Control plane"
Cohesion: 0.16
Nodes (16): 16. Engineering defaults chosen by the agent, 4.10 Data model, 4.11 Consistency checks (R4, R18), 4.12 Rule map, 4.1 Probes, 4.2 Probe rounds, 4.3 Node sample (R8, R11, R12), 4.4 Debounce (R10) (+8 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "asNet"
Cohesion: 0.27
Nodes (7): asNet(), TestErrorClassification(), TestIsRefusedIsECONNREFUSED(), TestResetBeforeHalfCloseIsENOTCONN(), asNet(), TestErrorClassification(), TestIsRefusedIsWSAECONNREFUSED()

### Community 11 - "Facts the design rests on"
Cohesion: 0.14
Nodes (13): 1. HA activity, 2. Replication (DR), 3. Services, TLS and transport, 4. Go standard library (Go 1.27.5 source), 5. Linux and container runtimes, 5a. Measured on lab brokers, 2026-12-17, 5b. SEMP v1 schema (request and reply XSD, broker 10.26.0), 5c. Documentation research, 2026-12-17 (+5 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "testing.T"
Cohesion: 0.05
Nodes (70): NewVPN(), TestNodeID(), TestNodeIDKeysAMap(), TestRouteIDString(), TestHistogramBuckets(), TestMetricDefCheck(), TestMetricKindString(), TestDefaultPeerAddr() (+62 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.13
Nodes (21): failingLoad(), badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret(), noContent() (+13 more)

### Community 21 - "NewRecorder"
Cohesion: 0.06
Nodes (44): How to add a metric id, AllProbeKinds(), labelValues(), CounterDefs(), CounterIDs(), GaugeDefs(), GaugeIDs(), HistogramDefs() (+36 more)

### Community 22 - "time.Duration"
Cohesion: 0.05
Nodes (19): deadWriter, TestHeartbeatKeepsTheMonotonicReading(), TestPeekRecorder(), legUserTimeout(), SetUserTimeout(), drain(), addrConn, ResolutionSpec (+11 more)

### Community 23 - "Registry"
Cohesion: 0.11
Nodes (15): newFakeResolver(), sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), listenerLimit(), reserve(), SourceKey(), fakeResolver (+7 more)

### Community 24 - "control.go"
Cohesion: 0.21
Nodes (5): stringEnum, deadlineError, denyAll, nodeChanged, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.11
Nodes (27): checkCase, row, scanResult, How to add a package, The import test, checkCases(), findRoot(), ip() (+19 more)

### Community 26 - "Boundaries"
Cohesion: 0.14
Nodes (24): AllSNIActions(), RouteIDs(), TestRouteIDs(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt() (+16 more)

### Community 27 - "runner"
Cohesion: 0.16
Nodes (9): kindIndex(), kinds(), ProbeKind, endEvent, flight, nodeState, openRound, runner (+1 more)

### Community 28 - "Snapshot"
Cohesion: 0.09
Nodes (18): AllCrossChecks(), AllVPNValues(), TestVPNValueLabel(), valueLabels(), TestSiteAndVPNViewCloneAreDeep(), CheckView, CrossCheck, Episode (+10 more)

### Community 30 - "env"
Cohesion: 0.09
Nodes (8): AllSempSchemes(), TestR6BackoffEnds(), newSinkBuf(), NodeSpec, RoundResult, env, lockedBuffer, sinkBuf

### Community 31 - "Prober"
Cohesion: 0.10
Nodes (17): AllModes(), loadCAPool(), newTLSConfig(), TestCAFileIsADirectory(), TestCAFileErrors(), newVPNSet(), Mode, ProbeSpec (+9 more)

### Community 32 - "ListenerSpec"
Cohesion: 0.21
Nodes (6): AllSourceModes(), AllProtocols(), ListenerSpec, Protocol, SNIPolicy, SourceMode

### Community 33 - "net.TCPConn"
Cohesion: 0.08
Nodes (17): attached(), tcp(), TestRejectResetsCountsAndLogs(), NewStopper(), streamCopy(), receive(), TestStopBeforeSetUpstreamReachesTheUpstreamLeg(), legUserTimeout() (+9 more)

### Community 34 - "Listener"
Cohesion: 0.12
Nodes (24): Listen(), nextAcceptBackoff(), StartListener(), closeWithin(), listenerOptions(), newFakeSocket(), newServed(), startTestListener() (+16 more)

### Community 35 - "t0"
Cohesion: 0.18
Nodes (22): NewLogLimiter(), TestLogLimiter(), TestLogLimiterConcurrentUse(), TestLogLimiterPrunesExpiredKeys(), RefuseOutcome(), t0(), TestRouteOutcomeAt(), TestRouteOutcomeConstructors() (+14 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.18
Nodes (21): AllConnectionResults(), newTestRejecter(), TestRejectBelowTheLogLevelKeepsTheLimiter(), TestRejectLogAttributes(), TestRejectLogIsRateLimitedPerListenerAndReason(), TestRejectSourceCheckCountsOnlyRejects(), DefaultStart(), NewFakeClock() (+13 more)

### Community 38 - "registry_test.go"
Cohesion: 0.15
Nodes (24): How to add a validated field, Key(), wantErr(), SiteName(), TestHost(), TestName(), TestSiteName(), TestSNIHost() (+16 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "Target"
Cohesion: 0.20
Nodes (7): AllSlots(), DefaultTarget(), TestSlot(), TestTarget(), Selector, Slot, Target

### Community 41 - "NodeSpec"
Cohesion: 0.13
Nodes (17): lookup(), stateOf(), checkCookie(), cookieLeaf(), TestSmallTypesAndErrors(), itoa(), newFailure(), parseFailure() (+9 more)

### Community 43 - "relay_test.go"
Cohesion: 0.25
Nodes (39): abort(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern(), read(), result() (+31 more)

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
Nodes (43): awaitArmed(), dueAt(), NewRegistry(), admit(), ask(), checkCloses(), closedCount(), newSignalCtx() (+35 more)

### Community 48 - ".Handle"
Cohesion: 0.11
Nodes (8): rejectLevel(), resetConn(), sniAttr(), TestSNIAttr(), LogConnections, closeLine, rejection, routeCount

### Community 49 - "SetLegOptions"
Cohesion: 0.13
Nodes (18): TestKeepaliveUserTimeout(), KeepAliveConfig(), option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake(), TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(), TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg() (+10 more)

### Community 50 - "BrokerText"
Cohesion: 0.14
Nodes (8): AllActivities(), TestActivityKnown(), BrokerText(), cutText(), TestBrokerText(), deref(), Activity, addrCache

### Community 51 - "NewError"
Cohesion: 0.14
Nodes (25): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError(), newNameError() (+17 more)

### Community 52 - "registry.go"
Cohesion: 0.22
Nodes (12): bindCheck(), buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile() (+4 more)

### Community 53 - "Node"
Cohesion: 0.05
Nodes (42): Auth, Backend, BackendMode, controller, CookieShape, countListener, Counts, Failure (+34 more)

### Community 54 - "StatusHeader"
Cohesion: 0.18
Nodes (7): AllReloadResults(), Readiness, ReadinessSource, ReloadResult, ReloadStatus, StatusHeader, StatusSource

### Community 55 - "Stopper"
Cohesion: 0.15
Nodes (12): closeFailed(), TestCloseFailed(), startStoppable(), AllCloseReasons(), stopReads(), TestCloseReasonsAreDistinctWords(), CloseReason, direction (+4 more)

### Community 56 - "grammars"
Cohesion: 0.12
Nodes (22): errOf(), Bool(), Duration(), fmtDuration(), Int(), intValue(), Port(), portValue() (+14 more)

### Community 57 - "Boundaries"
Cohesion: 0.12
Nodes (28): SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck(), peekCheckFixture() (+20 more)

### Community 58 - "config.go"
Cohesion: 0.13
Nodes (21): backendSpec, config, controlRequest, controlVPN, multiFlag, nodeSpec, AllLocalStatuses(), BindAddr() (+13 more)

### Community 59 - "NodeName"
Cohesion: 0.19
Nodes (12): AllSiteResultKinds(), HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), AllSiteStates(), NodeName (+4 more)

### Community 60 - "fakebroker/main_test.go"
Cohesion: 0.13
Nodes (24): NewSystemClock(), TestSystemClock(), main(), run(), runUntil(), say(), ctlDo(), httpDo() (+16 more)

### Community 61 - "testing.T"
Cohesion: 0.08
Nodes (40): result, rig, rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestHeaderPadding() (+32 more)

### Community 62 - "Secret"
Cohesion: 0.13
Nodes (11): New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), TestSecretZeroValue(), embeds (+3 more)

### Community 63 - "model.NodeID"
Cohesion: 0.10
Nodes (10): AllSamples(), AllVerdicts(), lowerHyphen(), TestVerdictLabel(), verdictLabels(), TestNodeViewCloneIsDeep(), MateView, NodeSample (+2 more)

### Community 64 - "RefusalReason"
Cohesion: 0.10
Nodes (17): checkEnum(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid(), TestStateTexts(), TestVPNStatesExcludeRouteOnlyReasons() (+9 more)

### Community 65 - "newPathRig"
Cohesion: 0.17
Nodes (22): TestEmptyAllowListAllowsEverySource(), TestDialFailureResetsAndCountsItsReason(), TestDialThatReturnsNoTCPConnectionFails(), hello(), newPathRig(), sniListener(), TestCloseCountsBytesAndLogs(), TestConcurrentConnectionsEachRelayAndRelease() (+14 more)

### Community 66 - "RouteTable"
Cohesion: 0.15
Nodes (9): listenerSettings(), newRouteTable(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision, RouteRef (+1 more)

### Community 67 - "net.go"
Cohesion: 0.09
Nodes (40): startBackend(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), SelfSignedCert(), TestDefaultScriptRequiresAuth(), TestDelayOnADeadConnectionEnds(), TestReadTimeoutDoesNotCancelADelay() (+32 more)

### Community 68 - "Clock"
Cohesion: 0.10
Nodes (21): Architecture, Boundaries, Package map, 11. Module boundaries and style, NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), NewDialer() (+13 more)

### Community 69 - "net.Conn"
Cohesion: 0.17
Nodes (8): DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), newScriptDialer(), DialControl, DialSpec, netDialer, peekTeeConn, scriptDialer

### Community 70 - "wantErr"
Cohesion: 0.26
Nodes (9): grammars(), hostileValues(), wantHidden(), TestHostileInputInFieldPath(), TestHostileInputInLists(), TestHostileInputIsRefusedByEveryGrammar(), TestFilePathEchoesOnlySafeValues(), grammar (+1 more)

### Community 71 - "model.RouteOutcome"
Cohesion: 0.15
Nodes (4): AllOutcomeKinds(), TestRouteOutcomeState(), OutcomeKind, RouteState

### Community 72 - "solace-proxy/main_test.go"
Cohesion: 0.14
Nodes (16): complain(), execute(), main(), printLine(), runArgs(), TestDefaultLinkTimeValues(), TestDiagnosticWriteFailureKeepsExitCode(), TestNoCommandAndUnknownCommandExitTwo() (+8 more)

### Community 73 - "execResult"
Cohesion: 0.22
Nodes (9): reply, execResult, p1Doc, p2aDoc, redundancyXML, replyDoc, routerStatus, vpnListXML (+1 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.11
Nodes (16): AllByteDirections(), AllProbeResults(), AllReadingKinds(), AllSNIPeekResults(), FailureClasses(), TestEnumTexts(), TestProbeResultIsFailure(), newVPNAcc() (+8 more)

### Community 75 - "Design"
Cohesion: 0.15
Nodes (12): 10. Security, 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration (+4 more)

### Community 77 - "model.Snapshot"
Cohesion: 0.11
Nodes (10): NewInitialSnapshot(), TestInitialSnapshot(), NewSnapshotHolder(), TestSnapshotHolder(), TestSnapshotHolderConcurrentUse(), TestSnapshotHolderNeverReturnsNil(), RouteCounters, RouteStatus (+2 more)

### Community 80 - "model.NodeID"
Cohesion: 0.17
Nodes (5): TestNodeViewID(), TestRoundResultNode(), TestListenerSpecPortFor(), NodeClass, SempOutage

### Community 81 - "RouteTables"
Cohesion: 0.21
Nodes (5): AllTopologies(), NewRouteTableStore(), routeTablesOrEmpty(), RouteTables, Settings

### Community 82 - "DialOutcome"
Cohesion: 0.31
Nodes (11): DialOutcome(), TestDialOfANodeWithoutAddressFails(), TestDialStopsAtTheHandshakeDeadline(), TestDialTriesTheAddressesLastGoodFirst(), node(), nodeView(), TestR24ExpiredHoldResets(), TestR24KeptReadingEndedResets() (+3 more)

### Community 83 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

### Community 87 - "NewRedundancy"
Cohesion: 0.25
Nodes (8): Redundancy, TestNewRedundancyF_M4(), TestRedundancyReplies(), DefaultScript(), NewRedundancy(), TestReplyShapesP1(), TestR1HAAndDRModes(), ownOther()

### Community 88 - "dialRequest"
Cohesion: 0.28
Nodes (4): dialOrder(), addrs(), TestDialOrderPutsTheLastGoodAddressFirst(), dialRequest

### Community 89 - "plainListener"
Cohesion: 0.28
Nodes (9): TestDefaultPeerHookIsTheRemoteAddress(), TestDialRefusedByTheNode(), TestDialUsesTheNodesPortOverride(), backendPort(), defaultSettings(), plainListener(), TestBlackholedNodeDoesNotDelayAnotherNode(), TestRouteTablesCarryTheSettings() (+1 more)

### Community 90 - "6. Data plane"
Cohesion: 0.25
Nodes (8): 6.1 Connection path, 6.2 Listeners and accept, 6.3 SNI peek, 6.4 Dial and relay, 6.5 Registry and limits, 6.6 What the operator must know, 6.7 Transparent mode (H15), 6. Data plane

### Community 92 - "creds.go"
Cohesion: 0.43
Nodes (3): newCredStore(), credHash, credStore

### Community 94 - "NewRelayer"
Cohesion: 0.40
Nodes (5): NewRelayer(), TestNewRelayerChecksItsOptions(), TestRelayTakesAndPassesOnlyTCPConn(), CopyFunc, RelayOptions

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 379 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **13 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `ServerName()` connect `Facts the design rests on` to `NewError`, `wantErr`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.046511627906976744 - nodes in this community are weakly interconnected._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05555555555555555 - nodes in this community are weakly interconnected._
- **Should `dev.ps1` be split into smaller, more focused modules?**
  _Cohesion score 0.14112903225806453 - nodes in this community are weakly interconnected._
- **Should `dev.sh` be split into smaller, more focused modules?**
  _Cohesion score 0.14717741935483872 - nodes in this community are weakly interconnected._