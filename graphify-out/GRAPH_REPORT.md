# Graph Report - solace-proxy  (2026-12-20)

## Corpus Check
- 172 files · ~305,671 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: (none) 15)

## Summary
- 2621 nodes · 10864 edges · 118 communities (100 shown, 18 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 1802 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `eea70762`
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
- net/netip.Addr
- control.go
- archtest_test.go
- Boundaries
- runner
- VPNName
- Relayer
- env
- Prober
- 11. Module boundaries and style
- net.TCPConn
- SiteName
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
- Boundaries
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
- Dial
- newRig
- solace-proxy/main_test.go
- VPNValue
- Settings
- CounterDefs
- RouteTable
- credStore
- model.Clock
- ListenerSpec
- wantErr
- scenarios_ha_test.go
- awaitArmed
- execResult
- TestEnumTexts
- Design
- Entry
- model.Snapshot
- RoundResult
- Store
- newPathRig
- NodeName
- connectError
- resolveError
- tlsError
- Secret
- heartbeat
- fixture
- 6. Data plane
- listenerOptions
- orderClock
- beatSignal
- net.Conn
- lockedBuffer
- fakebroker/main_test.go
- peekScriptConn
- net.Conn
- model.RefusalReason
- NewVPN
- AllRejectReasons
- nodeState
- sockopt_linux.go
- .C
- fakeTB
- signalCtx
- NewRecorder
- nodeClient
- VPNEntry
- RoleFromText
- model.Ticker
- Phase F -- Integration
- Listen
- model.Activity
- AllCrossChecks
- NewRegistry

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 75 edges
2. `newPathRig()` - 68 edges
3. `haSteady()` - 52 edges
4. `Store` - 45 edges
5. `NewFakeClock()` - 40 edges
6. `newFixture()` - 38 edges
7. `pathRig` - 37 edges
8. `fixture` - 36 edges
9. `newRig()` - 36 edges
10. `env` - 35 edges

## Surprising Connections (you probably didn't know these)
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `WO-08a SNI peek and route tables` --references--> `FuzzPeek()`  [INFERRED]
  docs/plan/work-orders.md → internal/proxy/peek_fuzz_test.go
- `WO-08b Listeners, accept path, dial` --references--> `Dial()`  [INFERRED]
  docs/plan/work-orders.md → internal/testkit/net.go
- `16. Engineering defaults chosen by the agent` --references--> `backoff`  [INFERRED]
  docs/plan/design.md → internal/probe/runner.go
- `4.10 Data model` --references--> `backoff`  [INFERRED]
  docs/plan/design.md → internal/probe/runner.go

## Import Cycles
- None detected.

## Communities (118 total, 18 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.06
Nodes (31): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase A -- Foundation, Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane (+23 more)

### Community 2 - "How to add a validated field"
Cohesion: 0.33
Nodes (6): AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), allowSourceCheck(), allowSourcesCheck()

