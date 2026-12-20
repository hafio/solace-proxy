# Graph Report - solace-proxy  (2026-12-21)

## Corpus Check
- 173 files · ~326,703 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: (none) 15)

## Summary
- 2681 nodes · 11141 edges · 124 communities (108 shown, 16 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 1913 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `ef4f4e05`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- env
- Work orders
- scenarios_ha_test.go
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
- Deps
- env
- Prober
- 11. Module boundaries and style
- SetLegOptions
- Handler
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
- rules_test.go
- net.TCPConn
- time.Duration
- .gauges
- NewError
- registry.go
- fakebroker.Node
- scenarios_dr_test.go
- Stopper
- grammars
- Boundaries
- BindAddr
- NodeView
- Dial
- newRig
- write
- Pair
- pathRig
- CounterDefs
- RouteTable
- credStore
- model.Clock
- model.ListenerStatus
- wantErr
- numbers_test.go
- WO-03 Shared model, validation gate, secret type
- execResult
- TestEnumTexts
- Design
- VPNInput
- model.Snapshot
- RoundResult
- Store
- newPathRig
- site.go
- connectError
- resolveError
- tlsError
- secret_test.go
- awaitArmed
- fixture
- 6. Data plane
- Listener
- orderClock
- time.Time
- net.Conn
- logBuffer
- fakebroker/main_test.go
- peekScriptConn
- Listen
- model.RefusalReason
- execute
- TestSettingsEnumTexts
- nodeState
- grammars
- model.Ticker
- rules.go
- solace-proxy/main_test.go
- TestPeekStandardLibraryParsing
- nodeClient
- FuzzPeek
- RoleFromText
- peekScriptConn
- Phase F -- Integration
- NewRedundancy
- fakebroker/main_test.go
- Architecture
- beatSignal
- peek.go
- .facts
- NewRelayer
- TestRunUntilStartFailure
- signalCtx
- countBeat
- multiFlag

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 81 edges
2. `newPathRig()` - 68 edges
3. `haSteady()` - 53 edges
4. `Store` - 45 edges
5. `NewFakeClock()` - 42 edges
6. `newFixture()` - 40 edges
7. `env` - 39 edges
8. `newRig()` - 37 edges
9. `fixture` - 37 edges
10. `pathRig` - 37 edges

## Surprising Connections (you probably didn't know these)
- `How to change a rule` --references--> `TestStoreInvariants()`  [INFERRED]
  docs/architecture.md → internal/state/store_test.go
- `Package map` --references--> `BuildInfo`  [INFERRED]
  docs/architecture.md → internal/model/buildinfo.go
- `How to add a package` --references--> `checkCases()`  [INFERRED]
  docs/architecture.md → internal/archtest/archtest_test.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `WO-08a SNI peek and route tables` --references--> `FuzzPeek()`  [INFERRED]
  docs/plan/work-orders.md → internal/proxy/peek_fuzz_test.go

## Import Cycles
- None detected.

## Communities (124 total, 16 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.07
Nodes (28): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane, Phase G -- Roles (+20 more)

### Community 2 - "scenarios_ha_test.go"
Cohesion: 0.08
Nodes (45): TestR17MateView(), TestR6RejectedCredentials(), ha(), haSteady(), TestSC10FailedNodeReturnsAsStandby(), TestSC11BothNodesDown(), TestSC12BothNodesReportActive(), TestSC13NeitherNodeReportsActive() (+37 more)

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
Nodes (20): 16. Engineering defaults chosen by the agent, 4.10 Data model, 4.11 Consistency checks (R4, R18), 4.12 Rule map, 4.1 Probes, 4.2 Probe rounds, 4.3 Node sample (R8, R11, R12), 4.4 Debounce (R10) (+12 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "asNet"
Cohesion: 0.21
Nodes (6): asNet(), TestErrorClassification(), TestIsRefusedIsECONNREFUSED(), TestResetBeforeHalfCloseIsENOTCONN(), acceptResult, fakeSocket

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
Cohesion: 0.03
Nodes (117): CookieShapes(), NewVPN(), checkEnum(), TestNodeID(), TestNodeIDKeysAMap(), TestRouteIDString(), TestHistogramBuckets(), TestMetricDefCheck() (+109 more)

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
Cohesion: 0.16
Nodes (6): drain(), systemTicker, systemTimer, entry, fakeTicker, fakeTimer

### Community 23 - "net/netip.Addr"
Cohesion: 0.10
Nodes (17): newFakeResolver(), sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), dialOrder(), addrs(), TestDialOrderPutsTheLastGoodAddressFirst(), listenerLimit() (+9 more)

### Community 24 - "control.go"
Cohesion: 0.19
Nodes (5): stringEnum, deadlineError, denyAll, nodeChanged, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.17
Nodes (17): checkCase, scanResult, checkCases(), findRoot(), ip(), modulePath(), moduleRelative(), scan() (+9 more)

### Community 26 - "Boundaries"
Cohesion: 0.26
Nodes (14): NewRouteTableStore(), routePlainListener(), routeTableFor(), sniRoute(), sniRouteListener(), TestRouteTablePolicies(), TestRouteTablesBuildErrors(), TestRouteTablesFollowRouteIDs() (+6 more)

### Community 27 - "runner"
Cohesion: 0.21
Nodes (6): kindIndex(), kinds(), newRunner(), openRound, runner, schedule

### Community 28 - "VPNName"
Cohesion: 0.21
Nodes (13): Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), StepCheck(), ptr() (+5 more)

