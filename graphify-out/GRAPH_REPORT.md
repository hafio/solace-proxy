# Graph Report - solace-proxy  (2026-12-23)

## Corpus Check
- 268 files · ~499,711 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 17 file(s) not represented in the graph (top: (none) 15, .golden 2)

## Summary
- 4476 nodes · 20243 edges · 179 communities (154 shown, 25 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 3377 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `77e1c998`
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
- testing.T
- testkit.Recorder
- time.Duration
- sync.Mutex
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
- One round
- context.Context
- Error
- relay_test.go
- probe.Prober
- binaries
- newScrubber
- SiteResult
- harness
- config-dr.yaml
- Store
- error.go
- validate/registry.go
- fakebroker.Node
- scenarios_dr_test.go
- Stopper
- newHarness
- .T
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
- .commitReload
- time.Time
- fakebroker/main_test.go
- sysinfo.go
- fakebroker.Node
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
- github.com/hafio/solace-proxy/internal/model.DialSpec
- io.Writer
- parseRunFlags
- NewFakeClock
- DefaultTarget
- model.BuildInfo
- newRig
- fakebroker.Backend
- 5.2 DR only
- 4. The rules in plain words
- newRecorder
- brokenWriter
- solace-proxy -- behaviour and scenarios
- AllVerdicts
- withheld
- Deps
- net.Conn
- orderClock
- Process
- net/netip.Addr
- Boundaries
- Keys
- 5.3 HA with DR
- config_test.go
- await
- 5.8 The conflict hold
- 7. What these rules cost
- runRESTProbe
- Operations
- fakebroker/reply.go
- 3. How to read the timelines
- net.TCPConn
- Recorder
- How to add a metric id
- startHarness
- usageError
- Script
- TestPeekRecorder
- counting
- health_test.go
- model.Ticker
- github.com/hafio/solace-proxy/internal/model.RoundResult
- SocketsConflict
- VPNResult
- Config
- model.RouteOutcome
- log/slog.Logger
- RefuseOutcome
- Server
- model.ProbeKind
- .fail
- stringEnum
- deadlineError
- denyAll
- nodeChanged
- peekFault
- failFS
- RoleFromText
- awaitArmed
- timeoutErr
- fileOps
- closeCounter
- intValue
- NewRecorder
- TestSettingsEnumTexts
- How to add a metric id
- fullSnapshot
- NewInitialSnapshot
- mustParseGates
- config/helpers_test.go
- 6. Data plane
- NewHeartbeat
- VPNEntry
- rig
- multiFlag
- TestResolveFilesReadsCredentialsAndCA
- TestPeekStandardLibraryParsing
- rig
- failReader
- .Serve
- ReferencedFiles
- Phase J -- Transparent mode (H15)
- asNet
- CookieShape

## God Nodes (most connected - your core abstractions)
1. `instance` - 103 edges
2. `newEnv()` - 93 edges
3. `harness` - 71 edges
4. `newPathRig()` - 71 edges
5. `newRig()` - 56 edges
6. `NewFakeClock()` - 56 edges
7. `haSteady()` - 54 edges
8. `mut()` - 51 edges
9. `mustParse()` - 50 edges
10. `Listen()` - 48 edges

## Surprising Connections (you probably didn't know these)
- `Logs` --references--> `instance`  [INFERRED]
  docs/operations.md → internal/app/build.go
- `Driving the store` --references--> `Settings`  [INFERRED]
  docs/architecture.md → internal/state/store.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `WO-08a SNI peek and route tables` --references--> `FuzzPeek()`  [INFERRED]
  docs/plan/work-orders.md → internal/proxy/peek_fuzz_test.go
- `Boundaries` --references--> `counting`  [INFERRED]
  docs/architecture.md → internal/app/sources.go

## Import Cycles
- None detected.

## Communities (179 total, 25 thin omitted)

### Community 0 - "env"
Cohesion: 0.16
Nodes (19): steps, BUILD_TARGETS, GH_TOKEN, LATEST, REF, SHIP_IMAGE, SHIP_LIBRARY, TAG (+11 more)

### Community 1 - "Work orders"
Cohesion: 0.10
Nodes (20): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase G -- Roles, Phase H -- Artifacts, Phase I -- Scale (+12 more)

### Community 2 - "testing.T"
Cohesion: 0.04
Nodes (87): NewVPN(), contains(), indexOf(), TestCredStoreErrors(), TestR6AuthBackoffSchedule(), TestR6BackoffEnds(), TestR6EitherKindBacksOffBoth(), TestR6ReloadSendsTheRotatedCredential() (+79 more)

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
Cohesion: 0.14
Nodes (18): 4.10 Data model, 4.11 Consistency checks (R4, R18), 4.12 Rule map, 4.1 Probes, 4.2 Probe rounds, 4.3 Node sample (R8, R11, R12), 4.4 Debounce (R10), 4.5 Site HA resolution (R13 to R15, R17, R26) (+10 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "NodeSpec"
Cohesion: 0.15
Nodes (7): AllSempSchemes(), deref(), SempScheme, SempSpec, TLSSpec, vpnListXML, vpnXML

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
Cohesion: 0.15
Nodes (17): KeepAliveConfig(), option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake(), TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(), TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg() (+9 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "testing.T"
Cohesion: 0.03
Nodes (127): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), readDoc(), TestDocsArePlainASCII(), TestOperationsDocSaysWhatToDoAboutSourceDenied() (+119 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.16
Nodes (7): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), Call, Op

### Community 22 - "time.Duration"
Cohesion: 0.11
Nodes (17): notifyClock, armedTimer, stepClock, TestKeepaliveUserTimeout(), legUserTimeout(), setTCPOption(), SetUserTimeout(), TestSetUserTimeoutReportsASocketItCannotReach() (+9 more)

### Community 23 - "sync.Mutex"
Cohesion: 0.06
Nodes (15): syncBuf, syncBuffer, syncBuffer, ftSNILog, listenerLimit(), NewRegistry(), output, Admission (+7 more)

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
Cohesion: 0.13
Nodes (11): kindIndex(), kinds(), newRunner(), timeoutResult(), endEvent, flight, nodeState, openRound (+3 more)

### Community 28 - "VPNName"
Cohesion: 0.18
Nodes (19): TestNodeViewID(), Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), OutageOf() (+11 more)

### Community 29 - "instance"
Cohesion: 0.07
Nodes (17): instance, rig, step, Phase F -- Integration, WO-12 Metrics, admin endpoint, logging, WO-13a App wiring, startup, self-checks, WO-13b Shutdown and drain, WO-15 Integration suite (+9 more)

### Community 30 - "env"
Cohesion: 0.08
Nodes (9): Site, newReqState(), defaultProbes(), shorterTimeout(), slowInterval(), ProbeSpec, env, lockedBuffer (+1 more)

### Community 31 - "scrub_test.go"
Cohesion: 0.09
Nodes (45): syncBuf, newOneConnListener(), TestForwardFlagErrors(), TestForwardFlagsReachTheHook(), TestForwardTransparentSetupAndListenErrors(), listenerFor(), waitFor(), writeTestFile() (+37 more)

### Community 32 - "StatusHeader"
Cohesion: 0.16
Nodes (6): fakeReady, fakeStatus, AllReloadResults(), Readiness, ReloadResult, StatusSource

### Community 33 - "yaml_test.go"
Cohesion: 0.13
Nodes (21): plain(), withProbes(), TestEmptyStringMeansNotSet(), TestNamesAreValidated(), TestProbeRanges(), TestFiguresFollowTheValuesInForce(), TestReportAtChangedValues(), oneProblem() (+13 more)

### Community 34 - "Handler"
Cohesion: 0.07
Nodes (18): Deps, reserve(), resetConn(), sniAttr(), TestSNIAttr(), env, countBeat, Deps (+10 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.22
Nodes (29): admit(), ask(), newSignalCtx(), newTestRegistry(), noViolations(), openGauge(), refused(), startWait() (+21 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "mustParse"
Cohesion: 0.11
Nodes (22): WO-14 Hot reload, byBind(), Diff(), TestDiffBindAddedAndRemoved(), TestDiffNoChangeIsEmpty(), TestDiffReorderedListenersIsEmpty(), TestDiffRespellingABindIsARemovalAndAnAddition(), TestDiffRestartKeys() (+14 more)

### Community 38 - "loader"
Cohesion: 0.16
Nodes (6): loader, named, refs, structErr(), vpnErr(), count()

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): env, DOCKERFILE, NO_COLOR, PLATFORMS, env, if, needs, outputs (+3 more)

### Community 40 - "One round"
Cohesion: 0.10
Nodes (16): One round, AllSlots(), TestSlot(), ApplyStarting(), dial(), Earliest(), holdDeadline(), NodeOutcome() (+8 more)

### Community 41 - "context.Context"
Cohesion: 0.10
Nodes (24): utcTime(), BrokerText(), TestBrokerText(), stateOf(), xmlWhere(), checkCookie(), cookieLeaf(), TestSmallTypesAndErrors() (+16 more)

### Community 43 - "relay_test.go"
Cohesion: 0.22
Nodes (40): abort(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern(), result(), startRelay() (+32 more)

### Community 44 - "probe.Prober"
Cohesion: 0.09
Nodes (11): options, loadCAPool(), newTLSConfig(), parseCAPool(), TestCAFileErrors(), latest(), config, dnsName (+3 more)

### Community 45 - "binaries"
Cohesion: 0.10
Nodes (21): if, needs, permissions, runs-on, strategy, needs, uses, permissions (+13 more)

### Community 46 - "newScrubber"
Cohesion: 0.14
Nodes (22): scrubber, scrubClass, scrubKey, scrubMap, addressReplacement(), asciiLower(), checkDisjoint(), checkOutEmpty() (+14 more)

### Community 47 - "SiteResult"
Cohesion: 0.11
Nodes (51): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), NewDebounce(), TestR13Rule1FreshAnswers(), activeA() (+43 more)

### Community 48 - "harness"
Cohesion: 0.08
Nodes (7): harness, logBuffer, reqKey, tickBefore, appListen(), booked(), scAuditAtB()

### Community 49 - "config-dr.yaml"
Cohesion: 0.05
Nodes (41): admin, bind, group, listeners, allow_sources, backend_port, bind, name (+33 more)

### Community 50 - "Store"
Cohesion: 0.11
Nodes (20): 16. Engineering defaults chosen by the agent, TestStateTexts(), TestVPNStatesExcludeRouteOnlyReasons(), RouteIDs(), AllRouteStates(), AllSiteStates(), AllVPNStates(), HoldRuns() (+12 more)

### Community 51 - "error.go"
Cohesion: 0.11
Nodes (31): config, BindAddr(), TestBindAddr(), cleanField(), echoName(), echoSafe(), isDigit(), isLower() (+23 more)

### Community 52 - "validate/registry.go"
Cohesion: 0.10
Nodes (30): How to add a validated field, diffKeys(), fieldKeys(), TestEveryFieldHasARuleAndEveryRuleAField(), TestEveryFieldIsDocumented(), Key(), TestKey(), buildRules() (+22 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.29
Nodes (6): Request, abort(), credentialOK(), newRequest(), respond(), TestCredentialAlwaysComparesBoth()

### Community 54 - "scenarios_dr_test.go"
Cohesion: 0.07
Nodes (65): defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node() (+57 more)

### Community 55 - "Stopper"
Cohesion: 0.11
Nodes (19): Dial errors, Metrics, Refusal reasons, Reject reasons, closeFailed(), TestCloseFailed(), startStoppable(), AllCloseReasons() (+11 more)

### Community 56 - "newHarness"
Cohesion: 0.07
Nodes (54): waitFor(), harness, recordingServer, newRecordingServer(), okReply(), plantCredentials(), TestCaptureCountForm(), TestCaptureCountRefusedBeforeAnyRequest() (+46 more)

### Community 57 - ".T"
Cohesion: 0.20
Nodes (32): scDR(), scHeldUntil(), scResult(), scStartDR(), scValues(), TestIntegrationDRAsymmetricGroup(), TestIntegrationDROneNodePerSite(), TestIntegrationSC32() (+24 more)

### Community 58 - "Snapshot"
Cohesion: 0.08
Nodes (12): TestSiteAndVPNViewCloneAreDeep(), TestStoreSnapshotImmutability(), SiteName(), TestSiteName(), VPNName(), CheckView, Round, RouteView (+4 more)

### Community 59 - "model.ListenerSpec"
Cohesion: 0.20
Nodes (19): RouteSpecs(), TestRouteIDs(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), NewRouteTables(), NewRouteTableStore(), ordersRef(), routePlainListener(), routeTableFor() (+11 more)

### Community 60 - "runRESTProbe"
Cohesion: 0.13
Nodes (20): capturer, credentials, exchange, masker, nodeClient, restRecord, cookieOf(), doPost() (+12 more)

### Community 61 - "newRig"
Cohesion: 0.09
Nodes (40): VPN, rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestHeaderPadding(), TestOutOfRangeStatusAnswers500() (+32 more)

### Community 62 - "mut"
Cohesion: 0.18
Nodes (19): TestSingleBrokerHAIsRefused(), mut(), refuse(), TestAConfigNeedsAListenerAndAnSNIBlockARoute(), TestAllowSources(), TestAWildcardAndAnotherAddressOnOnePortAreRefused(), TestDRNeedsExactlyOneRoutingChoice(), TestHAHasNoVPNAndNoSNI() (+11 more)

### Community 63 - "newForwarder"
Cohesion: 0.21
Nodes (12): oneConnListener, newForwarder(), tcpAddr(), TestForwardDialFailureShowsErrno(), TestForwardPlainDialsWithoutSourceOrHook(), TestForwardTransparentChecksTheClientBeforeLookingUp(), TestForwardTransparentPeerNotIPAndPort(), TestForwardTransparentRefusesBeforeAnyDial() (+4 more)

### Community 64 - "5.1 HA only"
Cohesion: 0.06
Nodes (31): 5.1 HA only, SC10 -- Failed node returns as standby, SC11 -- Both nodes down, SC12 -- Both nodes report active, SC13 -- Neither node reports active, SC14 -- Monitor node configured by mistake, SC15 -- SEMP down on the active node only, SC16 -- SEMP down on both nodes, no broker event (+23 more)

### Community 65 - "SNIText"
Cohesion: 0.14
Nodes (26): cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck() (+18 more)

### Community 66 - "RouteTable"
Cohesion: 0.10
Nodes (13): TestListenerSpecPortFor(), listenerSettings(), newRouteTable(), routeTablesOrEmpty(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower() (+5 more)

### Community 67 - "labcapture/store.go"
Cohesion: 0.26
Nodes (9): fileEntry, manifest, manifestNode, runFlags, session, stopEntry, newSession(), repeat() (+1 more)

### Community 68 - "newRig"
Cohesion: 0.15
Nodes (22): New(), TestHeadAnswersLikeGetWithoutBody(), TestHealthzDoesNotDependOnBrokers(), TestHealthzFromHeartbeats(), TestMethodsOtherThanGetAndHeadAreRefused(), TestMetricsIsMounted(), TestNewRejectsMissingDependencies(), TestPprofOnlyWhenEnabled() (+14 more)

### Community 69 - "model.RouteOutcome"
Cohesion: 0.15
Nodes (5): AllSourceModes(), AllTopologies(), RouteCounters, RouteStatus, SourceMode

### Community 70 - "wantErr"
Cohesion: 0.07
Nodes (43): 4. Go standard library (Go 1.27.5 source), AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), errOf(), grammars(), hostileValues() (+35 more)

### Community 71 - "testkit.FakeClock"
Cohesion: 0.17
Nodes (6): drain(), systemTicker, systemTimer, entry, fakeTicker, fakeTimer

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.14
Nodes (9): 10. Security, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type, Admin surface (`internal/admin`), Logs (`internal/admin`, logging setup), Metrics (`internal/metrics`) (+1 more)

### Community 73 - "execResult"
Cohesion: 0.18
Nodes (11): reply, countRequest, countShow, countVPN, pageDoc, execResult, p1Doc, p2aDoc (+3 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.07
Nodes (16): AllActivities(), AllByteDirections(), AllCrossChecks(), AllModes(), AllProbeResults(), AllReadingKinds(), AllSamples(), AllSiteResultKinds() (+8 more)

### Community 75 - "Design"
Cohesion: 0.17
Nodes (11): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 5. Role-targeted listeners (H4), 7. Hot reload (H11) (+3 more)

### Community 76 - ".commitReload"
Cohesion: 0.13
Nodes (11): candidate, lineLogger, loaded, prepared, queue, stateSettings(), bindConflicts(), logConfig() (+3 more)

### Community 77 - "time.Time"
Cohesion: 0.06
Nodes (32): nodeAddr(), nodeResult(), TestNodeViewCloneIsDeep(), reading(), TestR20ReadingValue(), TestR29KeptReadings(), TestR4VPNList(), OwnActivity() (+24 more)

### Community 78 - "fakebroker/main_test.go"
Cohesion: 0.21
Nodes (13): nodeSpec, ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost() (+5 more)

### Community 79 - "sysinfo.go"
Cohesion: 0.09
Nodes (26): goodSys(), fdLimit(), openPipe(), osFdLimit(), osPipe(), osPortRange(), osSomaxconn(), pipeProbe() (+18 more)

### Community 80 - "fakebroker.Node"
Cohesion: 0.14
Nodes (4): Auth, countListener, stack, authFrom()

### Community 81 - "time.Time"
Cohesion: 0.08
Nodes (33): addressesDoc, countersDoc, holdDoc, listenerDoc, nodeDoc, outageClassDoc, outageDoc, outcomeDoc (+25 more)

### Community 82 - "newPathRig"
Cohesion: 0.09
Nodes (56): siteStatus, status, vpnStatus, DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails() (+48 more)

### Community 83 - "env"
Cohesion: 0.14
Nodes (13): fakeRaw, optCall, optionSetter, recordSetter, transparentOptions, platformTransparent(), setsockoptInt(), TestSetsockoptInt() (+5 more)

### Community 87 - "secret_test.go"
Cohesion: 0.18
Nodes (8): newCredStore(), flakyLoad(), TestSecretZeroValue(), credHash, credStore, embeds, exported, hidden

### Community 88 - "config-ha.yaml"
Cohesion: 0.08
Nodes (25): admin, bind, group, listeners, backend_port, bind, name, protocol (+17 more)

### Community 89 - "fixture"
Cohesion: 0.12
Nodes (15): How to change a rule, hasLog(), orDash(), pairText(), parseResult(), siteKey(), checkInvariants(), checkRoundInvariants() (+7 more)

### Community 90 - "config-dr-mixed.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 91 - "proxy.Listener"
Cohesion: 0.10
Nodes (39): newNotifyClock(), NewSystemClock(), TestSystemClock(), newStuckResolver(), Listen(), NewListener(), nextAcceptBackoff(), StartListener() (+31 more)

### Community 92 - "config-dr-single.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 93 - "5. Scenarios"
Cohesion: 0.11
Nodes (18): 5.4 HA with DR on one site only, 5.5 Several replicas, 5.6 Routes that target a standby node or the standby site, 5.7 Added scenarios, 5.9 Positive confirmation, 5. Scenarios, SC52 -- Slot availability, SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted (+10 more)

### Community 94 - "reloader"
Cohesion: 0.21
Nodes (6): digest, fileFault, reloader, seen, section(), takeDigest()

### Community 95 - "github.com/hafio/solace-proxy/internal/model.DialSpec"
Cohesion: 0.16
Nodes (6): noDial, recDialer, recRedirect, redirectDial, fakeDialer, scriptDialer

### Community 96 - "io.Writer"
Cohesion: 0.08
Nodes (39): checkConfig(), complain(), configFlag(), execute(), healthcheck(), main(), osEnv(), printLine() (+31 more)

### Community 97 - "parseRunFlags"
Cohesion: 0.17
Nodes (14): sniServer, countBody(), firstError(), parseRunFlags(), runForward(), newFlagSet(), parseFlags(), usagef() (+6 more)

### Community 98 - "NewFakeClock"
Cohesion: 0.06
Nodes (49): Redundancy, NewLogging(), TestNewLoggingRefusesBadInput(), TestPackagesThatAddTheirOwnComponentGetOneAttributePerLine(), TestTimeComesFromTheInjectedClockInUTC(), TestBeatsReturnsACopy(), SelfSignedCert(), TestDelayOnADeadConnectionEnds() (+41 more)

### Community 99 - "DefaultTarget"
Cohesion: 0.22
Nodes (6): TestParseDefaultsOfTheDRBase(), TestParseEveryKeyExplicit(), TestParseHABase(), DefaultTarget(), TestTarget(), TestRouteSpecSelection()

### Community 100 - "model.BuildInfo"
Cohesion: 0.40
Nodes (3): TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue()

### Community 101 - "newRig"
Cohesion: 0.04
Nodes (94): reloadLive, statusReload, get(), newRig(), testCAPEM(), withConfig(), routeStates(), TestReadinessTurnsToDrainingOnStop() (+86 more)

### Community 102 - "fakebroker.Backend"
Cohesion: 0.13
Nodes (11): BackendMode, backendSpec, announcing, fakeNode, BackendModes(), NewBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart() (+3 more)

### Community 103 - "5.2 DR only"
Cohesion: 0.14
Nodes (14): 5.2 DR only, SC31 -- Steady state, mixed roles, SC32 -- Controlled switchover of one VPN, SC33 -- Switchover of all VPNs, SC34 -- Active site lost, nobody promotes yet; then B is promoted, SC35 -- Failed site returns still active, SC36 -- Promotion before demotion, SC37 -- VPN shut down at the active site (+6 more)

### Community 104 - "4. The rules in plain words"
Cohesion: 0.15
Nodes (13): 4.1 Rounds and requests, 4.2 The node, 4.3.1 Choosing the target, 4.3.2 The hold of a silent target, 4.3.3 Positive confirmation, 4.3.4 Two active nodes: the conflict hold, 4.3 The site, 4.4 The VPN value and the DR decision (+5 more)

### Community 105 - "newRecorder"
Cohesion: 0.15
Nodes (18): NewRegistry(), formatBound(), hasSample(), newRecorder(), readGolden(), scrape(), TestBrokerTextNeverBecomesALabelValue(), TestConcurrentRecording() (+10 more)

### Community 107 - "solace-proxy -- behaviour and scenarios"
Cohesion: 0.17
Nodes (11): 1. Summary, 2.1 The settings these rules use, 2.2 Figures that follow from the settings, 2. Settings and timings, 6. How long things take, 8. Decisions behind this behaviour, 9.1 Agent defaults the human may overrule, 9.2 Not verified on a broker (+3 more)

### Community 108 - "AllVerdicts"
Cohesion: 0.15
Nodes (7): AllVerdicts(), AllVPNValues(), lowerHyphen(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels()

### Community 109 - "withheld"
Cohesion: 0.18
Nodes (13): gates, TestAdminBindReadsOnlyTheAdminKey(), TestAdminBindRefusesWhatItCannotRead(), AdminBind(), decode(), decoderText(), lint(), lossy() (+5 more)

### Community 110 - "Deps"
Cohesion: 0.33
Nodes (3): fakeHeartbeats, beats, HeartbeatSource

### Community 111 - "net.Conn"
Cohesion: 0.06
Nodes (59): closeFails, startServing(), TestHeadOverTheWireHasNoBody(), TestOptionsStarIsRefused(), TestServeAnswersAndStopsWhenTheContextEnds(), TestSlowHeaderClientIsCut(), TestReloadRejectedChangesNothingAndSaysSo(), TestReloadSwapsTheRouteTableAndKeepsAnEstablishedConnection() (+51 more)

### Community 112 - "orderClock"
Cohesion: 0.29
Nodes (4): lastBefore(), TestTickerOriginIsTakenFirst(), orderClock, orderTicker

### Community 113 - "Process"
Cohesion: 0.06
Nodes (11): listenerThatFails, brokenSocket, gatedSocket, heldSocket, announcingConn, addrConn, failingListener, lateListener (+3 more)

### Community 114 - "net/netip.Addr"
Cohesion: 0.05
Nodes (25): fakeResolver, recResolver, resolver, DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), lookup(), newFakeResolver(), sourceAllowed() (+17 more)

### Community 115 - "Boundaries"
Cohesion: 0.09
Nodes (27): Files, Reader, Boundaries, Error format, Loading and checking, 3. Configuration, HealthcheckOS(), OSProcess() (+19 more)

### Community 116 - "Keys"
Cohesion: 0.15
Nodes (12): Configuration, Deployment shapes, Keys, Limits, keepalive, admin, log, reload, shutdown, Listeners, Probes, Resolution and transparent topology, Sites and nodes (+4 more)

### Community 117 - "5.3 HA with DR"
Cohesion: 0.22
Nodes (9): 5.3 HA with DR, SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady, SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby, SC46 -- HA failover on the standby site (b1 to b2), SC47 -- HA failover and DR switch at the same time, SC48 -- SEMP lost on the HA-active node of the active site only, SC49 -- SEMP lost on both nodes of one site, or on all four nodes, SC50 -- No HA-active node at a site (+1 more)

### Community 118 - "config_test.go"
Cohesion: 0.39
Nodes (10): labConfig, sempConf, loadConfig(), parseConfig(), goodConfig(), marshal(), TestLoadConfig(), TestParseConfigJSONProblems() (+2 more)

### Community 119 - "await"
Cohesion: 0.15
Nodes (31): live, newReloader(), TestQuiesceAndClaimExactlyOneWins(), TestQuiesceWaitsForACommitThatHasBegun(), TestShutdownAStuckCredentialReadInTheProbeRoundsIsAnError(), TestShutdownGoesOnWhenAReloadWaitsForAnAcceptLoopThatDoesNotEnd(), TestShutdownLeavesAStuckHandOverToTheProbeRoundsBehind(), TestShutdownWaitsForAReloadInFlightAndLaterTriggersDoNothing() (+23 more)

### Community 120 - "5.8 The conflict hold"
Cohesion: 0.22
Nodes (9): 5.8 The conflict hold, SC63 -- An overlap that clears inside the hold, SC64 -- A conflict that comes and goes: one hold per episode, SC65 -- Proxy start or replica restart during a conflict, SC66 -- Both nodes of a conflict go unread, SC67 -- The claimer goes unread, SC68 -- The held node goes unread, SC69 -- An HA conflict and a DR conflict at once (+1 more)

### Community 121 - "7. What these rules cost"
Cohesion: 0.22
Nodes (9): 7.1 The 15 s hold, 7.2 SEMP is the only role signal, 7.3 H39: SEMP must answer within 3 s, and a miss is two rounds, 7.4 H38 and H40: two active nodes, and SEMP that is unreliable, 7.5 H34: what the conflict hold costs, 7.6 H41: who is refused at once, 7.7 Several replicas, 7.8 Other costs the specification lists (+1 more)

### Community 122 - "runRESTProbe"
Cohesion: 0.18
Nodes (16): Unique(), nodeConf, portConf, target, tcpRecord, vpnConf, isRESTService(), loadCAPool() (+8 more)

### Community 123 - "Operations"
Cohesion: 0.22
Nodes (8): readiness, Logs, Operations, Reload, Shutdown, Start, self-checks and stop, /status, The admin endpoint

### Community 124 - "fakebroker/reply.go"
Cohesion: 0.27
Nodes (13): boolText(), cookieXML(), elem(), esc(), executeOK(), executeResult(), goodCookie(), pageLayout() (+5 more)

### Community 125 - "3. How to read the timelines"
Cohesion: 0.29
Nodes (7): 3.1 What the proxy asks, 3.2 Samples, node states, site results, VPN values, 3.3 What a route does with them, 3.4 The cell notation in the scenario tables, 3.5 The refusal reasons, 3.6 What "refused", "held" and "dialled" mean for a client, 3. How to read the timelines

### Community 126 - "net.TCPConn"
Cohesion: 0.07
Nodes (20): allowRig(), TestAllowListAdmitsListedPeers(), TestAllowListResetsADeniedSourceBeforeEverythingElse(), attached(), fillUntilBlocked(), tcp(), panicAfterTheDial(), panicInTheDial() (+12 more)

### Community 127 - "Recorder"
Cohesion: 0.22
Nodes (5): pick(), ours(), TestBadCallsAreDroppedNotPanics(), unknownID(), series

### Community 128 - "How to add a metric id"
Cohesion: 0.21
Nodes (14): New(), AllProbeKinds(), labelValues(), CounterDefs(), GaugeDefs(), HistogramDefs(), allDefs(), isASCII() (+6 more)

### Community 129 - "startHarness"
Cohesion: 0.18
Nodes (19): ftReloadStatus, TestIntegrationCaps(), TestIntegrationShutdownSpreadsTheCloses(), ftExpectRefusedDial(), ftLine(), ftOpen(), ftReload(), TestIntegrationReloadThatLowersTheIntervalLosesNoRound() (+11 more)

### Community 131 - "Script"
Cohesion: 0.20
Nodes (9): controller, controlRequest, controlVPN, AllLocalStatuses(), roles(), newController(), planVPN(), reply() (+1 more)

### Community 132 - "TestPeekRecorder"
Cohesion: 0.15
Nodes (3): TestPeekRecorder(), peekRecorder, peekScriptConn

### Community 133 - "counting"
Cohesion: 0.21
Nodes (4): fakeListeners, counting, statusSource, panicRecorder

### Community 134 - "health_test.go"
Cohesion: 0.29
Nodes (11): Health, healthRig, Healthcheck(), osGet(), readyURL(), newHealthRig(), TestHealthcheckAsksReadyzOnTheAdminAddress(), TestHealthcheckFailures() (+3 more)

### Community 137 - "SocketsConflict"
Cohesion: 0.67
Nodes (3): SocketsConflict(), TestSocketsConflict(), socketKey()

### Community 138 - "VPNResult"
Cohesion: 0.15
Nodes (24): Checks, logs and metrics, Driving the store, Reload, The state machine (`internal/state`), What the store keeps, episodeConflict(), episodeQuiet(), ShortenDeadline() (+16 more)

### Community 139 - "Config"
Cohesion: 0.17
Nodes (8): AdminSpec, Figures, ReloadSpec, ShutdownSpec, probeSettings(), proxySettings(), fmtDur(), TestFormatting()

### Community 140 - "model.RouteOutcome"
Cohesion: 0.08
Nodes (13): AllOutcomeKinds(), checkEnum(), AllDialErrorReasons(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid() (+5 more)

### Community 141 - "log/slog.Logger"
Cohesion: 0.09
Nodes (11): clockHandler, Startup, LogSpec, checkConnections(), newHandler(), TestEachLogConnectionsModeIsAccepted(), logLevel(), TestLogLevelMapping() (+3 more)

### Community 142 - "RefuseOutcome"
Cohesion: 0.16
Nodes (21): RefuseOutcome(), t0(), TestRouteOutcomeAt(), TestRouteOutcomeConstructors(), TestRouteOutcomeDeadlineCause(), TestRouteOutcomeState(), TestVPNResultState(), TestRoundResultNode() (+13 more)

### Community 145 - ".fail"
Cohesion: 0.23
Nodes (7): client, ftExpectOtherSourceAdmitted(), ftDialRaw(), ftExpectOneReject(), ftExpectTLSNode(), ftTLS(), TestIntegrationSNIRoutingPassesTLSThrough()

### Community 152 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

### Community 153 - "awaitArmed"
Cohesion: 0.25
Nodes (15): awaitArmed(), dueAt(), checkCloses(), closedCount(), startCloseAll(), TestDueAtIsExactAndDoesNotOverflow(), TestRegistryCloseAllClosesWhatIsDueAfterALateTick(), TestRegistryCloseAllEndsAtOnceWhenNoConnectionIsLeft() (+7 more)

### Community 155 - "fileOps"
Cohesion: 0.11
Nodes (9): fakeFile, fakeInfo, fileOps, osFileOps(), readBounded(), ReadFile(), opsFor(), TestReadBoundedRefusals() (+1 more)

### Community 157 - "intValue"
Cohesion: 0.52
Nodes (4): Int(), intValue(), portValue(), IntRange

### Community 158 - "NewRecorder"
Cohesion: 0.14
Nodes (12): TestCountingTalliesOnlyRouteTargetChanges(), newCounting(), TestNewRegistryChecksItsOptions(), NewRecorder(), TestRecorderAddWithBadLabelsIsNotCounted(), TestRecorderCalls(), TestRecorderConcurrentUse(), TestRecorderCounters() (+4 more)

### Community 159 - "TestSettingsEnumTexts"
Cohesion: 0.10
Nodes (15): 11. Module boundaries and style, reachable(), TestReachableConnections(), AllFdChecks(), AllProtocols(), AllSNIActions(), TestSettingsEnumTexts(), FdCheck (+7 more)

### Community 160 - "How to add a metric id"
Cohesion: 0.24
Nodes (13): How to add a metric id, TestOperationsDocNamesEveryMetricAndReason(), labelsFor(), recordAll(), TestEveryDefinitionIsRegistered(), TestLabelValueListsGolden(), CounterIDs(), GaugeIDs() (+5 more)

### Community 161 - "fullSnapshot"
Cohesion: 0.19
Nodes (10): TestNoSecretIsEchoed(), TestReadyzIgnoresRoutes(), addr(), fullListeners(), fullSnapshot(), nodeID(), routeID(), TestStatusEveryFieldOfDesign9() (+2 more)

### Community 162 - "NewInitialSnapshot"
Cohesion: 0.22
Nodes (7): TestReadinessNeedsBoundListenersAWarmUpAndNoDrain(), NewInitialSnapshot(), NewSnapshotHolder(), TestSnapshotHolder(), TestSnapshotHolderConcurrentUse(), TestSnapshotHolderNeverReturnsNil(), gatedSnaps

### Community 163 - "mustParseGates"
Cohesion: 0.26
Nodes (12): mustParseGates(), refuseGates(), clientHA(), TestARefusedAllowSourcesIsNotTheEmptyList(), TestClientListenerRefusesAWildcardAdminBind(), TestNamedSiteTargetInDR(), TestSNIDefault(), TestStandbySlotOfAPinnedVPNIsALoadError() (+4 more)

### Community 164 - "config/helpers_test.go"
Cohesion: 0.25
Nodes (8): indent(), withSemp(), TestSempPortAndSchemeDefaults(), TestSempTimeoutBound(), TestWarningsAndOptIns(), TestReportListsOptInsAndWarnings(), TestRemovedKeysAreRefusedAsUnknown(), TestUnknownKeysAreRefused()

### Community 165 - "6. Data plane"
Cohesion: 0.25
Nodes (8): 6.1 Connection path, 6.2 Listeners and accept, 6.3 SNI peek, 6.4 Dial and relay, 6.5 Registry and limits, 6.6 What the operator must know, 6.7 Transparent mode (H15), 6. Data plane

### Community 166 - "NewHeartbeat"
Cohesion: 0.28
Nodes (7): NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), TestLogLimiter(), TestLogLimiterPrunesExpiredKeys(), stepClock

### Community 167 - "VPNEntry"
Cohesion: 0.38
Nodes (5): newVPNAcc(), newVPNSet(), VPNEntry, vpnAcc, vpnSet

### Community 170 - "TestResolveFilesReadsCredentialsAndCA"
Cohesion: 0.33
Nodes (5): caPEM(), fakeReader(), TestResolveFilesReadsCredentialsAndCA(), TestResolveFilesRefusesACAWithoutCertificates(), TestResolveFilesReportsEveryProblem()

### Community 171 - "TestPeekStandardLibraryParsing"
Cohesion: 0.60
Nodes (6): peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing()

### Community 174 - ".Serve"
Cohesion: 0.40
Nodes (4): Phase D -- Data plane, WO-07 Relay, registry, limits, WO-08a SNI peek and route tables, WO-08b Listeners, accept path, dial

### Community 175 - "ReferencedFiles"
Cohesion: 0.50
Nodes (3): NamedFile, ReferencedFiles(), TestReferencedFilesListsTheCredentialFilesAndTheCAWhenSet()

### Community 176 - "Phase J -- Transparent mode (H15)"
Cohesion: 0.50
Nodes (4): LAB-03 Transparent-mode lab run and load gate L9 (human), Phase J -- Transparent mode (H15), WO-22 Transparent dial, capability self-check, status and metrics, WO-23 Transparent quadlet and Compose sets, host set-up files, posture test, docs

### Community 177 - "asNet"
Cohesion: 0.22
Nodes (7): asNet(), TestErrorClassification(), TestIsRefusedIsECONNREFUSED(), TestResetBeforeHalfCloseIsENOTCONN(), asNet(), TestErrorClassification(), TestIsRefusedIsWSAECONNREFUSED()

### Community 178 - "CookieShape"
Cohesion: 0.67
Nodes (3): CookieShape, Paging, CookieShapes()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 694 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **25 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `instance` connect `instance` to `counting`, `Server`, `sync.Mutex`, `control.go`, `NewRecorder`, `StatusHeader`, `Handler`, `probe.Prober`, `Store`, `model.ListenerSpec`, `WO-03 Shared model, validation gate, secret type`, `Design`, `.commitReload`, `newPathRig`, `proxy.Listener`, `reloader`, `newRig`, `Deps`, `Process`, `Boundaries`, `await`, `Operations`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.09523809523809523 - nodes in this community are weakly interconnected._
- **Why does `env` connect `env` to `fullSnapshot`, `testing.T`, `proxy/registry_test.go`, `Handler`, `github.com/hafio/solace-proxy/internal/model.RoundResult`, `probe.Prober`, `net/netip.Addr`, `testing.T`, `time.Duration`, `sync.Mutex`, `control.go`, `runner`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.03631138975966562 - nodes in this community are weakly interconnected._
- **Why does `harness` connect `harness` to `startHarness`, `fakebroker.Backend`, `.commitReload`, `time.Time`, `net.Conn`, `.fail`, `testing.T`, `time.Duration`, `sync.Mutex`, `control.go`, `.T`, `runRESTProbe`, `instance`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05405405405405406 - nodes in this community are weakly interconnected._