# Graph Report - solace-proxy  (2026-12-22)

## Corpus Check
- 254 files · ~446,849 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 17 file(s) not represented in the graph (top: (none) 15, .golden 2)

## Summary
- 4014 nodes · 17303 edges · 174 communities (141 shown, 33 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 2750 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `fc5a36e8`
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
- testkit.FakeClock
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
- probes_test.go
- image
- SiteName
- context.Context
- Error
- relay_test.go
- BrokerText
- binaries
- model.ListenerSpec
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
- fakebroker/config.go
- One round
- runRESTProbe
- newRig
- mustParse
- Dial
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
- RefuseOutcome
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
- proxy.Listener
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
- AllVerdicts
- Config
- requestResult
- AllRejectReasons
- files.go
- net.Conn
- github.com/hafio/solace-proxy/internal/model.Clock
- newForwarder
- Keys
- 5.3 HA with DR
- run
- time.Duration
- 5.8 The conflict hold
- 7. What these rules cost
- Entry
- .report
- fakebroker/reply.go
- 3. How to read the timelines
- model.Activity
- Recorder
- How to add a metric id
- rig
- usageError
- Script
- model.DialSpec
- counting
- health_test.go
- .C
- .plan
- time.Time
- model.Timer
- Settings
- .fill
- log/slog.Level
- Deps
- Server
- checkRoundInvariants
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
- fileOps
- closeCounter
- Stopper
- orderClock
- TestSettingsEnumTexts
- harness
- github.com/hafio/solace-proxy/internal/model.RoundResult
- fakeInfo
- .CloseAll
- Boundaries
- panicStorm
- fakeDialer
- sourceAllowed
- TestPeekStandardLibraryParsing
- model.SempScheme
- listenerThatFails
- failingListener
- secondAcceptFails
- failReader

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 82 edges
2. `newPathRig()` - 68 edges
3. `instance` - 64 edges
4. `NewFakeClock()` - 54 edges
5. `haSteady()` - 53 edges
6. `mut()` - 50 edges
7. `mustParse()` - 48 edges
8. `refuse()` - 47 edges
9. `newHarness()` - 46 edges
10. `Listen()` - 41 edges

## Surprising Connections (you probably didn't know these)
- `WO-01 Repo skeleton` --references--> `healthcheck()`  [INFERRED]
  docs/plan/work-orders.md → cmd/solace-proxy/main.go
- `Logs` --references--> `instance`  [INFERRED]
  docs/operations.md → internal/app/build.go
- `WO-08a SNI peek and route tables` --references--> `FuzzPeek()`  [INFERRED]
  docs/plan/work-orders.md → internal/proxy/peek_fuzz_test.go
- `WO-08b Listeners, accept path, dial` --references--> `Dial()`  [INFERRED]
  docs/plan/work-orders.md → internal/testkit/net.go
- `WO-12 Metrics, admin endpoint, logging` --references--> `instance`  [INFERRED]
  docs/plan/work-orders.md → internal/app/build.go

## Import Cycles
- None detected.

## Communities (174 total, 33 thin omitted)

### Community 0 - "env"
Cohesion: 0.16
Nodes (19): steps, BUILD_TARGETS, GH_TOKEN, LATEST, REF, SHIP_IMAGE, SHIP_LIBRARY, TAG (+11 more)

### Community 1 - "Work orders"
Cohesion: 0.07
Nodes (27): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane, Phase G -- Roles (+19 more)

### Community 2 - "scenarios_ha_test.go"
Cohesion: 0.07
Nodes (48): TestR6RejectedCredentials(), ha(), haSteady(), TestSC10FailedNodeReturnsAsStandby(), TestSC11BothNodesDown(), TestSC12BothNodesReportActive(), TestSC13NeitherNodeReportsActive(), TestSC15SempDownOnActiveNode() (+40 more)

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
Cohesion: 0.40
Nodes (3): asNet(), TestErrorClassification(), TestIsRefusedIsWSAECONNREFUSED()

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
Cohesion: 0.02
Nodes (154): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), CookieShape, Paging, readDoc() (+146 more)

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
Cohesion: 0.16
Nodes (7): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), Call, Op