### Community 29 - "Deps"
Cohesion: 0.13
Nodes (6): New(), NewHandler(), TestNewHandlerRejectsMissingDependencies(), Deps, HandlerOptions, panicRecorder

### Community 30 - "env"
Cohesion: 0.09
Nodes (8): AllSempSchemes(), TestR6BackoffEnds(), deref(), stalledNode(), NodeSpec, ProbeSpec, SempSpec, env

### Community 31 - "Prober"
Cohesion: 0.18
Nodes (9): loadCAPool(), TestCAFileIsADirectory(), TestDuplicateNodeAndVPNInSettings(), TestCAFileErrors(), newVPNSet(), config, Prober, reloadReq (+1 more)

### Community 32 - "11. Module boundaries and style"
Cohesion: 0.18
Nodes (8): 11. Module boundaries and style, AllModes(), BuildInfo, HeartbeatSource, Readiness, ReadinessSource, StatusHeader, StatusSource

### Community 33 - "SetLegOptions"
Cohesion: 0.14
Nodes (18): KeepAliveConfig(), option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake(), TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(), TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg() (+10 more)

### Community 34 - "Handler"
Cohesion: 0.10
Nodes (19): Boundaries, dialErrorReason(), dialShare(), NewDialer(), TestDialErrorReason(), TestDialShare(), reserve(), resetConn() (+11 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.25
Nodes (26): admit(), ask(), newTestRegistry(), noViolations(), openGauge(), refused(), startWait(), TestRegistryAdmitWithoutACloseFunctionPanics() (+18 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.10
Nodes (32): SelfSignedCert(), TestDelayOnADeadConnectionEnds(), New(), TestCloseBeforeStart(), TestHangWithoutHijack(), TestRequestLogIsBounded(), TestNodeServesTLS(), TestSelfSignedCert() (+24 more)

### Community 38 - "How to add a validated field"
Cohesion: 0.27
Nodes (14): How to add a validated field, Key(), New(), samples(), TestEveryRuleHasASample(), TestOptional(), TestRegistriesAreIndependent(), TestRegistryDesignMessages() (+6 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "SiteName"
Cohesion: 0.10
Nodes (23): One round, AllSlots(), DefaultTarget(), TestSlot(), TestTarget(), TestSiteAndVPNViewCloneAreDeep(), ApplyStarting(), dial() (+15 more)

### Community 41 - "context.Context"
Cohesion: 0.12
Nodes (23): BrokerText(), TestBrokerText(), lookup(), stateOf(), xmlWhere(), checkCookie(), cookieLeaf(), TestSmallTypesAndErrors() (+15 more)

### Community 43 - "relay_test.go"
Cohesion: 0.23
Nodes (40): abort(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern(), result(), startRelay() (+32 more)

### Community 44 - "steps"
Cohesion: 0.39
Nodes (9): steps, steps, steps, steps, id, if, name, run (+1 more)

### Community 45 - "binaries"
Cohesion: 0.25
Nodes (8): if, needs, runs-on, strategy, binaries, target, fail-fast, matrix

### Community 46 - "jobs"
Cohesion: 0.25
Nodes (8): needs, uses, jobs, gates, release, if, needs, runs-on

### Community 47 - "rules_test.go"
Cohesion: 0.16
Nodes (36): What the store keeps, HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), NewDebounce(), TestR13Rule1FreshAnswers() (+28 more)

### Community 48 - "net.TCPConn"
Cohesion: 0.14
Nodes (14): attached(), fillUntilBlocked(), startStoppable(), NewStopper(), stopReads(), streamCopy(), TestStopBeforeSetUpstreamReachesTheUpstreamLeg(), TestStopperKeepsItsDeadlineOverTheDeadlinesOfTheHandshake() (+6 more)

### Community 49 - "time.Duration"
Cohesion: 0.17
Nodes (7): TestKeepaliveUserTimeout(), legUserTimeout(), setTCPOption(), SetUserTimeout(), TestSetUserTimeoutReportsASocketItCannotReach(), legUserTimeout(), SetUserTimeout()

### Community 50 - ".gauges"
Cohesion: 0.12
Nodes (15): AllVerdicts(), AllVPNValues(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels(), TestStateTexts(), TestVPNStatesExcludeRouteOnlyReasons() (+7 more)

### Community 51 - "NewError"
Cohesion: 0.13
Nodes (21): cleanField(), echoName(), echoSafe(), isLower(), isUpper(), NewError(), newNameError(), safeByte() (+13 more)

### Community 52 - "registry.go"
Cohesion: 0.24
Nodes (12): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), sniHostCheck() (+4 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.06
Nodes (39): Auth, controller, controlRequest, controlVPN, CookieShape, Counts, Failure, Paging (+31 more)

### Community 54 - "scenarios_dr_test.go"
Cohesion: 0.06
Nodes (72): defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node() (+64 more)

### Community 55 - "Stopper"
Cohesion: 0.20
Nodes (8): closeFailed(), TestCloseFailed(), AllCloseReasons(), TestCloseReasonsAreDistinctWords(), CloseReason, direction, ending, session

### Community 56 - "grammars"
Cohesion: 0.24
Nodes (11): Bool(), Enum(), Int(), intValue(), Port(), portValue(), TestEnumBoolVersion(), TestPort() (+3 more)

### Community 57 - "Boundaries"
Cohesion: 0.18
Nodes (19): cutText(), SNIText(), TestSNIText(), TestR27Reload(), Peek(), peekCheck(), peekCheckFixture(), peekHelloFrom() (+11 more)

### Community 58 - "BindAddr"
Cohesion: 0.19
Nodes (14): BackendMode, backendSpec, config, nodeSpec, BackendModes(), TestBackendModesList(), BindAddr(), TestBindAddr() (+6 more)

### Community 59 - "NodeView"
Cohesion: 0.08
Nodes (9): lowerHyphen(), TestNodeViewCloneIsDeep(), TestNodeViewID(), OutageOf(), OwnActivity(), SampleOf(), NodeClass, NodeResult (+1 more)

### Community 60 - "Dial"
Cohesion: 0.14
Nodes (6): Backend, countListener, stack, NewBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart()

### Community 61 - "newRig"
Cohesion: 0.07
Nodes (42): result, rig, rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestDefaultScriptRequiresAuth(), TestGzipReply() (+34 more)

### Community 62 - "write"
Cohesion: 0.26
Nodes (16): TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), hello(), sniListener(), TestCloseCountsBytesAndLogs(), TestConcurrentConnectionsEachRelayAndRelease(), TestEveryCapResetsAndCounts(), TestIdleLongerThanPeekTimeoutStillRelays(), TestPeekTimeoutAndHandshakeTimeout() (+8 more)

### Community 63 - "Pair"
Cohesion: 0.19
Nodes (15): Announcement(), startBackend(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), Dial(), Pair(), ReadFull() (+7 more)

### Community 64 - "pathRig"
Cohesion: 0.10
Nodes (7): AllDialErrorReasons(), tcp(), panicAfterTheDial(), panicInTheDial(), TestRejectResetsCountsAndLogs(), DialErrorReason, pathRig

### Community 65 - "CounterDefs"
Cohesion: 0.15
Nodes (21): How to add a metric id, AllProbeKinds(), labelValues(), CounterDefs(), CounterIDs(), GaugeDefs(), GaugeIDs(), HistogramDefs() (+13 more)

### Community 66 - "RouteTable"
Cohesion: 0.07
Nodes (14): AllRejectReasons(), AllLogConnections(), rejectLevel(), TestRejectLevel(), routeTablesOrEmpty(), sniIsLabel(), sniLower(), sniPolicyDecision() (+6 more)

### Community 67 - "credStore"
Cohesion: 0.50
Nodes (3): newCredStore(), credHash, credStore

### Community 68 - "model.Clock"
Cohesion: 0.10
Nodes (14): NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), NewLogLimiter(), TestLogLimiter(), TestLogLimiterConcurrentUse(), TestLogLimiterPrunesExpiredKeys() (+6 more)

### Community 69 - "model.ListenerStatus"
Cohesion: 0.20
Nodes (3): AllSourceModes(), AllTopologies(), SourceMode

### Community 70 - "wantErr"
Cohesion: 0.14
Nodes (21): AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), hostileValues(), wantErr(), wantHidden(), TestHostileInputInLists() (+13 more)

### Community 71 - "numbers_test.go"
Cohesion: 0.20
Nodes (12): errOf(), Duration(), fmtDuration(), TestDuration(), TestDurationZeroForms(), TestFmtDuration(), TestInt(), TestIntUnbounded() (+4 more)

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.22
Nodes (5): 10. Security, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type

### Community 73 - "execResult"
Cohesion: 0.22
Nodes (9): reply, execResult, p1Doc, p2aDoc, redundancyXML, replyDoc, routerStatus, vpnListXML (+1 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.07
Nodes (18): AllByteDirections(), AllCrossChecks(), AllOutcomeKinds(), AllProbeResults(), AllReadingKinds(), AllReloadResults(), AllSamples(), AllSiteResultKinds() (+10 more)

### Community 75 - "Design"
Cohesion: 0.17
Nodes (11): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration, 5. Role-targeted listeners (H4) (+3 more)

### Community 76 - "VPNInput"
Cohesion: 0.27
Nodes (10): heldPicture(), noneReason(), pinnedResult(), reasonRank(), resolveVPN(), rules21(), siteText(), VPNInput (+2 more)

### Community 77 - "model.Snapshot"
Cohesion: 0.07
Nodes (33): Checks, logs and metrics, Driving the store, How to change a rule, Reload, The state machine (`internal/state`), RefuseOutcome(), t0(), TestRouteOutcomeAt() (+25 more)

### Community 81 - "Store"
Cohesion: 0.14
Nodes (14): RouteIDs(), TestRouteIDs(), HoldRuns(), New(), resolvedReadings(), routeSpecs(), siteNames(), checkInvariants() (+6 more)

### Community 82 - "newPathRig"
Cohesion: 0.11
Nodes (38): DialOutcome(), TestListenerSpecPortFor(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails() (+30 more)

### Community 83 - "site.go"
Cohesion: 0.18
Nodes (22): IsPending(), episodeConflict(), episodeQuiet(), freshAnswerer(), heldNode(), KeepFor(), NextPrevious(), NextSettled() (+14 more)

### Community 87 - "secret_test.go"
Cohesion: 0.16
Nodes (10): New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), TestSecretZeroValue(), embeds (+2 more)

### Community 88 - "awaitArmed"
Cohesion: 0.37
Nodes (12): awaitArmed(), dueAt(), checkCloses(), closedCount(), startCloseAll(), TestDueAtIsExactAndDoesNotOverflow(), TestRegistryCloseAllClosesWhatIsDueAfterALateTick(), TestRegistryCloseAllOf20000ConnectionsFinishesAtTheSpread() (+4 more)

### Community 89 - "fixture"
Cohesion: 0.20
Nodes (5): hasLog(), parseResult(), fixture, nodeIn, step

### Community 90 - "6. Data plane"
Cohesion: 0.25
Nodes (8): 6.1 Connection path, 6.2 Listeners and accept, 6.3 SNI peek, 6.4 Dial and relay, 6.5 Registry and limits, 6.6 What the operator must know, 6.7 Transparent mode (H15), 6. Data plane

### Community 91 - "Listener"
Cohesion: 0.12
Nodes (29): NewSystemClock(), TestSystemClock(), Listen(), nextAcceptBackoff(), StartListener(), closeWithin(), joinWithin(), listenerOptions() (+21 more)

### Community 92 - "orderClock"
Cohesion: 0.17
Nodes (6): heldTimerClock, orderClock, orderTicker, closeEvent, closeLog, notifyClock

### Community 93 - "time.Time"
Cohesion: 0.12
Nodes (19): deadWriter, reading(), TestR20ReadingValue(), TestR4VPNList(), Claims(), LowerEnd(), MateOf(), nodeFacts() (+11 more)

### Community 94 - "net.Conn"
Cohesion: 0.21
Nodes (7): DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), newScriptDialer(), DialControl, DialSpec, peekTeeConn, scriptDialer

### Community 95 - "logBuffer"
Cohesion: 0.11
Nodes (8): syncBuffer, awaitLog(), panicStorm(), TestPanicLineIsRateLimitedPerListener(), TestPanicStormOnOneListenerDoesNotSilenceAnother(), lockedBuffer, stuckResolver, logBuffer

### Community 96 - "fakebroker/main_test.go"
Cohesion: 0.36
Nodes (7): main(), run(), runUntil(), say(), TestHelpIsNotAnError(), TestRunUsageError(), start()

### Community 97 - "peekScriptConn"
Cohesion: 0.21
Nodes (3): TestPeekRecorder(), addrConn, peekRecorder

### Community 98 - "Listen"
Cohesion: 0.15
Nodes (18): TestStartAfterClose(), TestTLSNodeConnectRefused(), TestR5Connect(), TestDialerDialsWithTheSpec(), TestListenReportsABindFailure(), Accept(), acceptWithin(), Addr() (+10 more)

### Community 99 - "model.RefusalReason"
Cohesion: 0.19
Nodes (3): causeRank(), RouteCounters, RouteStatus

### Community 100 - "execute"
Cohesion: 0.23
Nodes (9): complain(), execute(), main(), printLine(), TestDiagnosticWriteFailureKeepsExitCode(), TestVersionOutputWriteFailureExitsOne(), TestBuildInfoLong(), TestBuildInfoShort() (+1 more)

### Community 101 - "TestSettingsEnumTexts"
Cohesion: 0.15
Nodes (7): AllFdChecks(), AllProtocols(), AllSNIActions(), TestSettingsEnumTexts(), FdCheck, Protocol, SNIPolicy

### Community 102 - "nodeState"
Cohesion: 0.29
Nodes (7): timeoutResult(), ProbeKind, endEvent, flight, nodeState, requestResult, slot

### Community 103 - "grammars"
Cohesion: 0.39
Nodes (11): isDigit(), grammars(), allDigits(), Host(), host(), isHexNumber(), labelRule(), Name() (+3 more)

### Community 105 - "rules.go"
Cohesion: 0.44
Nodes (8): row, TestCheckPackage(), allowedText(), Check(), CheckPackage(), internalPaths(), isToolPkg(), lookup()

### Community 106 - "solace-proxy/main_test.go"
Cohesion: 0.33
Nodes (7): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestUnimplementedCommandsExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), brokenWriter

