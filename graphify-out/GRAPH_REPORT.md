# Graph Report - solace-proxy  (2026-12-20)

## Corpus Check
- 172 files · ~291,411 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: (none) 15)

## Summary
- 2601 nodes · 10772 edges · 116 communities (93 shown, 23 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1747 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `afd0a3cf`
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
- testkit.Recorder
- time.Duration
- Registry
- control.go
- archtest_test.go
- Boundaries
- runner
- VPNName
- Handler
- env
- Prober
- 11. Module boundaries and style
- net.TCPConn
- Listener
- proxy/registry_test.go
- tag.yml
- NewFakeClock
- How to add a validated field
- image
- SiteName
- context.Context
- Error
- relay_test.go
- steps
- binaries
- jobs
- .allowSource
- RouteTables
- time.Duration
- SetLegOptions
- NewError
- registry.go
- fakebroker.Node
- newFixture
- Stopper
- grammars
- Boundaries
- BindAddr
- time.Time
- stackFor
- newRig
- write
- VPNValue
- rejection
- CounterDefs
- RouteTable
- Secret
- t0
- github.com/hafio/solace-proxy/internal/model.ListenerName
- wantErr
- scenarios_ha_test.go
- awaitArmed
- execResult
- TestEnumTexts
- Design
- How to add a metric id
- model.Snapshot
- RoundResult
- Store
- newPathRig
- NodeName
- connectError
- resolveError
- tlsError
- secret_test.go
- heartbeat
- fixture
- 6. Data plane
- listenerOptions
- orderClock
- beatSignal
- net.Conn
- lockedBuffer
- start
- peekScriptConn
- net.Conn
- .plan
- model.CounterID
- model.ListenerStatus
- context.Context
- sockopt_linux.go
- NewRelayer
- fakeTB
- signalCtx
- TestPeekStandardLibraryParsing
- addrCache
- multiFlag
- RoleFromText
- TestSecretZeroValue
- flakyLoad
- stringEnum
- deadlineError
- nodeChanged

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 70 edges
2. `newPathRig()` - 68 edges
3. `haSteady()` - 51 edges
4. `Store` - 44 edges
5. `NewFakeClock()` - 40 edges
6. `pathRig` - 37 edges
7. `newFixture()` - 37 edges
8. `newRig()` - 36 edges
9. `fixture` - 34 edges
10. `SiteName` - 34 edges

## Surprising Connections (you probably didn't know these)
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `Boundaries` --references--> `dialShare()`  [INFERRED]
  docs/architecture.md → internal/proxy/dial.go
- `Boundaries` --references--> `StartListener()`  [INFERRED]
  docs/architecture.md → internal/proxy/listener.go
- `16. Engineering defaults chosen by the agent` --references--> `direction`  [INFERRED]
  docs/plan/design.md → internal/proxy/relay.go
- `9. Admin endpoint, metrics, logs` --references--> `direction`  [INFERRED]
  docs/plan/design.md → internal/proxy/relay.go

## Import Cycles
- None detected.

## Communities (116 total, 23 thin omitted)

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

### Community 8 - "4. Control plane"
Cohesion: 0.17
Nodes (15): 4.10 Data model, 4.11 Consistency checks (R4, R18), 4.12 Rule map, 4.1 Probes, 4.2 Probe rounds, 4.3 Node sample (R8, R11, R12), 4.4 Debounce (R10), 4.5 Site HA resolution (R13 to R15, R17, R26) (+7 more)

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
Cohesion: 0.04
Nodes (101): NewVPN(), TestNodeID(), TestNodeIDKeysAMap(), TestRouteIDString(), TestHistogramBuckets(), TestMetricDefCheck(), TestMetricKindString(), TestDefaultPeerAddr() (+93 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.12
Nodes (22): failingLoad(), TestCredentialFileErrorsDuringBackoff(), badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret() (+14 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.17
Nodes (7): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), HistogramID, Call, Op

### Community 22 - "time.Duration"
Cohesion: 0.14
Nodes (6): drain(), systemTicker, systemTimer, entry, fakeTicker, fakeTimer

### Community 23 - "Registry"
Cohesion: 0.08
Nodes (14): newFakeResolver(), listenerLimit(), NewRegistry(), TestNewRegistryChecksItsOptions(), logLimiter, countBeat, fakeResolver, Admission (+6 more)

### Community 25 - "archtest_test.go"
Cohesion: 0.06
Nodes (46): checkCase, row, scanResult, complain(), execute(), main(), printLine(), runArgs() (+38 more)

### Community 26 - "Boundaries"
Cohesion: 0.15
Nodes (21): 11. Module boundaries and style, AllSNIActions(), TestListenerSpecPortFor(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), NewRouteTables(), routePlainListener(), routeTableFor(), sniRoute() (+13 more)

### Community 27 - "runner"
Cohesion: 0.13
Nodes (12): Failure, kindIndex(), kinds(), ProbeKind, endEvent, flight, nodeState, openRound (+4 more)

### Community 28 - "VPNName"
Cohesion: 0.14
Nodes (21): AllCrossChecks(), Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), OutageOf() (+13 more)

### Community 29 - "Handler"
Cohesion: 0.10
Nodes (17): Boundaries, TestDepsValidateNamesTheField(), TestLifecycleAfterClose(), New(), NewDialer(), newScriptDialer(), NewHandler(), resetConn() (+9 more)

### Community 30 - "env"
Cohesion: 0.11
Nodes (7): AllSempSchemes(), TestR6BackoffEnds(), stalledNode(), ProbeSpec, SempSpec, env, nodeClient

### Community 31 - "Prober"
Cohesion: 0.11
Nodes (14): AllModes(), loadCAPool(), newTLSConfig(), TestCAFileIsADirectory(), TestDuplicateNodeAndVPNInSettings(), TestCAFileErrors(), newVPNAcc(), newVPNSet() (+6 more)

### Community 32 - "11. Module boundaries and style"
Cohesion: 0.18
Nodes (7): AllReloadResults(), Readiness, ReadinessSource, ReloadResult, ReloadStatus, StatusHeader, StatusSource

### Community 33 - "net.TCPConn"
Cohesion: 0.12
Nodes (8): tcp(), panicAfterTheDial(), panicInTheDial(), TestRejectResetsCountsAndLogs(), streamCopy(), pathRig, rig, served

### Community 34 - "Listener"
Cohesion: 0.13
Nodes (7): nextAcceptBackoff(), joinWithin(), TestNextAcceptBackoff(), acceptResult, fakeSocket, Listener, Socket

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.27
Nodes (25): admit(), ask(), newTestRegistry(), noViolations(), openGauge(), refused(), startWait(), TestRegistryAdmitWithoutACloseFunctionPanics() (+17 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.09
Nodes (36): SelfSignedCert(), TestDelayOnADeadConnectionEnds(), New(), TestCloseBeforeStart(), TestHangWithoutHijack(), TestRequestLogIsBounded(), TestSelfSignedCert(), AllConnectionResults() (+28 more)

### Community 38 - "How to add a validated field"
Cohesion: 0.27
Nodes (14): How to add a validated field, Key(), New(), samples(), TestEveryRuleHasASample(), TestOptional(), TestRegistriesAreIndependent(), TestRegistryDesignMessages() (+6 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "SiteName"
Cohesion: 0.12
Nodes (20): AllSlots(), DefaultTarget(), TestSlot(), TestTarget(), ApplyStarting(), causeRank(), dial(), Earliest() (+12 more)

### Community 41 - "context.Context"
Cohesion: 0.12
Nodes (21): TestNodeViewID(), BrokerText(), TestBrokerText(), xmlWhere(), checkCookie(), cookieLeaf(), TestSmallTypesAndErrors(), itoa() (+13 more)

### Community 43 - "relay_test.go"
Cohesion: 0.17
Nodes (43): abort(), attached(), closeWrite(), newNotifyClock(), newTestRelayer(), pattern(), read(), result() (+35 more)

### Community 44 - "steps"
Cohesion: 0.39
Nodes (9): steps, steps, steps, steps, id, if, name, run (+1 more)

### Community 45 - "binaries"
Cohesion: 0.25
Nodes (8): if, needs, runs-on, strategy, binaries, target, fail-fast, matrix

### Community 46 - "jobs"
Cohesion: 0.25
Nodes (8): needs, uses, jobs, gates, release, if, needs, runs-on

### Community 47 - ".allowSource"
Cohesion: 0.40
Nodes (5): sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), SourceKey(), TestSourceKeyUnmapsAndDropsTheZone()

### Community 48 - "RouteTables"
Cohesion: 0.23
Nodes (5): NewRouteTableStore(), routeTablesOrEmpty(), RouteTables, RouteTableStore, Settings

### Community 49 - "time.Duration"
Cohesion: 0.14
Nodes (7): TestKeepaliveUserTimeout(), legUserTimeout(), SetUserTimeout(), TestR29KeptReadings(), KeepFor(), LowerEnd(), systemClock

### Community 50 - "SetLegOptions"
Cohesion: 0.13
Nodes (20): 16. Engineering defaults chosen by the agent, newRig(), KeepAliveConfig(), option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake() (+12 more)

### Community 51 - "NewError"
Cohesion: 0.15
Nodes (27): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError(), newNameError() (+19 more)

### Community 52 - "registry.go"
Cohesion: 0.24
Nodes (12): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), sniHostCheck() (+4 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.07
Nodes (29): Auth, controller, Counts, Request, result, rig, Script, stack (+21 more)

### Community 54 - "newFixture"
Cohesion: 0.07
Nodes (53): How to change a rule, defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture() (+45 more)

### Community 55 - "Stopper"
Cohesion: 0.13
Nodes (12): closeFailed(), TestCloseFailed(), AllCloseReasons(), stopReads(), TestCloseReasonsAreDistinctWords(), TestStopperKeepsItsDeadlineOverTheDeadlinesOfTheHandshake(), CloseReason, direction (+4 more)

### Community 56 - "grammars"
Cohesion: 0.16
Nodes (16): Bool(), Duration(), Enum(), fmtDuration(), Int(), intValue(), Port(), portValue() (+8 more)

### Community 57 - "Boundaries"
Cohesion: 0.12
Nodes (27): cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck() (+19 more)

### Community 58 - "BindAddr"
Cohesion: 0.21
Nodes (12): BackendMode, backendSpec, config, nodeSpec, BackendModes(), TestBackendModesList(), BindAddr(), TestBindAddr() (+4 more)

### Community 59 - "time.Time"
Cohesion: 0.09
Nodes (35): Checks, logs and metrics, Driving the store, One round, Reload, The state machine (`internal/state`), What the store keeps, deadWriter, AllSamples() (+27 more)

### Community 60 - "stackFor"
Cohesion: 0.33
Nodes (10): ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost(), TestControlRejects() (+2 more)

### Community 61 - "newRig"
Cohesion: 0.08
Nodes (43): CookieShape, Paging, VPN, rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply() (+35 more)

### Community 62 - "write"
Cohesion: 0.16
Nodes (17): AllDialErrorReasons(), hello(), sniListener(), TestCloseCountsBytesAndLogs(), TestConcurrentConnectionsEachRelayAndRelease(), TestEveryCapResetsAndCounts(), TestIdleLongerThanPeekTimeoutStillRelays(), TestPeekTimeoutAndHandshakeTimeout() (+9 more)

### Community 63 - "VPNValue"
Cohesion: 0.09
Nodes (16): AllVerdicts(), AllVPNValues(), lowerHyphen(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels(), TestVPNStatesExcludeRouteOnlyReasons() (+8 more)

### Community 64 - "rejection"
Cohesion: 0.15
Nodes (8): AllRejectReasons(), AllLogConnections(), rejectLevel(), sniAttr(), TestRejectLevel(), TestSNIAttr(), closeLine, rejection

### Community 65 - "CounterDefs"
Cohesion: 0.24
Nodes (10): AllProbeKinds(), labelValues(), CounterDefs(), GaugeDefs(), HistogramDefs(), fixedLabel(), openLabel(), LabelSpec (+2 more)

### Community 66 - "RouteTable"
Cohesion: 0.14
Nodes (9): listenerSettings(), newRouteTable(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision, RouteRef (+1 more)

### Community 67 - "Secret"
Cohesion: 0.18
Nodes (4): newCredStore(), credHash, credStore, Secret

### Community 68 - "t0"
Cohesion: 0.08
Nodes (27): checkEnum(), NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), NewLogLimiter(), TestLogLimiter(), TestLogLimiterConcurrentUse() (+19 more)

### Community 69 - "github.com/hafio/solace-proxy/internal/model.ListenerName"
Cohesion: 0.16
Nodes (10): dialErrorReason(), dialOrder(), dialShare(), addrs(), TestDialErrorReason(), TestDialOrderPutsTheLastGoodAddressFirst(), TestDialShare(), reserve() (+2 more)

### Community 70 - "wantErr"
Cohesion: 0.12
Nodes (25): errOf(), grammars(), hostileValues(), wantErr(), wantHidden(), TestHostileInputInFieldPath(), TestHostileInputInLists(), TestHostileInputIsRefusedByEveryGrammar() (+17 more)

### Community 71 - "scenarios_ha_test.go"
Cohesion: 0.08
Nodes (41): TestR17MateView(), TestR24Deadlines(), TestR6RejectedCredentials(), ha(), haSteady(), TestSC10FailedNodeReturnsAsStandby(), TestSC11BothNodesDown(), TestSC12BothNodesReportActive() (+33 more)

### Community 72 - "awaitArmed"
Cohesion: 0.28
Nodes (14): awaitArmed(), dueAt(), checkCloses(), closedCount(), startCloseAll(), TestDueAtIsExactAndDoesNotOverflow(), TestRegistryCloseAllClosesWhatIsDueAfterALateTick(), TestRegistryCloseAllOf20000ConnectionsFinishesAtTheSpread() (+6 more)

### Community 73 - "execResult"
Cohesion: 0.22
Nodes (9): reply, execResult, p1Doc, p2aDoc, redundancyXML, replyDoc, routerStatus, vpnListXML (+1 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.09
Nodes (15): AllActivities(), AllByteDirections(), AllOutcomeKinds(), AllProbeResults(), AllReadingKinds(), AllSiteResultKinds(), AllSNIPeekResults(), FailureClasses() (+7 more)

### Community 75 - "Design"
Cohesion: 0.15
Nodes (12): 10. Security, 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration (+4 more)

### Community 76 - "How to add a metric id"
Cohesion: 0.27
Nodes (11): How to add a metric id, CounterIDs(), GaugeIDs(), HistogramIDs(), allDefs(), isASCII(), labelList(), TestFixedLabelValueLists() (+3 more)

### Community 77 - "model.Snapshot"
Cohesion: 0.06
Nodes (27): RefuseOutcome(), TestSiteAndVPNViewCloneAreDeep(), NewInitialSnapshot(), NewSnapshot(), a1(), sampleData(), TestInitialSnapshot(), TestSnapshotDecide() (+19 more)

### Community 80 - "RoundResult"
Cohesion: 0.33
Nodes (3): newSinkBuf(), RoundResult, sinkBuf

### Community 81 - "Store"
Cohesion: 0.11
Nodes (30): RouteIDs(), TestRouteIDs(), HoldRuns(), New(), resolvedReadings(), siteNames(), TestStoreDefaultRouteOfListener(), heldPicture() (+22 more)

### Community 82 - "newPathRig"
Cohesion: 0.12
Nodes (34): DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails(), TestDialRefusedByTheNode() (+26 more)

### Community 83 - "NodeName"
Cohesion: 0.12
Nodes (48): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), NewDebounce(), TestR13Rule1FreshAnswers(), activeA() (+40 more)

### Community 87 - "secret_test.go"
Cohesion: 0.23
Nodes (9): New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), embeds, exported (+1 more)

### Community 89 - "fixture"
Cohesion: 0.11
Nodes (10): hasLog(), orDash(), pairText(), parseResult(), siteKey(), checkInvariants(), nilSnapshots, fixture (+2 more)

### Community 90 - "6. Data plane"
Cohesion: 0.25
Nodes (8): 6.1 Connection path, 6.2 Listeners and accept, 6.3 SNI peek, 6.4 Dial and relay, 6.5 Registry and limits, 6.6 What the operator must know, 6.7 Transparent mode (H15), 6. Data plane

### Community 91 - "listenerOptions"
Cohesion: 0.21
Nodes (23): NewSystemClock(), TestSystemClock(), Listen(), StartListener(), awaitLog(), closeWithin(), listenerOptions(), newFakeSocket() (+15 more)

### Community 92 - "orderClock"
Cohesion: 0.25
Nodes (3): orderClock, orderTicker, notifyClock

### Community 94 - "net.Conn"
Cohesion: 0.11
Nodes (10): Backend, countListener, Announcement(), DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), DialControl, DialSpec, netDialer (+2 more)

### Community 96 - "start"
Cohesion: 0.10
Nodes (22): Redundancy, NewBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart(), TestNewRedundancyF_M4(), TestRedundancyReplies(), DefaultScript(), NewRedundancy() (+14 more)

### Community 97 - "peekScriptConn"
Cohesion: 0.13
Nodes (4): TestPeekRecorder(), addrConn, peekRecorder, peekScriptConn

### Community 98 - "net.Conn"
Cohesion: 0.11
Nodes (36): startBackend(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), TestDefaultScriptRequiresAuth(), TestReadTimeoutDoesNotCancelADelay(), TestStartAfterClose(), TestNodeServesTLS() (+28 more)

### Community 99 - ".plan"
Cohesion: 0.27
Nodes (8): controlRequest, controlVPN, AllLocalStatuses(), LocalStatus, roles(), failureModes(), planVPN(), texts()

### Community 101 - "model.ListenerStatus"
Cohesion: 0.11
Nodes (8): AllSourceModes(), AllTopologies(), AllFdChecks(), AllProtocols(), TestSettingsEnumTexts(), FdCheck, Protocol, SourceMode

### Community 102 - "context.Context"
Cohesion: 0.23
Nodes (6): lookup(), stateOf(), timedOut(), withDeadline(), Resolver, dnsName

### Community 103 - "sockopt_linux.go"
Cohesion: 0.47
Nodes (4): legUserTimeout(), setTCPOption(), SetUserTimeout(), TestSetUserTimeoutReportsASocketItCannotReach()

### Community 104 - "NewRelayer"
Cohesion: 0.40
Nodes (5): NewRelayer(), TestNewRelayerChecksItsOptions(), TestRelayTakesAndPassesOnlyTCPConn(), CopyFunc, RelayOptions

### Community 107 - "TestPeekStandardLibraryParsing"
Cohesion: 0.60
Nodes (6): peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing()

### Community 110 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 393 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **23 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Secret` connect `Secret` to `TestSecretZeroValue`, `flakyLoad`, `SetLegOptions`, `file_test.go`, `secret_test.go`, `control.go`, `Handler`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `pathRig` connect `net.TCPConn` to `rejection`, `net.Conn`, `proxy/registry_test.go`, `SiteName`, `testing.T`, `RouteTables`, `newPathRig`, `Registry`, `control.go`, `write`, `listenerOptions`, `orderClock`, `Handler`, `net.Conn`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.046511627906976744 - nodes in this community are weakly interconnected._
- **Why does `fixture` connect `fixture` to `proxy/registry_test.go`, `scenarios_ha_test.go`, `testing.T`, `Store`, `NodeName`, `newFixture`, `control.go`, `time.Time`, `orderClock`, `lockedBuffer`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05555555555555555 - nodes in this community are weakly interconnected._