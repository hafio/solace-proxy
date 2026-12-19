# Graph Report - solace-proxy  (2026-12-20)

## Corpus Check
- 172 files · ~283,111 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: (none) 15)

## Summary
- 2557 nodes · 10699 edges · 119 communities (101 shown, 18 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1751 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `3bcd7c54`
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
- newEnv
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
- wantErr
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
- SiteName
- model.Activity
- NewError
- registry.go
- fakebroker.Node
- haSettings
- session
- grammars
- Boundaries
- config.go
- time.Time
- stackFor
- parse
- newRig
- model.NodeView
- AllRejectReasons
- CounterDefs
- RouteTable
- Listen
- model.Clock
- net.Conn
- grammars
- testing.T
- solace-proxy/main_test.go
- execResult
- TestEnumTexts
- Design
- How to add a metric id
- model.Snapshot
- model.NodeID
- Store
- newPathRig
- NodeName
- connectError
- resolveError
- tlsError
- Script
- NodeSpec
- fixture
- 6. Data plane
- logBuffer
- orderClock
- beatSignal
- Backend
- rig
- fakebroker/main.go
- peekScriptConn
- net.Conn
- .plan
- fakebroker/reply.go
- model.ListenerStatus
- until
- TestSettingsEnumTexts
- NewVPN
- NewRecorder
- CloseReason
- TestPeekStandardLibraryParsing
- addrCache
- NewRedundancy
- RoleFromText
- contains
- TestR4CookieShapes
- New
- serverSeesClose
- stringEnum
- deadlineError
- denyAll
- nodeChanged

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 70 edges
2. `newPathRig()` - 63 edges
3. `haSteady()` - 51 edges
4. `Store` - 43 edges
5. `newRig()` - 41 edges
6. `NewFakeClock()` - 40 edges
7. `newFixture()` - 36 edges
8. `newRig()` - 36 edges
9. `Prober` - 34 edges
10. `SiteName` - 34 edges

## Surprising Connections (you probably didn't know these)
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `Package map` --references--> `BuildInfo`  [INFERRED]
  docs/architecture.md → internal/model/buildinfo.go
- `4.10 Data model` --references--> `backoff`  [INFERRED]
  docs/plan/design.md → internal/probe/runner.go
- `4.11 Consistency checks (R4, R18)` --references--> `backoff`  [INFERRED]
  docs/plan/design.md → internal/probe/runner.go
- `4.1 Probes` --references--> `backoff`  [INFERRED]
  docs/plan/design.md → internal/probe/runner.go

## Import Cycles
- None detected.

## Communities (119 total, 18 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.05
Nodes (42): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase A -- Foundation, Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane (+34 more)

### Community 2 - "How to add a validated field"
Cohesion: 0.27
Nodes (7): AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), TestBindAddr(), allowSourceCheck(), allowSourcesCheck()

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

### Community 14 - "newEnv"
Cohesion: 0.08
Nodes (26): TestR6EitherKindBacksOffBoth(), TestCAFileThroughBuildConfig(), TestReloadRemovesANode(), TestWatchdogWithNoRoundYet(), TestDNSBlockedLookupCannotStallARound(), TestHTTPClientBounds(), TestNoEnvironmentProxy(), TestR5ClassesLogged() (+18 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.06
Nodes (38): failingLoad(), TestCredentialFileErrorsDuringBackoff(), newCredStore(), flakyLoad(), TestBackoffSurvivesAFailedReread(), badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile() (+30 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.16
Nodes (9): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), CounterID, HistogramID, Call (+1 more)

### Community 22 - "time.Duration"
Cohesion: 0.10
Nodes (9): legUserTimeout(), SetUserTimeout(), drain(), systemTicker, systemTimer, notifyClock, entry, fakeTicker (+1 more)

### Community 23 - "Registry"
Cohesion: 0.09
Nodes (15): DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), newFakeResolver(), dialOrder(), addrs(), TestDialOrderPutsTheLastGoodAddressFirst(), listenerLimit(), reserve() (+7 more)

### Community 25 - "archtest_test.go"
Cohesion: 0.10
Nodes (29): checkCase, row, scanResult, Architecture, How to add a package, Package map, The import test, checkCases() (+21 more)

