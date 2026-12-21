# Graph Report - solace-proxy  (2026-12-21)

## Corpus Check
- 198 files · ~382,692 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: (none) 15)

## Summary
- 3122 nodes · 12894 edges · 131 communities (117 shown, 14 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 2126 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `75303c61`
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
- newHarness
- Boundaries
- BindAddr
- NodeView
- runRESTProbe
- newRig
- write
- sni_test.go
- 5.1 HA only
- CounterDefs
- ListenerSpec
- scrub.go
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
- run
- labcapture/config.go
- model.NodeID
- Store
- newPathRig
- env
- connectError
- resolveError
- tlsError
- secret_test.go
- awaitArmed
- fixture
- 6. Data plane
- Listener
- orderClock
- 5. Scenarios
- net.Conn
- logBuffer
- fakebroker/main_test.go
- peekScriptConn
- Listen
- RouteTables
- execute
- TestSettingsEnumTexts
- labcapture/store.go
- 5.2 DR only
- 4. The rules in plain words
- scrub_test.go
- solace-proxy/main_test.go
- solace-proxy -- behaviour and scenarios
- NodeSpec
- parseRunFlags
- RoleFromText
- AllRefusalReasons
- Phase F -- Integration
- .handle
- fakebroker/main_test.go
- newForwarder
- beatSignal
- 5.3 HA with DR
- Store
- NewRelayer
- 5.8 The conflict hold
- 7. What these rules cost
- NewRecorder
- .report
- multiFlag
- 3. How to read the timelines
- model.Activity
- fakeTB
- transparent_linux.go
- timeoutErr
- usageError

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 81 edges
2. `newPathRig()` - 68 edges
3. `haSteady()` - 53 edges
4. `Store` - 45 edges
5. `NewFakeClock()` - 45 edges
6. `newHarness()` - 40 edges
7. `newFixture()` - 40 edges
8. `env` - 39 edges
9. `pathRig` - 37 edges
10. `fixture` - 37 edges

## Surprising Connections (you probably didn't know these)
- `How to change a rule` --references--> `TestStoreInvariants()`  [INFERRED]
  docs/architecture.md → internal/state/store_test.go
- `WO-08a SNI peek and route tables` --references--> `FuzzPeek()`  [INFERRED]
  docs/plan/work-orders.md → internal/proxy/peek_fuzz_test.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `WO-08b Listeners, accept path, dial` --references--> `Dial()`  [INFERRED]
  docs/plan/work-orders.md → internal/testkit/net.go
- `Boundaries` --references--> `CheckMoreCookie()`  [INFERRED]
  docs/architecture.md → internal/probe/labexport.go

## Import Cycles
- None detected.

## Communities (131 total, 14 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.07
Nodes (28): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane, Phase G -- Roles (+20 more)

### Community 2 - "scenarios_ha_test.go"
Cohesion: 0.07
Nodes (50): TestR14Hold(), TestR24Deadlines(), TestR6RejectedCredentials(), ha(), haSteady(), TestSC10FailedNodeReturnsAsStandby(), TestSC11BothNodesDown(), TestSC12BothNodesReportActive() (+42 more)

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
Nodes (19): 16. Engineering defaults chosen by the agent, 4.10 Data model, 4.11 Consistency checks (R4, R18), 4.12 Rule map, 4.1 Probes, 4.2 Probe rounds, 4.3 Node sample (R8, R11, R12), 4.4 Debounce (R10) (+11 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "asNet"
Cohesion: 0.25
Nodes (7): asNet(), TestErrorClassification(), TestIsRefusedIsECONNREFUSED(), TestResetBeforeHalfCloseIsENOTCONN(), asNet(), TestErrorClassification(), TestIsRefusedIsWSAECONNREFUSED()

### Community 11 - "Facts the design rests on"
Cohesion: 0.15
Nodes (12): 1. HA activity, 2. Replication (DR), 3. Services, TLS and transport, 4. Go standard library (Go 1.27.5 source), 5. Linux and container runtimes, 5a. Measured on lab brokers, 2026-12-17, 5b. SEMP v1 schema (request and reply XSD, broker 10.26.0), 5c. Documentation research, 2026-12-17 (+4 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "testing.T"
Cohesion: 0.04
Nodes (92): TestNodeID(), TestNodeIDKeysAMap(), TestRouteIDString(), TestHistogramBuckets(), TestMetricDefCheck(), TestMetricKindString(), TestDefaultPeerAddr(), TestNodeSpec() (+84 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.12
Nodes (22): Auth, badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret(), noContent() (+14 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.15
Nodes (8): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), HistogramID, Call, Op

### Community 22 - "time.Duration"
Cohesion: 0.17
Nodes (6): drain(), systemTicker, systemTimer, entry, fakeTicker, fakeTimer

### Community 23 - "net/netip.Addr"
Cohesion: 0.08
Nodes (20): DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), newFakeResolver(), sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), dialOrder(), addrs() (+12 more)

### Community 24 - "control.go"
Cohesion: 0.15
Nodes (7): step, stringEnum, deadlineError, denyAll, nodeChanged, stateKey, peekFault

### Community 25 - "archtest_test.go"
Cohesion: 0.11
Nodes (28): checkCase, row, scanResult, Architecture, How to add a package, The import test, checkCases(), findRoot() (+20 more)

### Community 26 - "Boundaries"
Cohesion: 0.19
Nodes (21): TestReloadAppliesANewAllowListToNewConnectionsOnly(), peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing(), NewRouteTables() (+13 more)

### Community 27 - "runner"
Cohesion: 0.15
Nodes (11): kindIndex(), kinds(), timeoutResult(), ProbeKind, endEvent, flight, nodeState, openRound (+3 more)

### Community 28 - "VPNName"
Cohesion: 0.12
Nodes (26): Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), StepCheck(), ptr() (+18 more)

### Community 29 - "Deps"
Cohesion: 0.15
Nodes (6): New(), NewRegistry(), TestNewRegistryChecksItsOptions(), Deps, panicRecorder, RegistryOptions

### Community 30 - "env"
Cohesion: 0.11
Nodes (4): TestR6BackoffEnds(), stalledNode(), ProbeSpec, env

### Community 31 - "Prober"
Cohesion: 0.11
Nodes (15): loadCAPool(), newTLSConfig(), TestCAFileIsADirectory(), TestDuplicateNodeAndVPNInSettings(), TestStaleEndEventsAreIgnored(), TestCAFileErrors(), newRunner(), TestSchedulerSkipsMissedTicks() (+7 more)

### Community 32 - "11. Module boundaries and style"
Cohesion: 0.14
Nodes (8): AllModes(), AllReloadResults(), Readiness, ReadinessSource, ReloadResult, ReloadStatus, StatusHeader, StatusSource

### Community 33 - "SetLegOptions"
Cohesion: 0.21
Nodes (15): option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake(), TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(), TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg(), TestUserTimeoutDefaultIs10000msOnBothLegs() (+7 more)

### Community 34 - "Handler"
Cohesion: 0.08
Nodes (18): Boundaries, dialShare(), NewDialer(), TestDialShare(), NewHandler(), TestNewHandlerRejectsMissingDependencies(), reserve(), resetConn() (+10 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.26
Nodes (26): admit(), ask(), newSignalCtx(), newTestRegistry(), noViolations(), openGauge(), refused(), startWait() (+18 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.14
Nodes (25): AllConnectionResults(), TestR1HAAndDRModes(), TestR27Reload(), TestPeekClearsDeadlineOnPanic(), newTestRejecter(), TestRejectBelowTheLogLevelKeepsTheLimiter(), TestRejectLogAttributes(), TestRejectLogIsRateLimitedPerListenerAndReason() (+17 more)

### Community 38 - "How to add a validated field"
Cohesion: 0.27
Nodes (14): How to add a validated field, Key(), New(), samples(), TestEveryRuleHasASample(), TestOptional(), TestRegistriesAreIndependent(), TestRegistryDesignMessages() (+6 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "SiteName"
Cohesion: 0.09
Nodes (24): One round, AllSlots(), DefaultTarget(), TestSlot(), TestTarget(), RefuseOutcome(), TestR25RefusalNeverClosesAnEstablishedConnection(), TestRefuseWithAReasonOutsideTheListCountsAsSignalLost() (+16 more)

### Community 41 - "context.Context"
Cohesion: 0.12
Nodes (21): lookup(), stateOf(), xmlWhere(), checkCookie(), cookieLeaf(), TestSmallTypesAndErrors(), itoa(), newFailure() (+13 more)

### Community 43 - "relay_test.go"
Cohesion: 0.22
Nodes (42): TestCloseCountsBytesAndLogs(), abort(), attached(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern() (+34 more)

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
Cohesion: 0.12
Nodes (44): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), TestR13Rule1FreshAnswers(), activeA(), sampleA() (+36 more)

### Community 48 - "net.TCPConn"
Cohesion: 0.08
Nodes (16): fillUntilBlocked(), startStoppable(), tcp(), panicAfterTheDial(), panicInTheDial(), TestRejectResetsCountsAndLogs(), stopReads(), streamCopy() (+8 more)

### Community 49 - "time.Duration"
Cohesion: 0.11
Nodes (12): TestKeepaliveUserTimeout(), nextAcceptBackoff(), TestNextAcceptBackoff(), legUserTimeout(), setTCPOption(), SetUserTimeout(), TestSetUserTimeoutReportsASocketItCannotReach(), legUserTimeout() (+4 more)

### Community 50 - ".gauges"
Cohesion: 0.08
Nodes (18): AllVerdicts(), AllVPNValues(), lowerHyphen(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels(), TestRouteOutcomeState() (+10 more)

### Community 51 - "NewError"
Cohesion: 0.15
Nodes (27): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError(), newNameError() (+19 more)

### Community 52 - "registry.go"
Cohesion: 0.24
Nodes (12): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), sniHostCheck() (+4 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.05
Nodes (34): Backend, controller, countListener, Counts, Failure, Request, result, rig (+26 more)

### Community 54 - "scenarios_dr_test.go"
Cohesion: 0.07
Nodes (66): defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node() (+58 more)

### Community 55 - "Stopper"
Cohesion: 0.20
Nodes (9): 9. Admin endpoint, metrics, logs, closeFailed(), TestCloseFailed(), AllCloseReasons(), TestCloseReasonsAreDistinctWords(), CloseReason, direction, ending (+1 more)

### Community 56 - "newHarness"
Cohesion: 0.08
Nodes (42): NewVPN(), CheckMoreCookie(), TestCheckMoreCookie(), harness, recordingServer, newRecordingServer(), okReply(), TestCaptureBadCookiesStopTheNode() (+34 more)

### Community 57 - "Boundaries"
Cohesion: 0.14
Nodes (27): cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck() (+19 more)

### Community 58 - "BindAddr"
Cohesion: 0.12
Nodes (22): BackendMode, backendSpec, config, controlRequest, controlVPN, nodeSpec, BackendModes(), TestBackendModesList() (+14 more)

### Community 59 - "NodeView"
Cohesion: 0.09
Nodes (21): TestNodeViewID(), OutageOf(), NewDebounce(), TestR17MateView(), TestR3PendingSample(), TestR8Sample(), FailedSample(), IsAnswer() (+13 more)

### Community 60 - "runRESTProbe"
Cohesion: 0.11
Nodes (28): capturer, credentials, exchange, masker, nodeClient, nodeConf, restRecord, tcpRecord (+20 more)

### Community 61 - "newRig"
Cohesion: 0.07
Nodes (46): CookieShape, Paging, Redundancy, TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestOutOfRangeStatusAnswers500() (+38 more)

### Community 62 - "write"
Cohesion: 0.14
Nodes (19): AllDialErrorReasons(), dialErrorReason(), TestDialErrorReason(), hello(), sniListener(), TestConcurrentConnectionsEachRelayAndRelease(), TestEveryCapResetsAndCounts(), TestIdleLongerThanPeekTimeoutStillRelays() (+11 more)

### Community 63 - "sni_test.go"
Cohesion: 0.14
Nodes (23): NewBackend(), startBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), Dial() (+15 more)

### Community 64 - "5.1 HA only"
Cohesion: 0.06
Nodes (31): 5.1 HA only, SC10 -- Failed node returns as standby, SC11 -- Both nodes down, SC12 -- Both nodes report active, SC13 -- Neither node reports active, SC14 -- Monitor node configured by mistake, SC15 -- SEMP down on the active node only, SC16 -- SEMP down on both nodes, no broker event (+23 more)

### Community 65 - "CounterDefs"
Cohesion: 0.15
Nodes (21): How to add a metric id, AllProbeKinds(), labelValues(), CounterDefs(), CounterIDs(), GaugeDefs(), GaugeIDs(), HistogramDefs() (+13 more)

### Community 66 - "ListenerSpec"
Cohesion: 0.13
Nodes (12): 11. Module boundaries and style, listenerSettings(), newRouteTable(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower(), ListenerSpec (+4 more)

### Community 67 - "scrub.go"
Cohesion: 0.12
Nodes (17): failFS, scrubber, scrubClass, scrubKey, scrubMap, addressReplacement(), checkDisjoint(), hostReplacement() (+9 more)

### Community 68 - "model.Clock"
Cohesion: 0.10
Nodes (14): NewSystemClock(), TestSystemClock(), NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), NewLogLimiter(), TestLogLimiter() (+6 more)

### Community 69 - "model.ListenerStatus"
Cohesion: 0.17
Nodes (5): AllSourceModes(), AllTopologies(), RouteCounters, RouteStatus, SourceMode

### Community 70 - "wantErr"
Cohesion: 0.12
Nodes (24): AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), grammars(), hostileValues(), wantErr(), wantHidden() (+16 more)

### Community 71 - "numbers_test.go"
Cohesion: 0.12
Nodes (21): errOf(), Duration(), fmtDuration(), Int(), intValue(), Port(), portValue(), TestDuration() (+13 more)

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.22
Nodes (5): 10. Security, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type

### Community 73 - "execResult"
Cohesion: 0.15
Nodes (13): reply, countRequest, countShow, countVPN, pageDoc, execResult, p1Doc, p2aDoc (+5 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.08
Nodes (15): AllByteDirections(), AllCrossChecks(), AllOutcomeKinds(), AllProbeResults(), AllReadingKinds(), AllSamples(), AllSiteResultKinds(), AllSNIPeekResults() (+7 more)

### Community 75 - "Design"
Cohesion: 0.17
Nodes (11): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration, 5. Role-targeted listeners (H4) (+3 more)

### Community 76 - "VPNInput"
Cohesion: 0.18
Nodes (16): What the store keeps, resolvedReadings(), heldPicture(), InHAConflict(), NextSettledVPN(), noneReason(), pinnedResult(), reasonRank() (+8 more)

### Community 77 - "model.Snapshot"
Cohesion: 0.06
Nodes (29): Checks, logs and metrics, Driving the store, How to change a rule, Reload, The state machine (`internal/state`), t0(), TestRouteOutcomeAt(), TestRouteOutcomeConstructors() (+21 more)

### Community 78 - "run"
Cohesion: 0.12
Nodes (24): modeFunc, TestForwardFlagErrors(), TestForwardTransparentSetupAndListenErrors(), listenerFor(), writeTestFile(), defaultEnv(), dialWithin(), main() (+16 more)

### Community 79 - "labcapture/config.go"
Cohesion: 0.23
Nodes (17): VPNName(), labConfig, portConf, sempConf, target, vpnConf, isRESTService(), loadConfig() (+9 more)

### Community 80 - "model.NodeID"
Cohesion: 0.11
Nodes (6): TestNodeViewCloneIsDeep(), TestRoundResultNode(), TestListenerSpecPortFor(), newSinkBuf(), NodeResult, sinkBuf

### Community 81 - "Store"
Cohesion: 0.10
Nodes (12): deadWriter, RouteIDs(), TestRouteIDs(), TestStartingBeforeTheFirstPublish(), HoldRuns(), KeepFor(), LowerEnd(), routeSpecs() (+4 more)

### Community 82 - "newPathRig"
Cohesion: 0.12
Nodes (34): DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails(), TestDialRefusedByTheNode() (+26 more)

### Community 83 - "env"
Cohesion: 0.16
Nodes (12): env, fakeRaw, optCall, optionSetter, recordSetter, transparentOptions, platformTransparent(), newTransparentControl() (+4 more)

### Community 87 - "secret_test.go"
Cohesion: 0.15
Nodes (13): newCredStore(), New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), TestSecretZeroValue() (+5 more)

### Community 88 - "awaitArmed"
Cohesion: 0.37
Nodes (12): awaitArmed(), dueAt(), checkCloses(), closedCount(), startCloseAll(), TestDueAtIsExactAndDoesNotOverflow(), TestRegistryCloseAllClosesWhatIsDueAfterALateTick(), TestRegistryCloseAllOf20000ConnectionsFinishesAtTheSpread() (+4 more)

### Community 89 - "fixture"
Cohesion: 0.12
Nodes (12): hasLog(), orDash(), pairText(), parseResult(), siteKey(), holdStartOf(), checkInvariants(), checkRoundInvariants() (+4 more)

### Community 90 - "6. Data plane"
Cohesion: 0.25
Nodes (8): 6.1 Connection path, 6.2 Listeners and accept, 6.3 SNI peek, 6.4 Dial and relay, 6.5 Registry and limits, 6.6 What the operator must know, 6.7 Transparent mode (H15), 6. Data plane

### Community 91 - "Listener"
Cohesion: 0.10
Nodes (28): Listen(), StartListener(), closeWithin(), joinWithin(), listenerOptions(), newFakeSocket(), newServed(), startPathListener() (+20 more)

### Community 92 - "orderClock"
Cohesion: 0.14
Nodes (8): lastBefore(), TestTickerOriginIsTakenFirst(), heldTimerClock, orderClock, orderTicker, closeEvent, closeLog, notifyClock

### Community 93 - "5. Scenarios"
Cohesion: 0.11
Nodes (18): 5.4 HA with DR on one site only, 5.5 Several replicas, 5.6 Routes that target a standby node or the standby site, 5.7 Added scenarios, 5.9 Positive confirmation, 5. Scenarios, SC52 -- Slot availability, SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted (+10 more)

### Community 94 - "net.Conn"
Cohesion: 0.12
Nodes (8): newScriptDialer(), fakeDialer, lateListener, scriptedConn, netDialer, peekTeeConn, scriptDialer, abort()

### Community 95 - "logBuffer"
Cohesion: 0.11
Nodes (10): syncBuffer, newStuckResolver(), awaitLog(), panicStorm(), startPanickingListener(), TestPanicLineIsRateLimitedPerListener(), TestPanicStormOnOneListenerDoesNotSilenceAnother(), lockedBuffer (+2 more)

### Community 96 - "fakebroker/main_test.go"
Cohesion: 0.19
Nodes (12): output, parseFlags(), main(), run(), runUntil(), say(), TestHelpIsNotAnError(), TestParseFlags() (+4 more)

### Community 97 - "peekScriptConn"
Cohesion: 0.12
Nodes (5): TestPeekRecorder(), addrConn, addrConn, peekRecorder, peekScriptConn

### Community 98 - "Listen"
Cohesion: 0.08
Nodes (39): SelfSignedCert(), rawClient(), TestDefaultScriptRequiresAuth(), TestDelayOnADeadConnectionEnds(), TestHeaderPadding(), TestRawBody(), TestReadTimeoutDoesNotCancelADelay(), TestStartAfterClose() (+31 more)

### Community 99 - "RouteTables"
Cohesion: 0.16
Nodes (8): AllLogConnections(), rejectLevel(), TestRejectLevel(), NewRouteTableStore(), routeTablesOrEmpty(), RouteTables, RouteTableStore, Settings

### Community 100 - "execute"
Cohesion: 0.23
Nodes (10): complain(), execute(), main(), printLine(), TestVersionOutputWriteFailureExitsOne(), Package map, TestBuildInfoLong(), TestBuildInfoShort() (+2 more)

### Community 101 - "TestSettingsEnumTexts"
Cohesion: 0.17
Nodes (7): checkEnum(), AllFdChecks(), AllProtocols(), AllSNIActions(), TestSettingsEnumTexts(), FdCheck, Protocol

### Community 102 - "labcapture/store.go"
Cohesion: 0.21
Nodes (7): fileEntry, manifest, manifestNode, session, stopEntry, xmlText(), stamp()

### Community 103 - "5.2 DR only"
Cohesion: 0.14
Nodes (14): 5.2 DR only, SC31 -- Steady state, mixed roles, SC32 -- Controlled switchover of one VPN, SC33 -- Switchover of all VPNs, SC34 -- Active site lost, nobody promotes yet; then B is promoted, SC35 -- Failed site returns still active, SC36 -- Promotion before demotion, SC37 -- VPN shut down at the active site (+6 more)

### Community 104 - "4. The rules in plain words"
Cohesion: 0.15
Nodes (13): 4.1 Rounds and requests, 4.2 The node, 4.3.1 Choosing the target, 4.3.2 The hold of a silent target, 4.3.3 Positive confirmation, 4.3.4 Two active nodes: the conflict hold, 4.3 The site, 4.4 The VPN value and the DR decision (+5 more)

### Community 105 - "scrub_test.go"
Cohesion: 0.41
Nodes (12): fullMap(), runScrubMode(), TestScrubCancelled(), TestScrubDirectoryCreateFailure(), TestScrubEveryClass(), TestScrubFlagAndSetupErrors(), TestScrubLeakIsNotWritten(), TestScrubMappingRefusals() (+4 more)

### Community 106 - "solace-proxy/main_test.go"
Cohesion: 0.29
Nodes (8): runArgs(), TestDefaultLinkTimeValues(), TestDiagnosticWriteFailureKeepsExitCode(), TestNoCommandAndUnknownCommandExitTwo(), TestUnimplementedCommandsExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), brokenWriter

### Community 107 - "solace-proxy -- behaviour and scenarios"
Cohesion: 0.17
Nodes (11): 1. Summary, 2.1 The settings these rules use, 2.2 Figures that follow from the settings, 2. Settings and timings, 6. How long things take, 8. Decisions behind this behaviour, 9.1 Agent defaults the human may overrule, 9.2 Not verified on a broker (+3 more)

### Community 108 - "NodeSpec"
Cohesion: 0.11
Nodes (11): AllSempSchemes(), BrokerText(), TestBrokerText(), trimXML(), deref(), newVPNAcc(), NodeSpec, SempSpec (+3 more)

### Community 109 - "parseRunFlags"
Cohesion: 0.29
Nodes (11): runFlags, countBody(), firstError(), parseRunFlags(), runForward(), splitTarget(), newFlagSet(), parseFlags() (+3 more)

### Community 110 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

### Community 111 - "AllRefusalReasons"
Cohesion: 0.22
Nodes (6): AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid(), TestRefuseOutcomeResetsForEveryRefusalReason()

### Community 112 - "Phase F -- Integration"
Cohesion: 0.33
Nodes (6): Phase F -- Integration, WO-12 Metrics, admin endpoint, logging, WO-13a App wiring, startup, self-checks, WO-13b Shutdown and drain, WO-14 Hot reload, WO-15 Integration suite

### Community 113 - ".handle"
Cohesion: 0.22
Nodes (7): forwarder, DialControl, errnoText(), familyName(), relay(), sameFamily(), transparentSource()

### Community 114 - "fakebroker/main_test.go"
Cohesion: 0.26
Nodes (12): ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost(), TestControlRejects() (+4 more)

### Community 115 - "newForwarder"
Cohesion: 0.38
Nodes (10): newForwarder(), tcpAddr(), TestForwardDialFailureShowsErrno(), TestForwardPlainDialsWithoutSourceOrHook(), TestForwardTransparentPeerNotIPAndPort(), TestForwardTransparentRefusesBeforeAnyDial(), TestForwardTransparentSourceAndFamilyFilter(), TestForwardTriesNextAddress() (+2 more)

### Community 117 - "5.3 HA with DR"
Cohesion: 0.22
Nodes (9): 5.3 HA with DR, SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady, SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby, SC46 -- HA failover on the standby site (b1 to b2), SC47 -- HA failover and DR switch at the same time, SC48 -- SEMP lost on the HA-active node of the active site only, SC49 -- SEMP lost on both nodes of one site, or on all four nodes, SC50 -- No HA-active node at a site (+1 more)

### Community 118 - "Store"
Cohesion: 0.17
Nodes (7): snapSource, closeLine, ConnInfo, nilSnapshots, rejection, routeState, Store

### Community 119 - "NewRelayer"
Cohesion: 0.40
Nodes (5): NewRelayer(), TestNewRelayerChecksItsOptions(), TestRelayTakesAndPassesOnlyTCPConn(), CopyFunc, RelayOptions

### Community 120 - "5.8 The conflict hold"
Cohesion: 0.22
Nodes (9): 5.8 The conflict hold, SC63 -- An overlap that clears inside the hold, SC64 -- A conflict that comes and goes: one hold per episode, SC65 -- Proxy start or replica restart during a conflict, SC66 -- Both nodes of a conflict go unread, SC67 -- The claimer goes unread, SC68 -- The held node goes unread, SC69 -- An HA conflict and a DR conflict at once (+1 more)

### Community 121 - "7. What these rules cost"
Cohesion: 0.22
Nodes (9): 7.1 The 15 s hold, 7.2 SEMP is the only role signal, 7.3 H39: SEMP must answer within 3 s, and a miss is two rounds, 7.4 H38 and H40: two active nodes, and SEMP that is unreliable, 7.5 H34: what the conflict hold costs, 7.6 H41: who is refused at once, 7.7 Several replicas, 7.8 Other costs the specification lists (+1 more)

### Community 122 - "NewRecorder"
Cohesion: 0.22
Nodes (9): NewRecorder(), TestRecorderAddWithBadLabelsIsNotCounted(), TestRecorderCalls(), TestRecorderConcurrentUse(), TestRecorderCounters(), TestRecorderGauges(), TestRecorderHistograms(), TestRecorderInvalidCallsAreNotCounted() (+1 more)

### Community 123 - ".report"
Cohesion: 0.25
Nodes (5): recConn, sniServer, firstRecord(), TestFirstRecord(), TestRecConnKeepsAtMostMaxHello()

### Community 125 - "3. How to read the timelines"
Cohesion: 0.29
Nodes (7): 3.1 What the proxy asks, 3.2 Samples, node states, site results, VPN values, 3.3 What a route does with them, 3.4 The cell notation in the scenario tables, 3.5 The refusal reasons, 3.6 What "refused", "held" and "dialled" mean for a client, 3. How to read the timelines

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 522 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **14 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Work orders` connect `Work orders` to `WO-03 Shared model, validation gate, secret type`, `4. Control plane`, `Phase F -- Integration`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `backoff` connect `4. Control plane` to `WO-03 Shared model, validation gate, secret type`, `Store`, `Stopper`, `secret_test.go`, `control.go`, `runner`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.06896551724137931 - nodes in this community are weakly interconnected._
- **Why does `WO-03 Shared model, validation gate, secret type` connect `WO-03 Shared model, validation gate, secret type` to `Handler`, `ListenerSpec`, `4. Control plane`, `file_test.go`, `sni_test.go`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `scenarios_ha_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.06823529411764706 - nodes in this community are weakly interconnected._