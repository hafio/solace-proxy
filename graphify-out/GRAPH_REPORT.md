# Graph Report - solace-proxy  (2026-12-23)

## Corpus Check
- 315 files · ~546,511 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 20 file(s) not represented in the graph (top: (none) 16, .golden 2, .container 1)

## Summary
- 5312 nodes · 22650 edges · 225 communities (198 shown, 27 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 3701 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `29573c70`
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
- RefuseOutcome
- Facts the design rests on
- solace-proxy -- implementation plan
- Lab spike (LAB-01)
- SetLegOptions
- The licence of solace-proxy
- outputs
- solace-proxy -- project conventions
- README.md
- github.com/hafio/solace-proxy
- asNet
- testkit.Recorder
- Socket
- sync.Mutex
- control.go
- archtest_test.go
- text
- requestResult
- solace-proxy
- instance
- env
- scrub_test.go
- Deps
- posture_test.go
- github.com/hafio/solace-proxy/internal/model.Clock
- proxy/registry_test.go
- tag.yml
- mustParse
- loader
- image
- model.RouteOutcome
- context.Context
- Error
- relay_test.go
- probe.Prober
- binaries
- newScrubber
- rules_test.go
- harness
- config-dr.yaml
- Store
- error.go
- validate/registry.go
- model.ListenerSpec
- scenarios_ha_test.go
- Stopper
- newHarness
- .T
- Snapshot
- startRun
- config_test.go
- newRig
- dev/config.yaml
- runner
- 5.1 HA only
- SNIText
- RouteTable
- newTestEnv
- scenarios_ha_test.go
- model.RouteOutcome
- wantErr
- time.Duration
- WO-03 Shared model, validation gate, secret type
- execResult
- TestEnumTexts
- Design
- SocketsConflict
- model.NodeSpec
- stackFor
- sysinfo.go
- kubernetes/config.yaml
- admin/status.go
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
- app.Process
- await
- io.Writer
- net.Conn
- NewFakeClock
- model.Reading
- model.BuildInfo
- startReload
- engine
- 5.2 DR only
- 4. The rules in plain words
- newRecorder
- brokenWriter
- solace-proxy -- behaviour and scenarios
- .gauges
- withheld
- TestPeekRecorder
- net.Listener
- NewLogLimiter
- The gates
- net/netip.Addr
- .connection
- loadgen/report.go
- 5.3 HA with DR
- mut
- quadlet/config.yaml
- 5.8 The conflict hold
- 7. What these rules cost
- compose/config.yaml
- newRig
- fakebroker.Node
- 3. How to read the timelines
- net.TCPConn
- Recorder
- How to add a metric id
- startHarness
- usageError
- BindAddr
- Deployment
- .commitReload
- LoadFile
- How to add a metric id
- eventually
- solace-proxy
- ResolveFiles
- session
- newForwarder
- log/slog.Level
- fakeInfo
- .runChecks
- .plan
- .fail
- stringEnum
- deadlineError
- denyAll
- nodeChanged
- peekFault
- failFS
- Listener
- services
- fake-a1
- fileOps
- closeCounter
- intValue
- hist.go
- networkpolicy.yaml
- fake-a2
- fake-b1
- fake-b2
- x-fake
- context
- flags_test.go
- sampler
- GOMEMLIMIT
- volumes
- multiFlag
- core
- admin.Server
- running
- failReader
- sniRoute
- healthcheck
- fakebroker/reply.go
- Compose example
- RouteTables
- ports
- spec
- github.com/hafio/solace-proxy/internal/model.DialSpec
- checkConfigRun
- .handle
- yaml_test.go
- .report
- pdb.yaml
- vpn.go
- counting
- containers
- kustomization.yaml
- DefaultTarget
- health_test.go
- spec
- RoleFromText
- volumes
- securityContext
- Listen
- TestPeekStandardLibraryParsing
- bind_linux.go
- livenessProbe
- readinessProbe
- securityContext
- startupProbe
- strategy
- Kubernetes example
- Podman quadlet example
- sinkBuf
- slot
- orderClock
- rig
- fakebroker/main.go
- config/helpers_test.go
- startPanickingListener
- Boundaries
- Operations
- crypto/tls.Config
- TestSettingsEnumTexts
- mustParseGates
- labcapture/store_test.go
- brokenFile
- fakebroker.Script
- rig
- beatSignal
- lockedBuffer

## God Nodes (most connected - your core abstractions)
1. `instance` - 103 edges
2. `newEnv()` - 94 edges
3. `harness` - 71 edges
4. `newPathRig()` - 71 edges
5. `NewFakeClock()` - 71 edges
6. `mustParse()` - 57 edges
7. `mut()` - 56 edges
8. `haSteady()` - 54 edges
9. `env` - 50 edges
10. `refuse()` - 50 edges

## Surprising Connections (you probably didn't know these)
- `How to change a rule` --references--> `TestStoreInvariants()`  [INFERRED]
  docs/architecture.md → internal/state/store_test.go
- `Logs` --references--> `instance`  [INFERRED]
  docs/operations.md → internal/app/selfcheck.go
- `WO-12 Metrics, admin endpoint, logging` --references--> `instance`  [INFERRED]
  docs/plan/work-orders.md → internal/app/selfcheck.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `WO-14 Hot reload` --references--> `Diff()`  [INFERRED]
  docs/plan/work-orders.md → internal/config/diff.go

## Import Cycles
- None detected.

## Communities (225 total, 27 thin omitted)

### Community 0 - "env"
Cohesion: 0.16
Nodes (19): steps, BUILD_TARGETS, GH_TOKEN, LATEST, REF, SHIP_IMAGE, SHIP_LIBRARY, TAG (+11 more)

### Community 1 - "Work orders"
Cohesion: 0.09
Nodes (22): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase G -- Roles, Phase H -- Artifacts, Phase I -- Scale (+14 more)

### Community 2 - "testing.T"
Cohesion: 0.02
Nodes (181): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), New(), startServing(), TestHeadAnswersLikeGetWithoutBody() (+173 more)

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

### Community 10 - "RefuseOutcome"
Cohesion: 0.11
Nodes (32): TestNoSecretIsEchoed(), TestReadyzIgnoresRoutes(), addr(), fullListeners(), fullSnapshot(), nodeID(), routeID(), TestStatusInitialGolden() (+24 more)

