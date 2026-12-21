# Graph Report - solace-proxy  (2026-12-22)

## Corpus Check
- 233 files · ~423,800 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 17 file(s) not represented in the graph (top: (none) 15, .golden 2)

## Summary
- 3726 nodes · 15529 edges · 151 communities (129 shown, 22 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 2560 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `0521353b`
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
- github.com/hafio/solace-proxy/internal/model.Clock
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
- config-dr.yaml
- Store
- NewError
- registry.go
- fakebroker.Node
- scenarios_dr_test.go
- Stopper
- newHarness
- Boundaries
- BindAddr
- nodeState
- runRESTProbe
- newRig
- mut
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
- labcapture/config.go
- model.NodeView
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
- model.DialSpec
- logBuffer
- io.Writer
- peekScriptConn
- Listen
- text
- model.BuildInfo
- TestSettingsEnumTexts
- Backend
- 5.2 DR only
- 4. The rules in plain words
- newRecorder
- brokenWriter
- solace-proxy -- behaviour and scenarios
- BrokerText
- parseRunFlags
- withProbes
- AllRefusalReasons
- files.go
- .handle
- fakebroker/main_test.go
- newForwarder
- Keys
- 5.3 HA with DR
- rejection
- NewRelayer
- 5.8 The conflict hold
- 7. What these rules cost
- fakebroker/reply.go
- .report
- multiFlag
- 3. How to read the timelines
- model.Activity
- Recorder
- mustParse
- timeoutErr
- usageError
- Server
- How to add a metric id
- fakeSocket
- Diff
- checkConfigRun
- creds.go
- peekScriptConn
- The state machine (`internal/state`)
- rig
- TestPeekStandardLibraryParsing
- Operations
- model.SempSpec
- Phase I -- Scale
- fakeDialer
- scriptedConn
- stringEnum
- deadlineError
- denyAll
- nodeChanged
- peekFault

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 81 edges
2. `newPathRig()` - 68 edges
3. `haSteady()` - 53 edges
4. `NewFakeClock()` - 50 edges
5. `newHarness()` - 46 edges
6. `mustParse()` - 45 edges
7. `Store` - 45 edges
8. `mut()` - 42 edges
9. `refuse()` - 40 edges
10. `newFixture()` - 40 edges

## Surprising Connections (you probably didn't know these)
- `WO-14 Hot reload` --references--> `Diff()`  [INFERRED]
  docs/plan/work-orders.md → internal/config/diff.go
- `How to change a rule` --references--> `TestStoreInvariants()`  [INFERRED]
  docs/architecture.md → internal/state/store_test.go
- `WO-08a SNI peek and route tables` --references--> `FuzzPeek()`  [INFERRED]
  docs/plan/work-orders.md → internal/proxy/peek_fuzz_test.go
- `WO-08b Listeners, accept path, dial` --references--> `Dial()`  [INFERRED]
  docs/plan/work-orders.md → internal/testkit/net.go
- `4. Go standard library (Go 1.27.5 source)` --references--> `ServerName()`  [INFERRED]
  docs/plan/facts.md → internal/validate/names.go

## Import Cycles
- None detected.

## Communities (151 total, 22 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.07
Nodes (29): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane, Phase F -- Integration, Phase G -- Roles (+21 more)

### Community 2 - "scenarios_ha_test.go"
Cohesion: 0.07
Nodes (53): TestR17MateView(), TestR24Deadlines(), TestR6RejectedCredentials(), ha(), haSteady(), TestSC10FailedNodeReturnsAsStandby(), TestSC11BothNodesDown(), TestSC12BothNodesReportActive() (+45 more)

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
Cohesion: 0.40
Nodes (3): asNet(), TestErrorClassification(), TestIsRefusedIsWSAECONNREFUSED()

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
Nodes (125): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestUnimplementedCommandsExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), readDoc(), TestDocsArePlainASCII() (+117 more)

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
Nodes (6): TestMetricDefOutOfRange(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), Call, Op

### Community 22 - "time.Duration"
Cohesion: 0.06
Nodes (23): TestHeartbeat(), TestHeartbeatKeepsTheMonotonicReading(), TestLogLimiterPrunesExpiredKeys(), TestKeepaliveUserTimeout(), nextAcceptBackoff(), TestNextAcceptBackoff(), legUserTimeout(), SetUserTimeout() (+15 more)

