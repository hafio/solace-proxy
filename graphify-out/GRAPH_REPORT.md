# Graph Report - solace-proxy  (2026-12-23)

## Corpus Check
- 260 files · ~482,316 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 17 file(s) not represented in the graph (top: (none) 15, .golden 2)

## Summary
- 4317 nodes · 19039 edges · 165 communities (138 shown, 27 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 3116 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `44b0aded`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- env
- Work orders
- testing.T
- 3. The rules
- dev.ps1
- dev.sh
- steps
- with
- 4. Control plane
- updates
- NodeSpec
- Facts the design rests on
- solace-proxy -- implementation plan
- Lab spike (LAB-01)
- SetLegOptions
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
- text
- runner
- VPNName
- instance
- env
- scrub_test.go
- StatusHeader
- yaml_test.go
- Handler
- proxy/registry_test.go
- tag.yml
- mustParse
- loader
- image
- RefuseOutcome
- context.Context
- Error
- relay_test.go
- probe.Prober
- binaries
- newScrubber
- SiteResult
- Boundaries
- config-dr.yaml
- Store
- error.go
- validate/registry.go
- fakebroker.Node
- scenarios_dr_test.go
- Stopper
- newHarness
- requestResult
- Snapshot
- model.ListenerSpec
- runRESTProbe
- newRig
- mut
- newForwarder
- 5.1 HA only
- SNIText
- RouteTable
- labcapture/store.go
- newRig
- model.RouteOutcome
- wantErr
- testkit.FakeClock
- WO-03 Shared model, validation gate, secret type
- execResult
- TestEnumTexts
- Design
- ListenerSpec
- time.Time
- fakebroker/main_test.go
- sysinfo.go
- config
- time.Time
- newPathRig
- env
- connectError
- resolveError
- tlsError
- secret_test.go
- config-ha.yaml
- fixture
- config-dr-mixed.yaml
- proxy.Listener
- config-dr-single.yaml
- 5. Scenarios
- reloader
- sync.Mutex
- io.Writer
- BindAddr
- NewFakeClock
- DefaultTarget
- model.BuildInfo
- newRig
- Backend
- 5.2 DR only
- 4. The rules in plain words
- newRecorder
- brokenWriter
- solace-proxy -- behaviour and scenarios
- .gauges
- withheld
- Deps
- net.Conn
- orderClock
- Process
- .handle
- ResolveFiles
- Keys
- 5.3 HA with DR
- config_test.go
- scriptedConn
- 5.8 The conflict hold
- 7. What these rules cost
- probeTCP
- Operations
- fakebroker/reply.go
- 3. How to read the timelines
- net.TCPConn
- Recorder
- How to add a metric id
- usageError
- Script
- TestPeekRecorder
- counting
- health_test.go
- model.Clock
- github.com/hafio/solace-proxy/internal/model.RoundResult
- SocketsConflict
- VPNResult
- Config
- AllRejectReasons
- log/slog.Logger
- Server
- model.ProbeKind
- stringEnum
- deadlineError
- denyAll
- nodeChanged
- peekFault
- failFS
- RoleFromText
- timeoutErr
- fileOps
- closeCounter
- numbers.go
- .C
- TestSettingsEnumTexts
- labcapture/store_test.go
- NewHeartbeat
- multiFlag
- rig
- failReader
- asNet
- TestEveryFieldHasARuleAndEveryRuleAField
- beatSignal

## God Nodes (most connected - your core abstractions)
1. `instance` - 103 edges
2. `newEnv()` - 93 edges
3. `newPathRig()` - 71 edges
4. `newRig()` - 56 edges
5. `NewFakeClock()` - 55 edges
6. `haSteady()` - 54 edges
7. `mut()` - 51 edges
8. `Listen()` - 50 edges
9. `mustParse()` - 50 edges
10. `refuse()` - 47 edges

## Surprising Connections (you probably didn't know these)
- `Logs` --references--> `instance`  [INFERRED]
  docs/operations.md → internal/app/build.go
- `WO-12 Metrics, admin endpoint, logging` --references--> `instance`  [INFERRED]
  docs/plan/work-orders.md → internal/app/build.go
- `WO-08a SNI peek and route tables` --references--> `FuzzPeek()`  [INFERRED]
  docs/plan/work-orders.md → internal/proxy/peek_fuzz_test.go
- `Driving the store` --references--> `Settings`  [INFERRED]
  docs/architecture.md → internal/state/store.go
- `How to change a rule` --references--> `TestStoreInvariants()`  [INFERRED]
  docs/architecture.md → internal/state/store_test.go

## Import Cycles
- None detected.

## Communities (165 total, 27 thin omitted)

### Community 0 - "env"
Cohesion: 0.16
Nodes (19): steps, BUILD_TARGETS, GH_TOKEN, LATEST, REF, SHIP_IMAGE, SHIP_LIBRARY, TAG (+11 more)

### Community 1 - "Work orders"
Cohesion: 0.07
Nodes (27): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase F -- Integration, Phase G -- Roles, Phase H -- Artifacts (+19 more)

### Community 2 - "testing.T"
Cohesion: 0.02
Nodes (162): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), readDoc(), TestDocsArePlainASCII(), TestOperationsDocSaysWhatToDoAboutSourceDenied() (+154 more)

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

