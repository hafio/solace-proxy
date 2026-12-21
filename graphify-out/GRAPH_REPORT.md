# Graph Report - solace-proxy  (2026-12-22)

## Corpus Check
- 256 files · ~451,062 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 17 file(s) not represented in the graph (top: (none) 15, .golden 2)

## Summary
- 4055 nodes · 17460 edges · 171 communities (139 shown, 32 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 2784 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `12f5757a`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- env
- Work orders
- newEnv
- 3. The rules
- dev.ps1
- dev.sh
- steps
- with
- 4. Control plane
- updates
- mustParse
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
- testkit.FakeClock
- net/netip.Addr
- control.go
- archtest_test.go
- text
- runner
- VPNName
- instance
- env
- .post
- 11. Module boundaries and style
- SetLegOptions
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
- BrokerText
- binaries
- diff_test.go
- rules_test.go
- net.TCPConn
- config-dr.yaml
- state.Store
- error.go
- numbers.go
- fakebroker.Node
- scenarios_dr_test.go
- Stopper
- newHarness
- lineLogger
- config
- One round
- runRESTProbe
- newRig
- mut
- mustParseGates
- 5.1 HA only
- CounterDefs
- model.ListenerSpec
- scrub.go
- newRig
- model.RouteOutcome
- wantErr
- Name
- WO-03 Shared model, validation gate, secret type
- execResult
- TestEnumTexts
- Design
- VPNInput
- model.Snapshot
- stackFor
- sysinfo.go
- crypto/x509.CertPool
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
- fakeSocket
- bytes.Buffer
- io.Writer
- net.Addr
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
- NewError
- clockHandler
- AllRejectReasons
- ResolveFiles
- net.Conn
- Process
- newForwarder
- Keys
- 5.3 HA with DR
- run
- time.Duration
- 5.8 The conflict hold
- 7. What these rules cost
- dialRequest
- .report
- fakebroker/reply.go
- 3. How to read the timelines
- model.Activity
- Recorder
- How to add a metric id
- rig
- usageError
- Script
- .handle
- counting
- health_test.go
- model/clock.go
- .plan
- time.Time
- Config
- .fill
- Logging
- readiness
- Server
- Deps
- failFS
- stringEnum
- deadlineError
- denyAll
- nodeChanged
- peekFault
- beatSignal
- github.com/hafio/solace-proxy/internal/model.Heartbeat
- labcapture/store_test.go
- rawDefault
- fileOps
- closeCounter
- sync.Once
- orderClock
- TestSettingsEnumTexts
- github.com/hafio/solace-proxy/internal/model.RoundResult
- RoleFromText
- model.VPNEntry
- addrCache
- panicStorm
- fakeDialer
- NewRegistry
- Failure
- multiFlag
- failReader

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 83 edges
2. `newPathRig()` - 69 edges
3. `instance` - 66 edges
4. `NewFakeClock()` - 54 edges
5. `haSteady()` - 53 edges
6. `mut()` - 51 edges
7. `mustParse()` - 48 edges
8. `refuse()` - 47 edges
9. `newHarness()` - 46 edges
10. `newRig()` - 41 edges

## Surprising Connections (you probably didn't know these)
- `WO-13a App wiring, startup, self-checks` --references--> `Run()`  [INFERRED]
  docs/plan/work-orders.md → internal/app/app.go
- `Logs` --references--> `instance`  [INFERRED]
  docs/operations.md → internal/app/build.go
- `WO-12 Metrics, admin endpoint, logging` --references--> `instance`  [INFERRED]
  docs/plan/work-orders.md → internal/app/build.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `WO-08a SNI peek and route tables` --references--> `FuzzPeek()`  [INFERRED]
  docs/plan/work-orders.md → internal/proxy/peek_fuzz_test.go

## Import Cycles
- None detected.

## Communities (171 total, 32 thin omitted)

### Community 0 - "env"
Cohesion: 0.16
Nodes (19): steps, BUILD_TARGETS, GH_TOKEN, LATEST, REF, SHIP_IMAGE, SHIP_LIBRARY, TAG (+11 more)

### Community 1 - "Work orders"
Cohesion: 0.06
Nodes (31): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase D -- Data plane, Phase F -- Integration, Phase G -- Roles (+23 more)

### Community 2 - "newEnv"
Cohesion: 0.05
Nodes (63): contains(), indexOf(), TestCredStoreErrors(), TestR6AuthBackoffSchedule(), TestR6EitherKindBacksOffBoth(), TestCAFileThroughBuildConfig(), TestDepsValidateNamesTheField(), TestDNSLookupTimeoutText() (+55 more)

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

### Community 10 - "mustParse"
Cohesion: 0.12
Nodes (22): mustParse(), TestAConfigNeedsAListenerAndAnSNIBlockARoute(), TestBackendPortOverrides(), TestBindsThatOpenOneSocketAreRefused(), TestMultiActiveWithoutTransparentListenerWarnsOnce(), TestSNIDefault(), TestSNIRules(), siteC() (+14 more)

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
Nodes (117): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), readDoc(), TestDocsArePlainASCII(), TestOperationsDocSaysWhatToDoAboutSourceDenied() (+109 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.08
Nodes (29): failingLoad(), TestCredentialFileErrorsDuringBackoff(), flakyLoad(), TestBackoffSurvivesAFailedReread(), badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened() (+21 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.15
Nodes (6): TestMetricDefOutOfRange(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), Call, Op

### Community 22 - "testkit.FakeClock"
Cohesion: 0.24
Nodes (4): drain(), entry, fakeTicker, fakeTimer

### Community 23 - "net/netip.Addr"
Cohesion: 0.10
Nodes (12): fakeResolver, resolver, newFakeResolver(), listenerLimit(), countingResolver, fakeResolver, fakeResolver, Admission (+4 more)

### Community 24 - "control.go"
Cohesion: 0.15
Nodes (6): errorDoc, healthDoc, readyDoc, status, step, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.11
Nodes (29): checkCase, row, scanResult, Architecture, How to add a package, Package map, The import test, checkCases() (+21 more)

### Community 26 - "text"
Cohesion: 0.20
Nodes (23): keyProblem, problemKind, rawAdmin, rawConfig, rawKeepalive, rawLeg, rawLimits, rawListener (+15 more)

### Community 27 - "runner"
Cohesion: 0.13
Nodes (13): TestStaleEndEventsAreIgnored(), kindIndex(), kinds(), newRunner(), TestSchedulerSkipsMissedTicks(), endEvent, flight, nodeState (+5 more)

### Community 28 - "VPNName"
Cohesion: 0.14
Nodes (21): TestDuplicateNodeAndVPNInSettings(), newVPNSet(), Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp() (+13 more)

### Community 29 - "instance"
Cohesion: 0.09
Nodes (6): instance, step, closer(), nodeAddr(), nodeResult(), round()

### Community 30 - "env"
Cohesion: 0.08
Nodes (7): Site, TestR6BackoffEnds(), newTLSConfig(), ProbeSpec, countBeat, env, Settings

### Community 31 - ".post"
Cohesion: 0.21
Nodes (9): CheckMoreCookie(), TestCheckMoreCookie(), capturer, exchange, masker, nodeClient, cookieOf(), storedHeaders() (+1 more)

### Community 32 - "11. Module boundaries and style"
Cohesion: 0.16
Nodes (6): fakeReady, fakeStatus, SelfChecks, Startup, Readiness, StatusHeader

### Community 33 - "SetLegOptions"
Cohesion: 0.14
Nodes (20): Boundaries, HealthcheckOS(), RunOS(), TestHealthcheckOSAsksARunningEndpoint(), TestRunOSAndHealthcheckOSFailOnAMissingConfig(), option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg() (+12 more)

### Community 34 - "Handler"
Cohesion: 0.09
Nodes (15): sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), SourceKey(), TestSourceKeyUnmapsAndDropsTheZone(), resetConn(), sniAttr(), TestSNIAttr() (+7 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.25
Nodes (26): admit(), ask(), newSignalCtx(), newTestRegistry(), noViolations(), openGauge(), refused(), startWait() (+18 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.06
Nodes (56): NewLogging(), TestNewLoggingRefusesBadInput(), TestPackagesThatAddTheirOwnComponentGetOneAttributePerLine(), TestTimeComesFromTheInjectedClockInUTC(), TestBeatsReturnsACopy(), NewBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart() (+48 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): env, DOCKERFILE, NO_COLOR, PLATFORMS, env, if, needs, outputs (+3 more)

### Community 40 - "SiteName"
Cohesion: 0.08
Nodes (27): Checks, logs and metrics, Driving the store, How to change a rule, One round, Reload, The state machine (`internal/state`), AllModes(), AllSlots() (+19 more)

### Community 41 - "context.Context"
Cohesion: 0.11
Nodes (26): utcTime(), lookup(), newReqState(), stateOf(), xmlWhere(), checkCookie(), cookieLeaf(), TestSmallTypesAndErrors() (+18 more)

### Community 43 - "relay_test.go"
Cohesion: 0.18
Nodes (47): abort(), attached(), awaitArmed(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern() (+39 more)

### Community 44 - "BrokerText"
Cohesion: 0.18
Nodes (6): BrokerText(), cutText(), TestBrokerText(), trimXML(), deref(), Prober

### Community 45 - "binaries"
Cohesion: 0.10
Nodes (21): if, needs, permissions, runs-on, strategy, needs, uses, permissions (+13 more)

### Community 46 - "diff_test.go"
Cohesion: 0.24
Nodes (11): Delta, WO-14 Hot reload, byBind(), Diff(), TestDiffBindAddedAndRemoved(), TestDiffNoChangeIsEmpty(), TestDiffRespellingABindIsARemovalAndAnAddition(), TestDiffRestartKeys() (+3 more)

### Community 47 - "rules_test.go"
Cohesion: 0.10
Nodes (55): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), TestR13Rule1FreshAnswers(), activeA(), holdStartOf() (+47 more)

### Community 48 - "net.TCPConn"
Cohesion: 0.11
Nodes (13): fillUntilBlocked(), tcp(), panicAfterTheDial(), panicInTheDial(), TestRejectResetsCountsAndLogs(), streamCopy(), legUserTimeout(), setTCPOption() (+5 more)

### Community 49 - "config-dr.yaml"
Cohesion: 0.05
Nodes (41): admin, bind, group, listeners, allow_sources, backend_port, bind, name (+33 more)

### Community 50 - "state.Store"
Cohesion: 0.11
Nodes (16): RouteIDs(), TestRouteIDs(), HoldRuns(), New(), resolvedReadings(), routeSpecs(), siteNames(), checkInvariants() (+8 more)

### Community 51 - "error.go"
Cohesion: 0.19
Nodes (18): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), newNameError(), safeByte() (+10 more)

### Community 52 - "numbers.go"
Cohesion: 0.11
Nodes (22): Bool(), Duration(), Enum(), fmtDuration(), Int(), intValue(), portValue(), TestFmtDuration() (+14 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.16
Nodes (8): Counts, Request, stack, abort(), credentialOK(), newRequest(), respond(), TestCredentialAlwaysComparesBoth()

### Community 54 - "scenarios_dr_test.go"
Cohesion: 0.06
Nodes (67): defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node() (+59 more)

### Community 55 - "Stopper"
Cohesion: 0.08
Nodes (23): Dial errors, Metrics, Refusal reasons, Reject reasons, closeFailed(), TestCloseFailed(), startStoppable(), AllCloseReasons() (+15 more)

### Community 56 - "newHarness"
Cohesion: 0.07
Nodes (59): NewVPN(), harness, recordingServer, syncBuf, timeoutErr, newRecordingServer(), okReply(), plantCredentials() (+51 more)

### Community 57 - "lineLogger"
Cohesion: 0.35
Nodes (3): lineLogger, queue, fdNeed()

### Community 58 - "config"
Cohesion: 0.18
Nodes (14): BackendMode, backendSpec, config, nodeSpec, BackendModes(), TestBackendModesList(), parseBackend(), parseFlags() (+6 more)

### Community 59 - "One round"
Cohesion: 0.16
Nodes (15): NewDebounce(), TestR17MateView(), TestR8Sample(), FailedSample(), IsAnswer(), IsPending(), OwnActivity(), SampleOf() (+7 more)

### Community 60 - "runRESTProbe"
Cohesion: 0.08
Nodes (46): fetch(), credentials, fileEntry, labConfig, manifest, manifestNode, nodeConf, portConf (+38 more)

### Community 61 - "newRig"
Cohesion: 0.09
Nodes (41): rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestHeaderPadding(), TestOutOfRangeStatusAnswers500(), TestPagingLimitCookies() (+33 more)

### Community 62 - "mut"
Cohesion: 0.11
Nodes (40): TestSingleBrokerHAIsRefused(), indent(), mut(), refuse(), withProbes(), withSemp(), TestAllowSources(), TestAWildcardAndAnotherAddressOnOnePortAreRefused() (+32 more)

### Community 63 - "mustParseGates"
Cohesion: 0.27
Nodes (11): mustParseGates(), refuseGates(), clientHA(), TestARefusedAllowSourcesIsNotTheEmptyList(), TestClientListenerRefusesAWildcardAdminBind(), TestNamedSiteTargetInDR(), TestStandbySlotOfAPinnedVPNIsALoadError(), TestTargetSelectorIsTheDefaultUntilRoleTargetsLand() (+3 more)

### Community 64 - "5.1 HA only"
Cohesion: 0.06
Nodes (31): 5.1 HA only, SC10 -- Failed node returns as standby, SC11 -- Both nodes down, SC12 -- Both nodes report active, SC13 -- Neither node reports active, SC14 -- Monitor node configured by mistake, SC15 -- SEMP down on the active node only, SC16 -- SEMP down on both nodes, no broker event (+23 more)

### Community 65 - "CounterDefs"
Cohesion: 0.20
Nodes (11): labelsFor(), AllProbeKinds(), labelValues(), CounterDefs(), HistogramDefs(), fixedLabel(), openLabel(), defAt() (+3 more)

### Community 66 - "model.ListenerSpec"
Cohesion: 0.07
Nodes (34): AllSNIActions(), listenerSettings(), peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing() (+26 more)

### Community 67 - "scrub.go"
Cohesion: 0.13
Nodes (22): scrubber, scrubClass, scrubKey, scrubMap, addressReplacement(), asciiLower(), checkDisjoint(), checkOutEmpty() (+14 more)

### Community 68 - "newRig"
Cohesion: 0.07
Nodes (61): startServing(), TestHeadAnswersLikeGetWithoutBody(), TestHeadOverTheWireHasNoBody(), TestHealthzDoesNotDependOnBrokers(), TestHealthzFromHeartbeats(), TestMethodsOtherThanGetAndHeadAreRefused(), TestMetricsIsMounted(), TestNoSecretIsEchoed() (+53 more)

### Community 69 - "model.RouteOutcome"
Cohesion: 0.10
Nodes (7): AllOutcomeKinds(), AllSourceModes(), AllTopologies(), OutcomeKind, RouteCounters, RouteStatus, SourceMode

### Community 70 - "wantErr"
Cohesion: 0.06
Nodes (51): How to add a validated field, 4. Go standard library (Go 1.27.5 source), diffKeys(), fieldKeys(), TestEveryFieldHasARuleAndEveryRuleAField(), TestEveryFieldIsDocumented(), AllowSource(), AllowSources() (+43 more)

### Community 71 - "Name"
Cohesion: 0.12
Nodes (23): Host(), Name(), TestHost(), TestUnique(), TestVPNName(), Unique(), VPNName(), Port() (+15 more)

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.14
Nodes (9): 10. Security, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type, Admin surface (`internal/admin`), Logs (`internal/admin`, logging setup), Metrics (`internal/metrics`) (+1 more)

### Community 73 - "execResult"
Cohesion: 0.15
Nodes (13): reply, countRequest, countShow, countVPN, pageDoc, execResult, p1Doc, p2aDoc (+5 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.07
Nodes (19): AllByteDirections(), AllConnectionResults(), AllCrossChecks(), AllProbeResults(), AllReadingKinds(), AllReloadResults(), AllSamples(), AllSiteResultKinds() (+11 more)

### Community 75 - "Design"
Cohesion: 0.11
Nodes (18): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 5. Role-targeted listeners (H4), 6.1 Connection path (+10 more)

### Community 76 - "VPNInput"
Cohesion: 0.21
Nodes (15): What the store keeps, TestNextSettledVPN(), EndKept(), heldPicture(), NextSettledVPN(), noneReason(), pinnedResult(), reasonRank() (+7 more)

### Community 77 - "model.Snapshot"
Cohesion: 0.06
Nodes (9): TestNodeViewCloneIsDeep(), TestNodeViewID(), TestSiteAndVPNViewCloneAreDeep(), TestRoundResultNode(), TestListenerSpecPortFor(), OutageOf(), NodeClass, RouteView (+1 more)

### Community 78 - "stackFor"
Cohesion: 0.33
Nodes (10): ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost(), TestControlRejects() (+2 more)

### Community 79 - "sysinfo.go"
Cohesion: 0.09
Nodes (27): goodSys(), fdLimit(), openPipe(), osFdLimit(), osPipe(), osPortRange(), osSomaxconn(), pipeProbe() (+19 more)

### Community 80 - "crypto/x509.CertPool"
Cohesion: 0.31
Nodes (6): loadCAPool(), parseCAPool(), TestCAFileIsADirectory(), TestCAFileErrors(), testCertificate(), TestTLSHandshakeThroughTheProxy()

### Community 81 - "time.Time"
Cohesion: 0.08
Nodes (36): addressesDoc, countersDoc, fakeListeners, holdDoc, listenerDoc, nodeDoc, outageClassDoc, outageDoc (+28 more)

### Community 82 - "newPathRig"
Cohesion: 0.09
Nodes (52): DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails() (+44 more)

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
Nodes (8): hasLog(), orDash(), pairText(), parseResult(), siteKey(), fixture, nodeIn, step

### Community 90 - "config-dr-mixed.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 91 - "Listener"
Cohesion: 0.19
Nodes (22): nextAcceptBackoff(), StartListener(), closeWithin(), joinWithin(), listenerOptions(), newFakeSocket(), newServed(), startPathListener() (+14 more)

### Community 92 - "config-dr-single.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 93 - "5. Scenarios"
Cohesion: 0.11
Nodes (18): 5.4 HA with DR on one site only, 5.5 Several replicas, 5.6 Routes that target a standby node or the standby site, 5.7 Added scenarios, 5.9 Positive confirmation, 5. Scenarios, SC52 -- Slot availability, SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted (+10 more)

### Community 95 - "bytes.Buffer"
Cohesion: 0.12
Nodes (4): syncBuf, syncBuffer, syncBuffer, lockedBuffer

### Community 96 - "io.Writer"
Cohesion: 0.10
Nodes (34): checkConfig(), complain(), configFlag(), execute(), healthcheck(), main(), osEnv(), printLine() (+26 more)

### Community 97 - "net.Addr"
Cohesion: 0.15
Nodes (4): listenerThatFails, brokenSocket, addrConn, addrConn

### Community 98 - "Listen"
Cohesion: 0.05
Nodes (68): result, rig, TestServeWithACancelledContextReturnsAtOnce(), startBackend(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), TestDefaultScriptRequiresAuth() (+60 more)

### Community 99 - "loader"
Cohesion: 0.21
Nodes (5): named, refs, socketKey(), structErr(), vpnErr()

### Community 100 - "model.BuildInfo"
Cohesion: 0.40
Nodes (3): TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue()

### Community 101 - "newRig"
Cohesion: 0.08
Nodes (45): get(), newRig(), testCAPEM(), withConfig(), routeStates(), TestReadinessTurnsToDrainingOnStop(), TestReadyStaysTrueWhileEveryRouteRefuses(), TestReadyzFollowsTheWarmUp() (+37 more)

### Community 102 - "Backend"
Cohesion: 0.15
Nodes (4): Backend, countListener, Announcement(), failingListener

### Community 103 - "5.2 DR only"
Cohesion: 0.14
Nodes (14): 5.2 DR only, SC31 -- Steady state, mixed roles, SC32 -- Controlled switchover of one VPN, SC33 -- Switchover of all VPNs, SC34 -- Active site lost, nobody promotes yet; then B is promoted, SC35 -- Failed site returns still active, SC36 -- Promotion before demotion, SC37 -- VPN shut down at the active site (+6 more)

### Community 104 - "4. The rules in plain words"
Cohesion: 0.15
Nodes (13): 4.1 Rounds and requests, 4.2 The node, 4.3.1 Choosing the target, 4.3.2 The hold of a silent target, 4.3.3 Positive confirmation, 4.3.4 Two active nodes: the conflict hold, 4.3 The site, 4.4 The VPN value and the DR decision (+5 more)

### Community 105 - "newRecorder"
Cohesion: 0.15
Nodes (19): New(), NewRegistry(), formatBound(), hasSample(), newRecorder(), readGolden(), scrape(), TestBrokerTextNeverBecomesALabelValue() (+11 more)

### Community 107 - "solace-proxy -- behaviour and scenarios"
Cohesion: 0.17
Nodes (11): 1. Summary, 2.1 The settings these rules use, 2.2 Figures that follow from the settings, 2. Settings and timings, 6. How long things take, 8. Decisions behind this behaviour, 9.1 Agent defaults the human may overrule, 9.2 Not verified on a broker (+3 more)

### Community 108 - ".gauges"
Cohesion: 0.09
Nodes (15): AllVerdicts(), AllVPNValues(), lowerHyphen(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels(), TestStateTexts() (+7 more)

### Community 109 - "NewError"
Cohesion: 0.10
Nodes (22): AdminSpec, gates, TestAdminBindRefusesWhatItCannotRead(), AdminBind(), decode(), decoderText(), lint(), lossy() (+14 more)

### Community 111 - "AllRejectReasons"
Cohesion: 0.09
Nodes (14): checkEnum(), TestRouteOutcomeState(), AllDialErrorReasons(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid() (+6 more)

### Community 112 - "ResolveFiles"
Cohesion: 0.24
Nodes (9): Files, OSReader(), ResolveFiles(), caPEM(), fakeReader(), TestOSReaderReadsRealFiles(), TestResolveFilesReadsCredentialsAndCA(), TestResolveFilesRefusesACAWithoutCertificates() (+1 more)

### Community 113 - "net.Conn"
Cohesion: 0.08
Nodes (14): DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), NewDialer(), newScriptDialer(), KeepAliveConfig(), TestKeepAliveConfigCarriesTheLeg(), dialWithin(), oneConnListener (+6 more)

### Community 114 - "Process"
Cohesion: 0.28
Nodes (7): Process, rig, Run(), start(), up(), osListen(), Listen()

### Community 115 - "newForwarder"
Cohesion: 0.32
Nodes (11): newForwarder(), tcpAddr(), TestForwardDialFailureShowsErrno(), TestForwardPlainDialsWithoutSourceOrHook(), TestForwardTransparentChecksTheClientBeforeLookingUp(), TestForwardTransparentPeerNotIPAndPort(), TestForwardTransparentRefusesBeforeAnyDial(), TestForwardTransparentSourceAndFamilyFilter() (+3 more)

### Community 116 - "Keys"
Cohesion: 0.09
Nodes (22): Configuration, Deployment shapes, Error format, Keys, Limits, keepalive, admin, log, reload, shutdown, Listeners, Loading and checking, Probes (+14 more)

### Community 117 - "5.3 HA with DR"
Cohesion: 0.22
Nodes (9): 5.3 HA with DR, SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady, SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby, SC46 -- HA failover on the standby site (b1 to b2), SC47 -- HA failover and DR switch at the same time, SC48 -- SEMP lost on the HA-active node of the active site only, SC49 -- SEMP lost on both nodes of one site, or on all four nodes, SC50 -- No HA-active node at a site (+1 more)

### Community 118 - "run"
Cohesion: 0.10
Nodes (44): modeFunc, TestForwardFlagErrors(), TestForwardFlagsReachTheHook(), TestForwardTransparentSetupAndListenErrors(), listenerFor(), writeTestFile(), defaultEnv(), dialWithin() (+36 more)

### Community 119 - "time.Duration"
Cohesion: 0.15
Nodes (8): notifyClock, newNotifyClock(), TestKeepaliveUserTimeout(), dialShare(), TestDialShare(), legUserTimeout(), SetUserTimeout(), heldTimerClock

### Community 120 - "5.8 The conflict hold"
Cohesion: 0.22
Nodes (9): 5.8 The conflict hold, SC63 -- An overlap that clears inside the hold, SC64 -- A conflict that comes and goes: one hold per episode, SC65 -- Proxy start or replica restart during a conflict, SC66 -- Both nodes of a conflict go unread, SC67 -- The claimer goes unread, SC68 -- The held node goes unread, SC69 -- An HA conflict and a DR conflict at once (+1 more)

### Community 121 - "7. What these rules cost"
Cohesion: 0.22
Nodes (9): 7.1 The 15 s hold, 7.2 SEMP is the only role signal, 7.3 H39: SEMP must answer within 3 s, and a miss is two rounds, 7.4 H38 and H40: two active nodes, and SEMP that is unreliable, 7.5 H34: what the conflict hold costs, 7.6 H41: who is refused at once, 7.7 Several replicas, 7.8 Other costs the specification lists (+1 more)

### Community 122 - "dialRequest"
Cohesion: 0.17
Nodes (6): dialOrder(), addrs(), TestDialOrderPutsTheLastGoodAddressFirst(), reserve(), dialRequest, nodeDial

### Community 123 - ".report"
Cohesion: 0.24
Nodes (5): recConn, sniServer, firstRecord(), TestFirstRecord(), TestRecConnKeepsAtMostMaxHello()

### Community 124 - "fakebroker/reply.go"
Cohesion: 0.24
Nodes (13): logBuffer, boolText(), cookieXML(), elem(), esc(), executeOK(), executeResult(), goodCookie() (+5 more)

### Community 125 - "3. How to read the timelines"
Cohesion: 0.29
Nodes (7): 3.1 What the proxy asks, 3.2 Samples, node states, site results, VPN values, 3.3 What a route does with them, 3.4 The cell notation in the scenario tables, 3.5 The refusal reasons, 3.6 What "refused", "held" and "dialled" mean for a client, 3. How to read the timelines

### Community 127 - "Recorder"
Cohesion: 0.22
Nodes (5): pick(), ours(), TestBadCallsAreDroppedNotPanics(), unknownID(), series

### Community 128 - "How to add a metric id"
Cohesion: 0.26
Nodes (16): How to add a metric id, TestOperationsDocNamesEveryMetricAndReason(), recordAll(), TestEveryDefinitionIsRegistered(), TestLabelValueListsGolden(), CounterIDs(), GaugeDefs(), GaugeIDs() (+8 more)

### Community 131 - "Script"
Cohesion: 0.20
Nodes (9): Auth, CookieShape, Paging, Redundancy, Script, VPN, pageLayout(), ownOther() (+1 more)

### Community 132 - ".handle"
Cohesion: 0.20
Nodes (7): forwarder, errnoText(), familyName(), relay(), sameFamily(), transparentSource(), abort()

### Community 133 - "counting"
Cohesion: 0.17
Nodes (5): counting, statusSource, TestCountingTalliesOnlyRouteTargetChanges(), newCounting(), panicRecorder

### Community 134 - "health_test.go"
Cohesion: 0.29
Nodes (11): Health, healthRig, Healthcheck(), osGet(), readyURL(), newHealthRig(), TestHealthcheckAsksReadyzOnTheAdminAddress(), TestHealthcheckFailures() (+3 more)

### Community 135 - "model/clock.go"
Cohesion: 0.18
Nodes (4): stepClock, systemClock, systemTicker, systemTimer

### Community 136 - ".plan"
Cohesion: 0.22
Nodes (9): controller, controlRequest, controlVPN, AllLocalStatuses(), LocalStatus, newController(), planVPN(), reply() (+1 more)

### Community 137 - "time.Time"
Cohesion: 0.15
Nodes (3): TestPeekRecorder(), peekRecorder, peekScriptConn

### Community 139 - "Config"
Cohesion: 0.11
Nodes (13): Config, Figures, ReloadSpec, ShutdownSpec, probeSettings(), proxySettings(), stateSettings(), reachable() (+5 more)

### Community 140 - ".fill"
Cohesion: 0.28
Nodes (13): dueAt(), checkCloses(), closedCount(), startCloseAll(), TestDueAtIsExactAndDoesNotOverflow(), TestRegistryCloseAllClosesWhatIsDueAfterALateTick(), TestRegistryCloseAllOf20000ConnectionsFinishesAtTheSpread(), TestRegistryCloseAllSkipsAConnectionThatEndedBeforeItsTurn() (+5 more)

### Community 141 - "Logging"
Cohesion: 0.10
Nodes (12): LogConfig, Logging, LogSpec, 16. Engineering defaults chosen by the agent, checkConnections(), TestEachLogConnectionsModeIsAccepted(), logLevel(), boolGauge() (+4 more)

### Community 142 - "readiness"
Cohesion: 0.22
Nodes (7): readiness, Logs, Operations, Start, self-checks and stop, /status, The admin endpoint, sample

### Community 143 - "Server"
Cohesion: 0.29
Nodes (4): New(), pprofHandler(), TestNewRejectsMissingDependencies(), writeJSON()

### Community 144 - "Deps"
Cohesion: 0.53
Nodes (6): Deps, 11. Module boundaries and style, HeartbeatSource, ReadinessSource, SnapshotSource, StatusSource

### Community 153 - "labcapture/store_test.go"
Cohesion: 0.70
Nodes (4): repeatStep, driveRepeat(), TestRepeatEndsWhenASlowRunPassesTheEnd(), TestRepeatNumbersARunByItsTickAndDropsTheTicksOfASlowRun()

### Community 155 - "fileOps"
Cohesion: 0.12
Nodes (9): fakeFile, fakeInfo, fileOps, osFileOps(), readBounded(), ReadFile(), opsFor(), TestReadBoundedRefusals() (+1 more)

### Community 158 - "orderClock"
Cohesion: 0.25
Nodes (4): lastBefore(), TestTickerOriginIsTakenFirst(), orderClock, orderTicker

### Community 159 - "TestSettingsEnumTexts"
Cohesion: 0.15
Nodes (6): AllFdChecks(), AllProtocols(), AllSempSchemes(), TestSettingsEnumTexts(), FdCheck, Protocol

### Community 162 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

### Community 163 - "model.VPNEntry"
Cohesion: 0.60
Nodes (3): newVPNAcc(), vpnAcc, vpnSet

### Community 165 - "panicStorm"
Cohesion: 0.21
Nodes (8): newStuckResolver(), awaitLog(), panicStorm(), startPanickingListener(), TestPanicLineIsRateLimitedPerListener(), TestPanicStormOnOneListenerDoesNotSilenceAnother(), stuckResolver, logBuffer

### Community 166 - "fakeDialer"
Cohesion: 0.33
Nodes (3): noDial, recDialer, fakeDialer

### Community 167 - "NewRegistry"
Cohesion: 0.50
Nodes (3): NewRegistry(), TestNewRegistryChecksItsOptions(), RegistryOptions

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 663 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **32 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Work orders` connect `Work orders` to `WO-03 Shared model, validation gate, secret type`, `4. Control plane`, `Keys`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.06060606060606061 - nodes in this community are weakly interconnected._
- **Why does `instance` connect `instance` to `Work orders`, `counting`, `4. Control plane`, `Config`, `Logging`, `readiness`, `Server`, `github.com/hafio/solace-proxy/internal/model.Heartbeat`, `control.go`, `11. Module boundaries and style`, `Handler`, `NewRegistry`, `BrokerText`, `Stopper`, `lineLogger`, `model.ListenerSpec`, `WO-03 Shared model, validation gate, secret type`, `Listener`, `newRig`, `Process`, `Keys`, `Recorder`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Should `newEnv` be split into smaller, more focused modules?**
  _Cohesion score 0.04712301587301587 - nodes in this community are weakly interconnected._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05405405405405406 - nodes in this community are weakly interconnected._
- **Should `dev.ps1` be split into smaller, more focused modules?**
  _Cohesion score 0.14112903225806453 - nodes in this community are weakly interconnected._