### Community 23 - "net/netip.Addr"
Cohesion: 0.08
Nodes (17): DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), newFakeResolver(), dialOrder(), addrs(), TestDialOrderPutsTheLastGoodAddressFirst(), listenerLimit(), countingResolver (+9 more)

### Community 24 - "control.go"
Cohesion: 0.15
Nodes (5): errorDoc, healthDoc, readyDoc, step, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.11
Nodes (29): checkCase, row, scanResult, Architecture, How to add a package, Package map, The import test, checkCases() (+21 more)

### Community 26 - "Boundaries"
Cohesion: 0.22
Nodes (18): RouteIDs(), TestRouteIDs(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), NewRouteTables(), NewRouteTableStore(), routePlainListener(), routeTableFor(), sniRoute() (+10 more)

### Community 27 - "runner"
Cohesion: 0.15
Nodes (11): kindIndex(), kinds(), timeoutResult(), endEvent, flight, nodeState, openRound, requestResult (+3 more)

### Community 28 - "VPNName"
Cohesion: 0.11
Nodes (26): Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), StepCheck(), ptr() (+18 more)

### Community 29 - "github.com/hafio/solace-proxy/internal/model.Clock"
Cohesion: 0.09
Nodes (11): clockHandler, Deps, LogConfig, Logging, Startup, LogSpec, checkConnections(), newHandler() (+3 more)

### Community 30 - "env"
Cohesion: 0.08
Nodes (5): TestR6BackoffEnds(), ProbeSpec, countBeat, env, lockedBuffer

### Community 31 - "Prober"
Cohesion: 0.10
Nodes (19): loadCAPool(), newTLSConfig(), TestCAFileIsADirectory(), TestDuplicateNodeAndVPNInSettings(), TestStaleEndEventsAreIgnored(), TestCAFileErrors(), New(), newRunner() (+11 more)

### Community 32 - "11. Module boundaries and style"
Cohesion: 0.12
Nodes (7): fakeReady, fakeStatus, AllModes(), AllReloadResults(), ReloadResult, ReloadStatus, StatusHeader

### Community 33 - "SetLegOptions"
Cohesion: 0.19
Nodes (16): 16. Engineering defaults chosen by the agent, option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake(), TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(), TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg() (+8 more)