### Community 10 - "NodeSpec"
Cohesion: 0.12
Nodes (11): AllReadingKinds(), AllSempSchemes(), deref(), newVPNAcc(), NodeSpec, ReadingKind, SempScheme, SempSpec (+3 more)

### Community 11 - "Facts the design rests on"
Cohesion: 0.18
Nodes (10): 1. HA activity, 2. Replication (DR), 3. Services, TLS and transport, 5. Linux and container runtimes, 5a. Measured on lab brokers, 2026-12-17, 5b. SEMP v1 schema (request and reply XSD, broker 10.26.0), 5c. Documentation research, 2026-12-17, 6. Lab unknowns (confirmed by captures) (+2 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "SetLegOptions"
Cohesion: 0.53
Nodes (6): TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(), TestSetLegOptionsLeavesTheUserTimeoutOut(), SetLegOptions(), defaultKeepalive(), TestSetLegOptionsOnAClosedConnectionFails(), TestSetLegOptionsWithoutAUserTimeoutSucceeds()

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.13
Nodes (22): failingLoad(), TestCredentialFileErrorsDuringBackoff(), badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret() (+14 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.14
Nodes (7): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), Call, Op

### Community 22 - "time.Duration"
Cohesion: 0.17
Nodes (9): notifyClock, TestKeepaliveUserTimeout(), legUserTimeout(), setTCPOption(), SetUserTimeout(), TestSetUserTimeoutReportsASocketItCannotReach(), KeepaliveLeg, heldTimerClock (+1 more)

### Community 23 - "Registry"
Cohesion: 0.06
Nodes (22): fakeResolver, resolver, nodeAddr(), DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), newFakeResolver(), dialOrder(), addrs() (+14 more)

### Community 24 - "control.go"
Cohesion: 0.16
Nodes (5): errorDoc, healthDoc, readyDoc, step, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.11
Nodes (29): checkCase, row, scanResult, Architecture, How to add a package, Package map, The import test, checkCases() (+21 more)

### Community 26 - "text"
Cohesion: 0.16
Nodes (24): keyProblem, problemKind, rawAdmin, rawConfig, rawDefault, rawKeepalive, rawLeg, rawLimits (+16 more)

### Community 27 - "runner"
Cohesion: 0.23
Nodes (5): kindIndex(), kinds(), newRunner(), runner, schedule

### Community 28 - "VPNName"
Cohesion: 0.12
Nodes (29): TestNodeViewID(), Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), OutageOf() (+21 more)

### Community 29 - "instance"
Cohesion: 0.06
Nodes (17): candidate, instance, lineLogger, loaded, prepared, queue, step, closer() (+9 more)

### Community 30 - "env"
Cohesion: 0.09
Nodes (8): Site, defaultProbes(), shorterTimeout(), slowInterval(), defaultProbes(), ProbeSpec, env, Settings

### Community 31 - "scrub_test.go"
Cohesion: 0.12
Nodes (38): modeFunc, TestForwardFlagErrors(), TestForwardTransparentSetupAndListenErrors(), writeTestFile(), main(), modes(), run(), runMain() (+30 more)

### Community 32 - "StatusHeader"
Cohesion: 0.14
Nodes (6): fakeReady, fakeStatus, Startup, AllReloadResults(), Readiness, ReloadResult

### Community 33 - "yaml_test.go"
Cohesion: 0.11
Nodes (27): indent(), withProbes(), withSemp(), TestEmptyStringMeansNotSet(), TestNamesAreValidated(), TestProbeRanges(), TestSempPortAndSchemeDefaults(), TestSempTimeoutBound() (+19 more)