### Community 11 - "Facts the design rests on"
Cohesion: 0.20
Nodes (9): 2. Replication (DR), 3. Services, TLS and transport, 5. Linux and container runtimes, 5a. Measured on lab brokers, 2026-12-17, 5b. SEMP v1 schema (request and reply XSD, broker 10.26.0), 5c. Documentation research, 2026-12-17, 6. Lab unknowns (confirmed by captures), 7. Sources (+1 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "SetLegOptions"
Cohesion: 0.21
Nodes (15): option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake(), TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(), TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg(), TestUserTimeoutDefaultIs10000msOnBothLegs() (+7 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "asNet"
Cohesion: 0.40
Nodes (3): asNet(), TestErrorClassification(), TestIsRefusedIsWSAECONNREFUSED()

### Community 21 - "testkit.Recorder"
Cohesion: 0.15
Nodes (6): TestMetricDefOutOfRange(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), Call, Op

### Community 22 - "Socket"
Cohesion: 0.24
Nodes (5): osListen(), Listen(), KeepAliveConfig(), TestKeepAliveConfigCarriesTheLeg(), Socket

### Community 23 - "sync.Mutex"
Cohesion: 0.17
Nodes (3): syncBuffer, syncBuffer, logBuffer

### Community 24 - "control.go"
Cohesion: 0.15
Nodes (5): errorDoc, healthDoc, readyDoc, step, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.11
Nodes (29): checkCase, row, scanResult, Architecture, How to add a package, Package map, The import test, checkCases() (+21 more)

### Community 26 - "text"
Cohesion: 0.16
Nodes (24): keyProblem, problemKind, rawAdmin, rawConfig, rawDefault, rawKeepalive, rawLeg, rawLimits (+16 more)

### Community 27 - "requestResult"
Cohesion: 0.18
Nodes (10): reqKey, newReqState(), TestRequestEndAfterShutdown(), timeoutResult(), endEvent, flight, nodeState, openRound (+2 more)

### Community 28 - "solace-proxy"
Cohesion: 0.04
Nodes (47): create_host_path, GOMEMLIMIT, TZ, interval, retries, start_period, test, timeout (+39 more)

### Community 29 - "instance"
Cohesion: 0.10
Nodes (6): instance, step, closer(), round(), drRound(), boolGauge()

### Community 30 - "env"
Cohesion: 0.07
Nodes (9): Site, AllSempSchemes(), TestR6BackoffEnds(), defaultProbes(), shorterTimeout(), slowInterval(), ProbeSpec, TLSSpec (+1 more)

### Community 31 - "scrub_test.go"
Cohesion: 0.27
Nodes (22): tempDir(), writeTestFile(), fullMap(), runScrubMode(), scrubWith(), storedExchange(), TestScrubCancelled(), TestScrubDirectoryCreateFailure() (+14 more)

### Community 32 - "Deps"
Cohesion: 0.13
Nodes (10): Deps, fakeReady, fakeStatus, 11. Module boundaries and style, AllReloadResults(), HeartbeatSource, Readiness, ReadinessSource (+2 more)

### Community 33 - "posture_test.go"
Cohesion: 0.05
Nodes (82): Figures, composeSet, artifactFiles(), asList(), asMap(), asString(), bindPort(), composeConfigProblems() (+74 more)

### Community 34 - "github.com/hafio/solace-proxy/internal/model.Clock"
Cohesion: 0.05
Nodes (25): Startup, readiness, LogSpec, 1. HA activity, checkConnections(), newHandler(), TestEachLogConnectionsModeIsAccepted(), AllLogConnections() (+17 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.14
Nodes (44): awaitArmed(), dueAt(), admit(), ask(), checkCloses(), closedCount(), newSignalCtx(), newTestRegistry() (+36 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "mustParse"
Cohesion: 0.10
Nodes (21): byBind(), Diff(), TestDiffBindAddedAndRemoved(), TestDiffNoChangeIsEmpty(), TestDiffReorderedListenersIsEmpty(), TestDiffRespellingABindIsARemovalAndAnAddition(), TestDiffRestartKeys(), TestDiffSwappedBindsAreTableChangesOnTheExistingSockets() (+13 more)

### Community 38 - "loader"
Cohesion: 0.15
Nodes (12): AdminSpec, loader, named, refs, structErr(), vpnErr(), count(), NewError() (+4 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): env, DOCKERFILE, NO_COLOR, PLATFORMS, env, if, needs, outputs (+3 more)

### Community 40 - "model.RouteOutcome"
Cohesion: 0.08
Nodes (9): AllOutcomeKinds(), AllDialErrorReasons(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid(), TestRefuseOutcomeResetsForEveryRefusalReason() (+1 more)

### Community 41 - "context.Context"
Cohesion: 0.08
Nodes (32): utcTime(), BrokerText(), cutText(), TestBrokerText(), lookup(), stateOf(), xmlWhere(), checkCookie() (+24 more)

### Community 43 - "relay_test.go"
Cohesion: 0.16
Nodes (52): TestCloseCountsBytesAndLogs(), abort(), attached(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern() (+44 more)

### Community 44 - "probe.Prober"
Cohesion: 0.11
Nodes (10): loadCAPool(), newTLSConfig(), parseCAPool(), TestCAFileErrors(), latest(), config, Prepared, reloadReq (+2 more)

### Community 45 - "binaries"
Cohesion: 0.10
Nodes (21): if, needs, permissions, runs-on, strategy, needs, uses, permissions (+13 more)

### Community 46 - "newScrubber"
Cohesion: 0.14
Nodes (22): scrubber, scrubClass, scrubKey, scrubMap, addressReplacement(), asciiLower(), checkDisjoint(), checkOutEmpty() (+14 more)

### Community 47 - "rules_test.go"
Cohesion: 0.09
Nodes (59): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), NewDebounce(), TestR13Rule1FreshAnswers(), activeA() (+51 more)

### Community 48 - "harness"
Cohesion: 0.08
Nodes (8): harness, logBuffer, siteStatus, status, tickBefore, vpnStatus, booked(), scAuditAtB()

### Community 49 - "config-dr.yaml"
Cohesion: 0.05
Nodes (41): admin, bind, group, listeners, allow_sources, backend_port, bind, name (+33 more)

### Community 50 - "Store"
Cohesion: 0.09
Nodes (31): Checks, logs and metrics, Driving the store, How to change a rule, One round, Reload, The state machine (`internal/state`), 16. Engineering defaults chosen by the agent, RouteIDs() (+23 more)

### Community 51 - "error.go"
Cohesion: 0.15
Nodes (22): 4. Go standard library (Go 1.27.5 source), cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), newNameError() (+14 more)

### Community 52 - "validate/registry.go"
Cohesion: 0.11
Nodes (29): How to add a validated field, diffKeys(), fieldKeys(), TestEveryFieldHasARuleAndEveryRuleAField(), TestEveryFieldIsDocumented(), Key(), TestKey(), buildRules() (+21 more)

### Community 53 - "model.ListenerSpec"
Cohesion: 0.21
Nodes (7): RouteSpecs(), TestListenerSpecPortFor(), TestRouteIDs(), listenerSettings(), newRouteTable(), sniLower(), TestSNILower()

### Community 54 - "scenarios_ha_test.go"
Cohesion: 0.06
Nodes (70): defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node() (+62 more)

### Community 55 - "Stopper"
Cohesion: 0.11
Nodes (17): Dial errors, Metrics, Refusal reasons, Reject reasons, closeFailed(), TestCloseFailed(), startStoppable(), AllCloseReasons() (+9 more)

### Community 56 - "newHarness"
Cohesion: 0.06
Nodes (60): CheckMoreCookie(), TestCheckMoreCookie(), harness, recordingServer, syncBuf, timeoutErr, newRecordingServer(), okReply() (+52 more)

### Community 57 - ".T"
Cohesion: 0.20
Nodes (38): scDR(), scHeldUntil(), scResult(), scStartDR(), scValues(), TestIntegrationDRAsymmetricGroup(), TestIntegrationDROneNodePerSite(), TestIntegrationSC32() (+30 more)

### Community 58 - "Snapshot"
Cohesion: 0.06
Nodes (13): TestSiteAndVPNViewCloneAreDeep(), TestStoreSnapshotImmutability(), SiteName(), VPNName(), CheckView, RouteView, SiteView, Snapshot (+5 more)

### Community 59 - "startRun"
Cohesion: 0.05
Nodes (74): dialFunc, endpoint, env, TestServeFailedAcceptEndsTheHandlers(), sampleTimes(), scripted(), TestRunAcceptsAFreshProxy(), TestRunInterruptedDuringTheBaseline() (+66 more)

### Community 60 - "config_test.go"
Cohesion: 0.07
Nodes (52): capturer, credentials, exchange, fileEntry, labConfig, manifest, manifestNode, masker (+44 more)

### Community 61 - "newRig"
Cohesion: 0.08
Nodes (42): rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestHeaderPadding(), TestOutOfRangeStatusAnswers500(), TestPagingLimitCookies() (+34 more)

### Community 62 - "dev/config.yaml"
Cohesion: 0.06
Nodes (30): admin, bind, group, limits, max_connections, listeners, backend_port, bind (+22 more)

### Community 63 - "runner"
Cohesion: 0.20
Nodes (7): TestStaleEndEventsAreIgnored(), kindIndex(), kinds(), newRunner(), TestSchedulerSkipsMissedTicks(), runner, schedule

### Community 64 - "5.1 HA only"
Cohesion: 0.06
Nodes (31): 5.1 HA only, SC10 -- Failed node returns as standby, SC11 -- Both nodes down, SC12 -- Both nodes report active, SC13 -- Neither node reports active, SC14 -- Monitor node configured by mistake, SC15 -- SEMP down on the active node only, SC16 -- SEMP down on both nodes, no broker event (+23 more)

### Community 65 - "SNIText"
Cohesion: 0.09
Nodes (30): Phase D -- Data plane, WO-07 Relay, registry, limits, WO-08a SNI peek and route tables, WO-08b Listeners, accept path, dial, SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello() (+22 more)

### Community 66 - "RouteTable"
Cohesion: 0.22
Nodes (5): sniIsLabel(), sniPolicyDecision(), RouteDecision, RouteRef, RouteTable

### Community 67 - "newTestEnv"
Cohesion: 0.13
Nodes (21): modeFunc, TestForwardFlagErrors(), TestForwardTransparentSetupAndListenErrors(), modes(), run(), usage(), newTestEnv(), TestDefaultEnv() (+13 more)

### Community 68 - "scenarios_ha_test.go"
Cohesion: 0.07
Nodes (49): TestR17MateView(), TestR6RejectedCredentials(), ha(), haSteady(), TestSC10FailedNodeReturnsAsStandby(), TestSC11BothNodesDown(), TestSC12BothNodesReportActive(), TestSC13NeitherNodeReportsActive() (+41 more)

### Community 69 - "model.RouteOutcome"
Cohesion: 0.15
Nodes (5): AllSourceModes(), AllTopologies(), RouteCounters, RouteStatus, SourceMode

### Community 70 - "wantErr"
Cohesion: 0.09
Nodes (32): AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), errOf(), grammars(), hostileValues(), wantErr() (+24 more)

### Community 71 - "time.Duration"
Cohesion: 0.06
Nodes (24): notifyClock, ReloadSpec, ShutdownSpec, armedTimer, stepClock, newNotifyClock(), fmtDur(), TestFormatting() (+16 more)

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.14
Nodes (10): 10. Security, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type, Admin surface (`internal/admin`), Logs (`internal/admin`, logging setup), Metrics (`internal/metrics`) (+2 more)

### Community 73 - "execResult"
Cohesion: 0.15
Nodes (13): reply, countRequest, countShow, countVPN, pageDoc, execResult, p1Doc, p2aDoc (+5 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.07
Nodes (16): AllActivities(), AllByteDirections(), AllCrossChecks(), AllModes(), AllProbeResults(), AllReadingKinds(), AllSamples(), AllSiteResultKinds() (+8 more)

### Community 75 - "Design"
Cohesion: 0.10
Nodes (19): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration, 5. Role-targeted listeners (H4) (+11 more)

### Community 76 - "SocketsConflict"
Cohesion: 0.67
Nodes (3): SocketsConflict(), TestSocketsConflict(), socketKey()

### Community 77 - "model.NodeSpec"
Cohesion: 0.08
Nodes (18): nodeResult(), TestNodeViewCloneIsDeep(), TestNodeViewID(), TestRoundResultNode(), OutageOf(), parseResult(), OwnActivity(), SampleOf() (+10 more)

### Community 78 - "stackFor"
Cohesion: 0.24
Nodes (10): ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost(), TestControlRejects() (+2 more)

### Community 79 - "sysinfo.go"
Cohesion: 0.09
Nodes (26): goodSys(), fdLimit(), openPipe(), osFdLimit(), osPipe(), osPortRange(), osSomaxconn(), pipeProbe() (+18 more)

### Community 80 - "kubernetes/config.yaml"
Cohesion: 0.07
Nodes (26): admin, bind, group, listeners, backend_port, bind, name, protocol (+18 more)

### Community 81 - "admin/status.go"
Cohesion: 0.06
Nodes (37): addressesDoc, countersDoc, fakeListeners, holdDoc, listenerDoc, nodeDoc, outageClassDoc, outageDoc (+29 more)

### Community 82 - "newPathRig"
Cohesion: 0.09
Nodes (53): DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails(), TestDialRefusedByTheNode() (+45 more)

### Community 83 - "env"
Cohesion: 0.14
Nodes (13): env, fakeRaw, optCall, optionSetter, output, recordSetter, transparentOptions, platformTransparent() (+5 more)

### Community 87 - "secret_test.go"
Cohesion: 0.13
Nodes (13): newCredStore(), New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), TestSecretZeroValue() (+5 more)

### Community 88 - "config-ha.yaml"
Cohesion: 0.08
Nodes (25): admin, bind, group, listeners, backend_port, bind, name, protocol (+17 more)

### Community 89 - "fixture"
Cohesion: 0.09
Nodes (17): AllSlots(), TestSlot(), hasLog(), orDash(), pairText(), siteKey(), holdStartOf(), checkInvariants() (+9 more)

### Community 90 - "config-dr-mixed.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 91 - "proxy.Listener"
Cohesion: 0.23
Nodes (26): NewSystemClock(), TestSystemClock(), TestR3HangingNodeIsAskedAtEveryTickOnTheRealClock(), NewListener(), StartListener(), closeWithin(), listenerOptions(), newBeatSignal() (+18 more)

### Community 92 - "config-dr-single.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 93 - "5. Scenarios"
Cohesion: 0.11
Nodes (18): 5.4 HA with DR on one site only, 5.5 Several replicas, 5.6 Routes that target a standby node or the standby site, 5.7 Added scenarios, 5.9 Positive confirmation, 5. Scenarios, SC52 -- Slot availability, SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted (+10 more)

### Community 94 - "app.Process"
Cohesion: 0.10
Nodes (18): digest, fileFault, reloader, seen, Phase F -- Integration, WO-12 Metrics, admin endpoint, logging, WO-13a App wiring, startup, self-checks, WO-13b Shutdown and drain (+10 more)

### Community 95 - "await"
Cohesion: 0.15
Nodes (31): live, TestQuiesceWaitsForACommitThatHasBegun(), TestShutdownAStuckCredentialReadInTheProbeRoundsIsAnError(), TestShutdownAStuckWatcherPollIsAnError(), TestShutdownGoesOnWhenAReloadWaitsForAnAcceptLoopThatDoesNotEnd(), TestShutdownLeavesAStuckHandOverToTheProbeRoundsBehind(), TestShutdownWaitsForAReloadInFlightAndLaterTriggersDoNothing(), waitFor() (+23 more)

### Community 96 - "io.Writer"
Cohesion: 0.16
Nodes (23): checkConfig(), complain(), configFlag(), execute(), healthcheck(), main(), osEnv(), printLine() (+15 more)

### Community 97 - "net.Conn"
Cohesion: 0.05
Nodes (17): listenerThatFails, brokenSocket, gatedSocket, heldSocket, announcingConn, addrConn, failingListener, lateListener (+9 more)

### Community 98 - "NewFakeClock"
Cohesion: 0.06
Nodes (54): NewLogging(), TestNewLoggingRefusesBadInput(), TestPackagesThatAddTheirOwnComponentGetOneAttributePerLine(), TestTimeComesFromTheInjectedClockInUTC(), testCAPEM(), TestBeatsReturnsACopy(), TestBindFailuresTakeDownWhatWasBound(), TestProcessNamesEveryMissingField() (+46 more)

### Community 99 - "model.Reading"
Cohesion: 0.17
Nodes (20): Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), StepCheck(), TestR4VPNList() (+12 more)

### Community 100 - "model.BuildInfo"
Cohesion: 0.40
Nodes (3): TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue()

### Community 101 - "startReload"
Cohesion: 0.09
Nodes (40): withConfig(), listenersCfg(), reloadCount(), scrape(), startReload(), TestPrepareRefusesWhatTheCommitCouldNotApply(), TestReloadAddsAndRemovesListenersAndForgetsTheGaugeOfAClosedOne(), TestReloadAllowSourcesDeniesNewConnectionsAndKeepsOpenOnes() (+32 more)

### Community 103 - "5.2 DR only"
Cohesion: 0.14
Nodes (14): 5.2 DR only, SC31 -- Steady state, mixed roles, SC32 -- Controlled switchover of one VPN, SC33 -- Switchover of all VPNs, SC34 -- Active site lost, nobody promotes yet; then B is promoted, SC35 -- Failed site returns still active, SC36 -- Promotion before demotion, SC37 -- VPN shut down at the active site (+6 more)

### Community 104 - "4. The rules in plain words"
Cohesion: 0.15
Nodes (13): 4.1 Rounds and requests, 4.2 The node, 4.3.1 Choosing the target, 4.3.2 The hold of a silent target, 4.3.3 Positive confirmation, 4.3.4 Two active nodes: the conflict hold, 4.3 The site, 4.4 The VPN value and the DR decision (+5 more)

### Community 105 - "newRecorder"
Cohesion: 0.15
Nodes (16): NewRegistry(), formatBound(), hasSample(), newRecorder(), scrape(), TestBrokerTextNeverBecomesALabelValue(), TestConcurrentRecording(), TestForget() (+8 more)

### Community 107 - "solace-proxy -- behaviour and scenarios"
Cohesion: 0.17
Nodes (11): 1. Summary, 2.1 The settings these rules use, 2.2 Figures that follow from the settings, 2. Settings and timings, 6. How long things take, 8. Decisions behind this behaviour, 9.1 Agent defaults the human may overrule, 9.2 Not verified on a broker (+3 more)

### Community 108 - ".gauges"
Cohesion: 0.08
Nodes (16): AllVerdicts(), AllVPNValues(), lowerHyphen(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels(), TestStateTexts() (+8 more)

### Community 109 - "withheld"
Cohesion: 0.18
Nodes (14): TestAdminBindReadsOnlyTheAdminKey(), TestAdminBindRefusesWhatItCannotRead(), AdminBind(), decode(), decoderText(), lint(), lossy(), notYAML() (+6 more)

### Community 111 - "net.Listener"
Cohesion: 0.12
Nodes (10): announcing, fakeNode, NewBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart(), appListen(), fetch(), groupListeners() (+2 more)

### Community 112 - "NewLogLimiter"
Cohesion: 0.11
Nodes (11): NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), NewLogLimiter(), TestLogLimiter(), TestLogLimiterConcurrentUse(), TestLogLimiterPrunesExpiredKeys() (+3 more)

### Community 113 - "The gates"
Cohesion: 0.10
Nodes (20): Budgets, Capacity, Fake brokers (broker host), Host prerequisites, L1: one instance, 20,000 connections for 30 minutes, L2a: reconnect storm, reset, L2b: reconnect storm, clean close, L3: failover under load (+12 more)

### Community 114 - "net/netip.Addr"
Cohesion: 0.05
Nodes (28): fakeResolver, recResolver, resolver, nodeAddr(), DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), newFakeResolver(), sourceAllowed() (+20 more)

### Community 115 - ".connection"
Cohesion: 0.19
Nodes (11): endReason, errKind, nodeSeen, stats, classifyConnect(), classifyEarly(), classifyLost(), errNames() (+3 more)

### Community 116 - "loadgen/report.go"
Cohesion: 0.15
Nodes (17): connectionReport, latencies, latency, messageReport, report, settings, stallReport, stormReport (+9 more)

### Community 117 - "5.3 HA with DR"
Cohesion: 0.22
Nodes (9): 5.3 HA with DR, SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady, SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby, SC46 -- HA failover on the standby site (b1 to b2), SC47 -- HA failover and DR switch at the same time, SC48 -- SEMP lost on the HA-active node of the active site only, SC49 -- SEMP lost on both nodes of one site, or on all four nodes, SC50 -- No HA-active node at a site (+1 more)

### Community 118 - "mut"
Cohesion: 0.14
Nodes (25): TestSingleBrokerHAIsRefused(), mut(), refuse(), TestAWildcardAndAnotherAddressOnOnePortAreRefused(), TestBackendPortOverrides(), TestBindsThatOpenOneSocketAreRefused(), TestDRNeedsExactlyOneRoutingChoice(), TestHAHasNoVPNAndNoSNI() (+17 more)

### Community 119 - "quadlet/config.yaml"
Cohesion: 0.08
Nodes (24): admin, bind, group, listeners, backend_port, bind, name, protocol (+16 more)

### Community 120 - "5.8 The conflict hold"
Cohesion: 0.22
Nodes (9): 5.8 The conflict hold, SC63 -- An overlap that clears inside the hold, SC64 -- A conflict that comes and goes: one hold per episode, SC65 -- Proxy start or replica restart during a conflict, SC66 -- Both nodes of a conflict go unread, SC67 -- The claimer goes unread, SC68 -- The held node goes unread, SC69 -- An HA conflict and a DR conflict at once (+1 more)

### Community 121 - "7. What these rules cost"
Cohesion: 0.22
Nodes (9): 7.1 The 15 s hold, 7.2 SEMP is the only role signal, 7.3 H39: SEMP must answer within 3 s, and a miss is two rounds, 7.4 H38 and H40: two active nodes, and SEMP that is unreliable, 7.5 H34: what the conflict hold costs, 7.6 H41: who is refused at once, 7.7 Several replicas, 7.8 Other costs the specification lists (+1 more)

### Community 122 - "compose/config.yaml"
Cohesion: 0.08
Nodes (24): admin, bind, group, listeners, backend_port, bind, name, protocol (+16 more)

### Community 123 - "newRig"
Cohesion: 0.10
Nodes (35): TestHealthzFromHeartbeats(), TestMethodsOtherThanGetAndHeadAreRefused(), TestReadyz(), TestSecurityHeadersAndFixedErrors(), at(), decode(), expect(), TestStatusEveryFieldOfDesign9() (+27 more)

### Community 124 - "fakebroker.Node"
Cohesion: 0.16
Nodes (8): countListener, Request, abort(), credentialOK(), newRequest(), respond(), TestCredentialAlwaysComparesBoth(), executeResult()

### Community 125 - "3. How to read the timelines"
Cohesion: 0.29
Nodes (7): 3.1 What the proxy asks, 3.2 Samples, node states, site results, VPN values, 3.3 What a route does with them, 3.4 The cell notation in the scenario tables, 3.5 The refusal reasons, 3.6 What "refused", "held" and "dialled" mean for a client, 3. How to read the timelines

### Community 126 - "net.TCPConn"
Cohesion: 0.10
Nodes (12): fillUntilBlocked(), tcp(), panicAfterTheDial(), panicInTheDial(), streamCopy(), legUserTimeout(), setTCPOption(), SetUserTimeout() (+4 more)

### Community 127 - "Recorder"
Cohesion: 0.22
Nodes (5): pick(), ours(), TestBadCallsAreDroppedNotPanics(), unknownID(), series

### Community 128 - "How to add a metric id"
Cohesion: 0.16
Nodes (21): How to add a metric id, New(), labelsFor(), AllProbeKinds(), labelValues(), CounterDefs(), GaugeDefs(), HistogramDefs() (+13 more)

### Community 129 - "startHarness"
Cohesion: 0.16
Nodes (24): ftReloadStatus, TestIntegrationCaps(), TestIntegrationShutdownSpreadsTheCloses(), ftExpectRefusedDial(), ftLine(), ftOpen(), ftReload(), TestIntegrationReloadThatLowersTheIntervalLosesNoRound() (+16 more)

### Community 131 - "BindAddr"
Cohesion: 0.08
Nodes (36): backendSpec, config, nodeSpec, vpnSpec, BackendModes(), TestBackendModesList(), BindAddr(), TestBindAddr() (+28 more)

### Community 132 - "Deployment"
Cohesion: 0.11
Nodes (18): A read-only SEMP account, Certificates of the brokers, Deployment, Deployment shapes, Docker Compose, Host limits, Kubernetes, Network reach (+10 more)

### Community 133 - ".commitReload"
Cohesion: 0.19
Nodes (8): candidate, loaded, prepared, proxySettings(), stateSettings(), bindConflicts(), logConfig(), summary()

### Community 134 - "LoadFile"
Cohesion: 0.14
Nodes (20): badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret(), noContent(), TestErrorFormat() (+12 more)

### Community 135 - "How to add a metric id"
Cohesion: 0.42
Nodes (9): TestOperationsDocNamesEveryMetricAndReason(), readGolden(), recordAll(), TestEveryDefinitionIsRegistered(), TestLabelValueListsGolden(), TestMetricNamesGolden(), CounterIDs(), GaugeIDs() (+1 more)

### Community 136 - "eventually"
Cohesion: 0.15
Nodes (19): rig, startReloadWith(), TestReloadHandsTheProbeSetToTheProberAndReadsTheCredentialsAgain(), countReads(), heldReload(), TestReloadFollowsTheWatchIntervalOfTheNewConfig(), TestReloadGoesOnWhenARemovedAcceptLoopDoesNotEnd(), TestWatcherDigestAndCredentialsNeverLeak() (+11 more)

### Community 137 - "solace-proxy"
Cohesion: 0.13
Nodes (15): source, target, solace-proxy, cap_drop, depends_on, mem_limit, networks, ports (+7 more)

### Community 138 - "ResolveFiles"
Cohesion: 0.15
Nodes (15): Files, NamedFile, Reader, Phase C -- Configuration, WO-06 Config schema, strict parse, check-config, OSReader(), ReferencedFiles(), ResolveFiles() (+7 more)

### Community 139 - "session"
Cohesion: 0.14
Nodes (8): readCalls, session, tcpConn, writeFails, TestSystemDialFromASourceAddress(), longAgo(), systemDial(), TestSystemDialReportsItsError()

### Community 140 - "newForwarder"
Cohesion: 0.24
Nodes (14): newForwarder(), tcpAddr(), TestForwardDialFailureShowsErrno(), TestForwardFlagsReachTheHook(), TestForwardPlainDialsWithoutSourceOrHook(), TestForwardTransparentChecksTheClientBeforeLookingUp(), TestForwardTransparentPeerNotIPAndPort(), TestForwardTransparentRefusesBeforeAnyDial() (+6 more)

### Community 141 - "log/slog.Level"
Cohesion: 0.22
Nodes (3): clockHandler, logLevel(), TestLogLevelMapping()

### Community 143 - ".runChecks"
Cohesion: 0.33
Nodes (3): lineLogger, queue, fdNeed()

### Community 144 - ".plan"
Cohesion: 0.23
Nodes (7): controller, controlRequest, controlVPN, AllLocalStatuses(), newController(), planVPN(), reply()

### Community 145 - ".fail"
Cohesion: 0.19
Nodes (9): client, ftSNILog, ftExpectOtherSourceAdmitted(), ftDialRaw(), ftExpectOneReject(), ftExpectTLSNode(), ftTLS(), TestIntegrationSNIRoutingPassesTLSThrough() (+1 more)

### Community 152 - "Listener"
Cohesion: 0.15
Nodes (6): fakeHeartbeats, beats, nextAcceptBackoff(), joinWithin(), TestNextAcceptBackoff(), Listener

### Community 153 - "services"
Cohesion: 0.18
Nodes (10): name, networks, stack, secrets, semp-password, semp-username, file, file (+2 more)

### Community 154 - "fake-a1"
Cohesion: 0.18
Nodes (11): cap_drop, command, mem_limit, networks, privileged, read_only, restart, security_opt (+3 more)

### Community 155 - "fileOps"
Cohesion: 0.18
Nodes (8): fakeFile, fileOps, osFileOps(), readBounded(), ReadFile(), opsFor(), TestReadBoundedRefusals(), TestReadFileOnTheRealFileSystem()

### Community 157 - "intValue"
Cohesion: 0.52
Nodes (4): Int(), intValue(), portValue(), IntRange

### Community 158 - "hist.go"
Cohesion: 0.23
Nodes (7): histogram, routeCount, bucketOf(), ms(), upperOf(), TestHistogramBuckets(), TestHistogramSummary()

### Community 159 - "networkpolicy.yaml"
Cohesion: 0.12
Nodes (16): apiVersion, namespaceSelector, from, ports, kind, app.kubernetes.io/name, metadata, name (+8 more)

### Community 160 - "fake-a2"
Cohesion: 0.18
Nodes (11): cap_drop, command, mem_limit, networks, privileged, read_only, restart, security_opt (+3 more)

### Community 161 - "fake-b1"
Cohesion: 0.18
Nodes (11): cap_drop, command, mem_limit, networks, privileged, read_only, restart, security_opt (+3 more)

### Community 162 - "fake-b2"
Cohesion: 0.18
Nodes (11): cap_drop, command, mem_limit, networks, privileged, read_only, restart, security_opt (+3 more)

### Community 163 - "x-fake"
Cohesion: 0.20
Nodes (10): x-fake, cap_drop, mem_limit, networks, privileged, read_only, restart, security_opt (+2 more)

### Community 164 - "context"
Cohesion: 0.39
Nodes (8): context, target, build, build, build, build, build, build

### Community 165 - "flags_test.go"
Cohesion: 0.13
Nodes (17): Host(), TestHost(), Port(), TestPort(), portCheck(), multiFlag, options, rawFlags (+9 more)

### Community 166 - "sampler"
Cohesion: 0.14
Nodes (10): gauge, proxyReport, reading, sampler, TestGrowTakesALowerCounterAsStartedAgain(), TestReadingLeavesOutWhatIsNotFinite(), addReason(), adminURL() (+2 more)

### Community 167 - "GOMEMLIMIT"
Cohesion: 0.43
Nodes (8): GOMEMLIMIT, TZ, environment, environment, environment, environment, environment, environment

### Community 168 - "volumes"
Cohesion: 0.29
Nodes (7): create_host_path, volumes, bind, read_only, source, target, type

### Community 170 - "core"
Cohesion: 0.29
Nodes (7): ulimits, ulimits, ulimits, ulimits, ulimits, core, ulimits

### Community 171 - "admin.Server"
Cohesion: 0.24
Nodes (3): stack, pprofHandler(), writeJSON()

### Community 174 - "sniRoute"
Cohesion: 0.25
Nodes (17): TestReloadAppliesANewAllowListToNewConnectionsOnly(), NewRouteTables(), NewRouteTableStore(), ordersRef(), routePlainListener(), routeTableFor(), sniRoute(), sniRouteListener() (+9 more)

### Community 175 - "healthcheck"
Cohesion: 0.33
Nodes (6): interval, retries, start_period, test, timeout, healthcheck

### Community 176 - "fakebroker/reply.go"
Cohesion: 0.30
Nodes (13): VPN, boolText(), cookieXML(), elem(), esc(), executeOK(), goodCookie(), pageLayout() (+5 more)

### Community 177 - "Compose example"
Cohesion: 0.40
Nodes (4): Before the first start, Compose example, Network reach, Operating

### Community 178 - "RouteTables"
Cohesion: 0.23
Nodes (4): routeTablesOrEmpty(), RouteTables, RouteTableStore, Settings

### Community 179 - "ports"
Cohesion: 0.12
Nodes (15): apiVersion, kind, app.kubernetes.io/name, metadata, labels, name, name, port (+7 more)

### Community 180 - "spec"
Cohesion: 0.15
Nodes (13): apiVersion, kind, app.kubernetes.io/name, app.kubernetes.io/name, metadata, labels, name, matchLabels (+5 more)

### Community 181 - "github.com/hafio/solace-proxy/internal/model.DialSpec"
Cohesion: 0.09
Nodes (11): noDial, recDialer, recRedirect, redirectDial, reloadLive, statusReload, sniHello(), TestConnectionsNeverMixTwoConfigurationsUnderRace() (+3 more)

### Community 182 - "checkConfigRun"
Cohesion: 0.29
Nodes (9): checkConfigRun(), fileEnv(), redirect(), TestCheckConfigDefaultsToTheImagePath(), TestCheckConfigOutputWriteFailureExitsOne(), TestCheckConfigReportsEveryProblemAndExitsOne(), TestCheckConfigUnreadableFileAndBadCommandLine(), TestCheckConfigWithFiles() (+1 more)

### Community 183 - ".handle"
Cohesion: 0.13
Nodes (9): NewDialer(), newScriptDialer(), forwarder, netDialer, errnoText(), familyName(), relay(), sameFamily() (+1 more)

### Community 184 - "yaml_test.go"
Cohesion: 0.16
Nodes (18): withProbes(), TestEmptyStringMeansNotSet(), TestNamesAreValidated(), TestProbeRanges(), TestFiguresFollowTheValuesInForce(), TestReportAtChangedValues(), oneProblem(), TestAllProblemsAreReportedInOneRun() (+10 more)

### Community 185 - ".report"
Cohesion: 0.22
Nodes (6): recConn, sniServer, abort(), firstRecord(), TestFirstRecord(), TestRecConnKeepsAtMostMaxHello()

### Community 186 - "pdb.yaml"
Cohesion: 0.20
Nodes (9): apiVersion, kind, app.kubernetes.io/name, metadata, name, matchLabels, spec, maxUnavailable (+1 more)

### Community 187 - "vpn.go"
Cohesion: 0.32
Nodes (15): What the store keeps, EndKept(), heldPicture(), NextSettledVPN(), noneReason(), pinnedResult(), reasonRank(), ResolveVPN() (+7 more)

### Community 188 - "counting"
Cohesion: 0.27
Nodes (3): counting, statusSource, panicRecorder

### Community 189 - "containers"
Cohesion: 0.22
Nodes (9): env, image, name, ports, resources, volumeMounts, limits, requests (+1 more)

### Community 190 - "kustomization.yaml"
Cohesion: 0.22
Nodes (8): apiVersion, configMapGenerator, files, name, generatorOptions, disableNameSuffixHash, kind, resources

### Community 191 - "DefaultTarget"
Cohesion: 0.17
Nodes (8): TestSNIDefault(), TestTargetBesideSNIIsRefused(), TestParseDefaultsOfTheDRBase(), TestParseEveryKeyExplicit(), TestParseHABase(), DefaultTarget(), TestTarget(), TestRouteSpecSelection()

### Community 192 - "health_test.go"
Cohesion: 0.29
Nodes (11): Health, healthRig, Healthcheck(), osGet(), readyURL(), newHealthRig(), TestHealthcheckAsksReadyzOnTheAdminAddress(), TestHealthcheckFailures() (+3 more)

### Community 193 - "spec"
Cohesion: 0.25
Nodes (8): podAntiAffinity, requiredDuringSchedulingIgnoredDuringExecution, affinity, automountServiceAccountToken, enableServiceLinks, hostNetwork, terminationGracePeriodSeconds, spec

### Community 194 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

### Community 195 - "volumes"
Cohesion: 0.29
Nodes (7): name, defaultMode, secretName, volumes, configMap, name, secret

### Community 196 - "securityContext"
Cohesion: 0.29
Nodes (7): type, fsGroup, runAsGroup, runAsNonRoot, runAsUser, seccompProfile, securityContext

### Community 197 - "Listen"
Cohesion: 0.09
Nodes (41): closeFails, TestReloadWarnsWhenARemovedSocketDoesNotCloseCleanly(), TestEachAcceptLoopBeatsOnItsOwnAccept(), Announcement(), startBackend(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted() (+33 more)

### Community 198 - "TestPeekStandardLibraryParsing"
Cohesion: 0.60
Nodes (6): peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing()

### Community 199 - "bind_linux.go"
Cohesion: 0.18
Nodes (5): rawConn, setsockoptInt(), TestSetsockoptInt(), bindNoPort(), bindNoPort()

### Community 200 - "livenessProbe"
Cohesion: 0.40
Nodes (5): livenessProbe, failureThreshold, httpGet, periodSeconds, timeoutSeconds

### Community 201 - "readinessProbe"
Cohesion: 0.40
Nodes (5): readinessProbe, failureThreshold, httpGet, periodSeconds, timeoutSeconds

### Community 202 - "securityContext"
Cohesion: 0.40
Nodes (5): securityContext, allowPrivilegeEscalation, capabilities, privileged, readOnlyRootFilesystem

### Community 203 - "startupProbe"
Cohesion: 0.40
Nodes (5): startupProbe, failureThreshold, httpGet, periodSeconds, timeoutSeconds

### Community 204 - "strategy"
Cohesion: 0.40
Nodes (5): maxSurge, maxUnavailable, strategy, rollingUpdate, type

### Community 205 - "Kubernetes example"
Cohesion: 0.40
Nodes (4): Apply, Before the first apply, Kubernetes example, Operating

### Community 206 - "Podman quadlet example"
Cohesion: 0.40
Nodes (4): Operating, Podman quadlet example, Rootful, Rootless

### Community 208 - "slot"
Cohesion: 0.40
Nodes (3): slot, stopRequest, TestSlotStop()

### Community 209 - "orderClock"
Cohesion: 0.25
Nodes (4): lastBefore(), TestTickerOriginIsTakenFirst(), orderClock, orderTicker

### Community 210 - "rig"
Cohesion: 0.24
Nodes (3): rig, syncBuf, deadWriter

### Community 211 - "fakebroker/main.go"
Cohesion: 0.31
Nodes (8): main(), run(), runUntil(), say(), serve(), TestHelpIsNotAnError(), TestRunUsageError(), TestServeServesAndStops()

### Community 212 - "config/helpers_test.go"
Cohesion: 0.20
Nodes (10): indent(), withSemp(), nonEmpty(), TestDesign5StandbyNodeWhereNoSecondNodeExists(), TestSempPortAndSchemeDefaults(), TestSempTimeoutBound(), TestWarningsAndOptIns(), TestReportListsOptInsAndWarnings() (+2 more)

### Community 213 - "startPanickingListener"
Cohesion: 0.29
Nodes (7): newStuckResolver(), awaitLog(), panicStorm(), startPanickingListener(), TestPanicLineIsRateLimitedPerListener(), TestPanicStormOnOneListenerDoesNotSilenceAnother(), stuckResolver

### Community 214 - "Boundaries"
Cohesion: 0.25
Nodes (8): gates, Boundaries, HealthcheckOS(), RunOS(), TestHealthcheckOSAsksARunningEndpoint(), TestRunOSAndHealthcheckOSFailOnAMissingConfig(), dialShare(), TestDialShare()

### Community 215 - "Operations"
Cohesion: 0.22
Nodes (8): Logs, Operations, Reload, Role-targeted routes, Shutdown, Start, self-checks and stop, /status, The admin endpoint

### Community 216 - "crypto/tls.Config"
Cohesion: 0.33
Nodes (4): options, serverName(), tlsFor(), TestTLSSettings()

### Community 217 - "TestSettingsEnumTexts"
Cohesion: 0.14
Nodes (11): reachable(), TestReachableConnections(), checkEnum(), AllFdChecks(), AllProtocols(), AllSNIActions(), TestSettingsEnumTexts(), FdCheck (+3 more)

### Community 218 - "mustParseGates"
Cohesion: 0.33
Nodes (8): TestDiffSameBindIsATableChange(), mustParseGates(), refuseGates(), clientHA(), TestARefusedAllowSourcesIsNotTheEmptyList(), TestClientListenerRefusesAWildcardAdminBind(), TestTransparentTopology(), TestUpstreamSourceIsProxyOnlyUntilTransparentLands()

### Community 219 - "labcapture/store_test.go"
Cohesion: 0.70
Nodes (4): repeatStep, driveRepeat(), TestRepeatEndsWhenASlowRunPassesTheEnd(), TestRepeatNumbersARunByItsTickAndDropsTheTicksOfASlowRun()

### Community 221 - "fakebroker.Script"
Cohesion: 0.16
Nodes (7): CookieShape, Failure, Paging, Redundancy, TestRedundancyReplies(), failureModes(), ownOther()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 1018 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **27 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `instance` connect `instance` to `testing.T`, `.commitReload`, `eventually`, `4. Control plane`, `log/slog.Level`, `.runChecks`, `Socket`, `Listener`, `control.go`, `Deps`, `github.com/hafio/solace-proxy/internal/model.Clock`, `admin.Server`, `probe.Prober`, `RouteTables`, `Store`, `counting`, `WO-03 Shared model, validation gate, secret type`, `Design`, `newPathRig`, `Operations`, `app.Process`, `await`, `net.Conn`, `startReload`, `newRecorder`, `NewLogLimiter`, `net/netip.Addr`, `newRig`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.08695652173913043 - nodes in this community are weakly interconnected._
- **Why does `env` connect `env` to `lockedBuffer`, `testing.T`, `proxy/registry_test.go`, `time.Duration`, `sinkBuf`, `admin/status.go`, `net/netip.Addr`, `control.go`, `Snapshot`, `requestResult`, `runner`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.020657435551052573 - nodes in this community are weakly interconnected._
- **Why does `harness` connect `harness` to `startHarness`, `testing.T`, `Listen`, `.commitReload`, `time.Duration`, `eventually`, `running`, `net.Listener`, `.fail`, `net/netip.Addr`, `admin/status.go`, `control.go`, `.T`, `requestResult`, `config_test.go`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05405405405405406 - nodes in this community are weakly interconnected._