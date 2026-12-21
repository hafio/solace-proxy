# Graph Report - solace-proxy  (2026-12-22)

## Corpus Check
- 254 files · ~440,661 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 17 file(s) not represented in the graph (top: (none) 15, .golden 2)

## Summary
- 3953 nodes · 17153 edges · 157 communities (129 shown, 28 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 2704 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `423e6e40`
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
- text
- runner
- VPNName
- instance
- env
- Prober
- 11. Module boundaries and style
- SetLegOptions
- Handler
- proxy/registry_test.go
- tag.yml
- NewFakeClock
- TestEveryFieldHasARuleAndEveryRuleAField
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
- config-dr.yaml
- state.Store
- NewError
- registry.go
- fakebroker.Node
- scenarios_dr_test.go
- Stopper
- newHarness
- Boundaries
- BindAddr
- One round
- runRESTProbe
- newRig
- mustParse
- net.Conn
- 5.1 HA only
- CounterDefs
- ListenerSpec
- scrub.go
- newRig
- model.ListenerStatus
- wantErr
- numbers_test.go
- WO-03 Shared model, validation gate, secret type
- execResult
- TestEnumTexts
- Design
- VPNInput
- model.Snapshot
- scrub_test.go
- sysinfo.go
- requestResult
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
- Listener
- config-dr-single.yaml
- 5. Scenarios
- net.Conn
- bytes.Buffer
- io.Writer
- net.Addr
- fakebroker/main_test.go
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
- Config
- parse
- AllRefusalReasons
- files.go
- .handle
- Boundaries
- newForwarder
- Keys
- 5.3 HA with DR
- run
- github.com/hafio/solace-proxy/internal/testkit.FakeClock
- 5.8 The conflict hold
- 7. What these rules cost
- t0
- .report
- multiFlag
- 3. How to read the timelines
- model.Activity
- Recorder
- SiteResult
- rig
- usageError
- NewSnapshot
- RefuseOutcome
- counting
- health_test.go
- checkConfigRun
- model.RouteOutcome
- heartbeat
- model.Clock
- 6. Data plane
- sysinfo_test.go
- clockHandler
- github.com/hafio/solace-proxy/internal/model.Heartbeat
- Phase I -- Scale
- github.com/hafio/solace-proxy/internal/model.Snapshot
- failFS
- stringEnum
- deadlineError
- denyAll
- nodeChanged
- peekFault
- beatSignal
- fakeTB
- labcapture/store_test.go
- transparent_linux.go
- OutageOf
- closeCounter

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 81 edges
2. `newPathRig()` - 68 edges
3. `instance` - 63 edges
4. `haSteady()` - 53 edges
5. `NewFakeClock()` - 53 edges
6. `newHarness()` - 46 edges
7. `mustParse()` - 45 edges
8. `mut()` - 42 edges
9. `Listen()` - 41 edges
10. `newFixture()` - 40 edges

## Surprising Connections (you probably didn't know these)
- `WO-01 Repo skeleton` --references--> `healthcheck()`  [INFERRED]
  docs/plan/work-orders.md → cmd/solace-proxy/main.go
- `WO-13a App wiring, startup, self-checks` --references--> `Run()`  [INFERRED]
  docs/plan/work-orders.md → internal/app/app.go
- `WO-12 Metrics, admin endpoint, logging` --references--> `instance`  [INFERRED]
  docs/plan/work-orders.md → internal/app/build.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `WO-08a SNI peek and route tables` --references--> `FuzzPeek()`  [INFERRED]
  docs/plan/work-orders.md → internal/proxy/peek_fuzz_test.go

## Import Cycles
- None detected.

## Communities (157 total, 28 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.08
Nodes (24): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase F -- Integration, Phase G -- Roles, Phase H -- Artifacts, Phase J -- Transparent mode (H15) (+16 more)

### Community 2 - "scenarios_ha_test.go"
Cohesion: 0.07
Nodes (49): TestR17MateView(), TestR24Deadlines(), TestR6RejectedCredentials(), ha(), haSteady(), TestSC10FailedNodeReturnsAsStandby(), TestSC11BothNodesDown(), TestSC12BothNodesReportActive() (+41 more)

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

### Community 10 - "asNet"
Cohesion: 0.22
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
Cohesion: 0.03
Nodes (143): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), readDoc(), TestDocsArePlainASCII(), TestOperationsDocSaysWhatToDoAboutSourceDenied() (+135 more)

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
Nodes (7): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), Call, Op