### Community 34 - "Handler"
Cohesion: 0.06
Nodes (26): readiness, sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), dialErrorReason(), dialShare(), TestDialErrorReason(), TestDialShare() (+18 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.15
Nodes (43): awaitArmed(), dueAt(), admit(), ask(), checkCloses(), closedCount(), newSignalCtx(), newTestRegistry() (+35 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "mustParse"
Cohesion: 0.11
Nodes (21): WO-14 Hot reload, byBind(), Diff(), TestDiffBindAddedAndRemoved(), TestDiffNoChangeIsEmpty(), TestDiffReorderedListenersIsEmpty(), TestDiffRespellingABindIsARemovalAndAnAddition(), TestDiffRestartKeys() (+13 more)

### Community 38 - "loader"
Cohesion: 0.16
Nodes (6): loader, named, refs, structErr(), vpnErr(), count()

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): env, DOCKERFILE, NO_COLOR, PLATFORMS, env, if, needs, outputs (+3 more)

### Community 40 - "RefuseOutcome"
Cohesion: 0.05
Nodes (36): One round, TestNoSecretIsEchoed(), TestReadyzIgnoresRoutes(), addr(), fullListeners(), fullSnapshot(), nodeID(), routeID() (+28 more)

### Community 41 - "context.Context"
Cohesion: 0.12
Nodes (24): utcTime(), BrokerText(), TestBrokerText(), lookup(), stateOf(), xmlWhere(), checkCookie(), cookieLeaf() (+16 more)

### Community 43 - "relay_test.go"
Cohesion: 0.22
Nodes (40): abort(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern(), result(), startRelay() (+32 more)

### Community 44 - "probe.Prober"
Cohesion: 0.09
Nodes (13): loadCAPool(), newTLSConfig(), parseCAPool(), TestDuplicateNodeAndVPNInSettings(), TestCAFileErrors(), newVPNSet(), latest(), config (+5 more)

### Community 45 - "binaries"
Cohesion: 0.10
Nodes (21): if, needs, permissions, runs-on, strategy, needs, uses, permissions (+13 more)

### Community 46 - "newScrubber"
Cohesion: 0.14
Nodes (22): scrubber, scrubClass, scrubKey, scrubMap, addressReplacement(), asciiLower(), checkDisjoint(), checkOutEmpty() (+14 more)

### Community 47 - "SiteResult"
Cohesion: 0.11
Nodes (46): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), TestR12OneNodeSite(), TestR15Standby(), TestR19SiteValue() (+38 more)

### Community 48 - "Boundaries"
Cohesion: 0.19
Nodes (8): Boundaries, NewStopper(), stopReads(), TestStopBeforeSetUpstreamReachesTheUpstreamLeg(), TestStopperKeepsItsDeadlineOverTheDeadlinesOfTheHandshake(), TestStopperRunsTheRegisteredFunctionOnce(), stopGuard, Stopper

### Community 49 - "config-dr.yaml"
Cohesion: 0.05
Nodes (41): admin, bind, group, listeners, allow_sources, backend_port, bind, name (+33 more)

### Community 50 - "Store"
Cohesion: 0.13
Nodes (15): 16. Engineering defaults chosen by the agent, RouteIDs(), New(), resolvedReadings(), siteNames(), InHAConflict(), VPNSpec, dialRequest (+7 more)

### Community 51 - "error.go"
Cohesion: 0.16
Nodes (24): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError(), newNameError() (+16 more)

### Community 52 - "validate/registry.go"
Cohesion: 0.24
Nodes (11): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), sniHostCheck() (+3 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.19
Nodes (8): Counts, Request, stack, credentialOK(), newRequest(), respond(), TestCredentialAlwaysComparesBoth(), executeResult()

### Community 54 - "scenarios_dr_test.go"
Cohesion: 0.04
Nodes (112): dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node(), route() (+104 more)

### Community 55 - "Stopper"
Cohesion: 0.15
Nodes (14): Dial errors, Metrics, Refusal reasons, Reject reasons, startStoppable(), NewRelayer(), TestNewRelayerChecksItsOptions(), TestRelayTakesAndPassesOnlyTCPConn() (+6 more)

### Community 56 - "newHarness"
Cohesion: 0.07
Nodes (55): waitFor(), harness, recordingServer, newRecordingServer(), okReply(), plantCredentials(), TestCaptureBadCookiesStopTheNode(), TestCaptureCountForm() (+47 more)

### Community 57 - "requestResult"
Cohesion: 0.25
Nodes (7): timeoutResult(), endEvent, flight, nodeState, openRound, requestResult, slot

### Community 58 - "Snapshot"
Cohesion: 0.06
Nodes (26): TestReadinessNeedsBoundListenersAWarmUpAndNoDrain(), TestSiteAndVPNViewCloneAreDeep(), NewInitialSnapshot(), NewSnapshot(), a1(), sampleData(), TestSnapshotDecide(), TestSnapshotDuplicateIDsResolveToTheFirst() (+18 more)

### Community 59 - "model.ListenerSpec"
Cohesion: 0.24
Nodes (17): TestReloadAppliesANewAllowListToNewConnectionsOnly(), NewRouteTables(), NewRouteTableStore(), ordersRef(), routePlainListener(), routeTableFor(), sniRoute(), sniRouteListener() (+9 more)

### Community 60 - "runRESTProbe"
Cohesion: 0.12
Nodes (26): fetch(), CheckMoreCookie(), TestCheckMoreCookie(), capturer, credentials, exchange, masker, nodeClient (+18 more)

### Community 61 - "newRig"
Cohesion: 0.07
Nodes (42): result, rig, rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestHeaderPadding() (+34 more)

### Community 62 - "mut"
Cohesion: 0.13
Nodes (32): TestDiffSameBindIsATableChange(), TestSingleBrokerHAIsRefused(), mustParseGates(), mut(), refuse(), refuseGates(), clientHA(), TestAllowSources() (+24 more)

### Community 63 - "newForwarder"
Cohesion: 0.32
Nodes (11): newForwarder(), tcpAddr(), TestForwardDialFailureShowsErrno(), TestForwardPlainDialsWithoutSourceOrHook(), TestForwardTransparentChecksTheClientBeforeLookingUp(), TestForwardTransparentPeerNotIPAndPort(), TestForwardTransparentRefusesBeforeAnyDial(), TestForwardTransparentSourceAndFamilyFilter() (+3 more)

### Community 64 - "5.1 HA only"
Cohesion: 0.06
Nodes (31): 5.1 HA only, SC10 -- Failed node returns as standby, SC11 -- Both nodes down, SC12 -- Both nodes report active, SC13 -- Neither node reports active, SC14 -- Monitor node configured by mistake, SC15 -- SEMP down on the active node only, SC16 -- SEMP down on both nodes, no broker event (+23 more)

### Community 65 - "SNIText"
Cohesion: 0.14
Nodes (23): cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), peekCheck(), peekCheckFixture() (+15 more)