### Community 22 - "testkit.FakeClock"
Cohesion: 0.24
Nodes (4): drain(), entry, fakeTicker, fakeTimer

### Community 23 - "net/netip.Addr"
Cohesion: 0.10
Nodes (13): fakeResolver, resolver, newFakeResolver(), dialOrder(), addrs(), TestDialOrderPutsTheLastGoodAddressFirst(), listenerLimit(), countingResolver (+5 more)

### Community 24 - "control.go"
Cohesion: 0.16
Nodes (6): errorDoc, healthDoc, readyDoc, status, step, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.11
Nodes (29): checkCase, row, scanResult, Architecture, How to add a package, Package map, The import test, checkCases() (+21 more)

### Community 26 - "text"
Cohesion: 0.16
Nodes (24): keyProblem, problemKind, rawAdmin, rawConfig, rawDefault, rawKeepalive, rawLeg, rawLimits (+16 more)

### Community 27 - "runner"
Cohesion: 0.19
Nodes (7): TestStaleEndEventsAreIgnored(), kindIndex(), kinds(), newRunner(), TestSchedulerSkipsMissedTicks(), runner, schedule

### Community 28 - "VPNName"
Cohesion: 0.13
Nodes (22): AllCrossChecks(), Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), StepCheck() (+14 more)

### Community 29 - "instance"
Cohesion: 0.08
Nodes (9): Logging, instance, step, closer(), nodeResult(), round(), boolGauge(), fdNeed() (+1 more)

### Community 30 - "env"
Cohesion: 0.09
Nodes (6): Site, stalledNode(), defaultProbes(), ProbeSpec, countBeat, env

### Community 31 - "Prober"
Cohesion: 0.20
Nodes (7): newTLSConfig(), TestDuplicateNodeAndVPNInSettings(), newVPNSet(), config, Prober, reloadReq, Settings

### Community 32 - "11. Module boundaries and style"
Cohesion: 0.12
Nodes (11): Deps, fakeReady, fakeStatus, Startup, AllReloadResults(), Readiness, ReadinessSource, ReloadResult (+3 more)

### Community 33 - "SetLegOptions"
Cohesion: 0.23
Nodes (15): option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake(), TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(), TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg(), TestUserTimeoutDefaultIs10000msOnBothLegs() (+7 more)

