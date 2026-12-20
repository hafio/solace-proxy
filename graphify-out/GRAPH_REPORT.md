# Graph Report - solace-proxy  (2026-12-20)

## Corpus Check
- 172 files · ~314,104 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: (none) 15)

## Summary
- 2649 nodes · 10980 edges · 128 communities (109 shown, 19 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 1836 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `5f3fb0b6`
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
- net/netip.Addr
- control.go
- archtest_test.go
- Boundaries
- runner
- VPNName
- Listener
- env
- Prober
- 11. Module boundaries and style
- net.TCPConn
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
- parse
- RouteTables
- time.Duration
- until
- NewError
- registry.go
- fakebroker.Node
- testing.T
- Stopper
- grammars
- Boundaries
- BindAddr
- NodeView
- Dial
- newRig
- fakebroker/reply.go
- .ServeHTTP
- AllRejectReasons
- CounterDefs
- RouteTable
- credStore
- model.Clock
- model.ListenerStatus
- wantErr
- .plan
- WO-03 Shared model, validation gate, secret type
- execResult
- TestEnumTexts
- Design
- github.com/hafio/solace-proxy/internal/model.NodeID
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
- time.Time
- net.Conn
- lockedBuffer
- fakebroker/main_test.go
- peekScriptConn
- net.Conn
- model.RefusalReason
- NewVPN
- TestSettingsEnumTexts
- nodeState
- sockopt_linux.go
- .C
- fakeTB
- context.Context
- TestPeekStandardLibraryParsing
- nodeClient
- dialRequest
- RoleFromText
- Phase F -- Integration
- NewRedundancy
- stackFor
- model.Clock
- New
- rig
- github.com/hafio/solace-proxy/internal/model.Snapshot
- TestResolverThatIgnoresItsContext
- TestR4CookieShapes
- Failure
- TestRejectSourceCheckCountsOnlyRejects
- countBeat
- multiFlag
- newReqState
- serverSeesClose
- TestCloseFailed

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 81 edges
2. `newPathRig()` - 68 edges
3. `haSteady()` - 52 edges
4. `Store` - 45 edges
5. `NewFakeClock()` - 40 edges
6. `env` - 39 edges
7. `newFixture()` - 39 edges
8. `pathRig` - 37 edges
9. `fixture` - 37 edges
10. `newRig()` - 36 edges

## Surprising Connections (you probably didn't know these)
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `WO-08a SNI peek and route tables` --references--> `FuzzPeek()`  [INFERRED]
  docs/plan/work-orders.md → internal/proxy/peek_fuzz_test.go
- `WO-08b Listeners, accept path, dial` --references--> `Dial()`  [INFERRED]
  docs/plan/work-orders.md → internal/testkit/net.go
- `4. Go standard library (Go 1.27.5 source)` --references--> `ServerName()`  [INFERRED]
  docs/plan/facts.md → internal/validate/names.go
- `16. Engineering defaults chosen by the agent` --references--> `backoff`  [INFERRED]
  docs/plan/design.md → internal/probe/runner.go

## Import Cycles
- None detected.

## Communities (128 total, 19 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.08
Nodes (24): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase G -- Roles, Phase H -- Artifacts (+16 more)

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
Cohesion: 0.17
Nodes (11): 1. HA activity, 2. Replication (DR), 3. Services, TLS and transport, 4. Go standard library (Go 1.27.5 source), 5. Linux and container runtimes, 5a. Measured on lab brokers, 2026-12-17, 5b. SEMP v1 schema (request and reply XSD, broker 10.26.0), 5c. Documentation research, 2026-12-17 (+3 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "newEnv"
Cohesion: 0.07
Nodes (27): TestR6EitherKindBacksOffBoth(), TestCAFileThroughBuildConfig(), TestReloadRemovesANode(), TestStaleEndEventsAreIgnored(), TestWatchdogWithNoRoundYet(), TestDNSBlockedLookupCannotStallARound(), TestHTTPClientBounds(), TestNoEnvironmentProxy() (+19 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.11
Nodes (24): failingLoad(), TestCredentialFileErrorsDuringBackoff(), flakyLoad(), TestBackoffSurvivesAFailedReread(), badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened() (+16 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.15
Nodes (8): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), HistogramID, Call, Op

### Community 22 - "time.Duration"
Cohesion: 0.28
Nodes (4): drain(), entry, fakeTicker, fakeTimer

### Community 23 - "net/netip.Addr"
Cohesion: 0.12
Nodes (14): newFakeResolver(), sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), listenerLimit(), reserve(), SourceKey(), TestSourceKeyUnmapsAndDropsTheZone() (+6 more)

### Community 24 - "control.go"
Cohesion: 0.19
Nodes (5): stringEnum, deadlineError, denyAll, nodeChanged, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.06
Nodes (46): checkCase, row, scanResult, complain(), execute(), main(), printLine(), runArgs() (+38 more)

### Community 26 - "Boundaries"
Cohesion: 0.16
Nodes (19): AllSNIActions(), TestListenerSpecPortFor(), listenerSettings(), newRouteTable(), routePlainListener(), routeTableFor(), sniRoute(), sniRouteListener() (+11 more)

### Community 27 - "runner"
Cohesion: 0.21
Nodes (6): kindIndex(), kinds(), newRunner(), openRound, runner, schedule

### Community 28 - "VPNName"
Cohesion: 0.21
Nodes (15): Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), StepCheck(), ptr() (+7 more)

### Community 29 - "Listener"
Cohesion: 0.11
Nodes (7): New(), Deps, Listener, ListenerOptions, panicRecorder, Socket, Deps

### Community 30 - "env"
Cohesion: 0.10
Nodes (6): 11. Module boundaries and style, TestR6BackoffEnds(), deref(), NodeSpec, ProbeSpec, env

### Community 31 - "Prober"
Cohesion: 0.18
Nodes (9): loadCAPool(), TestCAFileIsADirectory(), TestDuplicateNodeAndVPNInSettings(), TestCAFileErrors(), newVPNSet(), config, Prober, reloadReq (+1 more)

### Community 32 - "11. Module boundaries and style"
Cohesion: 0.14
Nodes (8): AllModes(), AllReloadResults(), Readiness, ReadinessSource, ReloadResult, ReloadStatus, StatusHeader, StatusSource

### Community 33 - "net.TCPConn"
Cohesion: 0.07
Nodes (27): newRig(), tcp(), panicAfterTheDial(), panicInTheDial(), TestRejectResetsCountsAndLogs(), streamCopy(), KeepAliveConfig(), option() (+19 more)

### Community 34 - "Handler"
Cohesion: 0.16
Nodes (9): Boundaries, NewDialer(), newScriptDialer(), NewHandler(), Dialer, Handler, HandlerOptions, Relayer (+1 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.15
Nodes (43): awaitArmed(), dueAt(), NewRegistry(), admit(), ask(), checkCloses(), closedCount(), newSignalCtx() (+35 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.14
Nodes (27): SelfSignedCert(), TestDefaultScriptRequiresAuth(), TestDelayOnADeadConnectionEnds(), TestStartAfterClose(), New(), TestCloseBeforeStart(), TestHangWithoutHijack(), TestRequestLogIsBounded() (+19 more)

### Community 38 - "How to add a validated field"
Cohesion: 0.24
Nodes (14): How to add a validated field, Key(), New(), samples(), TestEveryRuleHasASample(), TestOptional(), TestRegistriesAreIndependent(), TestRegistryDesignMessages() (+6 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "SiteName"
Cohesion: 0.09
Nodes (35): Checks, logs and metrics, One round, Reload, The state machine (`internal/state`), What the store keeps, AllSlots(), DefaultTarget(), TestSlot() (+27 more)

### Community 41 - "context.Context"
Cohesion: 0.15
Nodes (18): BrokerText(), TestBrokerText(), xmlWhere(), checkCookie(), cookieLeaf(), TestSmallTypesAndErrors(), itoa(), newFailure() (+10 more)

### Community 43 - "relay_test.go"
Cohesion: 0.13
Nodes (53): TestCloseCountsBytesAndLogs(), abort(), attached(), closeWrite(), newNotifyClock(), newTestRelayer(), pattern(), read() (+45 more)

### Community 44 - "steps"
Cohesion: 0.39
Nodes (9): steps, steps, steps, steps, id, if, name, run (+1 more)

### Community 45 - "binaries"
Cohesion: 0.25
Nodes (8): if, needs, runs-on, strategy, binaries, target, fail-fast, matrix

### Community 46 - "jobs"
Cohesion: 0.25
Nodes (8): needs, uses, jobs, gates, release, if, needs, runs-on

### Community 47 - "parse"
Cohesion: 0.17
Nodes (19): reply, VPN, TestCookiesAreBoundToTheirNode(), TestPagingLimitCookies(), parse(), vpn(), TestFailures(), TestScriptCopyAndUpdate() (+11 more)

### Community 48 - "RouteTables"
Cohesion: 0.23
Nodes (5): NewRouteTableStore(), routeTablesOrEmpty(), RouteTables, RouteTableStore, Settings

### Community 49 - "time.Duration"
Cohesion: 0.20
Nodes (6): TestKeepaliveUserTimeout(), nextAcceptBackoff(), TestNextAcceptBackoff(), legUserTimeout(), SetUserTimeout(), notifyClock

### Community 50 - "until"
Cohesion: 0.20
Nodes (15): TestDNSLookupTimeoutText(), TestDNSNeverResolved(), TestDNSTaskKeepsLastGood(), until(), quiet(), sameDurations(), TestE36TickHandledAfterTheLimit(), TestE38ReloadKeepsTheLimitOfARequestInFlight() (+7 more)

### Community 51 - "NewError"
Cohesion: 0.13
Nodes (29): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError(), newNameError() (+21 more)

### Community 52 - "registry.go"
Cohesion: 0.24
Nodes (12): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), sniHostCheck() (+4 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.16
Nodes (9): Auth, Counts, Request, Script, stack, credentialOK(), newRequest(), TestCredentialAlwaysComparesBoth() (+1 more)

### Community 54 - "testing.T"
Cohesion: 0.04
Nodes (144): How to change a rule, TestNodeID(), TestNodeIDKeysAMap(), TestRouteIDString(), TestHistogramBuckets(), TestMetricDefCheck(), TestMetricKindString(), TestDefaultPeerAddr() (+136 more)

### Community 55 - "Stopper"
Cohesion: 0.17
Nodes (7): 16. Engineering defaults chosen by the agent, stopReads(), direction, ending, session, stopGuard, Stopper

### Community 56 - "grammars"
Cohesion: 0.14
Nodes (18): Duration(), fmtDuration(), Int(), intValue(), Port(), portValue(), TestDuration(), TestEnumBoolVersion() (+10 more)

### Community 57 - "Boundaries"
Cohesion: 0.11
Nodes (29): cutText(), SNIText(), TestSNIText(), TestR27Reload(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek() (+21 more)

### Community 58 - "BindAddr"
Cohesion: 0.21
Nodes (13): BackendMode, backendSpec, config, nodeSpec, BackendModes(), TestBackendModesList(), BindAddr(), TestBindAddr() (+5 more)

### Community 59 - "NodeView"
Cohesion: 0.07
Nodes (30): AllVerdicts(), lowerHyphen(), TestVerdictLabel(), verdictLabels(), TestNodeViewCloneIsDeep(), TestNodeViewID(), OutageOf(), NewDebounce() (+22 more)

### Community 60 - "Dial"
Cohesion: 0.17
Nodes (5): Backend, countListener, NewBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart()

### Community 61 - "newRig"
Cohesion: 0.11
Nodes (21): rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestGzipReply(), TestHeaderPadding(), TestOutOfRangeStatusAnswers500(), TestRawBody(), TestRequestRecordKeepsNoCredential() (+13 more)

### Community 62 - "fakebroker/reply.go"
Cohesion: 0.32
Nodes (12): boolText(), cookieXML(), elem(), esc(), executeOK(), goodCookie(), pageLayout(), redundancyReply() (+4 more)

### Community 63 - ".ServeHTTP"
Cohesion: 0.28
Nodes (6): controller, abort(), respond(), executeResult(), newController(), reply()

### Community 64 - "AllRejectReasons"
Cohesion: 0.12
Nodes (9): AllDialErrorReasons(), AllRejectReasons(), TestReasonTexts(), AllLogConnections(), dialErrorReason(), TestDialErrorReason(), rejectLevel(), TestRejectLevel() (+1 more)

### Community 65 - "CounterDefs"
Cohesion: 0.15
Nodes (21): How to add a metric id, AllProbeKinds(), labelValues(), CounterDefs(), CounterIDs(), GaugeDefs(), GaugeIDs(), HistogramDefs() (+13 more)

### Community 66 - "RouteTable"
Cohesion: 0.14
Nodes (7): sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision, RouteRef, RouteTable

### Community 67 - "credStore"
Cohesion: 0.23
Nodes (4): newCredStore(), TestSecretZeroValue(), credHash, credStore

### Community 68 - "model.Clock"
Cohesion: 0.16
Nodes (16): NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), NewLogLimiter(), TestLogLimiter(), TestLogLimiterConcurrentUse(), TestLogLimiterPrunesExpiredKeys() (+8 more)

### Community 69 - "model.ListenerStatus"
Cohesion: 0.17
Nodes (5): AllSourceModes(), AllTopologies(), RouteCounters, RouteStatus, SourceMode

### Community 70 - "wantErr"
Cohesion: 0.15
Nodes (20): errOf(), hostileValues(), wantErr(), wantHidden(), TestHostileInputInFieldPath(), TestHostileInputInLists(), TestHostileInputIsRefusedByEveryGrammar(), TestHost() (+12 more)

### Community 71 - ".plan"
Cohesion: 0.23
Nodes (10): controlRequest, controlVPN, AllLocalStatuses(), VPNName(), Bool(), Enum(), LocalStatus, roles() (+2 more)

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.22
Nodes (5): 10. Security, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type

### Community 73 - "execResult"
Cohesion: 0.24
Nodes (8): execResult, p1Doc, p2aDoc, redundancyXML, replyDoc, routerStatus, vpnListXML, vpnXML

### Community 74 - "TestEnumTexts"
Cohesion: 0.08
Nodes (15): AllActivities(), AllByteDirections(), AllCrossChecks(), AllProbeResults(), AllReadingKinds(), AllSamples(), AllSiteResultKinds(), AllSNIPeekResults() (+7 more)

### Community 75 - "Design"
Cohesion: 0.17
Nodes (11): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration, 5. Role-targeted listeners (H4) (+3 more)

### Community 76 - "github.com/hafio/solace-proxy/internal/model.NodeID"
Cohesion: 0.17
Nodes (10): closeFailed(), resetConn(), sniAttr(), TestSNIAttr(), closeLine, CloseReason, ConnInfo, rejecter (+2 more)

### Community 77 - "model.Snapshot"
Cohesion: 0.08
Nodes (18): Driving the store, TestSiteAndVPNViewCloneAreDeep(), NewInitialSnapshot(), NewSnapshot(), a1(), sampleData(), TestSnapshotDuplicateIDsResolveToTheFirst(), TestSnapshotIsImmutable() (+10 more)

### Community 80 - "RoundResult"
Cohesion: 0.19
Nodes (3): newSinkBuf(), NodeResult, sinkBuf

### Community 81 - "Store"
Cohesion: 0.09
Nodes (22): AllVPNValues(), checkEnum(), TestVPNValueLabel(), valueLabels(), TestStateTexts(), TestVPNStatesExcludeRouteOnlyReasons(), RouteIDs(), TestRouteIDs() (+14 more)

### Community 82 - "newPathRig"
Cohesion: 0.09
Nodes (55): DialOutcome(), RefuseOutcome(), TestRouteOutcomeConstructors(), TestSnapshotDecide(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext() (+47 more)

### Community 83 - "NodeName"
Cohesion: 0.14
Nodes (39): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), TestR13Rule1FreshAnswers(), activeA(), TestR12OneNodeSite() (+31 more)

### Community 87 - "secret_test.go"
Cohesion: 0.23
Nodes (9): New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), embeds, exported (+1 more)

### Community 89 - "fixture"
Cohesion: 0.15
Nodes (8): hasLog(), orDash(), pairText(), parseResult(), siteKey(), fixture, nodeIn, step

### Community 90 - "6. Data plane"
Cohesion: 0.25
Nodes (8): 6.1 Connection path, 6.2 Listeners and accept, 6.3 SNI peek, 6.4 Dial and relay, 6.5 Registry and limits, 6.6 What the operator must know, 6.7 Transparent mode (H15), 6. Data plane

### Community 91 - "listenerOptions"
Cohesion: 0.13
Nodes (30): NewSystemClock(), TestSystemClock(), TestR3HangingNodeIsAskedAtEveryTickOnTheRealClock(), Listen(), StartListener(), awaitLog(), closeWithin(), joinWithin() (+22 more)

### Community 92 - "orderClock"
Cohesion: 0.21
Nodes (5): lastBefore(), TestTickerOriginIsTakenFirst(), heldTimerClock, orderClock, orderTicker

### Community 93 - "time.Time"
Cohesion: 0.11
Nodes (17): deadWriter, newBeatSignal(), reading(), TestR20ReadingValue(), TestR29KeptReadings(), TestR4VPNList(), KeepFor(), LowerEnd() (+9 more)

### Community 94 - "net.Conn"
Cohesion: 0.12
Nodes (11): DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), stalledNode(), DialControl, DialSpec, acceptResult, fakeSocket, netDialer (+3 more)

### Community 96 - "fakebroker/main_test.go"
Cohesion: 0.16
Nodes (16): parseFlags(), main(), run(), runUntil(), say(), freePort(), loop(), TestHelpIsNotAnError() (+8 more)

### Community 97 - "peekScriptConn"
Cohesion: 0.13
Nodes (4): TestPeekRecorder(), addrConn, peekRecorder, peekScriptConn

### Community 98 - "net.Conn"
Cohesion: 0.12
Nodes (32): Announcement(), startBackend(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), TestReadTimeoutDoesNotCancelADelay(), TestTLSNodeConnectRefused(), TestR5Connect() (+24 more)

### Community 99 - "model.RefusalReason"
Cohesion: 0.12
Nodes (9): AllOutcomeKinds(), AllRefusalReasons(), TestEveryRefusalIsARejectReason(), TestRefusalReasonValid(), AllRouteStates(), causeRank(), reasonRank(), OutcomeKind (+1 more)

### Community 100 - "NewVPN"
Cohesion: 0.24
Nodes (11): NewVPN(), TestMalformedItemsCounted(), TestRateLimitedLinesStaySilentWhenDenied(), got1(), TestR4MalformedAndDuplicate(), TestR4P2aReplyShapes(), TestR4Paging(), TestR4PagingFailures() (+3 more)

### Community 101 - "TestSettingsEnumTexts"
Cohesion: 0.15
Nodes (7): AllFdChecks(), AllProtocols(), AllSempSchemes(), TestSettingsEnumTexts(), FdCheck, Protocol, SempSpec

### Community 102 - "nodeState"
Cohesion: 0.24
Nodes (7): timeoutResult(), ProbeKind, endEvent, flight, nodeState, requestResult, slot

### Community 103 - "sockopt_linux.go"
Cohesion: 0.47
Nodes (4): legUserTimeout(), setTCPOption(), SetUserTimeout(), TestSetUserTimeoutReportsASocketItCannotReach()

### Community 106 - "context.Context"
Cohesion: 0.35
Nodes (5): lookup(), stateOf(), timedOut(), withDeadline(), dnsName

### Community 107 - "TestPeekStandardLibraryParsing"
Cohesion: 0.27
Nodes (10): Phase D -- Data plane, WO-07 Relay, registry, limits, WO-08a SNI peek and route tables, WO-08b Listeners, accept path, dial, peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt() (+2 more)

### Community 108 - "nodeClient"
Cohesion: 0.18
Nodes (7): newTLSConfig(), newVPNAcc(), VPNEntry, addrCache, nodeClient, vpnAcc, vpnSet

### Community 109 - "dialRequest"
Cohesion: 0.24
Nodes (7): dialOrder(), dialShare(), addrs(), TestDialOrderPutsTheLastGoodAddressFirst(), TestDialShare(), dialRequest, nodeDial

### Community 110 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

### Community 112 - "Phase F -- Integration"
Cohesion: 0.33
Nodes (6): Phase F -- Integration, WO-12 Metrics, admin endpoint, logging, WO-13a App wiring, startup, self-checks, WO-13b Shutdown and drain, WO-14 Hot reload, WO-15 Integration suite

### Community 113 - "NewRedundancy"
Cohesion: 0.25
Nodes (8): Redundancy, TestNewRedundancyF_M4(), TestRedundancyReplies(), DefaultScript(), NewRedundancy(), TestReplyShapesP1(), TestR1HAAndDRModes(), ownOther()

### Community 114 - "stackFor"
Cohesion: 0.36
Nodes (9): ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost(), TestControlRejects() (+1 more)

### Community 115 - "model.Clock"
Cohesion: 0.17
Nodes (3): logLimiter, stepClock, systemClock

### Community 116 - "New"
Cohesion: 0.25
Nodes (8): contains(), indexOf(), TestCredStoreErrors(), TestR6AuthBackoffSchedule(), TestDepsValidateNamesTheField(), TestLifecycleAfterClose(), TestDepsAndLifecycle(), New()

### Community 119 - "TestResolverThatIgnoresItsContext"
Cohesion: 0.40
Nodes (3): newStuckResolver(), TestResolverThatIgnoresItsContext(), stuckResolver

### Community 120 - "TestR4CookieShapes"
Cohesion: 0.50
Nodes (4): CookieShape, Paging, CookieShapes(), TestR4CookieShapes()

### Community 122 - "TestRejectSourceCheckCountsOnlyRejects"
Cohesion: 0.50
Nodes (3): AllConnectionResults(), TestRejectSourceCheckCountsOnlyRejects(), ConnectionResult

### Community 125 - "newReqState"
Cohesion: 0.67
Nodes (3): newReqState(), TestRequestEndAfterShutdown(), TestE36RequestNotSentAfterItsLimit()

### Community 126 - "serverSeesClose"
Cohesion: 0.67
Nodes (3): serverSeesClose(), TestHandshakeEndsWithTheRequest(), TestUnansweredRequestEndsWithTheRequest()

### Community 127 - "TestCloseFailed"
Cohesion: 0.67
Nodes (3): TestCloseFailed(), AllCloseReasons(), TestCloseReasonsAreDistinctWords()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 386 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **19 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `pathRig` connect `net.TCPConn` to `AllRejectReasons`, `net.Conn`, `proxy/registry_test.go`, `Handler`, `Dial`, `RouteTables`, `newPathRig`, `testing.T`, `net/netip.Addr`, `control.go`, `listenerOptions`, `orderClock`, `time.Time`, `net.Conn`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Are the 72 inferred relationships involving `newEnv()` (e.g. with `TestCredStoreErrors()` and `TestR6AuthBackoffSchedule()`) actually correct?**
  _`newEnv()` has 72 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `fixture` connect `fixture` to `proxy/registry_test.go`, `Store`, `NodeName`, `testing.T`, `control.go`, `orderClock`, `time.Time`, `lockedBuffer`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.08 - nodes in this community are weakly interconnected._
- **Why does `Design` connect `Design` to `WO-03 Shared model, validation gate, secret type`, `4. Control plane`, `Stopper`, `6. Data plane`, `env`?**
  _High betweenness centrality (0.020) - this node is a cross-community bridge._