### Community 66 - "RouteTable"
Cohesion: 0.15
Nodes (7): routeTablesOrEmpty(), sniIsLabel(), sniPolicyDecision(), RouteDecision, RouteRef, RouteTable, RouteTables

### Community 67 - "labcapture/store.go"
Cohesion: 0.20
Nodes (10): fileEntry, manifest, manifestNode, runFlags, session, stopEntry, xmlText(), newSession() (+2 more)

### Community 68 - "newRig"
Cohesion: 0.08
Nodes (35): New(), startServing(), TestHeadAnswersLikeGetWithoutBody(), TestHeadOverTheWireHasNoBody(), TestHealthzDoesNotDependOnBrokers(), TestHealthzFromHeartbeats(), TestMethodsOtherThanGetAndHeadAreRefused(), TestMetricsIsMounted() (+27 more)

### Community 69 - "model.RouteOutcome"
Cohesion: 0.15
Nodes (5): AllSourceModes(), AllTopologies(), RouteCounters, RouteStatus, SourceMode

### Community 70 - "wantErr"
Cohesion: 0.07
Nodes (49): How to add a validated field, 4. Go standard library (Go 1.27.5 source), TestEveryFieldIsDocumented(), AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), Key() (+41 more)

### Community 71 - "testkit.FakeClock"
Cohesion: 0.26
Nodes (4): drain(), entry, fakeTicker, fakeTimer

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.14
Nodes (9): 10. Security, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type, Admin surface (`internal/admin`), Logs (`internal/admin`, logging setup), Metrics (`internal/metrics`) (+1 more)