### Community 34 - "Handler"
Cohesion: 0.11
Nodes (12): NewHandler(), TestNewHandlerRejectsMissingDependencies(), resetConn(), sniAttr(), TestSNIAttr(), closeLine, dialRequest, Handler (+4 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.27
Nodes (25): admit(), ask(), newTestRegistry(), noViolations(), openGauge(), refused(), startWait(), TestRegistryAdmitWithoutACloseFunctionPanics() (+17 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.05
Nodes (58): TestHealthzFromHeartbeats(), NewLogging(), TestNewLoggingRefusesBadInput(), TestPackagesThatAddTheirOwnComponentGetOneAttributePerLine(), TestTimeComesFromTheInjectedClockInUTC(), TestBeatsReturnsACopy(), SelfSignedCert(), TestDelayOnADeadConnectionEnds() (+50 more)

### Community 38 - "probes_test.go"
Cohesion: 0.17
Nodes (18): recordingServer, timeoutErr, TestOneManifestPerRunOfAMode(), files(), pemOf(), readJSON(), splitAddr(), restHarness() (+10 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): env, DOCKERFILE, NO_COLOR, PLATFORMS, env, if, needs, outputs (+3 more)

### Community 40 - "SiteName"
Cohesion: 0.08
Nodes (21): AllSlots(), TestSlot(), TestRouteOutcomeState(), AllRefusalReasons(), TestRefusalReasonValid(), AllRouteStates(), TestRefuseOutcomeResetsForEveryRefusalReason(), ApplyStarting() (+13 more)

### Community 41 - "context.Context"
Cohesion: 0.12
Nodes (22): utcTime(), lookup(), stateOf(), xmlWhere(), checkCookie(), cookieLeaf(), TestSmallTypesAndErrors(), itoa() (+14 more)

### Community 43 - "relay_test.go"
Cohesion: 0.20
Nodes (44): abort(), attached(), awaitArmed(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern() (+36 more)

### Community 44 - "BrokerText"
Cohesion: 0.15
Nodes (8): BrokerText(), TestBrokerText(), trimXML(), deref(), newVPNAcc(), addrCache, vpnAcc, vpnSet

### Community 45 - "binaries"
Cohesion: 0.10
Nodes (21): if, needs, permissions, runs-on, strategy, needs, uses, permissions (+13 more)

### Community 46 - "model.ListenerSpec"
Cohesion: 0.20
Nodes (17): byBind(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), NewRouteTables(), NewRouteTableStore(), routePlainListener(), routeTableFor(), sniRoute(), sniRouteListener() (+9 more)

### Community 47 - "rules_test.go"
Cohesion: 0.11
Nodes (51): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), NewDebounce(), TestR13Rule1FreshAnswers(), activeA() (+43 more)

### Community 48 - "net.TCPConn"
Cohesion: 0.12
Nodes (10): fillUntilBlocked(), tcp(), panicAfterTheDial(), panicInTheDial(), streamCopy(), legUserTimeout(), SetUserTimeout(), pathRig (+2 more)

### Community 49 - "config-dr.yaml"
Cohesion: 0.05
Nodes (41): admin, bind, group, listeners, allow_sources, backend_port, bind, name (+33 more)

### Community 50 - "state.Store"
Cohesion: 0.11
Nodes (17): RouteIDs(), TestRouteIDs(), AllSiteStates(), HoldRuns(), flag(), resolvedReadings(), routeSpecs(), siteNames() (+9 more)

### Community 51 - "NewError"
Cohesion: 0.09
Nodes (38): 4. Go standard library (Go 1.27.5 source), cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError() (+30 more)

### Community 52 - "registry.go"
Cohesion: 0.24
Nodes (11): bindCheck(), buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile() (+3 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.23
Nodes (6): Counts, Request, credentialOK(), newRequest(), respond(), TestCredentialAlwaysComparesBoth()

### Community 54 - "scenarios_dr_test.go"
Cohesion: 0.07
Nodes (63): dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node(), route() (+55 more)

### Community 55 - "Stopper"
Cohesion: 0.11
Nodes (19): Dial errors, Metrics, Refusal reasons, Reject reasons, closeFailed(), TestCloseFailed(), startStoppable(), AllCloseReasons() (+11 more)

### Community 56 - "newHarness"
Cohesion: 0.15
Nodes (27): CheckMoreCookie(), TestCheckMoreCookie(), newRecordingServer(), okReply(), plantCredentials(), TestCaptureCountForm(), TestCaptureCountRefusedBeforeAnyRequest(), TestCaptureCountsWhatTheMaskChanged() (+19 more)

### Community 57 - "Boundaries"
Cohesion: 0.13
Nodes (27): cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck() (+19 more)

### Community 58 - "fakebroker/config.go"
Cohesion: 0.17
Nodes (14): backendSpec, config, multiFlag, nodeSpec, BindAddr(), Name(), Enum(), parseBackend() (+6 more)

### Community 59 - "One round"
Cohesion: 0.11
Nodes (19): One round, RoleFromText(), TestRoleFromText(), OutageOf(), TestR17MateView(), TestR3PendingSample(), TestR8Sample(), FailedSample() (+11 more)

### Community 60 - "runRESTProbe"
Cohesion: 0.06
Nodes (53): fetch(), capturer, credentials, exchange, fileEntry, labConfig, manifest, manifestNode (+45 more)

### Community 61 - "newRig"
Cohesion: 0.07
Nodes (47): result, rig, rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestDefaultScriptRequiresAuth(), TestGzipReply() (+39 more)

### Community 62 - "mustParse"
Cohesion: 0.06
Nodes (86): Delta, WO-14 Hot reload, Diff(), TestDiffBindAddedAndRemoved(), TestDiffNoChangeIsEmpty(), TestDiffRespellingABindIsARemovalAndAnAddition(), TestDiffRestartKeys(), TestDiffSameBindIsATableChange() (+78 more)

### Community 63 - "Dial"
Cohesion: 0.31
Nodes (14): Dial(), TestForwardEndToEnd(), TestForwardFlagsReachTheHook(), goRun(), listenerFor(), waitFor(), hello(), startSNI() (+6 more)

### Community 64 - "5.1 HA only"
Cohesion: 0.06
Nodes (31): 5.1 HA only, SC10 -- Failed node returns as standby, SC11 -- Both nodes down, SC12 -- Both nodes report active, SC13 -- Neither node reports active, SC14 -- Monitor node configured by mistake, SC15 -- SEMP down on the active node only, SC16 -- SEMP down on both nodes, no broker event (+23 more)

### Community 65 - "CounterDefs"
Cohesion: 0.24
Nodes (11): AllProbeKinds(), labelValues(), CounterDefs(), GaugeDefs(), HistogramDefs(), allDefs(), fixedLabel(), openLabel() (+3 more)

### Community 66 - "ListenerSpec"
Cohesion: 0.12
Nodes (11): listenerSettings(), newRouteTable(), routeTablesOrEmpty(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision (+3 more)

### Community 67 - "scrub.go"
Cohesion: 0.10
Nodes (32): scrubber, scrubClass, scrubKey, scrubMap, countBody(), firstError(), parseRunFlags(), runForward() (+24 more)

### Community 68 - "newRig"
Cohesion: 0.10
Nodes (33): New(), startServing(), TestHeadAnswersLikeGetWithoutBody(), TestHeadOverTheWireHasNoBody(), TestHealthzDoesNotDependOnBrokers(), TestMethodsOtherThanGetAndHeadAreRefused(), TestMetricsIsMounted(), TestNewRejectsMissingDependencies() (+25 more)

### Community 69 - "model.ListenerStatus"
Cohesion: 0.20
Nodes (3): AllSourceModes(), AllTopologies(), SourceMode

### Community 70 - "wantErr"
Cohesion: 0.08
Nodes (40): How to add a validated field, diffKeys(), fieldKeys(), TestEveryFieldHasARuleAndEveryRuleAField(), TestEveryFieldIsDocumented(), AllowSource(), AllowSources(), TestAllowSource() (+32 more)

### Community 71 - "numbers_test.go"
Cohesion: 0.15
Nodes (16): Bool(), Duration(), fmtDuration(), Int(), intValue(), Port(), portValue(), TestDuration() (+8 more)

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.13
Nodes (10): 10. Security, 11. Module boundaries and style, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type, Admin surface (`internal/admin`), Logs (`internal/admin`, logging setup) (+2 more)

### Community 73 - "execResult"
Cohesion: 0.15
Nodes (13): reply, countRequest, countShow, countVPN, pageDoc, execResult, p1Doc, p2aDoc (+5 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.07
Nodes (17): AllByteDirections(), AllModes(), AllNodeRoles(), AllOutcomeKinds(), AllProbeResults(), AllReadingKinds(), AllSamples(), AllSiteResultKinds() (+9 more)

### Community 75 - "Design"
Cohesion: 0.11
Nodes (18): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 5. Role-targeted listeners (H4), 6.1 Connection path (+10 more)

### Community 76 - "VPNInput"
Cohesion: 0.20
Nodes (18): What the store keeps, episodeConflict(), episodeQuiet(), ShortenDeadline(), TestR30ConflictHold(), heldPicture(), NextSettledVPN(), noneReason() (+10 more)

### Community 77 - "RefuseOutcome"
Cohesion: 0.07
Nodes (24): TestReadinessNeedsBoundListenersAWarmUpAndNoDrain(), RefuseOutcome(), TestSiteAndVPNViewCloneAreDeep(), NewInitialSnapshot(), NewSnapshot(), a1(), sampleData(), TestInitialSnapshot() (+16 more)

### Community 78 - "scrub_test.go"
Cohesion: 0.26
Nodes (19): fullMap(), runScrubMode(), scrubWith(), storedExchange(), TestScrubCancelled(), TestScrubDirectoryCreateFailure(), TestScrubDirectoryNameLeakIsNotCreated(), TestScrubEveryClass() (+11 more)

### Community 79 - "sysinfo.go"
Cohesion: 0.09
Nodes (27): goodSys(), fdLimit(), openPipe(), osFdLimit(), osPipe(), osPortRange(), osSomaxconn(), pipeProbe() (+19 more)

### Community 80 - "requestResult"
Cohesion: 0.11
Nodes (4): TestNodeViewCloneIsDeep(), TestNodeViewID(), TestRoundResultNode(), TestListenerSpecPortFor()

### Community 81 - "time.Time"
Cohesion: 0.13
Nodes (34): addressesDoc, countersDoc, fakeListeners, holdDoc, listenerDoc, nodeDoc, outageClassDoc, outageDoc (+26 more)

### Community 82 - "newPathRig"
Cohesion: 0.10
Nodes (48): DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails(), TestDialRefusedByTheNode() (+40 more)

### Community 83 - "env"
Cohesion: 0.18
Nodes (11): fakeRaw, optCall, optionSetter, recordSetter, transparentOptions, platformTransparent(), newTransparentControl(), platformTransparent() (+3 more)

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
Cohesion: 0.17
Nodes (27): osListen(), NewSystemClock(), TestSystemClock(), Listen(), StartListener(), closeWithin(), listenerOptions(), newFakeSocket() (+19 more)

### Community 92 - "config-dr-single.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 93 - "5. Scenarios"
Cohesion: 0.11
Nodes (18): 5.4 HA with DR on one site only, 5.5 Several replicas, 5.6 Routes that target a standby node or the standby site, 5.7 Added scenarios, 5.9 Positive confirmation, 5. Scenarios, SC52 -- Slot availability, SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted (+10 more)

### Community 94 - "proxy.Listener"
Cohesion: 0.12
Nodes (5): brokenSocket, rig, joinWithin(), acceptResult, fakeSocket

### Community 95 - "bytes.Buffer"
Cohesion: 0.12
Nodes (4): syncBuf, syncBuffer, syncBuffer, lockedBuffer

### Community 96 - "io.Writer"
Cohesion: 0.12
Nodes (29): checkConfig(), complain(), configFlag(), execute(), healthcheck(), main(), osEnv(), printLine() (+21 more)

### Community 97 - "net.Addr"
Cohesion: 0.20
Nodes (4): addrConn, lateListener, addrConn, transparentSource()

### Community 98 - "fakebroker/main_test.go"
Cohesion: 0.07
Nodes (58): TestServeWithACancelledContextReturnsAtOnce(), NewBackend(), startBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted() (+50 more)

### Community 99 - "loader"
Cohesion: 0.15
Nodes (7): loader, named, refs, socketKey(), structErr(), vpnErr(), count()

### Community 100 - "model.BuildInfo"
Cohesion: 0.40
Nodes (3): TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue()

### Community 101 - "newRig"
Cohesion: 0.10
Nodes (33): get(), newRig(), withConfig(), routeStates(), TestReadinessTurnsToDrainingOnStop(), TestReadyStaysTrueWhileEveryRouteRefuses(), TestReadyzFollowsTheWarmUp(), TestTargetChangeIsLoggedAndCountedOnce() (+25 more)

### Community 102 - "Backend"
Cohesion: 0.13
Nodes (7): Backend, BackendMode, countListener, stack, Announcement(), BackendModes(), TestBackendModesList()

### Community 103 - "5.2 DR only"
Cohesion: 0.14
Nodes (14): 5.2 DR only, SC31 -- Steady state, mixed roles, SC32 -- Controlled switchover of one VPN, SC33 -- Switchover of all VPNs, SC34 -- Active site lost, nobody promotes yet; then B is promoted, SC35 -- Failed site returns still active, SC36 -- Promotion before demotion, SC37 -- VPN shut down at the active site (+6 more)

### Community 104 - "4. The rules in plain words"
Cohesion: 0.15
Nodes (13): 4.1 Rounds and requests, 4.2 The node, 4.3.1 Choosing the target, 4.3.2 The hold of a silent target, 4.3.3 Positive confirmation, 4.3.4 Two active nodes: the conflict hold, 4.3 The site, 4.4 The VPN value and the DR decision (+5 more)

### Community 105 - "newRecorder"
Cohesion: 0.14
Nodes (19): New(), NewRegistry(), formatBound(), hasSample(), newRecorder(), readGolden(), scrape(), TestBrokerTextNeverBecomesALabelValue() (+11 more)

### Community 107 - "solace-proxy -- behaviour and scenarios"
Cohesion: 0.17
Nodes (11): 1. Summary, 2.1 The settings these rules use, 2.2 Figures that follow from the settings, 2. Settings and timings, 6. How long things take, 8. Decisions behind this behaviour, 9.1 Agent defaults the human may overrule, 9.2 Not verified on a broker (+3 more)

### Community 108 - "AllVerdicts"
Cohesion: 0.15
Nodes (7): AllVerdicts(), AllVPNValues(), lowerHyphen(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels()

### Community 109 - "Config"
Cohesion: 0.10
Nodes (20): AdminSpec, Config, Figures, gates, ReloadSpec, ShutdownSpec, probeSettings(), proxySettings() (+12 more)

### Community 110 - "requestResult"
Cohesion: 0.27
Nodes (7): timeoutResult(), endEvent, flight, nodeState, openRound, requestResult, slot

### Community 111 - "AllRejectReasons"
Cohesion: 0.11
Nodes (12): checkEnum(), AllDialErrorReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestStateTexts(), TestVPNStatesExcludeRouteOnlyReasons(), AllVPNStates() (+4 more)

### Community 112 - "files.go"
Cohesion: 0.12
Nodes (17): Files, Reader, Error format, Loading and checking, WO-06 Config schema, strict parse, check-config, TestStartupSummaryAndGauges(), Hash(), OSReader() (+9 more)

### Community 113 - "net.Conn"
Cohesion: 0.10
Nodes (14): DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), dialWithin(), readUntilClosed(), TestReadUntilClosed(), oneConnListener, scriptedConn, peekTeeConn (+6 more)

### Community 114 - "github.com/hafio/solace-proxy/internal/model.Clock"
Cohesion: 0.12
Nodes (16): Process, 16. Engineering defaults chosen by the agent, 3. Configuration, Phase F -- Integration, WO-12 Metrics, admin endpoint, logging, WO-13a App wiring, startup, self-checks, WO-13b Shutdown and drain, WO-15 Integration suite (+8 more)

### Community 115 - "newForwarder"
Cohesion: 0.32
Nodes (11): newForwarder(), tcpAddr(), TestForwardDialFailureShowsErrno(), TestForwardPlainDialsWithoutSourceOrHook(), TestForwardTransparentChecksTheClientBeforeLookingUp(), TestForwardTransparentPeerNotIPAndPort(), TestForwardTransparentRefusesBeforeAnyDial(), TestForwardTransparentSourceAndFamilyFilter() (+3 more)

### Community 116 - "Keys"
Cohesion: 0.15
Nodes (12): Configuration, Deployment shapes, Keys, Limits, keepalive, admin, log, reload, shutdown, Listeners, Probes, Resolution and transparent topology, Sites and nodes (+4 more)

### Community 117 - "5.3 HA with DR"
Cohesion: 0.22
Nodes (9): 5.3 HA with DR, SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady, SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby, SC46 -- HA failover on the standby site (b1 to b2), SC47 -- HA failover and DR switch at the same time, SC48 -- SEMP lost on the HA-active node of the active site only, SC49 -- SEMP lost on both nodes of one site, or on all four nodes, SC50 -- No HA-active node at a site (+1 more)

### Community 118 - "run"
Cohesion: 0.13
Nodes (24): modeFunc, TestForwardFlagErrors(), TestForwardTransparentSetupAndListenErrors(), writeTestFile(), defaultEnv(), dialWithin(), main(), modes() (+16 more)

### Community 119 - "time.Duration"
Cohesion: 0.12
Nodes (13): notifyClock, newNotifyClock(), TestKeepaliveUserTimeout(), dialShare(), TestDialShare(), nextAcceptBackoff(), TestNextAcceptBackoff(), legUserTimeout() (+5 more)

### Community 120 - "5.8 The conflict hold"
Cohesion: 0.22
Nodes (9): 5.8 The conflict hold, SC63 -- An overlap that clears inside the hold, SC64 -- A conflict that comes and goes: one hold per episode, SC65 -- Proxy start or replica restart during a conflict, SC66 -- Both nodes of a conflict go unread, SC67 -- The claimer goes unread, SC68 -- The held node goes unread, SC69 -- An HA conflict and a DR conflict at once (+1 more)

### Community 121 - "7. What these rules cost"
Cohesion: 0.22
Nodes (9): 7.1 The 15 s hold, 7.2 SEMP is the only role signal, 7.3 H39: SEMP must answer within 3 s, and a miss is two rounds, 7.4 H38 and H40: two active nodes, and SEMP that is unreliable, 7.5 H34: what the conflict hold costs, 7.6 H41: who is refused at once, 7.7 Several replicas, 7.8 Other costs the specification lists (+1 more)

### Community 122 - "Entry"
Cohesion: 0.12
Nodes (7): spyClock, reserve(), newSignalCtx(), ConnInfo, Entry, listenerCount, signalCtx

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
Nodes (6): pick(), ours(), TestBadCallsAreDroppedNotPanics(), unknownID(), Recorder, series

### Community 128 - "How to add a metric id"
Cohesion: 0.23
Nodes (15): How to add a metric id, TestOperationsDocNamesEveryMetricAndReason(), labelsFor(), recordAll(), TestEveryDefinitionIsRegistered(), TestLabelValueListsGolden(), CounterIDs(), GaugeIDs() (+7 more)

### Community 131 - "Script"
Cohesion: 0.16
Nodes (9): Auth, Failure, Redundancy, Script, VPN, pageLayout(), failureModes(), ownOther() (+1 more)

### Community 132 - "model.DialSpec"
Cohesion: 0.19
Nodes (5): NewDialer(), newScriptDialer(), forwarder, netDialer, scriptDialer

### Community 133 - "counting"
Cohesion: 0.13
Nodes (8): counting, statusSource, TestCountingTalliesOnlyRouteTargetChanges(), newCounting(), NewRegistry(), TestNewRegistryChecksItsOptions(), panicRecorder, RegistryOptions

### Community 134 - "health_test.go"
Cohesion: 0.29
Nodes (10): Health, healthRig, Healthcheck(), osGet(), readyURL(), newHealthRig(), TestHealthcheckAsksReadyzOnTheAdminAddress(), TestHealthcheckFailures() (+2 more)

### Community 136 - ".plan"
Cohesion: 0.22
Nodes (9): controller, controlRequest, controlVPN, AllLocalStatuses(), LocalStatus, newController(), planVPN(), reply() (+1 more)

### Community 137 - "time.Time"
Cohesion: 0.11
Nodes (5): TestPeekRecorder(), LowerEnd(), heartbeat, peekRecorder, peekScriptConn

### Community 139 - "Settings"
Cohesion: 0.17
Nodes (7): TestEachLogConnectionsModeIsAccepted(), reachable(), TestReachableConnections(), AllLogConnections(), rejectLevel(), TestRejectLevel(), Settings

### Community 140 - ".fill"
Cohesion: 0.33
Nodes (11): checkCloses(), closedCount(), startCloseAll(), TestRegistryCloseAllClosesWhatIsDueAfterALateTick(), TestRegistryCloseAllOf20000ConnectionsFinishesAtTheSpread(), TestRegistryCloseAllSkipsAConnectionThatEndedBeforeItsTurn(), TestRegistryCloseAllSpreadsTheClosesEvenlyOnTheFakeClock(), TestRegistryCloseAllStepHasAFloorAndStaysInsideTheSpread() (+3 more)

### Community 141 - "log/slog.Level"
Cohesion: 0.14
Nodes (7): clockHandler, LogConfig, LogSpec, checkConnections(), newHandler(), logLevel(), TestLogLevelMapping()

### Community 142 - "Deps"
Cohesion: 0.13
Nodes (11): fakeHeartbeats, beats, readiness, Logs, Operations, Start, self-checks and stop, /status, The admin endpoint (+3 more)

### Community 143 - "Server"
Cohesion: 0.33
Nodes (4): Server, pprofHandler(), writeJSON(), abort()

### Community 144 - "checkRoundInvariants"
Cohesion: 0.10
Nodes (11): Checks, logs and metrics, Driving the store, How to change a rule, Reload, The state machine (`internal/state`), checkRoundInvariants(), sameSiteEpisode(), TestStoreInvariants() (+3 more)

### Community 153 - "labcapture/store_test.go"
Cohesion: 0.70
Nodes (4): repeatStep, driveRepeat(), TestRepeatEndsWhenASlowRunPassesTheEnd(), TestRepeatNumbersARunByItsTickAndDropsTheTicksOfASlowRun()

### Community 155 - "fileOps"
Cohesion: 0.20
Nodes (8): fakeFile, fileOps, osFileOps(), readBounded(), ReadFile(), opsFor(), TestReadBoundedRefusals(), TestReadFileOnTheRealFileSystem()

### Community 157 - "Stopper"
Cohesion: 0.21
Nodes (7): NewStopper(), stopReads(), TestStopBeforeSetUpstreamReachesTheUpstreamLeg(), TestStopperKeepsItsDeadlineOverTheDeadlinesOfTheHandshake(), TestStopperRunsTheRegisteredFunctionOnce(), stopGuard, Stopper

### Community 158 - "orderClock"
Cohesion: 0.25
Nodes (4): lastBefore(), TestTickerOriginIsTakenFirst(), orderClock, orderTicker

### Community 159 - "TestSettingsEnumTexts"
Cohesion: 0.18
Nodes (6): AllFdChecks(), AllProtocols(), AllSNIActions(), TestSettingsEnumTexts(), FdCheck, Protocol

### Community 164 - "Boundaries"
Cohesion: 0.33
Nodes (5): Boundaries, HealthcheckOS(), RunOS(), TestHealthcheckOSAsksARunningEndpoint(), TestRunOSAndHealthcheckOSFailOnAMissingConfig()

### Community 165 - "panicStorm"
Cohesion: 0.33
Nodes (5): awaitLog(), panicStorm(), TestPanicLineIsRateLimitedPerListener(), TestPanicStormOnOneListenerDoesNotSilenceAnother(), stuckResolver

### Community 167 - "sourceAllowed"
Cohesion: 0.33
Nodes (5): sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), SourceKey(), TestSourceKeyUnmapsAndDropsTheZone()

### Community 168 - "TestPeekStandardLibraryParsing"
Cohesion: 0.60
Nodes (6): peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 653 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **33 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `instance` connect `instance` to `counting`, `4. Control plane`, `Deps`, `Server`, `net/netip.Addr`, `control.go`, `Prober`, `11. Module boundaries and style`, `Handler`, `model.ListenerSpec`, `state.Store`, `Stopper`, `newRig`, `WO-03 Shared model, validation gate, secret type`, `proxy.Listener`, `newRig`, `newRecorder`, `Config`, `github.com/hafio/solace-proxy/internal/model.Clock`, `Recorder`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.07142857142857142 - nodes in this community are weakly interconnected._
- **Why does `fixture` connect `fixture` to `scenarios_ha_test.go`, `proxy/registry_test.go`, `time.Time`, `testing.T`, `rules_test.go`, `checkRoundInvariants`, `state.Store`, `scenarios_dr_test.go`, `time.Duration`, `control.go`, `Recorder`, `bytes.Buffer`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `scenarios_ha_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.070578231292517 - nodes in this community are weakly interconnected._
- **Why does `lockedBuffer` connect `bytes.Buffer` to `control.go`, `env`, `net/netip.Addr`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05405405405405406 - nodes in this community are weakly interconnected._