### Community 26 - "Boundaries"
Cohesion: 0.19
Nodes (19): TestListenerSpecPortFor(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), NewRouteTables(), routePlainListener(), routeTableFor(), sniRoute(), sniRouteListener(), TestRouteTablePolicies() (+11 more)

### Community 27 - "runner"
Cohesion: 0.12
Nodes (15): TestStaleEndEventsAreIgnored(), kindIndex(), kinds(), newRunner(), TestR3RequestEndingAtATickHasEnded(), TestSchedulerSkipsMissedTicks(), ProbeKind, endEvent (+7 more)

### Community 28 - "VPNName"
Cohesion: 0.13
Nodes (30): AllCrossChecks(), Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), StepCheck() (+22 more)

### Community 29 - "Handler"
Cohesion: 0.11
Nodes (13): NewHandler(), resetConn(), sniAttr(), TestSNIAttr(), Deps, dialRequest, Handler, HandlerOptions (+5 more)

### Community 30 - "env"
Cohesion: 0.10
Nodes (5): AllSempSchemes(), TestR6BackoffEnds(), SempSpec, env, lockedBuffer

### Community 31 - "Prober"
Cohesion: 0.10
Nodes (15): loadCAPool(), newTLSConfig(), TestCAFileIsADirectory(), TestDuplicateNodeAndVPNInSettings(), TestCAFileErrors(), newVPNAcc(), newVPNSet(), testCertificate() (+7 more)

### Community 32 - "11. Module boundaries and style"
Cohesion: 0.14
Nodes (10): 11. Module boundaries and style, AllModes(), AllReloadResults(), Mode, Readiness, ReadinessSource, ReloadResult, ReloadStatus (+2 more)

### Community 33 - "net.TCPConn"
Cohesion: 0.06
Nodes (36): Boundaries, allowRig(), TestAllowListAdmitsListedPeers(), TestAllowListResetsADeniedSourceBeforeEverythingElse(), startStoppable(), tcp(), newTestRejecter(), TestRejectBelowTheLogLevelKeepsTheLimiter() (+28 more)