### Community 107 - "TestPeekStandardLibraryParsing"
Cohesion: 0.60
Nodes (6): peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing()

### Community 108 - "nodeClient"
Cohesion: 0.13
Nodes (7): newTLSConfig(), newVPNAcc(), addrCache, nodeClient, vpnAcc, vpnSet, netDialer

### Community 109 - "FuzzPeek"
Cohesion: 0.32
Nodes (7): FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), peekEndlessRecords(), peekHelloSplit(), peekSSLv2Hello(), TestPeekClientHello()

### Community 110 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

### Community 112 - "Phase F -- Integration"
Cohesion: 0.33
Nodes (6): Phase F -- Integration, WO-12 Metrics, admin endpoint, logging, WO-13a App wiring, startup, self-checks, WO-13b Shutdown and drain, WO-14 Hot reload, WO-15 Integration suite

### Community 113 - "NewRedundancy"
Cohesion: 0.25
Nodes (8): Redundancy, TestNewRedundancyF_M4(), TestRedundancyReplies(), DefaultScript(), NewRedundancy(), TestReplyShapesP1(), TestR1HAAndDRModes(), ownOther()

### Community 114 - "fakebroker/main_test.go"
Cohesion: 0.22
Nodes (16): parseFlags(), ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost() (+8 more)