### Community 3 - "3. The rules"
Cohesion: 0.05
Nodes (36): 1. Purpose and how to read it, 2.1 The requests, 2.2 What each request tells, per kind of node, 2.3 Role reading: `local-status` only (decided), 2.4 The four-way picture, 2.5 The measurements (M1 to M11), 2. The signals, 3.1 Terms (+28 more)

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
Cohesion: 0.13
Nodes (19): 4.10 Data model, 4.11 Consistency checks (R4, R18), 4.12 Rule map, 4.1 Probes, 4.2 Probe rounds, 4.3 Node sample (R8, R11, R12), 4.4 Debounce (R10), 4.5 Site HA resolution (R13 to R15, R17, R26) (+11 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "asNet"
Cohesion: 0.27
Nodes (7): asNet(), TestErrorClassification(), TestIsRefusedIsECONNREFUSED(), TestResetBeforeHalfCloseIsENOTCONN(), asNet(), TestErrorClassification(), TestIsRefusedIsWSAECONNREFUSED()

### Community 11 - "Facts the design rests on"
Cohesion: 0.18
Nodes (10): 1. HA activity, 2. Replication (DR), 3. Services, TLS and transport, 5. Linux and container runtimes, 5a. Measured on lab brokers, 2026-12-17, 5b. SEMP v1 schema (request and reply XSD, broker 10.26.0), 5c. Documentation research, 2026-12-17, 6. Lab unknowns (confirmed by captures) (+2 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "testing.T"
Cohesion: 0.04
Nodes (93): NewSystemClock(), TestSystemClock(), TestNodeID(), TestNodeIDKeysAMap(), TestRouteIDString(), TestHistogramBuckets(), TestMetricDefCheck(), TestMetricKindString() (+85 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.13
Nodes (20): badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret(), noContent(), TestErrorFormat() (+12 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.15
Nodes (8): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), HistogramID, Call, Op

### Community 22 - "time.Duration"
Cohesion: 0.26
Nodes (4): drain(), entry, fakeTicker, fakeTimer

### Community 23 - "net/netip.Addr"
Cohesion: 0.12
Nodes (12): DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), dialOrder(), addrs(), TestDialOrderPutsTheLastGoodAddressFirst(), listenerLimit(), reserve(), Admission (+4 more)

### Community 24 - "control.go"
Cohesion: 0.19
Nodes (5): stringEnum, deadlineError, denyAll, nodeChanged, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.11
Nodes (28): checkCase, row, scanResult, Architecture, How to add a package, The import test, checkCases(), findRoot() (+20 more)

### Community 26 - "Boundaries"
Cohesion: 0.24
Nodes (11): AllSNIActions(), routePlainListener(), routeTableFor(), sniRoute(), sniRouteListener(), TestRouteTablePolicies(), TestRouteTablesBuildErrors(), TestRouteTableSingleRoute() (+3 more)

### Community 27 - "runner"
Cohesion: 0.23
Nodes (5): kindIndex(), kinds(), newRunner(), runner, schedule

### Community 28 - "VPNName"
Cohesion: 0.15
Nodes (17): TestNodeViewID(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), OutageOf(), StepCheck() (+9 more)

### Community 29 - "Relayer"
Cohesion: 0.17
Nodes (12): New(), NewHandler(), NewRelayer(), TestNewRelayerChecksItsOptions(), TestRelayTakesAndPassesOnlyTCPConn(), Deps, CopyFunc, HandlerOptions (+4 more)

### Community 30 - "env"
Cohesion: 0.08
Nodes (10): AllSempSchemes(), TestR6BackoffEnds(), newFakeResolver(), deref(), NodeSpec, ProbeSpec, SempSpec, countBeat (+2 more)

### Community 31 - "Prober"
Cohesion: 0.13
Nodes (13): loadCAPool(), lookup(), TestCAFileIsADirectory(), withDeadline(), TestCAFileErrors(), newStuckResolver(), Resolver, config (+5 more)

### Community 32 - "11. Module boundaries and style"
Cohesion: 0.14
Nodes (8): AllModes(), AllReloadResults(), Readiness, ReadinessSource, ReloadResult, ReloadStatus, StatusHeader, StatusSource

### Community 33 - "net.TCPConn"
Cohesion: 0.07
Nodes (17): AllDialErrorReasons(), dialErrorReason(), TestDialErrorReason(), tcp(), panicAfterTheDial(), panicInTheDial(), resetConn(), sniAttr() (+9 more)

### Community 34 - "SiteName"
Cohesion: 0.17
Nodes (18): TestSiteAndVPNViewCloneAreDeep(), episodeConflict(), episodeQuiet(), ShortenDeadline(), TestR30ConflictHold(), heldPicture(), noneReason(), pinnedResult() (+10 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.29
Nodes (24): admit(), ask(), newTestRegistry(), noViolations(), openGauge(), refused(), TestRegistryAdmitWithoutACloseFunctionPanics(), TestRegistryChecksTheCapsInTheOrderOfTheConnectionPath() (+16 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.09
Nodes (36): result, SelfSignedCert(), TestDelayOnADeadConnectionEnds(), TestReadTimeoutDoesNotCancelADelay(), New(), TestCloseBeforeStart(), TestHangWithoutHijack(), TestRequestLogIsBounded() (+28 more)

### Community 38 - "How to add a validated field"
Cohesion: 0.27
Nodes (14): How to add a validated field, Key(), New(), samples(), TestEveryRuleHasASample(), TestOptional(), TestRegistriesAreIndependent(), TestRegistryDesignMessages() (+6 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "SiteName"
Cohesion: 0.09
Nodes (23): Checks, logs and metrics, How to change a rule, Reload, The state machine (`internal/state`), What the store keeps, AllSlots(), DefaultTarget(), TestSlot() (+15 more)

### Community 41 - "context.Context"
Cohesion: 0.17
Nodes (17): BrokerText(), TestBrokerText(), xmlWhere(), checkCookie(), cookieLeaf(), TestSmallTypesAndErrors(), itoa(), newFailure() (+9 more)

### Community 43 - "relay_test.go"
Cohesion: 0.17
Nodes (44): TestCloseCountsBytesAndLogs(), abort(), attached(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern() (+36 more)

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
Cohesion: 0.33
Nodes (5): sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), SourceKey(), TestSourceKeyUnmapsAndDropsTheZone()

### Community 48 - "Boundaries"
Cohesion: 0.16
Nodes (13): Boundaries, RouteIDs(), TestRouteIDs(), dialShare(), TestDialShare(), NewRouteTables(), NewRouteTableStore(), routeTablesOrEmpty() (+5 more)

### Community 49 - "time.Duration"
Cohesion: 0.18
Nodes (7): TestKeepaliveUserTimeout(), nextAcceptBackoff(), TestNextAcceptBackoff(), legUserTimeout(), SetUserTimeout(), KeepFor(), notifyClock

### Community 50 - "SetLegOptions"
Cohesion: 0.18
Nodes (16): option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake(), TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(), TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg(), TestUserTimeoutDefaultIs10000msOnBothLegs() (+8 more)

### Community 51 - "NewError"
Cohesion: 0.15
Nodes (26): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError(), newNameError() (+18 more)

### Community 52 - "registry.go"
Cohesion: 0.24
Nodes (12): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), sniHostCheck() (+4 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.07
Nodes (37): Auth, controller, controlRequest, controlVPN, Counts, Failure, Redundancy, Request (+29 more)

### Community 54 - "newFixture"
Cohesion: 0.08
Nodes (50): defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node() (+42 more)

### Community 55 - "Stopper"
Cohesion: 0.11
Nodes (16): closeFailed(), TestCloseFailed(), AllCloseReasons(), NewStopper(), stopReads(), TestCloseReasonsAreDistinctWords(), TestStopBeforeSetUpstreamReachesTheUpstreamLeg(), TestStopperKeepsItsDeadlineOverTheDeadlinesOfTheHandshake() (+8 more)

### Community 56 - "grammars"
Cohesion: 0.18
Nodes (14): Bool(), Duration(), Enum(), fmtDuration(), Int(), intValue(), Port(), portValue() (+6 more)

### Community 57 - "Boundaries"
Cohesion: 0.10
Nodes (33): cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck() (+25 more)

### Community 58 - "BindAddr"
Cohesion: 0.13
Nodes (17): BackendMode, backendSpec, config, multiFlag, nodeSpec, BackendModes(), TestBackendModesList(), BindAddr() (+9 more)

### Community 59 - "time.Time"
Cohesion: 0.11
Nodes (29): One round, deadWriter, TestNodeViewCloneIsDeep(), reading(), TestR29KeptReadings(), TestR4VPNList(), TestR8Sample(), FailedSample() (+21 more)

### Community 60 - "Dial"
Cohesion: 0.15
Nodes (12): Backend, Announcement(), NewBackend(), startBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart(), TestBackendCloseDropsConnections(), TestBackendModes() (+4 more)

### Community 61 - "newRig"
Cohesion: 0.07
Nodes (41): rig, rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestDefaultScriptRequiresAuth(), TestGzipReply(), TestHeaderPadding() (+33 more)

### Community 62 - "solace-proxy/main_test.go"
Cohesion: 0.13
Nodes (18): complain(), execute(), main(), printLine(), runArgs(), TestDefaultLinkTimeValues(), TestDiagnosticWriteFailureKeepsExitCode(), TestNoCommandAndUnknownCommandExitTwo() (+10 more)

### Community 63 - "VPNValue"
Cohesion: 0.09
Nodes (15): AllVerdicts(), AllVPNValues(), lowerHyphen(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels(), TestStateTexts() (+7 more)

### Community 64 - "Settings"
Cohesion: 0.20
Nodes (4): AllLogConnections(), rejectLevel(), TestRejectLevel(), Settings

### Community 65 - "CounterDefs"
Cohesion: 0.15
Nodes (21): How to add a metric id, AllProbeKinds(), labelValues(), CounterDefs(), CounterIDs(), GaugeDefs(), GaugeIDs(), HistogramDefs() (+13 more)

### Community 66 - "RouteTable"
Cohesion: 0.19
Nodes (8): newRouteTable(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision, RouteRef, RouteTable

### Community 67 - "credStore"
Cohesion: 0.42
Nodes (3): newCredStore(), credHash, credStore

### Community 68 - "model.Clock"
Cohesion: 0.15
Nodes (11): NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), NewLogLimiter(), TestLogLimiter(), TestLogLimiterConcurrentUse(), TestLogLimiterPrunesExpiredKeys() (+3 more)

### Community 69 - "ListenerSpec"
Cohesion: 0.13
Nodes (10): 11. Module boundaries and style, AllSourceModes(), TestListenerSpecPortFor(), listenerSettings(), ListenerSpec, RouteCounters, RouteName, RouteStatus (+2 more)

### Community 70 - "wantErr"
Cohesion: 0.11
Nodes (29): 16. Engineering defaults chosen by the agent, 4. Go standard library (Go 1.27.5 source), errOf(), grammars(), hostileValues(), wantErr(), wantHidden(), TestHostileInputInLists() (+21 more)

### Community 71 - "scenarios_ha_test.go"
Cohesion: 0.08
Nodes (45): TestR17MateView(), TestR24Deadlines(), TestR6RejectedCredentials(), ha(), haSteady(), TestSC10FailedNodeReturnsAsStandby(), TestSC11BothNodesDown(), TestSC12BothNodesReportActive() (+37 more)

### Community 72 - "awaitArmed"
Cohesion: 0.26
Nodes (14): awaitArmed(), dueAt(), checkCloses(), closedCount(), startCloseAll(), TestDueAtIsExactAndDoesNotOverflow(), TestRegistryCloseAllClosesWhatIsDueAfterALateTick(), TestRegistryCloseAllOf20000ConnectionsFinishesAtTheSpread() (+6 more)

### Community 73 - "execResult"
Cohesion: 0.22
Nodes (9): reply, execResult, p1Doc, p2aDoc, redundancyXML, replyDoc, routerStatus, vpnListXML (+1 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.08
Nodes (15): AllByteDirections(), AllOutcomeKinds(), AllProbeResults(), AllReadingKinds(), AllSamples(), AllSiteResultKinds(), AllSNIPeekResults(), AllTopologies() (+7 more)

### Community 75 - "Design"
Cohesion: 0.15
Nodes (12): 10. Security, 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration (+4 more)

### Community 76 - "Entry"
Cohesion: 0.13
Nodes (6): closeLine, ConnInfo, Entry, panicRecorder, rejection, routeCount

### Community 77 - "model.Snapshot"
Cohesion: 0.07
Nodes (28): Driving the store, RefuseOutcome(), t0(), TestRouteOutcomeAt(), TestRouteOutcomeConstructors(), TestRouteOutcomeDeadlineCause(), TestVPNResultState(), TestRoundResultNode() (+20 more)

### Community 80 - "RoundResult"
Cohesion: 0.33
Nodes (3): newSinkBuf(), RoundResult, sinkBuf

### Community 81 - "Store"
Cohesion: 0.17
Nodes (10): HoldRuns(), resolvedReadings(), siteNames(), checkInvariants(), InHAConflict(), routeState, Settings, siteState (+2 more)

### Community 82 - "newPathRig"
Cohesion: 0.09
Nodes (47): DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails() (+39 more)

### Community 83 - "NodeName"
Cohesion: 0.13
Nodes (46): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), NewDebounce(), TestR13Rule1FreshAnswers(), activeA() (+38 more)

### Community 87 - "Secret"
Cohesion: 0.13
Nodes (12): WO-03 Shared model, validation gate, secret type, New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), TestSecretZeroValue() (+4 more)

### Community 89 - "fixture"
Cohesion: 0.11
Nodes (10): hasLog(), orDash(), pairText(), parseResult(), siteKey(), snapSource, nilSnapshots, fixture (+2 more)

### Community 90 - "6. Data plane"
Cohesion: 0.25
Nodes (8): 6.1 Connection path, 6.2 Listeners and accept, 6.3 SNI peek, 6.4 Dial and relay, 6.5 Registry and limits, 6.6 What the operator must know, 6.7 Transparent mode (H15), 6. Data plane

### Community 91 - "listenerOptions"
Cohesion: 0.11
Nodes (25): StartListener(), awaitLog(), closeWithin(), joinWithin(), listenerOptions(), newFakeSocket(), newServed(), startPathListener() (+17 more)

### Community 92 - "orderClock"
Cohesion: 0.25
Nodes (4): lastBefore(), TestTickerOriginIsTakenFirst(), orderClock, orderTicker

### Community 94 - "net.Conn"
Cohesion: 0.15
Nodes (12): countListener, stalledNode(), NewDialer(), newScriptDialer(), dialWithin(), DialControl, Dialer, DialSpec (+4 more)

### Community 96 - "fakebroker/main_test.go"
Cohesion: 0.14
Nodes (25): parseFlags(), main(), run(), runUntil(), say(), ctlDo(), httpDo(), loop() (+17 more)

### Community 97 - "peekScriptConn"
Cohesion: 0.11
Nodes (5): stack, TestPeekRecorder(), addrConn, peekRecorder, peekScriptConn

### Community 98 - "net.Conn"
Cohesion: 0.14
Nodes (25): TestStartAfterClose(), TestTLSNodeConnectRefused(), TestR5Connect(), TestDialerDialsWithTheSpec(), TestListenReportsABindFailure(), Accept(), acceptWithin(), Addr() (+17 more)

### Community 99 - "model.RefusalReason"
Cohesion: 0.13
Nodes (8): TestRouteOutcomeState(), AllRefusalReasons(), TestRefusalReasonValid(), AllRouteStates(), TestRefuseOutcomeResetsForEveryRefusalReason(), causeRank(), reasonRank(), RouteState

### Community 100 - "NewVPN"
Cohesion: 0.13
Nodes (18): CookieShape, Paging, TestNewRedundancyF_M4(), CookieShapes(), DefaultScript(), NewRedundancy(), NewVPN(), TestMalformedItemsCounted() (+10 more)

### Community 101 - "AllRejectReasons"
Cohesion: 0.12
Nodes (9): checkEnum(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), AllFdChecks(), AllProtocols(), TestSettingsEnumTexts(), FdCheck (+1 more)

### Community 102 - "nodeState"
Cohesion: 0.23
Nodes (7): ProbeKind, endEvent, flight, nodeState, openRound, requestResult, slot

### Community 103 - "sockopt_linux.go"
Cohesion: 0.47
Nodes (4): legUserTimeout(), setTCPOption(), SetUserTimeout(), TestSetUserTimeoutReportsASocketItCannotReach()

### Community 106 - "signalCtx"
Cohesion: 0.40
Nodes (3): newSignalCtx(), startWait(), signalCtx

### Community 107 - "NewRecorder"
Cohesion: 0.22
Nodes (9): NewRecorder(), TestRecorderAddWithBadLabelsIsNotCounted(), TestRecorderCalls(), TestRecorderConcurrentUse(), TestRecorderCounters(), TestRecorderGauges(), TestRecorderHistograms(), TestRecorderInvalidCallsAreNotCounted() (+1 more)

### Community 108 - "nodeClient"
Cohesion: 0.17
Nodes (5): newTLSConfig(), stateOf(), addrCache, nodeClient, tlsConfig()

### Community 109 - "VPNEntry"
Cohesion: 0.32
Nodes (6): TestDuplicateNodeAndVPNInSettings(), newVPNAcc(), newVPNSet(), VPNEntry, vpnAcc, vpnSet

### Community 110 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

### Community 112 - "Phase F -- Integration"
Cohesion: 0.33
Nodes (6): Phase F -- Integration, WO-12 Metrics, admin endpoint, logging, WO-13a App wiring, startup, self-checks, WO-13b Shutdown and drain, WO-14 Hot reload, WO-15 Integration suite

### Community 113 - "Listen"
Cohesion: 0.50
Nodes (3): Listen(), KeepAliveConfig(), TestKeepAliveConfigCarriesTheLeg()

### Community 117 - "NewRegistry"
Cohesion: 0.67
Nodes (3): NewRegistry(), TestNewRegistryChecksItsOptions(), RegistryOptions

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 387 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **18 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `pathRig` connect `net.TCPConn` to `net.Conn`, `proxy/registry_test.go`, `AllRejectReasons`, `SiteName`, `testing.T`, `Dial`, `Boundaries`, `newPathRig`, `net/netip.Addr`, `control.go`, `listenerOptions`, `orderClock`, `net.Conn`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `env` connect `env` to `proxy/registry_test.go`, `nodeState`, `Entry`, `Prober`, `testing.T`, `RoundResult`, `control.go`, `fixture`, `runner`, `orderClock`, `lockedBuffer`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.0625 - nodes in this community are weakly interconnected._
- **Why does `Work orders` connect `Work orders` to `4. Control plane`, `Phase F -- Integration`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05405405405405406 - nodes in this community are weakly interconnected._