### Community 22 - "time.Duration"
Cohesion: 0.09
Nodes (11): TestKeepaliveUserTimeout(), nextAcceptBackoff(), TestNextAcceptBackoff(), legUserTimeout(), SetUserTimeout(), drain(), systemTicker, systemTimer (+3 more)

### Community 23 - "net/netip.Addr"
Cohesion: 0.07
Nodes (23): fakeResolver, resolver, DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), newFakeResolver(), sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer() (+15 more)

### Community 24 - "control.go"
Cohesion: 0.15
Nodes (6): errorDoc, healthDoc, readyDoc, status, step, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.11
Nodes (29): checkCase, row, scanResult, Architecture, How to add a package, Package map, The import test, checkCases() (+21 more)

### Community 26 - "text"
Cohesion: 0.16
Nodes (24): keyProblem, problemKind, rawAdmin, rawConfig, rawDefault, rawKeepalive, rawLeg, rawLimits (+16 more)

### Community 27 - "runner"
Cohesion: 0.14
Nodes (10): kindIndex(), kinds(), newRunner(), timeoutResult(), endEvent, flight, nodeState, openRound (+2 more)

### Community 28 - "VPNName"
Cohesion: 0.19
Nodes (18): Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), StepCheck(), TestR4VPNList() (+10 more)

### Community 29 - "instance"
Cohesion: 0.06
Nodes (23): LogConfig, Logging, instance, readiness, step, LogSpec, Logs, Operations (+15 more)

### Community 30 - "env"
Cohesion: 0.09
Nodes (5): TestR6BackoffEnds(), newSinkBuf(), countBeat, env, sinkBuf

### Community 31 - "Prober"
Cohesion: 0.08
Nodes (15): AllSempSchemes(), loadCAPool(), newTLSConfig(), TestCAFileIsADirectory(), TestDuplicateNodeAndVPNInSettings(), TestCAFileErrors(), deref(), newVPNAcc() (+7 more)

### Community 32 - "11. Module boundaries and style"
Cohesion: 0.12
Nodes (8): fakeStatus, Startup, TestReadinessNeedsBoundListenersAWarmUpAndNoDrain(), AllModes(), AllReloadResults(), ReloadResult, ReloadStatus, StatusHeader

### Community 33 - "SetLegOptions"
Cohesion: 0.23
Nodes (15): option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake(), TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(), TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg(), TestUserTimeoutDefaultIs10000msOnBothLegs() (+7 more)