### Community 73 - "execResult"
Cohesion: 0.15
Nodes (13): reply, countRequest, countShow, countVPN, pageDoc, execResult, p1Doc, p2aDoc (+5 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.07
Nodes (16): AllActivities(), AllByteDirections(), AllCrossChecks(), AllModes(), AllOutcomeKinds(), AllProbeResults(), AllSamples(), AllSiteResultKinds() (+8 more)

### Community 75 - "Design"
Cohesion: 0.11
Nodes (18): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 5. Role-targeted listeners (H4), 6.1 Connection path (+10 more)

### Community 76 - "ListenerSpec"
Cohesion: 0.15
Nodes (12): 11. Module boundaries and style, TestListenerSpecPortFor(), listenerSettings(), newRouteTable(), sniLower(), TestSNILower(), ListenerSpec, ReadinessSource (+4 more)

### Community 77 - "time.Time"
Cohesion: 0.10
Nodes (29): nodeResult(), TestNodeViewCloneIsDeep(), NewDebounce(), TestR13Rule1FreshAnswers(), activeA(), sampleA(), sampleN(), samplePending() (+21 more)

### Community 78 - "fakebroker/main_test.go"
Cohesion: 0.21
Nodes (13): Announcement(), ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost() (+5 more)

### Community 79 - "sysinfo.go"
Cohesion: 0.09
Nodes (26): goodSys(), fdLimit(), openPipe(), osFdLimit(), osPipe(), osPortRange(), osSomaxconn(), pipeProbe() (+18 more)

### Community 80 - "config"
Cohesion: 0.20
Nodes (13): Auth, BackendMode, backendSpec, config, nodeSpec, BackendModes(), TestBackendModesList(), parseBackend() (+5 more)

### Community 81 - "time.Time"
Cohesion: 0.11
Nodes (34): addressesDoc, countersDoc, fakeListeners, holdDoc, listenerDoc, nodeDoc, outageClassDoc, outageDoc (+26 more)

### Community 82 - "newPathRig"
Cohesion: 0.09
Nodes (57): status, NewLogLimiter(), DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason() (+49 more)

### Community 83 - "env"
Cohesion: 0.12
Nodes (14): env, fakeRaw, optCall, optionSetter, recordSetter, transparentOptions, platformTransparent(), setsockoptInt() (+6 more)

### Community 87 - "secret_test.go"
Cohesion: 0.17
Nodes (9): newCredStore(), flakyLoad(), TestBackoffSurvivesAFailedReread(), TestSecretZeroValue(), credHash, credStore, embeds, exported (+1 more)

### Community 88 - "config-ha.yaml"
Cohesion: 0.08
Nodes (25): admin, bind, group, listeners, backend_port, bind, name, protocol (+17 more)

### Community 89 - "fixture"
Cohesion: 0.13
Nodes (14): hasLog(), orDash(), pairText(), parseResult(), siteKey(), holdStartOf(), TestR14Hold(), checkInvariants() (+6 more)

### Community 90 - "config-dr-mixed.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 91 - "proxy.Listener"
Cohesion: 0.12
Nodes (36): newNotifyClock(), NewSystemClock(), TestSystemClock(), Listen(), NewListener(), nextAcceptBackoff(), StartListener(), awaitLog() (+28 more)

### Community 92 - "config-dr-single.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 93 - "5. Scenarios"
Cohesion: 0.11
Nodes (18): 5.4 HA with DR on one site only, 5.5 Several replicas, 5.6 Routes that target a standby node or the standby site, 5.7 Added scenarios, 5.9 Positive confirmation, 5. Scenarios, SC52 -- Slot availability, SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted (+10 more)

### Community 94 - "reloader"
Cohesion: 0.25
Nodes (6): digest, fileFault, reloader, seen, section(), takeDigest()

### Community 95 - "sync.Mutex"
Cohesion: 0.06
Nodes (14): syncBuf, noDial, recDialer, recRedirect, recResolver, redirectDial, syncBuffer, syncBuffer (+6 more)

### Community 96 - "io.Writer"
Cohesion: 0.09
Nodes (37): checkConfig(), complain(), configFlag(), execute(), healthcheck(), main(), osEnv(), printLine() (+29 more)

### Community 97 - "BindAddr"
Cohesion: 0.16
Nodes (16): at(), Unique(), sempConf, countBody(), firstError(), isRESTService(), parseRunFlags(), portError() (+8 more)

### Community 98 - "NewFakeClock"
Cohesion: 0.09
Nodes (35): NewLogging(), TestNewLoggingRefusesBadInput(), TestPackagesThatAddTheirOwnComponentGetOneAttributePerLine(), TestTimeComesFromTheInjectedClockInUTC(), testCAPEM(), TestBeatsReturnsACopy(), TestTheCAFileIsReadThroughTheFileSeam(), TestDelayOnADeadConnectionEnds() (+27 more)

### Community 99 - "DefaultTarget"
Cohesion: 0.17
Nodes (9): TestParseDefaultsOfTheDRBase(), TestParseEveryKeyExplicit(), TestParseHABase(), DefaultTarget(), TestTarget(), RouteSpecs(), TestRouteIDs(), TestRouteSpecSelection() (+1 more)

### Community 100 - "model.BuildInfo"
Cohesion: 0.40
Nodes (3): TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue()

### Community 101 - "newRig"
Cohesion: 0.04
Nodes (131): reloadLive, statusReload, TestStatusInitialGolden(), Run(), start(), get(), newRig(), withConfig() (+123 more)

### Community 102 - "Backend"
Cohesion: 0.11
Nodes (7): Phase D -- Data plane, WO-07 Relay, registry, limits, WO-08a SNI peek and route tables, WO-08b Listeners, accept path, dial, Backend, countListener, failingListener

### Community 103 - "5.2 DR only"
Cohesion: 0.14
Nodes (14): 5.2 DR only, SC31 -- Steady state, mixed roles, SC32 -- Controlled switchover of one VPN, SC33 -- Switchover of all VPNs, SC34 -- Active site lost, nobody promotes yet; then B is promoted, SC35 -- Failed site returns still active, SC36 -- Promotion before demotion, SC37 -- VPN shut down at the active site (+6 more)

### Community 104 - "4. The rules in plain words"
Cohesion: 0.15
Nodes (13): 4.1 Rounds and requests, 4.2 The node, 4.3.1 Choosing the target, 4.3.2 The hold of a silent target, 4.3.3 Positive confirmation, 4.3.4 Two active nodes: the conflict hold, 4.3 The site, 4.4 The VPN value and the DR decision (+5 more)

### Community 105 - "newRecorder"
Cohesion: 0.13
Nodes (18): NewRegistry(), formatBound(), hasSample(), newRecorder(), readGolden(), scrape(), TestBrokerTextNeverBecomesALabelValue(), TestConcurrentRecording() (+10 more)

### Community 107 - "solace-proxy -- behaviour and scenarios"
Cohesion: 0.17
Nodes (11): 1. Summary, 2.1 The settings these rules use, 2.2 Figures that follow from the settings, 2. Settings and timings, 6. How long things take, 8. Decisions behind this behaviour, 9.1 Agent defaults the human may overrule, 9.2 Not verified on a broker (+3 more)

### Community 108 - ".gauges"
Cohesion: 0.09
Nodes (16): AllVerdicts(), AllVPNValues(), lowerHyphen(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels(), TestStateTexts() (+8 more)

### Community 109 - "withheld"
Cohesion: 0.13
Nodes (17): gates, TestAdminBindRefusesWhatItCannotRead(), AdminBind(), decode(), decoderText(), lint(), lossy(), notYAML() (+9 more)

### Community 111 - "net.Conn"
Cohesion: 0.04
Nodes (80): closeFails, live, NewBackend(), startBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart(), TestBackendCloseDropsConnections(), TestBackendModes() (+72 more)

### Community 112 - "orderClock"
Cohesion: 0.25
Nodes (4): lastBefore(), TestTickerOriginIsTakenFirst(), orderClock, orderTicker

### Community 113 - "Process"
Cohesion: 0.06
Nodes (13): brokenSocket, gatedSocket, heldSocket, Process, rig, osListen(), KeepAliveConfig(), TestKeepAliveConfigCarriesTheLeg() (+5 more)

### Community 114 - ".handle"
Cohesion: 0.10
Nodes (11): forwarder, sniServer, netDialer, errnoText(), familyName(), relay(), sameFamily(), transparentSource() (+3 more)

### Community 115 - "ResolveFiles"
Cohesion: 0.15
Nodes (15): Files, NamedFile, Reader, Phase C -- Configuration, WO-06 Config schema, strict parse, check-config, OSReader(), ReferencedFiles(), ResolveFiles() (+7 more)

### Community 116 - "Keys"
Cohesion: 0.11
Nodes (18): Configuration, Deployment shapes, Error format, Keys, Limits, keepalive, admin, log, reload, shutdown, Listeners, Loading and checking, Probes (+10 more)

### Community 117 - "5.3 HA with DR"
Cohesion: 0.22
Nodes (9): 5.3 HA with DR, SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady, SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby, SC46 -- HA failover on the standby site (b1 to b2), SC47 -- HA failover and DR switch at the same time, SC48 -- SEMP lost on the HA-active node of the active site only, SC49 -- SEMP lost on both nodes of one site, or on all four nodes, SC50 -- No HA-active node at a site (+1 more)

### Community 118 - "config_test.go"
Cohesion: 0.51
Nodes (9): labConfig, loadConfig(), parseConfig(), goodConfig(), marshal(), TestLoadConfig(), TestParseConfigJSONProblems(), TestParseConfigRefusals() (+1 more)

### Community 120 - "5.8 The conflict hold"
Cohesion: 0.22
Nodes (9): 5.8 The conflict hold, SC63 -- An overlap that clears inside the hold, SC64 -- A conflict that comes and goes: one hold per episode, SC65 -- Proxy start or replica restart during a conflict, SC66 -- Both nodes of a conflict go unread, SC67 -- The claimer goes unread, SC68 -- The held node goes unread, SC69 -- An HA conflict and a DR conflict at once (+1 more)

### Community 121 - "7. What these rules cost"
Cohesion: 0.22
Nodes (9): 7.1 The 15 s hold, 7.2 SEMP is the only role signal, 7.3 H39: SEMP must answer within 3 s, and a miss is two rounds, 7.4 H38 and H40: two active nodes, and SEMP that is unreliable, 7.5 H34: what the conflict hold costs, 7.6 H41: who is refused at once, 7.7 Several replicas, 7.8 Other costs the specification lists (+1 more)

### Community 122 - "probeTCP"
Cohesion: 0.33
Nodes (9): portConf, target, tcpRecord, vpnConf, dropURL(), probeTCP(), readFirst(), runTCPProbe() (+1 more)

### Community 123 - "Operations"
Cohesion: 0.25
Nodes (7): Logs, Operations, Reload, Shutdown, Start, self-checks and stop, /status, The admin endpoint

### Community 124 - "fakebroker/reply.go"
Cohesion: 0.14
Nodes (19): CookieShape, Paging, Redundancy, Script, VPN, logBuffer, boolText(), cookieXML() (+11 more)

### Community 125 - "3. How to read the timelines"
Cohesion: 0.29
Nodes (7): 3.1 What the proxy asks, 3.2 Samples, node states, site results, VPN values, 3.3 What a route does with them, 3.4 The cell notation in the scenario tables, 3.5 The refusal reasons, 3.6 What "refused", "held" and "dialled" mean for a client, 3. How to read the timelines

### Community 126 - "net.TCPConn"
Cohesion: 0.09
Nodes (14): allowRig(), TestAllowListAdmitsListedPeers(), TestAllowListResetsADeniedSourceBeforeEverythingElse(), attached(), fillUntilBlocked(), tcp(), panicAfterTheDial(), panicInTheDial() (+6 more)

### Community 127 - "Recorder"
Cohesion: 0.22
Nodes (5): pick(), ours(), TestBadCallsAreDroppedNotPanics(), unknownID(), series

### Community 128 - "How to add a metric id"
Cohesion: 0.14
Nodes (27): How to add a metric id, TestOperationsDocNamesEveryMetricAndReason(), New(), labelsFor(), recordAll(), TestEveryDefinitionIsRegistered(), TestLabelValueListsGolden(), AllProbeKinds() (+19 more)

### Community 131 - "Script"
Cohesion: 0.19
Nodes (11): controller, controlRequest, controlVPN, AllLocalStatuses(), Bool(), Enum(), LocalStatus, newController() (+3 more)

### Community 132 - "TestPeekRecorder"
Cohesion: 0.09
Nodes (6): listenerThatFails, TestPeekRecorder(), addrConn, addrConn, peekRecorder, peekScriptConn

### Community 133 - "counting"
Cohesion: 0.14
Nodes (9): Deps, counting, statusSource, TestCountingTalliesOnlyRouteTargetChanges(), newCounting(), NewRegistry(), HeartbeatSource, panicRecorder (+1 more)

### Community 134 - "health_test.go"
Cohesion: 0.23
Nodes (13): Health, healthRig, Healthcheck(), osGet(), readyURL(), newHealthRig(), TestHealthcheckAsksReadyzOnTheAdminAddress(), TestHealthcheckFailures() (+5 more)

### Community 136 - "github.com/hafio/solace-proxy/internal/model.RoundResult"
Cohesion: 0.17
Nodes (3): newSinkBuf(), sinkBuf, snapSource

### Community 137 - "SocketsConflict"
Cohesion: 0.67
Nodes (3): SocketsConflict(), TestSocketsConflict(), socketKey()

### Community 138 - "VPNResult"
Cohesion: 0.18
Nodes (20): Checks, logs and metrics, Driving the store, How to change a rule, Reload, The state machine (`internal/state`), What the store keeps, heldPicture(), NextSettledVPN() (+12 more)

### Community 139 - "Config"
Cohesion: 0.16
Nodes (9): AdminSpec, Figures, ReloadSpec, ShutdownSpec, probeSettings(), proxySettings(), stateSettings(), fmtDur() (+1 more)

### Community 140 - "AllRejectReasons"
Cohesion: 0.20
Nodes (4): AllDialErrorReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts()

### Community 141 - "log/slog.Logger"
Cohesion: 0.09
Nodes (8): clockHandler, LogSpec, checkConnections(), newHandler(), logLevel(), TestLogLevelMapping(), Deps, Deps

### Community 143 - "Server"
Cohesion: 0.33
Nodes (3): pprofHandler(), writeJSON(), abort()

### Community 152 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

### Community 155 - "fileOps"
Cohesion: 0.11
Nodes (9): fakeFile, fakeInfo, fileOps, osFileOps(), readBounded(), ReadFile(), opsFor(), TestReadBoundedRefusals() (+1 more)

### Community 157 - "numbers.go"
Cohesion: 0.17
Nodes (14): Duration(), fmtDuration(), Int(), intValue(), Port(), portValue(), TestDuration(), TestFmtDuration() (+6 more)

### Community 159 - "TestSettingsEnumTexts"
Cohesion: 0.10
Nodes (15): TestEachLogConnectionsModeIsAccepted(), reachable(), TestReachableConnections(), checkEnum(), AllFdChecks(), AllLogConnections(), AllProtocols(), AllSNIActions() (+7 more)

### Community 160 - "labcapture/store_test.go"
Cohesion: 0.70
Nodes (4): repeatStep, driveRepeat(), TestRepeatEndsWhenASlowRunPassesTheEnd(), TestRepeatNumbersARunByItsTickAndDropsTheTicksOfASlowRun()

### Community 166 - "NewHeartbeat"
Cohesion: 0.15
Nodes (8): NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), TestLogLimiter(), TestLogLimiterPrunesExpiredKeys(), heartbeat, stepClock

### Community 177 - "asNet"
Cohesion: 0.22
Nodes (7): asNet(), TestErrorClassification(), TestIsRefusedIsECONNREFUSED(), TestResetBeforeHalfCloseIsENOTCONN(), asNet(), TestErrorClassification(), TestIsRefusedIsWSAECONNREFUSED()

### Community 182 - "TestEveryFieldHasARuleAndEveryRuleAField"
Cohesion: 0.50
Nodes (3): diffKeys(), fieldKeys(), TestEveryFieldHasARuleAndEveryRuleAField()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 686 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **27 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `instance` connect `instance` to `Work orders`, `testing.T`, `counting`, `4. Control plane`, `log/slog.Logger`, `Server`, `control.go`, `StatusHeader`, `Handler`, `probe.Prober`, `Store`, `model.ListenerSpec`, `WO-03 Shared model, validation gate, secret type`, `proxy.Listener`, `reloader`, `sync.Mutex`, `newRig`, `newRecorder`, `Deps`, `net.Conn`, `Process`, `Keys`, `Operations`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.07142857142857142 - nodes in this community are weakly interconnected._
- **Why does `Dial()` connect `net.Conn` to `newRig`, `newRig`, `Backend`, `4. Control plane`, `WO-03 Shared model, validation gate, secret type`, `fakebroker/main_test.go`, `Boundaries`, `time.Duration`, `control.go`, `newHarness`, `proxy.Listener`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.023809523809523808 - nodes in this community are weakly interconnected._
- **Why does `Work orders` connect `Work orders` to `WO-03 Shared model, validation gate, secret type`, `4. Control plane`, `ResolveFiles`, `Backend`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05405405405405406 - nodes in this community are weakly interconnected._