### Community 115 - "Architecture"
Cohesion: 0.40
Nodes (4): Architecture, How to add a package, Package map, The import test

### Community 117 - "peek.go"
Cohesion: 0.50
Nodes (3): HelloKind, peekFault, PeekResult

### Community 118 - ".facts"
Cohesion: 0.22
Nodes (5): orDash(), pairText(), siteKey(), snapSource, nilSnapshots

### Community 119 - "NewRelayer"
Cohesion: 0.40
Nodes (5): NewRelayer(), TestNewRelayerChecksItsOptions(), TestRelayTakesAndPassesOnlyTCPConn(), CopyFunc, RelayOptions

### Community 120 - "TestRunUntilStartFailure"
Cohesion: 0.50
Nodes (5): freePort(), loop(), TestRunUntilServesAndStops(), TestRunUntilStartFailure(), waitFor()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 392 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **16 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `env` connect `env` to `proxy/registry_test.go`, `nodeClient`, `Prober`, `testing.T`, `RoundResult`, `.facts`, `net/netip.Addr`, `control.go`, `countBeat`, `orderClock`, `logBuffer`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Are the 72 inferred relationships involving `newEnv()` (e.g. with `TestCredStoreErrors()` and `TestR6AuthBackoffSchedule()`) actually correct?**
  _`newEnv()` has 72 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `WO-03 Shared model, validation gate, secret type` connect `WO-03 Shared model, validation gate, secret type` to `Handler`, `4. Control plane`, `newPathRig`, `file_test.go`, `Pair`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.06896551724137931 - nodes in this community are weakly interconnected._
- **Why does `Phase A -- Foundation` connect `WO-03 Shared model, validation gate, secret type` to `Work orders`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._