### Community 34 - "Handler"
Cohesion: 0.08
Nodes (15): spyClock, NewHandler(), TestNewHandlerRejectsMissingDependencies(), reserve(), resetConn(), sniAttr(), TestSNIAttr(), routeTablesOrEmpty() (+7 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.17
Nodes (39): awaitArmed(), dueAt(), admit(), ask(), checkCloses(), closedCount(), newSignalCtx(), newTestRegistry() (+31 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.09
Nodes (33): logLevel(), TestBeatsReturnsACopy(), TestLogLevelMapping(), TestDelayOnADeadConnectionEnds(), TestCloseBeforeStart(), TestRequestLogIsBounded(), TestSelfSignedCert(), AllConnectionResults() (+25 more)

### Community 38 - "TestEveryFieldHasARuleAndEveryRuleAField"
Cohesion: 0.50
Nodes (3): diffKeys(), fieldKeys(), TestEveryFieldHasARuleAndEveryRuleAField()

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "SiteName"
Cohesion: 0.09
Nodes (16): AllSlots(), TestSlot(), TestSiteAndVPNViewCloneAreDeep(), ApplyStarting(), causeRank(), dial(), Earliest(), holdDeadline() (+8 more)

### Community 41 - "context.Context"
Cohesion: 0.09
Nodes (28): utcTime(), BrokerText(), TestBrokerText(), lookup(), stateOf(), xmlWhere(), checkCookie(), cookieLeaf() (+20 more)

### Community 43 - "relay_test.go"
Cohesion: 0.17
Nodes (53): TestCloseCountsBytesAndLogs(), TestConcurrentConnectionsEachRelayAndRelease(), TestShutdownStopDuringTheHandshake(), TestSNIRejectsAndTheServerNameStaysOutOfTheLabels(), abort(), attached(), closeWrite(), newNotifyClock() (+45 more)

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
Cohesion: 0.14
Nodes (41): What the store keeps, HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), NewDebounce(), TestR13Rule1FreshAnswers() (+33 more)

### Community 48 - "net.TCPConn"
Cohesion: 0.09
Nodes (16): dialErrorReason(), TestDialErrorReason(), fillUntilBlocked(), tcp(), panicAfterTheDial(), panicInTheDial(), TestRejectResetsCountsAndLogs(), streamCopy() (+8 more)

### Community 49 - "config-dr.yaml"
Cohesion: 0.05
Nodes (41): admin, bind, group, listeners, allow_sources, backend_port, bind, name (+33 more)

### Community 50 - "state.Store"
Cohesion: 0.15
Nodes (10): RouteIDs(), TestRouteIDs(), resolvedReadings(), routeSpecs(), siteNames(), InHAConflict(), checkKey, Settings (+2 more)

### Community 51 - "NewError"
Cohesion: 0.11
Nodes (33): 4. Go standard library (Go 1.27.5 source), cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError() (+25 more)

### Community 52 - "registry.go"
Cohesion: 0.24
Nodes (11): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), sniHostCheck() (+3 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.06
Nodes (40): Deps, Auth, controller, CookieShape, Counts, Failure, Paging, Redundancy (+32 more)

### Community 54 - "scenarios_dr_test.go"
Cohesion: 0.07
Nodes (52): How to change a rule, defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture() (+44 more)

### Community 55 - "Stopper"
Cohesion: 0.09
Nodes (23): Dial errors, Metrics, Refusal reasons, Reject reasons, 16. Engineering defaults chosen by the agent, closeFailed(), TestCloseFailed(), startStoppable() (+15 more)

### Community 56 - "newHarness"
Cohesion: 0.05
Nodes (67): NewVPN(), TestMalformedItemsCounted(), TestRateLimitedLinesStaySilentWhenDenied(), got1(), TestR4MalformedAndDuplicate(), TestR4P2aReplyShapes(), TestR4Paging(), TestR4PagingFailures() (+59 more)

### Community 57 - "Boundaries"
Cohesion: 0.11
Nodes (32): cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck() (+24 more)

### Community 58 - "BindAddr"
Cohesion: 0.09
Nodes (32): controlRequest, controlVPN, BackendModes(), TestBackendModesList(), AllLocalStatuses(), BindAddr(), TestBindAddr(), Bool() (+24 more)

### Community 59 - "One round"
Cohesion: 0.11
Nodes (19): Checks, logs and metrics, Driving the store, One round, Reload, The state machine (`internal/state`), RoleFromText(), TestRoleFromText(), parseResult() (+11 more)

### Community 60 - "runRESTProbe"
Cohesion: 0.06
Nodes (53): fetch(), capturer, credentials, exchange, fileEntry, labConfig, manifest, manifestNode (+45 more)

### Community 61 - "newRig"
Cohesion: 0.06
Nodes (47): result, rig, rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestHeaderPadding() (+39 more)

### Community 62 - "mustParse"
Cohesion: 0.07
Nodes (72): Delta, Diff(), TestDiffBindAddedAndRemoved(), TestDiffNoChangeIsEmpty(), TestDiffRestartKeys(), TestDiffSameBindIsATableChange(), TestDiffSwappedBindsAreTableChangesOnTheExistingSockets(), TestDiffTopologyIsValidationOnly() (+64 more)

### Community 63 - "net.Conn"
Cohesion: 0.11
Nodes (40): startBackend(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), SelfSignedCert(), TestDefaultScriptRequiresAuth(), TestReadTimeoutDoesNotCancelADelay(), TestStartAfterClose() (+32 more)

### Community 64 - "5.1 HA only"
Cohesion: 0.06
Nodes (31): 5.1 HA only, SC10 -- Failed node returns as standby, SC11 -- Both nodes down, SC12 -- Both nodes report active, SC13 -- Neither node reports active, SC14 -- Monitor node configured by mistake, SC15 -- SEMP down on the active node only, SC16 -- SEMP down on both nodes, no broker event (+23 more)

### Community 65 - "CounterDefs"
Cohesion: 0.14
Nodes (27): How to add a metric id, TestOperationsDocNamesEveryMetricAndReason(), New(), labelsFor(), recordAll(), TestEveryDefinitionIsRegistered(), TestLabelValueListsGolden(), AllProbeKinds() (+19 more)

### Community 66 - "ListenerSpec"
Cohesion: 0.16
Nodes (9): listenerSettings(), newRouteTable(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision, RouteRef (+1 more)

### Community 67 - "scrub.go"
Cohesion: 0.13
Nodes (22): scrubber, scrubClass, scrubKey, scrubMap, addressReplacement(), asciiLower(), checkDisjoint(), checkOutEmpty() (+14 more)

### Community 68 - "newRig"
Cohesion: 0.14
Nodes (22): startServing(), TestHeadAnswersLikeGetWithoutBody(), TestHealthzDoesNotDependOnBrokers(), TestHealthzFromHeartbeats(), TestMethodsOtherThanGetAndHeadAreRefused(), TestMetricsIsMounted(), TestNewRejectsMissingDependencies(), TestPprofOnlyWhenEnabled() (+14 more)

### Community 69 - "model.ListenerStatus"
Cohesion: 0.17
Nodes (5): AllSourceModes(), AllTopologies(), RouteCounters, RouteStatus, SourceMode

### Community 70 - "wantErr"
Cohesion: 0.08
Nodes (43): How to add a validated field, TestEveryFieldIsDocumented(), AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), Key(), TestKey() (+35 more)

### Community 71 - "numbers_test.go"
Cohesion: 0.20
Nodes (11): Duration(), fmtDuration(), Int(), intValue(), portValue(), TestDuration(), TestFmtDuration(), TestUserTimeout() (+3 more)

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.13
Nodes (10): 10. Security, 11. Module boundaries and style, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type, Admin surface (`internal/admin`), Logs (`internal/admin`, logging setup) (+2 more)

### Community 73 - "execResult"
Cohesion: 0.15
Nodes (13): reply, countRequest, countShow, countVPN, pageDoc, execResult, p1Doc, p2aDoc (+5 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.08
Nodes (15): AllByteDirections(), AllCrossChecks(), AllNodeRoles(), AllProbeResults(), AllReadingKinds(), AllSamples(), AllSiteResultKinds(), AllSNIPeekResults() (+7 more)

### Community 75 - "Design"
Cohesion: 0.17
Nodes (11): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 5. Role-targeted listeners (H4), 7. Hot reload (H11) (+3 more)

### Community 76 - "VPNInput"
Cohesion: 0.22
Nodes (15): episodeConflict(), episodeQuiet(), ShortenDeadline(), TestR30ConflictHold(), heldPicture(), noneReason(), pinnedResult(), reasonRank() (+7 more)

### Community 77 - "model.Snapshot"
Cohesion: 0.13
Nodes (5): NewSnapshotHolder(), TestSnapshotHolder(), TestSnapshotHolderConcurrentUse(), TestSnapshotHolderNeverReturnsNil(), RouteView

### Community 78 - "scrub_test.go"
Cohesion: 0.24
Nodes (21): writeTestFile(), fullMap(), runScrubMode(), scrubWith(), storedExchange(), TestScrubCancelled(), TestScrubDirectoryCreateFailure(), TestScrubDirectoryNameLeakIsNotCreated() (+13 more)

### Community 79 - "sysinfo.go"
Cohesion: 0.09
Nodes (27): goodSys(), fdLimit(), openPipe(), osFdLimit(), osPipe(), osPortRange(), osSomaxconn(), pipeProbe() (+19 more)

### Community 80 - "requestResult"
Cohesion: 0.11
Nodes (5): nodeResult(), TestNodeViewCloneIsDeep(), TestNodeViewID(), TestRoundResultNode(), requestResult

### Community 81 - "time.Time"
Cohesion: 0.06
Nodes (37): addressesDoc, countersDoc, holdDoc, listenerDoc, nodeDoc, outageClassDoc, outageDoc, outcomeDoc (+29 more)

### Community 82 - "newPathRig"
Cohesion: 0.06
Nodes (60): byBind(), DialOutcome(), AllSNIActions(), TestListenerSpecPortFor(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext() (+52 more)

### Community 83 - "env"
Cohesion: 0.14
Nodes (12): env, fakeRaw, optCall, optionSetter, recordSetter, transparentOptions, platformTransparent(), newTransparentControl() (+4 more)

### Community 87 - "secret_test.go"
Cohesion: 0.20
Nodes (7): newCredStore(), TestSecretZeroValue(), credHash, credStore, embeds, exported, hidden

### Community 88 - "config-ha.yaml"
Cohesion: 0.08
Nodes (25): admin, bind, group, listeners, backend_port, bind, name, protocol (+17 more)

### Community 89 - "fixture"
Cohesion: 0.18
Nodes (10): hasLog(), orDash(), pairText(), siteKey(), holdStartOf(), TestR14Hold(), HoldRuns(), checkInvariants() (+2 more)

### Community 90 - "config-dr-mixed.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 91 - "Listener"
Cohesion: 0.09
Nodes (36): rig, osListen(), NewSystemClock(), TestSystemClock(), newStuckResolver(), Listen(), StartListener(), awaitLog() (+28 more)

### Community 92 - "config-dr-single.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 93 - "5. Scenarios"
Cohesion: 0.11
Nodes (18): 5.4 HA with DR on one site only, 5.5 Several replicas, 5.6 Routes that target a standby node or the standby site, 5.7 Added scenarios, 5.9 Positive confirmation, 5. Scenarios, SC52 -- Slot availability, SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted (+10 more)

### Community 94 - "net.Conn"
Cohesion: 0.07
Nodes (15): brokenSocket, noDial, stalledNode(), NewDialer(), newScriptDialer(), fakeDialer, lateListener, oneConnListener (+7 more)

### Community 95 - "bytes.Buffer"
Cohesion: 0.12
Nodes (4): syncBuf, syncBuffer, syncBuffer, lockedBuffer

### Community 96 - "io.Writer"
Cohesion: 0.19
Nodes (19): checkConfig(), complain(), configFlag(), execute(), healthcheck(), main(), osEnv(), printLine() (+11 more)

### Community 97 - "net.Addr"
Cohesion: 0.13
Nodes (5): listenerThatFails, stack, addrConn, failingListener, addrConn

### Community 98 - "fakebroker/main_test.go"
Cohesion: 0.12
Nodes (30): backendSpec, config, nodeSpec, parseFlags(), main(), run(), runUntil(), say() (+22 more)

### Community 99 - "loader"
Cohesion: 0.19
Nodes (6): loader, named, refs, structErr(), vpnErr(), count()

### Community 100 - "model.BuildInfo"
Cohesion: 0.40
Nodes (3): TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue()

### Community 101 - "newRig"
Cohesion: 0.11
Nodes (32): get(), newRig(), withConfig(), routeStates(), TestReadinessTurnsToDrainingOnStop(), TestReadyStaysTrueWhileEveryRouteRefuses(), TestReadyzFollowsTheWarmUp(), TestTargetChangeIsLoggedAndCountedOnce() (+24 more)

### Community 102 - "Backend"
Cohesion: 0.13
Nodes (11): Phase D -- Data plane, WO-07 Relay, registry, limits, WO-08a SNI peek and route tables, WO-08b Listeners, accept path, dial, Backend, BackendMode, countListener, Announcement() (+3 more)

### Community 103 - "5.2 DR only"
Cohesion: 0.14
Nodes (14): 5.2 DR only, SC31 -- Steady state, mixed roles, SC32 -- Controlled switchover of one VPN, SC33 -- Switchover of all VPNs, SC34 -- Active site lost, nobody promotes yet; then B is promoted, SC35 -- Failed site returns still active, SC36 -- Promotion before demotion, SC37 -- VPN shut down at the active site (+6 more)

### Community 104 - "4. The rules in plain words"
Cohesion: 0.15
Nodes (13): 4.1 Rounds and requests, 4.2 The node, 4.3.1 Choosing the target, 4.3.2 The hold of a silent target, 4.3.3 Positive confirmation, 4.3.4 Two active nodes: the conflict hold, 4.3 The site, 4.4 The VPN value and the DR decision (+5 more)

### Community 105 - "newRecorder"
Cohesion: 0.13
Nodes (17): NewRegistry(), formatBound(), hasSample(), newRecorder(), readGolden(), scrape(), TestBrokerTextNeverBecomesALabelValue(), TestConcurrentRecording() (+9 more)

### Community 107 - "solace-proxy -- behaviour and scenarios"
Cohesion: 0.17
Nodes (11): 1. Summary, 2.1 The settings these rules use, 2.2 Figures that follow from the settings, 2. Settings and timings, 6. How long things take, 8. Decisions behind this behaviour, 9.1 Agent defaults the human may overrule, 9.2 Not verified on a broker (+3 more)

### Community 108 - ".gauges"
Cohesion: 0.09
Nodes (16): AllVerdicts(), AllVPNValues(), lowerHyphen(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels(), TestStateTexts() (+8 more)

### Community 109 - "Config"
Cohesion: 0.11
Nodes (14): AdminSpec, Config, Figures, ReloadSpec, ShutdownSpec, Site, probeSettings(), proxySettings() (+6 more)

### Community 110 - "parse"
Cohesion: 0.25
Nodes (8): gates, decode(), parse(), plain(), yamlProblem(), yamlProblems(), withheld(), TestPlainReducesDecoderText()

### Community 111 - "AllRefusalReasons"
Cohesion: 0.09
Nodes (17): TestEachLogConnectionsModeIsAccepted(), checkEnum(), AllDialErrorReasons(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid() (+9 more)

### Community 112 - "files.go"
Cohesion: 0.18
Nodes (17): Files, Reader, Error format, Loading and checking, Phase C -- Configuration, WO-06 Config schema, strict parse, check-config, TestStartupSummaryAndGauges(), Hash() (+9 more)

### Community 113 - ".handle"
Cohesion: 0.22
Nodes (6): forwarder, errnoText(), familyName(), relay(), sameFamily(), transparentSource()

### Community 114 - "Boundaries"
Cohesion: 0.12
Nodes (22): Process, Boundaries, 3. Configuration, Run(), start(), up(), HealthcheckOS(), OSProcess() (+14 more)

### Community 115 - "newForwarder"
Cohesion: 0.18
Nodes (14): secondAcceptFails, newForwarder(), tcpAddr(), TestForwardDialFailureShowsErrno(), TestForwardPlainDialsWithoutSourceOrHook(), TestForwardTransparentChecksTheClientBeforeLookingUp(), TestForwardTransparentPeerNotIPAndPort(), TestForwardTransparentRefusesBeforeAnyDial() (+6 more)

### Community 116 - "Keys"
Cohesion: 0.15
Nodes (12): Configuration, Deployment shapes, Keys, Limits, keepalive, admin, log, reload, shutdown, Listeners, Probes, Resolution and transparent topology, Sites and nodes (+4 more)

### Community 117 - "5.3 HA with DR"
Cohesion: 0.22
Nodes (9): 5.3 HA with DR, SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady, SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby, SC46 -- HA failover on the standby site (b1 to b2), SC47 -- HA failover and DR switch at the same time, SC48 -- SEMP lost on the HA-active node of the active site only, SC49 -- SEMP lost on both nodes of one site, or on all four nodes, SC50 -- No HA-active node at a site (+1 more)

### Community 118 - "run"
Cohesion: 0.14
Nodes (21): modeFunc, TestForwardFlagErrors(), TestForwardTransparentSetupAndListenErrors(), defaultEnv(), dialWithin(), main(), modes(), run() (+13 more)

### Community 119 - "github.com/hafio/solace-proxy/internal/testkit.FakeClock"
Cohesion: 0.13
Nodes (8): notifyClock, newNotifyClock(), heldTimerClock, orderClock, orderTicker, closeEvent, closeLog, notifyClock

### Community 120 - "5.8 The conflict hold"
Cohesion: 0.22
Nodes (9): 5.8 The conflict hold, SC63 -- An overlap that clears inside the hold, SC64 -- A conflict that comes and goes: one hold per episode, SC65 -- Proxy start or replica restart during a conflict, SC66 -- Both nodes of a conflict go unread, SC67 -- The claimer goes unread, SC68 -- The held node goes unread, SC69 -- An HA conflict and a DR conflict at once (+1 more)

### Community 121 - "7. What these rules cost"
Cohesion: 0.22
Nodes (9): 7.1 The 15 s hold, 7.2 SEMP is the only role signal, 7.3 H39: SEMP must answer within 3 s, and a miss is two rounds, 7.4 H38 and H40: two active nodes, and SEMP that is unreliable, 7.5 H34: what the conflict hold costs, 7.6 H41: who is refused at once, 7.7 Several replicas, 7.8 Other costs the specification lists (+1 more)

### Community 122 - "t0"
Cohesion: 0.15
Nodes (16): NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), NewLogLimiter(), TestLogLimiter(), TestLogLimiterConcurrentUse(), TestLogLimiterPrunesExpiredKeys() (+8 more)

### Community 123 - ".report"
Cohesion: 0.22
Nodes (6): recConn, sniServer, abort(), firstRecord(), TestFirstRecord(), TestRecConnKeepsAtMostMaxHello()

### Community 125 - "3. How to read the timelines"
Cohesion: 0.29
Nodes (7): 3.1 What the proxy asks, 3.2 Samples, node states, site results, VPN values, 3.3 What a route does with them, 3.4 The cell notation in the scenario tables, 3.5 The refusal reasons, 3.6 What "refused", "held" and "dialled" mean for a client, 3. How to read the timelines

### Community 127 - "Recorder"
Cohesion: 0.26
Nodes (4): pick(), TestBadCallsAreDroppedNotPanics(), unknownID(), series

### Community 128 - "SiteResult"
Cohesion: 0.24
Nodes (15): IsPending(), freshAnswerer(), heldNode(), NextPrevious(), NextSettled(), pendingNodes(), ResolveSite(), rule1() (+7 more)

### Community 129 - "rig"
Cohesion: 0.15
Nodes (4): fakeListeners, fakeReady, rig, deadWriter

### Community 131 - "NewSnapshot"
Cohesion: 0.24
Nodes (10): NewSnapshot(), a1(), sampleData(), TestSnapshotDecide(), TestSnapshotDuplicateIDsResolveToTheFirst(), TestSnapshotIsImmutable(), TestSnapshotLookup(), TestSnapshotNodeAddresses() (+2 more)

### Community 132 - "RefuseOutcome"
Cohesion: 0.23
Nodes (14): TestNoSecretIsEchoed(), TestReadyzIgnoresRoutes(), addr(), fullListeners(), fullSnapshot(), nodeID(), routeID(), TestStatusEveryFieldOfDesign9() (+6 more)

### Community 133 - "counting"
Cohesion: 0.27
Nodes (3): counting, statusSource, panicRecorder

### Community 134 - "health_test.go"
Cohesion: 0.29
Nodes (10): Health, healthRig, Healthcheck(), osGet(), readyURL(), newHealthRig(), TestHealthcheckAsksReadyzOnTheAdminAddress(), TestHealthcheckFailures() (+2 more)

### Community 135 - "checkConfigRun"
Cohesion: 0.25
Nodes (10): checkConfigRun(), fileEnv(), redirect(), TestCheckConfigDefaultsToTheImagePath(), TestCheckConfigOutputWriteFailureExitsOne(), TestCheckConfigReportsEveryProblemAndExitsOne(), TestCheckConfigUnreadableFileAndBadCommandLine(), TestCheckConfigWithFiles() (+2 more)

### Community 139 - "6. Data plane"
Cohesion: 0.25
Nodes (8): 6.1 Connection path, 6.2 Listeners and accept, 6.3 SNI peek, 6.4 Dial and relay, 6.5 Registry and limits, 6.6 What the operator must know, 6.7 Transparent mode (H15), 6. Data plane

### Community 140 - "sysinfo_test.go"
Cohesion: 0.33
Nodes (6): TestOSReadsOnLinux(), OS(), TestStubsReportNotSupported(), TestOSHasEveryRead(), TestOSRuntimeReportsWithoutChanging(), TestPortRangeSize()

### Community 143 - "Phase I -- Scale"
Cohesion: 0.50
Nodes (4): LAB-02 Load gates run (human), Phase I -- Scale, WO-18 Load generator and capacity gates, WO-19 Tuning from measurements (only if a load gate fails)

### Community 153 - "labcapture/store_test.go"
Cohesion: 0.70
Nodes (4): repeatStep, driveRepeat(), TestRepeatEndsWhenASlowRunPassesTheEnd(), TestRepeatNumbersARunByItsTickAndDropsTheTicksOfASlowRun()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 642 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **28 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `instance` connect `instance` to `Work orders`, `counting`, `github.com/hafio/solace-proxy/internal/model.Heartbeat`, `net/netip.Addr`, `control.go`, `Prober`, `11. Module boundaries and style`, `Handler`, `NewFakeClock`, `state.Store`, `fakebroker.Node`, `Stopper`, `Design`, `newPathRig`, `Listener`, `newRig`, `newRecorder`, `Config`, `Boundaries`, `Recorder`?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `Work orders` connect `Work orders` to `Backend`, `WO-03 Shared model, validation gate, secret type`, `4. Control plane`, `Phase I -- Scale`, `files.go`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.08 - nodes in this community are weakly interconnected._
- **Why does `Dial()` connect `net.Conn` to `fakebroker/main_test.go`, `newRig`, `Backend`, `4. Control plane`, `WO-03 Shared model, validation gate, secret type`, `Design`, `time.Duration`, `control.go`, `Boundaries`, `newHarness`, `Listener`, `net.Conn`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._
- **Should `scenarios_ha_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07020408163265306 - nodes in this community are weakly interconnected._