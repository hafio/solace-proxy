# Graph Report - solace-proxy  (2026-12-22)

## Corpus Check
- 257 files · ~454,360 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 17 file(s) not represented in the graph (top: (none) 15, .golden 2)

## Summary
- 4084 nodes · 17658 edges · 168 communities (137 shown, 31 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 2784 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1f407438`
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
- newRig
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
- net/netip.Addr
- control.go
- archtest_test.go
- text
- runner
- VPNName
- instance
- env
- labcapture/store.go
- model.StatusHeader
- Boundaries
- Handler
- proxy/registry_test.go
- tag.yml
- NewFakeClock
- loader
- image
- SiteName
- context.Context
- Error
- relay_test.go
- probe.Prober
- binaries
- yaml_test.go
- rules_test.go
- net.TCPConn
- config-dr.yaml
- state.Store
- error.go
- validate/registry.go
- fakebroker.Node
- scenarios_dr_test.go
- Stopper
- newHarness
- lineLogger
- BindAddr
- site.go
- runRESTProbe
- newRig
- mut
- newForwarder
- 5.1 HA only
- SNIText
- model.ListenerSpec
- mustParse
- RefuseOutcome
- model.RouteOutcome
- wantErr
- testkit.FakeClock
- WO-03 Shared model, validation gate, secret type
- execResult
- TestEnumTexts
- Design
- time.Time
- One round
- stackFor
- sysinfo.go
- github.com/hafio/solace-proxy/internal/model.LogConnections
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
- .post
- bytes.Buffer
- io.Writer
- numbers.go
- Listen
- loader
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
- AllRejectReasons
- ResolveFiles
- net.Conn
- diff_test.go
- .Serve
- Keys
- 5.3 HA with DR
- run
- .Reset
- 5.8 The conflict hold
- 7. What these rules cost
- orderClock
- fakeInfo
- fakebroker/reply.go
- 3. How to read the timelines
- github.com/hafio/solace-proxy/internal/model.Snapshot
- Recorder
- How to add a metric id
- rig
- usageError
- Script
- .report
- counting
- health_test.go
- model.Ticker
- github.com/hafio/solace-proxy/internal/model.RoundResult
- time.Time
- asNet
- Config
- TestOperationsDocNamesEveryMetricAndReason
- github.com/hafio/solace-proxy/internal/model.Clock
- config/helpers_test.go
- Server
- 6. Data plane
- AllVPNValues
- stringEnum
- deadlineError
- denyAll
- nodeChanged
- peekFault
- beatSignal
- The state machine (`internal/state`)
- clockHandler
- rawDefault
- fileOps
- closeCounter
- rig
- TestSettingsEnumTexts
- labcapture/store_test.go
- TestR4CookieShapes
- TestEveryFieldHasARuleAndEveryRuleAField
- model.VPNEntry
- stuckResolver
- NewRegistry
- multiFlag
- failReader

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 83 edges
2. `instance` - 74 edges
3. `newPathRig()` - 69 edges
4. `NewFakeClock()` - 54 edges
5. `haSteady()` - 53 edges
6. `mut()` - 51 edges
7. `mustParse()` - 48 edges
8. `refuse()` - 47 edges
9. `newHarness()` - 46 edges
10. `Listen()` - 42 edges

## Surprising Connections (you probably didn't know these)
- `WO-12 Metrics, admin endpoint, logging` --references--> `instance`  [INFERRED]
  docs/plan/work-orders.md → internal/app/build.go
- `WO-08a SNI peek and route tables` --references--> `FuzzPeek()`  [INFERRED]
  docs/plan/work-orders.md → internal/proxy/peek_fuzz_test.go
- `WO-13a App wiring, startup, self-checks` --references--> `Run()`  [INFERRED]
  docs/plan/work-orders.md → internal/app/app.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `Boundaries` --references--> `counting`  [INFERRED]
  docs/architecture.md → internal/app/sources.go

## Import Cycles
- None detected.

## Communities (168 total, 31 thin omitted)

### Community 0 - "env"
Cohesion: 0.16
Nodes (19): steps, BUILD_TARGETS, GH_TOKEN, LATEST, REF, SHIP_IMAGE, SHIP_LIBRARY, TAG (+11 more)

### Community 1 - "Work orders"
Cohesion: 0.07
Nodes (27): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase F -- Integration, Phase G -- Roles, Phase H -- Artifacts (+19 more)

### Community 2 - "testing.T"
Cohesion: 0.02
Nodes (152): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), readDoc(), TestDocsArePlainASCII(), TestOperationsDocSaysWhatToDoAboutSourceDenied() (+144 more)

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

### Community 10 - "newRig"
Cohesion: 0.15
Nodes (24): startServing(), TestHeadAnswersLikeGetWithoutBody(), TestHeadOverTheWireHasNoBody(), TestHealthzFromHeartbeats(), TestMethodsOtherThanGetAndHeadAreRefused(), TestMetricsIsMounted(), TestOptionsStarIsRefused(), TestPprofOnlyWhenEnabled() (+16 more)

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
Cohesion: 0.23
Nodes (15): option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake(), TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(), TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg(), TestUserTimeoutDefaultIs10000msOnBothLegs() (+7 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.14
Nodes (20): badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret(), noContent(), TestErrorFormat() (+12 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.15
Nodes (7): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), Call, Op

### Community 22 - "time.Duration"
Cohesion: 0.13
Nodes (11): notifyClock, Figures, ReloadSpec, newNotifyClock(), TestKeepaliveUserTimeout(), nextAcceptBackoff(), TestNextAcceptBackoff(), legUserTimeout() (+3 more)

### Community 23 - "net/netip.Addr"
Cohesion: 0.07
Nodes (19): fakeResolver, resolver, newFakeResolver(), dialOrder(), addrs(), TestDialOrderPutsTheLastGoodAddressFirst(), listenerLimit(), reserve() (+11 more)

### Community 24 - "control.go"
Cohesion: 0.16
Nodes (6): errorDoc, healthDoc, readyDoc, status, step, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.11
Nodes (29): checkCase, row, scanResult, Architecture, How to add a package, Package map, The import test, checkCases() (+21 more)

### Community 26 - "text"
Cohesion: 0.20
Nodes (23): keyProblem, problemKind, rawAdmin, rawConfig, rawKeepalive, rawLeg, rawLimits, rawListener (+15 more)

### Community 27 - "runner"
Cohesion: 0.13
Nodes (14): TestStaleEndEventsAreIgnored(), kindIndex(), kinds(), newRunner(), TestSchedulerSkipsMissedTicks(), timeoutResult(), endEvent, flight (+6 more)

### Community 28 - "VPNName"
Cohesion: 0.13
Nodes (22): AllCrossChecks(), Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), StepCheck() (+14 more)

### Community 29 - "instance"
Cohesion: 0.07
Nodes (13): instance, readiness, step, Logs, Operations, Shutdown, Start, self-checks and stop, /status (+5 more)

### Community 30 - "env"
Cohesion: 0.08
Nodes (6): TestR6BackoffEnds(), newTLSConfig(), stalledNode(), countBeat, env, tlsConfig()

### Community 31 - "labcapture/store.go"
Cohesion: 0.23
Nodes (9): fileEntry, manifest, manifestNode, runFlags, session, stopEntry, newSession(), repeat() (+1 more)

### Community 32 - "model.StatusHeader"
Cohesion: 0.12
Nodes (7): fakeReady, fakeStatus, Startup, AllReloadResults(), Readiness, ReloadResult, ReloadStatus

### Community 33 - "Boundaries"
Cohesion: 0.10
Nodes (25): Process, gates, Boundaries, Error format, Loading and checking, 16. Engineering defaults chosen by the agent, Run(), start() (+17 more)

### Community 34 - "Handler"
Cohesion: 0.09
Nodes (14): sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), dialErrorReason(), TestDialErrorReason(), resetConn(), sniAttr(), TestSNIAttr() (+6 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.16
Nodes (39): dueAt(), admit(), ask(), checkCloses(), closedCount(), newSignalCtx(), newTestRegistry(), noViolations() (+31 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.06
Nodes (44): NewLogging(), TestNewLoggingRefusesBadInput(), TestPackagesThatAddTheirOwnComponentGetOneAttributePerLine(), TestTimeComesFromTheInjectedClockInUTC(), logLevel(), TestLogLevelMapping(), TestDelayOnADeadConnectionEnds(), TestCloseBeforeStart() (+36 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): env, DOCKERFILE, NO_COLOR, PLATFORMS, env, if, needs, outputs (+3 more)

### Community 40 - "SiteName"
Cohesion: 0.09
Nodes (17): AllSlots(), TestSlot(), TestSiteAndVPNViewCloneAreDeep(), ApplyStarting(), dial(), Earliest(), holdDeadline(), NodeOutcome() (+9 more)

### Community 41 - "context.Context"
Cohesion: 0.10
Nodes (28): utcTime(), BrokerText(), cutText(), TestBrokerText(), lookup(), stateOf(), xmlWhere(), checkCookie() (+20 more)

### Community 43 - "relay_test.go"
Cohesion: 0.20
Nodes (44): abort(), attached(), awaitArmed(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern() (+36 more)

### Community 44 - "probe.Prober"
Cohesion: 0.14
Nodes (7): loadCAPool(), parseCAPool(), TestCAFileIsADirectory(), TestCAFileErrors(), deref(), config, reloadReq

### Community 45 - "binaries"
Cohesion: 0.10
Nodes (21): if, needs, permissions, runs-on, strategy, needs, uses, permissions (+13 more)

### Community 46 - "yaml_test.go"
Cohesion: 0.13
Nodes (21): decoderText(), plain(), withProbes(), TestEmptyStringMeansNotSet(), TestNamesAreValidated(), TestProbeRanges(), TestFiguresFollowTheValuesInForce(), TestReportAtChangedValues() (+13 more)

### Community 47 - "rules_test.go"
Cohesion: 0.16
Nodes (37): addr(), fullSnapshot(), HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), TestR13Rule1FreshAnswers() (+29 more)

### Community 48 - "net.TCPConn"
Cohesion: 0.11
Nodes (13): fillUntilBlocked(), tcp(), panicAfterTheDial(), panicInTheDial(), TestRejectResetsCountsAndLogs(), streamCopy(), legUserTimeout(), setTCPOption() (+5 more)

### Community 49 - "config-dr.yaml"
Cohesion: 0.05
Nodes (41): admin, bind, group, listeners, allow_sources, backend_port, bind, name (+33 more)

### Community 50 - "state.Store"
Cohesion: 0.11
Nodes (22): What the store keeps, RouteIDs(), TestRouteIDs(), New(), routeSpecs(), siteNames(), heldPicture(), InHAConflict() (+14 more)

### Community 51 - "error.go"
Cohesion: 0.18
Nodes (19): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), newNameError(), safeByte() (+11 more)

### Community 52 - "validate/registry.go"
Cohesion: 0.26
Nodes (10): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), Check (+2 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.19
Nodes (8): Counts, Request, stack, credentialOK(), newRequest(), respond(), TestCredentialAlwaysComparesBoth(), executeResult()

### Community 54 - "scenarios_dr_test.go"
Cohesion: 0.04
Nodes (111): defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node() (+103 more)

### Community 55 - "Stopper"
Cohesion: 0.08
Nodes (26): Dial errors, Metrics, Refusal reasons, Reject reasons, closeFailed(), TestCloseFailed(), startStoppable(), AllCloseReasons() (+18 more)

### Community 56 - "newHarness"
Cohesion: 0.06
Nodes (64): NewVPN(), AllLocalStatuses(), CheckMoreCookie(), TestCheckMoreCookie(), harness, recordingServer, scriptedConn, syncBuf (+56 more)

### Community 58 - "BindAddr"
Cohesion: 0.11
Nodes (28): BackendMode, backendSpec, config, nodeSpec, BackendModes(), TestBackendModesList(), BindAddr(), TestBindAddr() (+20 more)

### Community 59 - "site.go"
Cohesion: 0.17
Nodes (24): Claims(), episodeConflict(), episodeQuiet(), freshAnswerer(), heldNode(), HoldRuns(), NextPrevious(), NextSettled() (+16 more)

### Community 60 - "runRESTProbe"
Cohesion: 0.10
Nodes (39): fetch(), credentials, labConfig, nodeConf, portConf, restRecord, sempConf, target (+31 more)

### Community 61 - "newRig"
Cohesion: 0.09
Nodes (37): rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestHeaderPadding(), TestOutOfRangeStatusAnswers500(), TestPagingLimitCookies() (+29 more)

### Community 62 - "mut"
Cohesion: 0.15
Nodes (28): TestSingleBrokerHAIsRefused(), mustParseGates(), mut(), refuse(), refuseGates(), clientHA(), TestARefusedAllowSourcesIsNotTheEmptyList(), TestBindsThatOpenOneSocketAreRefused() (+20 more)

### Community 63 - "newForwarder"
Cohesion: 0.14
Nodes (17): forwarder, errnoText(), familyName(), relay(), sameFamily(), newForwarder(), tcpAddr(), TestForwardDialFailureShowsErrno() (+9 more)

### Community 64 - "5.1 HA only"
Cohesion: 0.06
Nodes (31): 5.1 HA only, SC10 -- Failed node returns as standby, SC11 -- Both nodes down, SC12 -- Both nodes report active, SC13 -- Neither node reports active, SC14 -- Monitor node configured by mistake, SC15 -- SEMP down on the active node only, SC16 -- SEMP down on both nodes, no broker event (+23 more)

### Community 65 - "SNIText"
Cohesion: 0.11
Nodes (33): TestBeatsReturnsACopy(), SNIText(), TestSNIText(), TestR27Reload(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek() (+25 more)

### Community 66 - "model.ListenerSpec"
Cohesion: 0.06
Nodes (30): proxySettings(), byBind(), AllSNIActions(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), listenerSettings(), newRouteTable(), NewRouteTables(), NewRouteTableStore() (+22 more)

### Community 67 - "mustParse"
Cohesion: 0.12
Nodes (19): mustParse(), TestAConfigNeedsAListenerAndAnSNIBlockARoute(), TestAllowSources(), TestAWildcardAndAnotherAddressOnOnePortAreRefused(), TestBackendPortOverrides(), TestMultiActiveWithoutTransparentListenerWarnsOnce(), TestSNIDefault(), TestAdminRules() (+11 more)

### Community 68 - "RefuseOutcome"
Cohesion: 0.09
Nodes (26): TestHealthzDoesNotDependOnBrokers(), TestReadyzIgnoresRoutes(), routeID(), TestStatusInitialGolden(), TestReadinessNeedsBoundListenersAWarmUpAndNoDrain(), RefuseOutcome(), NewInitialSnapshot(), NewSnapshot() (+18 more)

### Community 69 - "model.RouteOutcome"
Cohesion: 0.17
Nodes (5): AllSourceModes(), AllTopologies(), RouteCounters, RouteStatus, SourceMode

### Community 70 - "wantErr"
Cohesion: 0.07
Nodes (49): How to add a validated field, 4. Go standard library (Go 1.27.5 source), TestEveryFieldIsDocumented(), AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), Key() (+41 more)

### Community 71 - "testkit.FakeClock"
Cohesion: 0.31
Nodes (4): drain(), entry, fakeTicker, fakeTimer

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.15
Nodes (9): 10. Security, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type, Admin surface (`internal/admin`), Logs (`internal/admin`, logging setup), Metrics (`internal/metrics`) (+1 more)

### Community 73 - "execResult"
Cohesion: 0.15
Nodes (13): reply, countRequest, countShow, countVPN, pageDoc, execResult, p1Doc, p2aDoc (+5 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.07
Nodes (19): AllActivities(), AllByteDirections(), AllModes(), AllNodeRoles(), AllOutcomeKinds(), AllProbeResults(), AllReadingKinds(), AllSamples() (+11 more)

### Community 75 - "Design"
Cohesion: 0.17
Nodes (11): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration, 5. Role-targeted listeners (H4) (+3 more)

### Community 76 - "time.Time"
Cohesion: 0.08
Nodes (11): TestNoSecretIsEchoed(), fullListeners(), nodeID(), NewHeartbeat(), TestHeartbeatConcurrentUse(), TestNodeViewCloneIsDeep(), TestRoundResultNode(), TestListenerSpecPortFor() (+3 more)

### Community 77 - "One round"
Cohesion: 0.11
Nodes (18): One round, RoleFromText(), TestRoleFromText(), TestNodeViewID(), OutageOf(), NewDebounce(), TestR8Sample(), FailedSample() (+10 more)

### Community 78 - "stackFor"
Cohesion: 0.29
Nodes (11): Announcement(), ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost() (+3 more)

### Community 79 - "sysinfo.go"
Cohesion: 0.09
Nodes (27): goodSys(), fdLimit(), openPipe(), osFdLimit(), osPipe(), osPortRange(), osSomaxconn(), pipeProbe() (+19 more)

### Community 80 - "github.com/hafio/solace-proxy/internal/model.LogConnections"
Cohesion: 0.22
Nodes (7): LogConfig, LogSpec, checkConnections(), TestEachLogConnectionsModeIsAccepted(), AllLogConnections(), rejectLevel(), TestRejectLevel()

### Community 81 - "time.Time"
Cohesion: 0.13
Nodes (34): addressesDoc, countersDoc, fakeListeners, holdDoc, listenerDoc, nodeDoc, outageClassDoc, outageDoc (+26 more)

### Community 82 - "newPathRig"
Cohesion: 0.09
Nodes (51): DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails(), TestDialRefusedByTheNode() (+43 more)

### Community 83 - "env"
Cohesion: 0.11
Nodes (15): env, fakeRaw, optCall, optionSetter, output, recordSetter, transparentOptions, platformTransparent() (+7 more)

### Community 87 - "secret_test.go"
Cohesion: 0.20
Nodes (7): newCredStore(), TestSecretZeroValue(), credHash, credStore, embeds, exported, hidden

### Community 88 - "config-ha.yaml"
Cohesion: 0.08
Nodes (25): admin, bind, group, listeners, backend_port, bind, name, protocol (+17 more)

### Community 89 - "fixture"
Cohesion: 0.16
Nodes (9): hasLog(), orDash(), pairText(), parseResult(), siteKey(), checkInvariants(), fixture, nodeIn (+1 more)

### Community 90 - "config-dr-mixed.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 91 - "proxy.Listener"
Cohesion: 0.12
Nodes (25): StartListener(), awaitLog(), closeWithin(), joinWithin(), listenerOptions(), newFakeSocket(), newServed(), panicStorm() (+17 more)

### Community 92 - "config-dr-single.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 93 - "5. Scenarios"
Cohesion: 0.11
Nodes (18): 5.4 HA with DR on one site only, 5.5 Several replicas, 5.6 Routes that target a standby node or the standby site, 5.7 Added scenarios, 5.9 Positive confirmation, 5. Scenarios, SC52 -- Slot availability, SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted (+10 more)

### Community 94 - ".post"
Cohesion: 0.25
Nodes (7): capturer, exchange, masker, nodeClient, cookieOf(), storedHeaders(), xmlText()

### Community 95 - "bytes.Buffer"
Cohesion: 0.10
Nodes (5): syncBuf, syncBuffer, syncBuffer, addrCache, lockedBuffer

### Community 96 - "io.Writer"
Cohesion: 0.12
Nodes (29): checkConfig(), complain(), configFlag(), execute(), healthcheck(), main(), osEnv(), printLine() (+21 more)

### Community 97 - "numbers.go"
Cohesion: 0.13
Nodes (19): Bool(), Duration(), Enum(), fmtDuration(), Int(), intValue(), Port(), portValue() (+11 more)

### Community 98 - "Listen"
Cohesion: 0.05
Nodes (69): live, rig, osListen(), NewBackend(), startBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart(), TestBackendCloseDropsConnections() (+61 more)

### Community 99 - "loader"
Cohesion: 0.21
Nodes (8): refs, socketKey(), structErr(), NewError(), TestErrorFormat(), TestErrorIsTyped(), TestErrorShown(), TestHostileInputInFieldPath()

### Community 100 - "model.BuildInfo"
Cohesion: 0.40
Nodes (3): TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue()

### Community 101 - "newRig"
Cohesion: 0.07
Nodes (56): get(), newRig(), testCAPEM(), withConfig(), routeStates(), TestReadinessTurnsToDrainingOnStop(), TestReadyStaysTrueWhileEveryRouteRefuses(), TestReadyzFollowsTheWarmUp() (+48 more)

### Community 102 - "Backend"
Cohesion: 0.16
Nodes (3): Backend, countListener, failingListener

### Community 103 - "5.2 DR only"
Cohesion: 0.14
Nodes (14): 5.2 DR only, SC31 -- Steady state, mixed roles, SC32 -- Controlled switchover of one VPN, SC33 -- Switchover of all VPNs, SC34 -- Active site lost, nobody promotes yet; then B is promoted, SC35 -- Failed site returns still active, SC36 -- Promotion before demotion, SC37 -- VPN shut down at the active site (+6 more)

### Community 104 - "4. The rules in plain words"
Cohesion: 0.15
Nodes (13): 4.1 Rounds and requests, 4.2 The node, 4.3.1 Choosing the target, 4.3.2 The hold of a silent target, 4.3.3 Positive confirmation, 4.3.4 Two active nodes: the conflict hold, 4.3 The site, 4.4 The VPN value and the DR decision (+5 more)

### Community 105 - "newRecorder"
Cohesion: 0.17
Nodes (16): NewRegistry(), formatBound(), hasSample(), newRecorder(), scrape(), TestBrokerTextNeverBecomesALabelValue(), TestConcurrentRecording(), TestForget() (+8 more)

### Community 107 - "solace-proxy -- behaviour and scenarios"
Cohesion: 0.17
Nodes (11): 1. Summary, 2.1 The settings these rules use, 2.2 Figures that follow from the settings, 2. Settings and timings, 6. How long things take, 8. Decisions behind this behaviour, 9.1 Agent defaults the human may overrule, 9.2 Not verified on a broker (+3 more)

### Community 108 - ".gauges"
Cohesion: 0.07
Nodes (20): AllVerdicts(), checkEnum(), TestVerdictLabel(), verdictLabels(), TestRouteOutcomeState(), AllRefusalReasons(), TestReasonTexts(), TestRefusalReasonValid() (+12 more)

### Community 109 - "withheld"
Cohesion: 0.21
Nodes (10): decode(), lint(), lossy(), notYAML(), parse(), yamlProblem(), yamlProblems(), vpnErr() (+2 more)

### Community 110 - "Deps"
Cohesion: 0.22
Nodes (7): Deps, fakeHeartbeats, beats, 11. Module boundaries and style, HeartbeatSource, ReadinessSource, StatusSource

### Community 112 - "ResolveFiles"
Cohesion: 0.21
Nodes (10): Files, Phase C -- Configuration, WO-06 Config schema, strict parse, check-config, ResolveFiles(), caPEM(), fakeReader(), TestOSReaderReadsRealFiles(), TestResolveFilesReadsCredentialsAndCA() (+2 more)

### Community 113 - "net.Conn"
Cohesion: 0.06
Nodes (18): noDial, recDialer, redirectDial, DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), NewDialer(), newScriptDialer(), fakeDialer (+10 more)

### Community 114 - "diff_test.go"
Cohesion: 0.27
Nodes (10): Delta, WO-14 Hot reload, Diff(), TestDiffBindAddedAndRemoved(), TestDiffNoChangeIsEmpty(), TestDiffRespellingABindIsARemovalAndAnAddition(), TestDiffRestartKeys(), TestDiffSameBindIsATableChange() (+2 more)

### Community 115 - ".Serve"
Cohesion: 0.40
Nodes (4): Phase D -- Data plane, WO-07 Relay, registry, limits, WO-08a SNI peek and route tables, WO-08b Listeners, accept path, dial

### Community 116 - "Keys"
Cohesion: 0.15
Nodes (12): Configuration, Deployment shapes, Keys, Limits, keepalive, admin, log, reload, shutdown, Listeners, Probes, Resolution and transparent topology, Sites and nodes (+4 more)

### Community 117 - "5.3 HA with DR"
Cohesion: 0.22
Nodes (9): 5.3 HA with DR, SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady, SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby, SC46 -- HA failover on the standby site (b1 to b2), SC47 -- HA failover and DR switch at the same time, SC48 -- SEMP lost on the HA-active node of the active site only, SC49 -- SEMP lost on both nodes of one site, or on all four nodes, SC50 -- No HA-active node at a site (+1 more)

### Community 118 - "run"
Cohesion: 0.05
Nodes (68): failFS, modeFunc, scrubber, scrubClass, scrubKey, scrubMap, TestForwardFlagErrors(), TestForwardFlagsReachTheHook() (+60 more)

### Community 120 - "5.8 The conflict hold"
Cohesion: 0.22
Nodes (9): 5.8 The conflict hold, SC63 -- An overlap that clears inside the hold, SC64 -- A conflict that comes and goes: one hold per episode, SC65 -- Proxy start or replica restart during a conflict, SC66 -- Both nodes of a conflict go unread, SC67 -- The claimer goes unread, SC68 -- The held node goes unread, SC69 -- An HA conflict and a DR conflict at once (+1 more)

### Community 121 - "7. What these rules cost"
Cohesion: 0.22
Nodes (9): 7.1 The 15 s hold, 7.2 SEMP is the only role signal, 7.3 H39: SEMP must answer within 3 s, and a miss is two rounds, 7.4 H38 and H40: two active nodes, and SEMP that is unreliable, 7.5 H34: what the conflict hold costs, 7.6 H41: who is refused at once, 7.7 Several replicas, 7.8 Other costs the specification lists (+1 more)

### Community 122 - "orderClock"
Cohesion: 0.25
Nodes (4): lastBefore(), TestTickerOriginIsTakenFirst(), orderClock, orderTicker

### Community 124 - "fakebroker/reply.go"
Cohesion: 0.22
Nodes (14): VPN, logBuffer, boolText(), cookieXML(), elem(), esc(), executeOK(), goodCookie() (+6 more)

### Community 125 - "3. How to read the timelines"
Cohesion: 0.29
Nodes (7): 3.1 What the proxy asks, 3.2 Samples, node states, site results, VPN values, 3.3 What a route does with them, 3.4 The cell notation in the scenario tables, 3.5 The refusal reasons, 3.6 What "refused", "held" and "dialled" mean for a client, 3. How to read the timelines

### Community 127 - "Recorder"
Cohesion: 0.22
Nodes (5): pick(), ours(), TestBadCallsAreDroppedNotPanics(), unknownID(), series

### Community 128 - "How to add a metric id"
Cohesion: 0.16
Nodes (20): How to add a metric id, New(), labelsFor(), AllProbeKinds(), labelValues(), CounterDefs(), GaugeDefs(), HistogramDefs() (+12 more)

### Community 131 - "Script"
Cohesion: 0.12
Nodes (13): Auth, controller, controlRequest, controlVPN, Failure, Redundancy, Script, TestRedundancyReplies() (+5 more)

### Community 132 - ".report"
Cohesion: 0.22
Nodes (6): recConn, sniServer, abort(), firstRecord(), TestFirstRecord(), TestRecConnKeepsAtMostMaxHello()

### Community 133 - "counting"
Cohesion: 0.27
Nodes (3): counting, statusSource, panicRecorder

### Community 134 - "health_test.go"
Cohesion: 0.29
Nodes (11): Health, healthRig, Healthcheck(), osGet(), readyURL(), newHealthRig(), TestHealthcheckAsksReadyzOnTheAdminAddress(), TestHealthcheckFailures() (+3 more)

### Community 135 - "model.Ticker"
Cohesion: 0.20
Nodes (3): TestHeartbeatKeepsTheMonotonicReading(), stepClock, systemClock

### Community 137 - "time.Time"
Cohesion: 0.08
Nodes (7): listenerThatFails, brokenSocket, TestPeekRecorder(), addrConn, addrConn, peekRecorder, peekScriptConn

### Community 138 - "asNet"
Cohesion: 0.22
Nodes (7): asNet(), TestErrorClassification(), TestIsRefusedIsECONNREFUSED(), TestResetBeforeHalfCloseIsENOTCONN(), asNet(), TestErrorClassification(), TestIsRefusedIsWSAECONNREFUSED()

### Community 139 - "Config"
Cohesion: 0.10
Nodes (12): AdminSpec, ShutdownSpec, Site, probeSettings(), stateSettings(), reachable(), TestReachableConnections(), count() (+4 more)

### Community 140 - "TestOperationsDocNamesEveryMetricAndReason"
Cohesion: 0.24
Nodes (11): TestOperationsDocNamesEveryMetricAndReason(), readGolden(), recordAll(), TestEveryDefinitionIsRegistered(), TestLabelValueListsGolden(), TestMetricNamesGolden(), CounterIDs(), GaugeIDs() (+3 more)

### Community 141 - "github.com/hafio/solace-proxy/internal/model.Clock"
Cohesion: 0.13
Nodes (7): queue, newHandler(), boolGauge(), Deps, HandlerOptions, ListenerOptions, Deps

### Community 142 - "config/helpers_test.go"
Cohesion: 0.25
Nodes (8): indent(), withSemp(), TestSempPortAndSchemeDefaults(), TestSempTimeoutBound(), TestWarningsAndOptIns(), TestReportListsOptInsAndWarnings(), TestRemovedKeysAreRefusedAsUnknown(), TestUnknownKeysAreRefused()

### Community 143 - "Server"
Cohesion: 0.26
Nodes (5): New(), pprofHandler(), TestNewRejectsMissingDependencies(), writeJSON(), abort()

### Community 144 - "6. Data plane"
Cohesion: 0.25
Nodes (8): 6.1 Connection path, 6.2 Listeners and accept, 6.3 SNI peek, 6.4 Dial and relay, 6.5 Registry and limits, 6.6 What the operator must know, 6.7 Transparent mode (H15), 6. Data plane

### Community 145 - "AllVPNValues"
Cohesion: 0.25
Nodes (4): AllVPNValues(), lowerHyphen(), TestVPNValueLabel(), valueLabels()

### Community 152 - "The state machine (`internal/state`)"
Cohesion: 0.29
Nodes (6): Checks, logs and metrics, Driving the store, How to change a rule, Reload, The state machine (`internal/state`), TestStoreInvariants()

### Community 155 - "fileOps"
Cohesion: 0.20
Nodes (8): fakeFile, fileOps, osFileOps(), readBounded(), ReadFile(), opsFor(), TestReadBoundedRefusals(), TestReadFileOnTheRealFileSystem()

### Community 159 - "TestSettingsEnumTexts"
Cohesion: 0.14
Nodes (7): AllFdChecks(), AllProtocols(), AllSempSchemes(), TestSettingsEnumTexts(), FdCheck, ProbeSpec, Protocol

### Community 160 - "labcapture/store_test.go"
Cohesion: 0.70
Nodes (4): repeatStep, driveRepeat(), TestRepeatEndsWhenASlowRunPassesTheEnd(), TestRepeatNumbersARunByItsTickAndDropsTheTicksOfASlowRun()

### Community 161 - "TestR4CookieShapes"
Cohesion: 0.50
Nodes (4): CookieShape, Paging, CookieShapes(), TestR4CookieShapes()

### Community 162 - "TestEveryFieldHasARuleAndEveryRuleAField"
Cohesion: 0.50
Nodes (3): diffKeys(), fieldKeys(), TestEveryFieldHasARuleAndEveryRuleAField()

### Community 163 - "model.VPNEntry"
Cohesion: 0.32
Nodes (5): TestDuplicateNodeAndVPNInSettings(), newVPNAcc(), newVPNSet(), vpnAcc, vpnSet

### Community 167 - "NewRegistry"
Cohesion: 0.21
Nodes (4): NewRegistry(), TestNewRegistryChecksItsOptions(), logLimiter, RegistryOptions

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 665 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **31 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `rawDefault` connect `rawDefault` to `text`, `loader`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.07142857142857142 - nodes in this community are weakly interconnected._
- **Why does `Dial()` connect `Listen` to `4. Control plane`, `WO-03 Shared model, validation gate, secret type`, `newRig`, `stackFor`, `net.Conn`, `.Serve`, `time.Duration`, `control.go`, `newHarness`, `proxy.Listener`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.0240078392944635 - nodes in this community are weakly interconnected._
- **Why does `instance` connect `instance` to `Work orders`, `testing.T`, `counting`, `4. Control plane`, `Config`, `github.com/hafio/solace-proxy/internal/model.Clock`, `Server`, `control.go`, `model.StatusHeader`, `Boundaries`, `Handler`, `NewFakeClock`, `NewRegistry`, `probe.Prober`, `Stopper`, `lineLogger`, `model.ListenerSpec`, `WO-03 Shared model, validation gate, secret type`, `Design`, `time.Time`, `newPathRig`, `Listen`, `newRig`, `Deps`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05405405405405406 - nodes in this community are weakly interconnected._