### Community 34 - "Listener"
Cohesion: 0.12
Nodes (23): Listen(), nextAcceptBackoff(), StartListener(), closeWithin(), listenerOptions(), newFakeSocket(), newServed(), startTestListener() (+15 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.14
Nodes (43): awaitArmed(), dueAt(), NewRegistry(), admit(), ask(), checkCloses(), closedCount(), newSignalCtx() (+35 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.29
Nodes (15): TestR27Reload(), DefaultStart(), NewFakeClock(), fired(), mustPanic(), TestFakeClockConcurrentUse(), TestFakeClockFiresInDeadlineOrder(), TestFakeClockStartAndAdvance() (+7 more)

### Community 38 - "wantErr"
Cohesion: 0.13
Nodes (25): Key(), wantErr(), SiteName(), TestHost(), TestName(), TestSiteName(), TestSNIHost(), TestUnique() (+17 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "SiteName"
Cohesion: 0.11
Nodes (28): Checks, logs and metrics, How to change a rule, One round, Reload, The state machine (`internal/state`), What the store keeps, AllSlots(), DefaultTarget() (+20 more)

### Community 41 - "context.Context"
Cohesion: 0.12
Nodes (20): lookup(), stateOf(), xmlWhere(), checkCookie(), cookieLeaf(), TestSmallTypesAndErrors(), itoa(), newFailure() (+12 more)

### Community 43 - "relay_test.go"
Cohesion: 0.17
Nodes (52): TestCloseCountsBytesAndLogs(), TestConcurrentConnectionsEachRelayAndRelease(), abort(), attached(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer() (+44 more)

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
Cohesion: 0.13
Nodes (10): AllLogConnections(), TestKeepaliveUserTimeout(), rejectLevel(), TestRejectLevel(), NewRouteTableStore(), routeTablesOrEmpty(), LogConnections, RouteTables (+2 more)

### Community 49 - "SiteName"
Cohesion: 0.14
Nodes (21): AllRefusalReasons(), TestRefusalReasonValid(), TestSiteAndVPNViewCloneAreDeep(), TestRefuseOutcomeResetsForEveryRefusalReason(), causeRank(), heldPicture(), noneReason(), pinnedResult() (+13 more)

### Community 51 - "NewError"
Cohesion: 0.13
Nodes (26): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError(), newNameError() (+18 more)

### Community 52 - "registry.go"
Cohesion: 0.22
Nodes (12): bindCheck(), buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile() (+4 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.15
Nodes (10): controller, Counts, Request, stack, abort(), newRequest(), respond(), executeResult() (+2 more)

### Community 54 - "haSettings"
Cohesion: 0.30
Nodes (13): defaultProbes(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), node(), route(), vpnRoutes() (+5 more)

### Community 55 - "session"
Cohesion: 0.35
Nodes (3): direction, ending, session

### Community 56 - "grammars"
Cohesion: 0.11
Nodes (24): How to add a validated field, legUserTimeout(), setTCPOption(), SetUserTimeout(), TestSetUserTimeoutReportsASocketItCannotReach(), errOf(), Duration(), fmtDuration() (+16 more)

### Community 57 - "Boundaries"
Cohesion: 0.12
Nodes (27): cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck() (+19 more)

### Community 58 - "config.go"
Cohesion: 0.19
Nodes (14): backendSpec, config, multiFlag, nodeSpec, BindAddr(), Name(), parseBackend(), parseFlags() (+6 more)

### Community 59 - "time.Time"
Cohesion: 0.09
Nodes (16): deadWriter, AllSamples(), Claims(), episodeConflict(), episodeQuiet(), LowerEnd(), ShortenDeadline(), nodeFacts() (+8 more)

### Community 60 - "stackFor"
Cohesion: 0.36
Nodes (9): ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost(), TestControlRejects() (+1 more)

### Community 61 - "parse"
Cohesion: 0.19
Nodes (18): TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestPagingLimitCookies(), parse(), vpn(), TestFailures(), TestScriptCopyAndUpdate(), TestVPNReplies() (+10 more)

### Community 62 - "newRig"
Cohesion: 0.13
Nodes (18): TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestOutOfRangeStatusAnswers500(), TestRequestRecordKeepsNoCredential(), newRig(), TestAnswerDelay(), TestAuth(), TestBodyTooLarge() (+10 more)

### Community 63 - "model.NodeView"
Cohesion: 0.11
Nodes (26): AllVerdicts(), lowerHyphen(), TestVerdictLabel(), verdictLabels(), NewDebounce(), activeA(), sampleA(), sampleN() (+18 more)

### Community 64 - "AllRejectReasons"
Cohesion: 0.14
Nodes (8): checkEnum(), AllDialErrorReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), dialErrorReason(), TestDialErrorReason(), DialErrorReason

### Community 65 - "CounterDefs"
Cohesion: 0.24
Nodes (10): AllProbeKinds(), labelValues(), CounterDefs(), GaugeDefs(), HistogramDefs(), fixedLabel(), openLabel(), LabelSpec (+2 more)

### Community 66 - "RouteTable"
Cohesion: 0.14
Nodes (9): listenerSettings(), newRouteTable(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision, RouteRef (+1 more)

### Community 67 - "Listen"
Cohesion: 0.15
Nodes (23): SelfSignedCert(), TestDefaultScriptRequiresAuth(), TestDelayOnADeadConnectionEnds(), TestReadTimeoutDoesNotCancelADelay(), TestStartAfterClose(), New(), TestCloseBeforeStart(), TestRequestLogIsBounded() (+15 more)

### Community 68 - "model.Clock"
Cohesion: 0.07
Nodes (17): NewSystemClock(), TestSystemClock(), NewHeartbeat(), TestHeartbeat(), TestHeartbeatKeepsTheMonotonicReading(), NewLogLimiter(), TestLogLimiter(), TestLogLimiterPrunesExpiredKeys() (+9 more)

### Community 69 - "net.Conn"
Cohesion: 0.23
Nodes (8): NewDialer(), TestDialerDialsWithTheSpec(), newScriptDialer(), DialControl, Dialer, DialSpec, netDialer, scriptDialer

### Community 70 - "grammars"
Cohesion: 0.33
Nodes (7): grammars(), hostileValues(), wantHidden(), TestHostileInputInLists(), TestHostileInputIsRefusedByEveryGrammar(), grammar, hostileCase

### Community 71 - "testing.T"
Cohesion: 0.04
Nodes (114): TestNodeID(), TestNodeIDKeysAMap(), TestRouteIDString(), TestHistogramBuckets(), TestMetricDefCheck(), TestMetricKindString(), TestDefaultPeerAddr(), TestNodeSpec() (+106 more)

### Community 72 - "solace-proxy/main_test.go"
Cohesion: 0.14
Nodes (17): complain(), execute(), main(), printLine(), runArgs(), TestDefaultLinkTimeValues(), TestDiagnosticWriteFailureKeepsExitCode(), TestNoCommandAndUnknownCommandExitTwo() (+9 more)

### Community 73 - "execResult"
Cohesion: 0.22
Nodes (9): reply, execResult, p1Doc, p2aDoc, redundancyXML, replyDoc, routerStatus, vpnListXML (+1 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.09
Nodes (15): AllByteDirections(), AllConnectionResults(), AllOutcomeKinds(), AllProbeResults(), AllReadingKinds(), AllSiteResultKinds(), AllSNIPeekResults(), FailureClasses() (+7 more)

### Community 75 - "Design"
Cohesion: 0.15
Nodes (12): 10. Security, 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration (+4 more)

### Community 76 - "How to add a metric id"
Cohesion: 0.24
Nodes (11): How to add a metric id, CounterIDs(), GaugeIDs(), HistogramIDs(), allDefs(), isASCII(), labelList(), TestFixedLabelValueLists() (+3 more)

### Community 77 - "model.Snapshot"
Cohesion: 0.07
Nodes (31): Driving the store, TestHeartbeatConcurrentUse(), TestLogLimiterConcurrentUse(), RefuseOutcome(), t0(), TestRouteOutcomeAt(), TestRouteOutcomeConstructors(), TestRouteOutcomeDeadlineCause() (+23 more)

### Community 80 - "model.NodeID"
Cohesion: 0.10
Nodes (9): TestNodeViewCloneIsDeep(), TestNodeViewID(), TestRoundResultNode(), newSinkBuf(), OutageOf(), NodeResult, RoundResult, SempOutage (+1 more)

### Community 81 - "Store"
Cohesion: 0.10
Nodes (23): AllVPNValues(), TestVPNValueLabel(), valueLabels(), TestStateTexts(), TestVPNStatesExcludeRouteOnlyReasons(), RouteIDs(), TestRouteIDs(), AllRouteStates() (+15 more)

### Community 82 - "newPathRig"
Cohesion: 0.10
Nodes (40): DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails(), TestDialRefusedByTheNode(), TestDialStopsAtTheHandshakeDeadline(), TestDialThatReturnsNoTCPConnectionFails() (+32 more)

### Community 83 - "NodeName"
Cohesion: 0.19
Nodes (29): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), TestR13Rule1FreshAnswers(), TestR12OneNodeSite(), TestR15Standby() (+21 more)

### Community 87 - "Script"
Cohesion: 0.14
Nodes (10): Auth, Failure, Redundancy, Script, credentialOK(), TestCredentialAlwaysComparesBoth(), TestRedundancyReplies(), failureModes() (+2 more)

### Community 88 - "NodeSpec"
Cohesion: 0.30
Nodes (7): BrokerText(), TestBrokerText(), trimXML(), deref(), replyLen(), TestBodyCapAtTheEdge(), NodeSpec

### Community 89 - "fixture"
Cohesion: 0.17
Nodes (8): hasLog(), orDash(), pairText(), parseResult(), siteKey(), fixture, nodeIn, step

### Community 90 - "6. Data plane"
Cohesion: 0.25
Nodes (8): 6.1 Connection path, 6.2 Listeners and accept, 6.3 SNI peek, 6.4 Dial and relay, 6.5 Registry and limits, 6.6 What the operator must know, 6.7 Transparent mode (H15), 6. Data plane

### Community 92 - "orderClock"
Cohesion: 0.25
Nodes (4): lastBefore(), TestTickerOriginIsTakenFirst(), orderClock, orderTicker

### Community 94 - "Backend"
Cohesion: 0.17
Nodes (9): Backend, BackendMode, countListener, BackendModes(), NewBackend(), startBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart() (+1 more)

### Community 95 - "rig"
Cohesion: 0.22
Nodes (5): result, rig, rawClient(), TestHeaderPadding(), TestRawBody()

### Community 96 - "fakebroker/main.go"
Cohesion: 0.22
Nodes (11): main(), run(), runUntil(), say(), freePort(), loop(), TestHelpIsNotAnError(), TestRunUntilServesAndStops() (+3 more)

### Community 97 - "peekScriptConn"
Cohesion: 0.13
Nodes (4): TestPeekRecorder(), addrConn, peekRecorder, peekScriptConn

### Community 98 - "net.Conn"
Cohesion: 0.10
Nodes (26): Announcement(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), Accept(), acceptWithin(), Dial(), dialWithin() (+18 more)

### Community 99 - ".plan"
Cohesion: 0.23
Nodes (10): controlRequest, controlVPN, AllLocalStatuses(), Bool(), Enum(), TestEnumBoolVersion(), Version(), LocalStatus (+2 more)

### Community 100 - "fakebroker/reply.go"
Cohesion: 0.30
Nodes (13): VPN, boolText(), cookieXML(), elem(), esc(), executeOK(), goodCookie(), pageLayout() (+5 more)

### Community 101 - "model.ListenerStatus"
Cohesion: 0.20
Nodes (3): AllSourceModes(), AllTopologies(), SourceMode

### Community 102 - "until"
Cohesion: 0.22
Nodes (7): TestDNSLookupTimeoutText(), TestDNSNeverResolved(), TestDNSTaskKeepsLastGood(), until(), newStuckResolver(), TestResolverThatIgnoresItsContext(), stuckResolver

### Community 103 - "TestSettingsEnumTexts"
Cohesion: 0.20
Nodes (6): AllFdChecks(), AllProtocols(), AllSNIActions(), TestSettingsEnumTexts(), FdCheck, Protocol

### Community 104 - "NewVPN"
Cohesion: 0.31
Nodes (9): NewVPN(), TestMalformedItemsCounted(), TestRateLimitedLinesStaySilentWhenDenied(), got1(), TestR4MalformedAndDuplicate(), TestR4P2aReplyShapes(), TestR4Paging(), TestR4PagingFailures() (+1 more)

### Community 105 - "NewRecorder"
Cohesion: 0.22
Nodes (9): NewRecorder(), TestRecorderAddWithBadLabelsIsNotCounted(), TestRecorderCalls(), TestRecorderConcurrentUse(), TestRecorderCounters(), TestRecorderGauges(), TestRecorderHistograms(), TestRecorderInvalidCallsAreNotCounted() (+1 more)

### Community 106 - "CloseReason"
Cohesion: 0.33
Nodes (6): closeFailed(), TestCloseFailed(), AllCloseReasons(), TestCloseReasonsAreDistinctWords(), closeLine, CloseReason

### Community 107 - "TestPeekStandardLibraryParsing"
Cohesion: 0.60
Nodes (6): peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing()

### Community 109 - "NewRedundancy"
Cohesion: 0.40
Nodes (5): TestNewRedundancyF_M4(), DefaultScript(), NewRedundancy(), TestReplyShapesP1(), TestR1HAAndDRModes()

### Community 110 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

### Community 111 - "contains"
Cohesion: 0.40
Nodes (5): contains(), indexOf(), TestCredStoreErrors(), TestR6AuthBackoffSchedule(), TestDepsAndLifecycle()

### Community 112 - "TestR4CookieShapes"
Cohesion: 0.50
Nodes (4): CookieShape, Paging, CookieShapes(), TestR4CookieShapes()

### Community 113 - "New"
Cohesion: 0.50
Nodes (3): TestDepsValidateNamesTheField(), TestLifecycleAfterClose(), New()

### Community 114 - "serverSeesClose"
Cohesion: 0.67
Nodes (3): serverSeesClose(), TestHandshakeEndsWithTheRequest(), TestUnansweredRequestEndsWithTheRequest()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 386 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **18 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Design` connect `Design` to `11. Module boundaries and style`, `4. Control plane`, `6. Data plane`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `pathRig` connect `net.TCPConn` to `AllRejectReasons`, `net.Conn`, `proxy/registry_test.go`, `net.Conn`, `testing.T`, `time.Time`, `model.Snapshot`, `RouteTables`, `newPathRig`, `Registry`, `control.go`, `logBuffer`, `orderClock`, `Handler`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.046511627906976744 - nodes in this community are weakly interconnected._
- **Why does `Prober` connect `Prober` to `net.TCPConn`, `NodeSpec`, `context.Context`, `New`, `Registry`, `control.go`, `runner`, `Handler`, `env`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05555555555555555 - nodes in this community are weakly interconnected._