### Community 34 - "Handler"
Cohesion: 0.08
Nodes (16): Boundaries, dialShare(), NewDialer(), TestDialShare(), NewHandler(), reserve(), routeTablesOrEmpty(), dialRequest (+8 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.09
Nodes (50): lastBefore(), TestTickerOriginIsTakenFirst(), awaitArmed(), dueAt(), NewRegistry(), admit(), ask(), checkCloses() (+42 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.10
Nodes (34): NewLogging(), TestNewLoggingRefusesBadInput(), TestTimeComesFromTheInjectedClockInUTC(), TestDelayOnADeadConnectionEnds(), TestCloseBeforeStart(), TestRequestLogIsBounded(), TestSelfSignedCert(), AllConnectionResults() (+26 more)

### Community 38 - "How to add a validated field"
Cohesion: 0.12
Nodes (24): How to add a validated field, diffKeys(), fieldKeys(), TestEveryFieldHasARuleAndEveryRuleAField(), TestEveryFieldIsDocumented(), TestEveryRemovedKeyIsDocumented(), Key(), TestCleanField() (+16 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "SiteName"
Cohesion: 0.09
Nodes (17): AllSlots(), TestSlot(), TestSiteAndVPNViewCloneAreDeep(), ApplyStarting(), causeRank(), dial(), Earliest(), holdDeadline() (+9 more)

### Community 41 - "context.Context"
Cohesion: 0.15
Nodes (10): lookup(), newReqState(), stateOf(), timedOut(), timeoutFailure(), withDeadline(), TestRequestEndAfterShutdown(), dnsName (+2 more)

### Community 43 - "relay_test.go"
Cohesion: 0.21
Nodes (42): abort(), attached(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern(), result() (+34 more)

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
Cohesion: 0.10
Nodes (53): One round, What the store keeps, HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), NewDebounce() (+45 more)

### Community 48 - "net.TCPConn"
Cohesion: 0.10
Nodes (13): fillUntilBlocked(), tcp(), panicAfterTheDial(), panicInTheDial(), TestRejectResetsCountsAndLogs(), streamCopy(), legUserTimeout(), setTCPOption() (+5 more)

### Community 49 - "config-dr.yaml"
Cohesion: 0.05
Nodes (41): admin, bind, group, listeners, allow_sources, backend_port, bind, name (+33 more)

### Community 50 - "Store"
Cohesion: 0.07
Nodes (24): nodeID(), AllVerdicts(), AllVPNValues(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels(), TestVPNStatesExcludeRouteOnlyReasons() (+16 more)

### Community 51 - "NewError"
Cohesion: 0.23
Nodes (21): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), newNameError(), safeByte() (+13 more)

### Community 52 - "registry.go"
Cohesion: 0.24
Nodes (11): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), sniHostCheck() (+3 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.09
Nodes (20): Auth, controller, controlRequest, controlVPN, Counts, Failure, Redundancy, Request (+12 more)

### Community 54 - "scenarios_dr_test.go"
Cohesion: 0.07
Nodes (65): defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node() (+57 more)

### Community 55 - "Stopper"
Cohesion: 0.09
Nodes (23): Dial errors, Metrics, Refusal reasons, Reject reasons, 9. Admin endpoint, metrics, logs, closeFailed(), TestCloseFailed(), startStoppable() (+15 more)

### Community 56 - "newHarness"
Cohesion: 0.07
Nodes (57): NewVPN(), harness, recordingServer, syncBuf, newRecordingServer(), okReply(), plantCredentials(), TestCaptureBadCookiesStopTheNode() (+49 more)

### Community 57 - "Boundaries"
Cohesion: 0.14
Nodes (25): cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck() (+17 more)

### Community 58 - "BindAddr"
Cohesion: 0.12
Nodes (21): backendSpec, config, nodeSpec, AllLocalStatuses(), BindAddr(), TestBindAddr(), VPNName(), Enum() (+13 more)

### Community 59 - "nodeState"
Cohesion: 0.18
Nodes (6): parseResult(), Claims(), MateOf(), nodeFacts(), MateView, nodeState

### Community 60 - "runRESTProbe"
Cohesion: 0.08
Nodes (34): CheckMoreCookie(), TestCheckMoreCookie(), capturer, credentials, exchange, fileEntry, manifest, manifestNode (+26 more)

### Community 61 - "newRig"
Cohesion: 0.07
Nodes (43): VPN, rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestHeaderPadding(), TestOutOfRangeStatusAnswers500() (+35 more)

### Community 62 - "mut"
Cohesion: 0.13
Nodes (32): TestSingleBrokerHAIsRefused(), mustParseGates(), mut(), refuse(), refuseGates(), clientHA(), TestAConfigNeedsAListenerAndAnSNIBlockARoute(), TestAllowSources() (+24 more)

### Community 63 - "net.Conn"
Cohesion: 0.09
Nodes (27): startBackend(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), stalledNode(), Accept(), acceptWithin(), Dial() (+19 more)

### Community 64 - "5.1 HA only"
Cohesion: 0.06
Nodes (31): 5.1 HA only, SC10 -- Failed node returns as standby, SC11 -- Both nodes down, SC12 -- Both nodes report active, SC13 -- Neither node reports active, SC14 -- Monitor node configured by mistake, SC15 -- SEMP down on the active node only, SC16 -- SEMP down on both nodes, no broker event (+23 more)

### Community 65 - "CounterDefs"
Cohesion: 0.21
Nodes (14): New(), labelsFor(), AllProbeKinds(), labelValues(), CounterDefs(), GaugeDefs(), HistogramDefs(), allDefs() (+6 more)

### Community 66 - "ListenerSpec"
Cohesion: 0.14
Nodes (12): 11. Module boundaries and style, TestListenerSpecPortFor(), listenerSettings(), newRouteTable(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower() (+4 more)

### Community 67 - "scrub.go"
Cohesion: 0.10
Nodes (23): failFS, scrubber, scrubClass, scrubKey, scrubMap, addressReplacement(), asciiLower(), checkDisjoint() (+15 more)

### Community 68 - "newRig"
Cohesion: 0.06
Nodes (33): fakeListeners, rig, deadWriter, TestHeadAnswersLikeGetWithoutBody(), TestHealthzDoesNotDependOnBrokers(), TestHealthzFromHeartbeats(), TestMethodsOtherThanGetAndHeadAreRefused(), TestMetricsIsMounted() (+25 more)

### Community 69 - "model.ListenerStatus"
Cohesion: 0.20
Nodes (3): AllSourceModes(), AllTopologies(), SourceMode

### Community 70 - "wantErr"
Cohesion: 0.12
Nodes (26): AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), errOf(), hostileValues(), wantErr(), wantHidden() (+18 more)

### Community 71 - "numbers_test.go"
Cohesion: 0.15
Nodes (16): Bool(), Duration(), fmtDuration(), Int(), intValue(), Port(), portValue(), TestDuration() (+8 more)

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.15
Nodes (9): 10. Security, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type, Admin surface (`internal/admin`), Logs (`internal/admin`, logging setup), Metrics (`internal/metrics`) (+1 more)

### Community 73 - "execResult"
Cohesion: 0.18
Nodes (11): reply, countRequest, countShow, countVPN, pageDoc, execResult, p1Doc, p2aDoc (+3 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.08
Nodes (17): AllByteDirections(), AllCrossChecks(), AllNodeRoles(), AllProbeResults(), AllReadingKinds(), AllSamples(), AllSiteResultKinds(), AllSNIPeekResults() (+9 more)

### Community 75 - "Design"
Cohesion: 0.10
Nodes (19): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration, 5. Role-targeted listeners (H4) (+11 more)

### Community 76 - "VPNInput"
Cohesion: 0.16
Nodes (15): episodeConflict(), episodeQuiet(), ShortenDeadline(), heldPicture(), noneReason(), pinnedResult(), reasonRank(), resolveVPN() (+7 more)

### Community 77 - "model.Snapshot"
Cohesion: 0.07
Nodes (29): AllOutcomeKinds(), RefuseOutcome(), t0(), TestRouteOutcomeAt(), TestRouteOutcomeConstructors(), TestRouteOutcomeDeadlineCause(), TestVPNResultState(), NewInitialSnapshot() (+21 more)

### Community 78 - "scrub_test.go"
Cohesion: 0.11
Nodes (43): newOneConnListener(), TestForwardFlagErrors(), TestForwardFlagsReachTheHook(), TestForwardTransparentSetupAndListenErrors(), listenerFor(), writeTestFile(), defaultEnv(), dialWithin() (+35 more)

### Community 79 - "labcapture/config.go"
Cohesion: 0.15
Nodes (24): Unique(), labConfig, nodeConf, portConf, sempConf, target, tcpRecord, vpnConf (+16 more)

### Community 80 - "model.NodeView"
Cohesion: 0.06
Nodes (11): lowerHyphen(), TestNodeViewCloneIsDeep(), TestNodeViewID(), TestRoundResultNode(), newSinkBuf(), OutageOf(), OwnActivity(), SampleOf() (+3 more)

### Community 81 - "time.Time"
Cohesion: 0.11
Nodes (35): addressesDoc, countersDoc, holdDoc, listenerDoc, nodeDoc, outageClassDoc, outageDoc, outcomeDoc (+27 more)

### Community 82 - "newPathRig"
Cohesion: 0.10
Nodes (46): DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails(), TestDialStopsAtTheHandshakeDeadline() (+38 more)

### Community 83 - "env"
Cohesion: 0.12
Nodes (14): env, fakeRaw, optCall, optionSetter, recordSetter, transparentOptions, platformTransparent(), setsockoptInt() (+6 more)

### Community 87 - "secret_test.go"
Cohesion: 0.16
Nodes (10): New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), TestSecretZeroValue(), embeds (+2 more)

### Community 88 - "config-ha.yaml"
Cohesion: 0.08
Nodes (25): admin, bind, group, listeners, backend_port, bind, name, protocol (+17 more)

### Community 89 - "fixture"
Cohesion: 0.18
Nodes (11): hasLog(), orDash(), pairText(), siteKey(), holdStartOf(), checkInvariants(), checkRoundInvariants(), TestStoreInvariants() (+3 more)

### Community 90 - "config-dr-mixed.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 91 - "Listener"
Cohesion: 0.13
Nodes (28): fakeHeartbeats, NewSystemClock(), TestSystemClock(), Listen(), StartListener(), closeWithin(), joinWithin(), listenerOptions() (+20 more)

### Community 92 - "config-dr-single.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 93 - "5. Scenarios"
Cohesion: 0.11
Nodes (18): 5.4 HA with DR on one site only, 5.5 Several replicas, 5.6 Routes that target a standby node or the standby site, 5.7 Added scenarios, 5.9 Positive confirmation, 5. Scenarios, SC52 -- Slot availability, SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted (+10 more)

### Community 94 - "model.DialSpec"
Cohesion: 0.29
Nodes (3): newScriptDialer(), netDialer, scriptDialer

### Community 95 - "logBuffer"
Cohesion: 0.11
Nodes (9): syncBuf, syncBuffer, newStuckResolver(), awaitLog(), panicStorm(), TestPanicLineIsRateLimitedPerListener(), TestPanicStormOnOneListenerDoesNotSilenceAnother(), stuckResolver (+1 more)

### Community 96 - "io.Writer"
Cohesion: 0.18
Nodes (14): checkConfig(), complain(), execute(), main(), osEnv(), printLine(), TestDiagnosticWriteFailureKeepsExitCode(), TestOSEnvHasEveryFunction() (+6 more)

### Community 97 - "peekScriptConn"
Cohesion: 0.11
Nodes (6): listenerThatFails, TestPeekRecorder(), addrConn, secondAcceptFails, addrConn, peekRecorder

### Community 98 - "Listen"
Cohesion: 0.09
Nodes (36): startServing(), TestServeAnswersAndStopsWhenTheContextEnds(), TestSlowHeaderClientIsCut(), SelfSignedCert(), TestDefaultScriptRequiresAuth(), TestReadTimeoutDoesNotCancelADelay(), TestStartAfterClose(), New() (+28 more)

### Community 99 - "text"
Cohesion: 0.06
Nodes (48): AdminSpec, Config, Figures, gates, keyProblem, loader, named, problemKind (+40 more)

### Community 100 - "model.BuildInfo"
Cohesion: 0.40
Nodes (3): TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue()

### Community 101 - "TestSettingsEnumTexts"
Cohesion: 0.18
Nodes (6): AllFdChecks(), AllProtocols(), AllSNIActions(), TestSettingsEnumTexts(), FdCheck, Protocol

### Community 102 - "Backend"
Cohesion: 0.13
Nodes (9): Backend, BackendMode, countListener, BackendModes(), NewBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart(), TestBackendModesList() (+1 more)

### Community 103 - "5.2 DR only"
Cohesion: 0.14
Nodes (14): 5.2 DR only, SC31 -- Steady state, mixed roles, SC32 -- Controlled switchover of one VPN, SC33 -- Switchover of all VPNs, SC34 -- Active site lost, nobody promotes yet; then B is promoted, SC35 -- Failed site returns still active, SC36 -- Promotion before demotion, SC37 -- VPN shut down at the active site (+6 more)

### Community 104 - "4. The rules in plain words"
Cohesion: 0.15
Nodes (13): 4.1 Rounds and requests, 4.2 The node, 4.3.1 Choosing the target, 4.3.2 The hold of a silent target, 4.3.3 Positive confirmation, 4.3.4 Two active nodes: the conflict hold, 4.3 The site, 4.4 The VPN value and the DR decision (+5 more)

### Community 105 - "newRecorder"
Cohesion: 0.15
Nodes (17): NewRegistry(), formatBound(), hasSample(), newRecorder(), readGolden(), scrape(), TestBrokerTextNeverBecomesALabelValue(), TestConcurrentRecording() (+9 more)

### Community 107 - "solace-proxy -- behaviour and scenarios"
Cohesion: 0.17
Nodes (11): 1. Summary, 2.1 The settings these rules use, 2.2 Figures that follow from the settings, 2. Settings and timings, 6. How long things take, 8. Decisions behind this behaviour, 9.1 Agent defaults the human may overrule, 9.2 Not verified on a broker (+3 more)

### Community 108 - "BrokerText"
Cohesion: 0.13
Nodes (22): utcTime(), BrokerText(), TestBrokerText(), xmlWhere(), checkCookie(), cookieLeaf(), TestSmallTypesAndErrors(), itoa() (+14 more)

### Community 109 - "parseRunFlags"
Cohesion: 0.33
Nodes (10): countBody(), firstError(), parseRunFlags(), runForward(), newFlagSet(), parseFlags(), usagef(), runSNIListen() (+2 more)

### Community 110 - "withProbes"
Cohesion: 0.17
Nodes (17): plain(), indent(), withProbes(), withSemp(), TestEmptyStringMeansNotSet(), TestProbeRanges(), TestSempPortAndSchemeDefaults(), TestSempTimeoutBound() (+9 more)

### Community 111 - "AllRefusalReasons"
Cohesion: 0.09
Nodes (15): checkEnum(), TestRouteOutcomeState(), AllDialErrorReasons(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid() (+7 more)

### Community 112 - "files.go"
Cohesion: 0.22
Nodes (14): Files, Reader, WO-06 Config schema, strict parse, check-config, Hash(), OSReader(), ResolveFiles(), caPEM(), fakeReader() (+6 more)

### Community 113 - ".handle"
Cohesion: 0.22
Nodes (6): forwarder, errnoText(), familyName(), relay(), sameFamily(), transparentSource()

### Community 114 - "fakebroker/main_test.go"
Cohesion: 0.29
Nodes (11): Announcement(), ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost() (+3 more)

### Community 115 - "newForwarder"
Cohesion: 0.32
Nodes (11): newForwarder(), tcpAddr(), TestForwardDialFailureShowsErrno(), TestForwardPlainDialsWithoutSourceOrHook(), TestForwardTransparentChecksTheClientBeforeLookingUp(), TestForwardTransparentPeerNotIPAndPort(), TestForwardTransparentRefusesBeforeAnyDial(), TestForwardTransparentSourceAndFamilyFilter() (+3 more)

### Community 116 - "Keys"
Cohesion: 0.12
Nodes (16): Configuration, Deployment shapes, Error format, Keys, Limits, keepalive, admin, log, reload, shutdown, Listeners, Loading and checking, Probes (+8 more)

### Community 117 - "5.3 HA with DR"
Cohesion: 0.22
Nodes (9): 5.3 HA with DR, SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady, SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby, SC46 -- HA failover on the standby site (b1 to b2), SC47 -- HA failover and DR switch at the same time, SC48 -- SEMP lost on the HA-active node of the active site only, SC49 -- SEMP lost on both nodes of one site, or on all four nodes, SC50 -- No HA-active node at a site (+1 more)

### Community 118 - "rejection"
Cohesion: 0.13
Nodes (14): TestEachLogConnectionsModeIsAccepted(), AllLogConnections(), sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), SourceKey(), TestSourceKeyUnmapsAndDropsTheZone(), rejectLevel() (+6 more)

### Community 119 - "NewRelayer"
Cohesion: 0.40
Nodes (5): NewRelayer(), TestNewRelayerChecksItsOptions(), TestRelayTakesAndPassesOnlyTCPConn(), CopyFunc, RelayOptions

### Community 120 - "5.8 The conflict hold"
Cohesion: 0.22
Nodes (9): 5.8 The conflict hold, SC63 -- An overlap that clears inside the hold, SC64 -- A conflict that comes and goes: one hold per episode, SC65 -- Proxy start or replica restart during a conflict, SC66 -- Both nodes of a conflict go unread, SC67 -- The claimer goes unread, SC68 -- The held node goes unread, SC69 -- An HA conflict and a DR conflict at once (+1 more)

### Community 121 - "7. What these rules cost"
Cohesion: 0.22
Nodes (9): 7.1 The 15 s hold, 7.2 SEMP is the only role signal, 7.3 H39: SEMP must answer within 3 s, and a miss is two rounds, 7.4 H38 and H40: two active nodes, and SEMP that is unreliable, 7.5 H34: what the conflict hold costs, 7.6 H41: who is refused at once, 7.7 Several replicas, 7.8 Other costs the specification lists (+1 more)

### Community 122 - "fakebroker/reply.go"
Cohesion: 0.24
Nodes (15): CookieShape, Paging, boolText(), cookieXML(), elem(), esc(), executeOK(), executeResult() (+7 more)

### Community 123 - ".report"
Cohesion: 0.22
Nodes (6): recConn, sniServer, abort(), firstRecord(), TestFirstRecord(), TestRecConnKeepsAtMostMaxHello()

### Community 125 - "3. How to read the timelines"
Cohesion: 0.29
Nodes (7): 3.1 What the proxy asks, 3.2 Samples, node states, site results, VPN values, 3.3 What a route does with them, 3.4 The cell notation in the scenario tables, 3.5 The refusal reasons, 3.6 What "refused", "held" and "dialled" mean for a client, 3. How to read the timelines

### Community 127 - "Recorder"
Cohesion: 0.24
Nodes (5): pick(), TestBadCallsAreDroppedNotPanics(), unknownID(), Recorder, series

### Community 128 - "mustParse"
Cohesion: 0.18
Nodes (16): mustParse(), TestMultiActiveWithoutTransparentListenerWarnsOnce(), TestAdminRules(), TestKeepaliveAndLimits(), TestParseDefaultsOfTheDRBase(), TestParseEveryKeyExplicit(), TestParseHABase(), TestFiguresAtDefaults() (+8 more)

### Community 131 - "Server"
Cohesion: 0.29
Nodes (5): Server, New(), pprofHandler(), writeJSON(), abort()

### Community 132 - "How to add a metric id"
Cohesion: 0.27
Nodes (14): How to add a metric id, TestOperationsDocNamesEveryMetricAndReason(), recordAll(), TestEveryDefinitionIsRegistered(), TestLabelValueListsGolden(), CounterIDs(), GaugeIDs(), HistogramIDs() (+6 more)

### Community 133 - "fakeSocket"
Cohesion: 0.19
Nodes (3): acceptResult, fakeSocket, Socket

### Community 134 - "Diff"
Cohesion: 0.27
Nodes (9): Delta, byBind(), Diff(), TestDiffBindAddedAndRemoved(), TestDiffNoChangeIsEmpty(), TestDiffRestartKeys(), TestDiffSameBindIsATableChange(), TestDiffSwappedBindsAreTableChangesOnTheExistingSockets() (+1 more)

### Community 135 - "checkConfigRun"
Cohesion: 0.29
Nodes (9): checkConfigRun(), fileEnv(), redirect(), TestCheckConfigDefaultsToTheImagePath(), TestCheckConfigOutputWriteFailureExitsOne(), TestCheckConfigReportsEveryProblemAndExitsOne(), TestCheckConfigUnreadableFileAndBadCommandLine(), TestCheckConfigWithFiles() (+1 more)

### Community 136 - "creds.go"
Cohesion: 0.50
Nodes (3): newCredStore(), credHash, credStore

### Community 138 - "The state machine (`internal/state`)"
Cohesion: 0.33
Nodes (5): Checks, logs and metrics, Driving the store, How to change a rule, Reload, The state machine (`internal/state`)

### Community 140 - "TestPeekStandardLibraryParsing"
Cohesion: 0.60
Nodes (6): peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing()

### Community 141 - "Operations"
Cohesion: 0.40
Nodes (4): Logs, Operations, /status, The admin endpoint

### Community 143 - "Phase I -- Scale"
Cohesion: 0.50
Nodes (4): LAB-02 Load gates run (human), Phase I -- Scale, WO-18 Load generator and capacity gates, WO-19 Tuning from measurements (only if a load gate fails)

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 637 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **22 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Design` connect `Design` to `SetLegOptions`, `ListenerSpec`, `WO-03 Shared model, validation gate, secret type`, `4. Control plane`, `Stopper`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `fixture` connect `fixture` to `scenarios_ha_test.go`, `proxy/registry_test.go`, `testing.T`, `rules_test.go`, `time.Time`, `Store`, `scenarios_dr_test.go`, `control.go`, `nodeState`, `Recorder`, `logBuffer`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.06666666666666667 - nodes in this community are weakly interconnected._
- **Why does `Work orders` connect `Work orders` to `WO-03 Shared model, validation gate, secret type`, `4. Control plane`, `Phase I -- Scale`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `scenarios_ha_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.06734006734006734 - nodes in this community are weakly interconnected._