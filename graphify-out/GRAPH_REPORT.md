# Graph Report - solace-proxy  (2026-12-23)

## Corpus Check
- 318 files · ~561,791 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 20 file(s) not represented in the graph (top: (none) 16, .golden 2, .container 1)

## Summary
- 5424 nodes · 23004 edges · 222 communities (198 shown, 24 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 3815 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `26675c13`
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
- One round
- net.TCPConn
- solace-proxy -- implementation plan
- Lab spike (LAB-01)
- SetLegOptions
- The licence of solace-proxy
- outputs
- solace-proxy -- project conventions
- solace-proxy
- github.com/hafio/solace-proxy
- sampler
- testkit.Recorder
- Socket
- pathRig
- control.go
- archtest_test.go
- text
- Boundaries
- solace-proxy
- instance
- env
- scrub_test.go
- model.StatusHeader
- posture_test.go
- Handler
- proxy/registry_test.go
- tag.yml
- bytes.Buffer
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
- labcapture/config.go
- validate/registry.go
- awaitArmed
- scenarios_ha_test.go
- Stopper
- newHarness
- .T
- Snapshot
- startRun
- config_test.go
- Listen
- dev/config.yaml
- runner
- 5.1 HA only
- SNIText
- RouteTable
- NewHeartbeat
- .ServeHTTP
- model.RouteOutcome
- wantErr
- testkit.FakeClock
- WO-03 Shared model, validation gate, secret type
- execResult
- TestEnumTexts
- Design
- net.Listener
- time.Time
- stackFor
- sysinfo.go
- kubernetes/config.yaml
- buildStatus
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
- labcapture/store.go
- io.Writer
- sync.Once
- NewFakeClock
- model.Reading
- model.BuildInfo
- newRig
- env
- 5.2 DR only
- 4. The rules in plain words
- newRecorder
- brokenWriter
- solace-proxy -- behaviour and scenarios
- AllVPNValues
- withheld
- model.Ticker
- BrokerText
- net.Addr
- The gates
- net/netip.Addr
- .connection
- loadgen/report.go
- 5.3 HA with DR
- mustParse
- quadlet/config.yaml
- 5.8 The conflict hold
- 7. What these rules cost
- compose/config.yaml
- newRig
- fakebroker.Node
- 3. How to read the timelines
- time.Duration
- Recorder
- How to add a metric id
- startHarness
- usageError
- BindAddr
- Deployment
- .commitReload
- LoadFile
- How to add a metric id
- rig
- solace-proxy
- github.com/hafio/solace-proxy/internal/secret.Secret
- session
- newForwarder
- github.com/hafio/solace-proxy/internal/model.Clock
- fakeInfo
- .runChecks
- asNet
- .fail
- stringEnum
- deadlineError
- denyAll
- nodeChanged
- peekFault
- AllVerdicts
- github.com/hafio/solace-proxy/internal/model.Heartbeat
- services
- fake-a1
- fileOps
- closeCounter
- numbers.go
- hist.go
- networkpolicy.yaml
- fake-a2
- fake-b1
- fake-b2
- x-fake
- context
- flags_test.go
- Security
- GOMEMLIMIT
- volumes
- multiFlag
- core
- admin.Server
- events
- failReader
- sniRoute
- healthcheck
- fakebroker/reply.go
- Compose example
- AllLogConnections
- ports
- spec
- github.com/hafio/solace-proxy/internal/model.DialSpec
- checkConfigRun
- .Serve
- Phase B -- Lab spike (runs in parallel with C, D, E)
- .report
- pdb.yaml
- vpn.go
- counting
- containers
- kustomization.yaml
- model.RouteState
- health_test.go
- spec
- RoleFromText
- volumes
- securityContext
- Accept
- bind_linux.go
- livenessProbe
- readinessProbe
- securityContext
- startupProbe
- strategy
- Kubernetes example
- Podman quadlet example
- orderClock
- rig
- fakebroker/main.go
- sync.Mutex
- Operations
- newStats
- .Status
- labcapture/store_test.go
- brokenFile
- fakebroker.Script
- rig
- beatSignal
- model/clock.go
- Unreleased
- stack
- fakeRaw

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 112 edges
2. `instance` - 103 edges
3. `harness` - 71 edges
4. `newPathRig()` - 71 edges
5. `NewFakeClock()` - 71 edges
6. `mustParse()` - 57 edges
7. `mut()` - 56 edges
8. `haSteady()` - 55 edges
9. `env` - 54 edges
10. `refuse()` - 50 edges

## Surprising Connections (you probably didn't know these)
- `How to change a rule` --references--> `TestStoreInvariants()`  [INFERRED]
  docs/architecture.md → internal/state/store_test.go
- `Logs` --references--> `instance`  [INFERRED]
  docs/operations.md → internal/app/selfcheck.go
- `13. Image and deploy examples` --references--> `hostPort()`  [INFERRED]
  docs/plan/design.md → tools/loadgen/sample_test.go
- `WO-08a SNI peek and route tables` --references--> `FuzzPeek()`  [INFERRED]
  docs/plan/work-orders.md → internal/proxy/peek_fuzz_test.go
- `WO-12 Metrics, admin endpoint, logging` --references--> `instance`  [INFERRED]
  docs/plan/work-orders.md → internal/app/selfcheck.go

## Import Cycles
- None detected.

## Communities (222 total, 24 thin omitted)

### Community 0 - "env"
Cohesion: 0.16
Nodes (19): steps, BUILD_TARGETS, GH_TOKEN, LATEST, REF, SHIP_IMAGE, SHIP_LIBRARY, TAG (+11 more)

### Community 1 - "Work orders"
Cohesion: 0.10
Nodes (19): Definition of done for v1, LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase C -- Configuration, Phase G -- Roles, Phase H -- Artifacts, Phase I -- Scale, Phase J -- Transparent mode (H15) (+11 more)

### Community 2 - "testing.T"
Cohesion: 0.02
Nodes (167): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), readDoc(), TestDocsArePlainASCII(), TestOperationsDocSaysWhatToDoAboutSourceDenied() (+159 more)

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
Cohesion: 0.08
Nodes (29): A rejected reload, Capacity alarms, Consistency checks, DR controlled failover, DR uncontrolled failover and the returning site, HA failover (unplanned), Loss of the SEMP path, Planned maintenance of an HA pair (+21 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "One round"
Cohesion: 0.07
Nodes (35): Architecture, Checks, logs and metrics, How to add a selector, How to change a rule, One round, Package map, Reload, The state machine (`internal/state`) (+27 more)

### Community 11 - "net.TCPConn"
Cohesion: 0.12
Nodes (16): attached(), fillUntilBlocked(), NewStopper(), stopReads(), streamCopy(), TestStopBeforeSetUpstreamReachesTheUpstreamLeg(), TestStopperKeepsItsDeadlineOverTheDeadlinesOfTheHandshake(), TestStopperRunsTheRegisteredFunctionOnce() (+8 more)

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

### Community 18 - "solace-proxy"
Cohesion: 0.25
Nodes (7): Build, test and scan, Deployment shapes, Documentation, Licence, Quick start, solace-proxy, Status

### Community 20 - "sampler"
Cohesion: 0.08
Nodes (31): endpoint, reading, sampler, sampleTimes(), scripted(), TestReadingLeavesOutWhatIsNotFinite(), TestRunAcceptsAFreshProxy(), TestRunInterruptedDuringTheBaseline() (+23 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.15
Nodes (7): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), Call, Op

### Community 22 - "Socket"
Cohesion: 0.24
Nodes (5): osListen(), Listen(), KeepAliveConfig(), TestKeepAliveConfigCarriesTheLeg(), netDialer

### Community 23 - "pathRig"
Cohesion: 0.11
Nodes (6): tcp(), panicAfterTheDial(), panicInTheDial(), TestRejectResetsCountsAndLogs(), pathConfig, pathRig

### Community 24 - "control.go"
Cohesion: 0.16
Nodes (5): errorDoc, healthDoc, readyDoc, step, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.12
Nodes (27): checkCase, row, scanResult, How to add a package, The import test, checkCases(), findRoot(), ip() (+19 more)

### Community 26 - "text"
Cohesion: 0.16
Nodes (24): keyProblem, problemKind, rawAdmin, rawConfig, rawDefault, rawKeepalive, rawLeg, rawLimits (+16 more)

### Community 27 - "Boundaries"
Cohesion: 0.12
Nodes (17): gates, Boundaries, HealthcheckOS(), OSProcess(), RunOS(), TestHealthcheckOSAsksARunningEndpoint(), TestOSListenBindsAndReportsAFailureAsAnError(), TestOSProcessHasEverySeam() (+9 more)

### Community 28 - "solace-proxy"
Cohesion: 0.04
Nodes (47): create_host_path, GOMEMLIMIT, TZ, interval, retries, start_period, test, timeout (+39 more)

### Community 29 - "instance"
Cohesion: 0.08
Nodes (7): instance, step, closer(), round(), drRound(), boolGauge(), Socket

### Community 30 - "env"
Cohesion: 0.05
Nodes (14): Site, AllSempSchemes(), TestR6BackoffEnds(), newTLSConfig(), newSinkBuf(), stalledNode(), defaultProbes(), shorterTimeout() (+6 more)

### Community 31 - "scrub_test.go"
Cohesion: 0.14
Nodes (36): tempDir(), writeTestFile(), newTestEnv(), TestDefaultEnv(), TestRunConfigErrorsExitOne(), TestRunDispatch(), TestRunFlagErrors(), TestRunMain() (+28 more)

### Community 32 - "model.StatusHeader"
Cohesion: 0.15
Nodes (7): fakeReady, fakeStatus, Startup, 11. Module boundaries and style, Readiness, ReadinessSource, StatusSource

### Community 33 - "posture_test.go"
Cohesion: 0.05
Nodes (82): Figures, composeSet, artifactFiles(), asList(), asMap(), asString(), bindPort(), composeConfigProblems() (+74 more)

### Community 34 - "Handler"
Cohesion: 0.13
Nodes (8): reserve(), resetConn(), sniAttr(), TestSNIAttr(), dialRequest, Handler, nodeDial, routeCount

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.22
Nodes (29): admit(), ask(), newSignalCtx(), newTestRegistry(), noViolations(), openGauge(), refused(), startWait() (+21 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "bytes.Buffer"
Cohesion: 0.11
Nodes (5): syncBuf, syncBuffer, syncBuffer, syncBuf, logBuffer

### Community 38 - "loader"
Cohesion: 0.14
Nodes (12): AdminSpec, loader, named, refs, How to add a listener option, structErr(), vpnErr(), count() (+4 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): env, DOCKERFILE, NO_COLOR, PLATFORMS, env, if, needs, outputs (+3 more)

### Community 40 - "model.RouteOutcome"
Cohesion: 0.06
Nodes (17): AllOutcomeKinds(), checkEnum(), AllDialErrorReasons(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid() (+9 more)

### Community 41 - "context.Context"
Cohesion: 0.07
Nodes (23): options, utcTime(), lookup(), stateOf(), TestSmallTypesAndErrors(), newFailure(), parseFailure(), statusFailure() (+15 more)

### Community 43 - "relay_test.go"
Cohesion: 0.22
Nodes (40): abort(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern(), result(), startRelay() (+32 more)

### Community 44 - "probe.Prober"
Cohesion: 0.10
Nodes (12): loadCAPool(), parseCAPool(), TestDuplicateNodeAndVPNInSettings(), TestCAFileErrors(), newVPNSet(), latest(), config, Prepared (+4 more)

### Community 45 - "binaries"
Cohesion: 0.10
Nodes (21): if, needs, permissions, runs-on, strategy, needs, uses, permissions (+13 more)

### Community 46 - "newScrubber"
Cohesion: 0.10
Nodes (23): failFS, scrubber, scrubClass, scrubKey, scrubMap, addressReplacement(), asciiLower(), checkDisjoint() (+15 more)

### Community 47 - "rules_test.go"
Cohesion: 0.09
Nodes (55): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), TestR13Rule1FreshAnswers(), activeA(), holdStartOf() (+47 more)

### Community 48 - "harness"
Cohesion: 0.08
Nodes (7): fakeNode, harness, logBuffer, reqKey, tickBefore, appListen(), booked()

### Community 49 - "config-dr.yaml"
Cohesion: 0.05
Nodes (41): admin, bind, group, listeners, allow_sources, backend_port, bind, name (+33 more)

### Community 50 - "Store"
Cohesion: 0.10
Nodes (22): 16. Engineering defaults chosen by the agent, byBind(), TestVPNStatesExcludeRouteOnlyReasons(), RouteIDs(), RouteSpecs(), TestRouteIDs(), AllSiteStates(), AllVPNStates() (+14 more)

### Community 51 - "labcapture/config.go"
Cohesion: 0.10
Nodes (30): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError(), newNameError() (+22 more)

### Community 52 - "validate/registry.go"
Cohesion: 0.10
Nodes (30): How to add a validated field, diffKeys(), fieldKeys(), TestEveryFieldHasARuleAndEveryRuleAField(), TestEveryFieldIsDocumented(), TestEveryRemovedKeyIsDocumented(), Key(), buildRules() (+22 more)

### Community 53 - "awaitArmed"
Cohesion: 0.25
Nodes (15): awaitArmed(), dueAt(), checkCloses(), closedCount(), startCloseAll(), TestDueAtIsExactAndDoesNotOverflow(), TestRegistryCloseAllClosesWhatIsDueAfterALateTick(), TestRegistryCloseAllEndsAtOnceWhenNoConnectionIsLeft() (+7 more)

### Community 54 - "scenarios_ha_test.go"
Cohesion: 0.04
Nodes (119): defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node() (+111 more)

### Community 55 - "Stopper"
Cohesion: 0.11
Nodes (19): Dial errors, Metrics, Refusal reasons, Reject reasons, closeFailed(), TestCloseFailed(), startStoppable(), AllCloseReasons() (+11 more)

### Community 56 - "newHarness"
Cohesion: 0.06
Nodes (61): harness, recordingServer, timeoutErr, newRecordingServer(), okReply(), plantCredentials(), TestCaptureCountForm(), TestCaptureCountRefusedBeforeAnyRequest() (+53 more)

### Community 57 - ".T"
Cohesion: 0.23
Nodes (37): scDR(), scHeldUntil(), scResult(), scStartDR(), scValues(), TestIntegrationDRAsymmetricGroup(), TestIntegrationDROneNodePerSite(), TestIntegrationSC32() (+29 more)

### Community 58 - "Snapshot"
Cohesion: 0.05
Nodes (34): Driving the store, TestReadinessNeedsBoundListenersAWarmUpAndNoDrain(), t0(), TestRouteOutcomeAt(), TestRouteOutcomeConstructors(), TestRouteOutcomeDeadlineCause(), TestSiteAndVPNViewCloneAreDeep(), TestVPNResultState() (+26 more)

### Community 59 - "startRun"
Cohesion: 0.10
Nodes (43): TestServeFailedAcceptEndsTheHandlers(), backend(), echoAll(), endings(), outDir(), reset(), serve(), startRun() (+35 more)

### Community 60 - "config_test.go"
Cohesion: 0.08
Nodes (45): fetch(), capturer, credentials, exchange, labConfig, masker, nodeClient, nodeConf (+37 more)

### Community 61 - "Listen"
Cohesion: 0.04
Nodes (79): VPN, TestProcessNamesEveryMissingField(), TestStartFailsBeforeBindingAnything(), SelfSignedCert(), rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode() (+71 more)

### Community 62 - "dev/config.yaml"
Cohesion: 0.06
Nodes (30): admin, bind, group, limits, max_connections, listeners, backend_port, bind (+22 more)

### Community 63 - "runner"
Cohesion: 0.12
Nodes (14): TestStaleEndEventsAreIgnored(), kindIndex(), kinds(), newRunner(), TestSchedulerSkipsMissedTicks(), timeoutResult(), endEvent, flight (+6 more)

### Community 64 - "5.1 HA only"
Cohesion: 0.06
Nodes (31): 5.1 HA only, SC10 -- Failed node returns as standby, SC11 -- Both nodes down, SC12 -- Both nodes report active, SC13 -- Neither node reports active, SC14 -- Monitor node configured by mistake, SC15 -- SEMP down on the active node only, SC16 -- SEMP down on both nodes, no broker event (+23 more)

### Community 65 - "SNIText"
Cohesion: 0.12
Nodes (32): SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck(), peekCheckFixture() (+24 more)

### Community 66 - "RouteTable"
Cohesion: 0.10
Nodes (11): routeTablesOrEmpty(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision, RouteRef, RouteTable (+3 more)

### Community 67 - "NewHeartbeat"
Cohesion: 0.15
Nodes (4): NewHeartbeat(), TestHeartbeatConcurrentUse(), heartbeat, logLimiter

### Community 68 - ".ServeHTTP"
Cohesion: 0.21
Nodes (9): Auth, Request, credentialOK(), newRequest(), respond(), TestCredentialAlwaysComparesBoth(), TestCanonical(), canonical() (+1 more)

### Community 69 - "model.RouteOutcome"
Cohesion: 0.15
Nodes (5): AllSourceModes(), AllTopologies(), RouteCounters, RouteStatus, SourceMode

### Community 70 - "wantErr"
Cohesion: 0.10
Nodes (32): 4. Go standard library (Go 1.27.5 source), AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), errOf(), grammars(), hostileValues() (+24 more)

### Community 71 - "testkit.FakeClock"
Cohesion: 0.21
Nodes (4): drain(), entry, fakeTicker, fakeTimer

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.22
Nodes (6): 10. Security, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type, Logs (`internal/admin`, logging setup)

### Community 73 - "execResult"
Cohesion: 0.17
Nodes (12): reply, countRequest, countShow, countVPN, pageDoc, execResult, p1Doc, p2aDoc (+4 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.06
Nodes (21): AllActivities(), AllByteDirections(), AllConnectionResults(), AllCrossChecks(), AllModes(), AllProbeResults(), AllReadingKinds(), AllReloadResults() (+13 more)

### Community 75 - "Design"
Cohesion: 0.10
Nodes (19): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration, 5. Role-targeted listeners (H4) (+11 more)

### Community 76 - "net.Listener"
Cohesion: 0.20
Nodes (6): backendSpec, BackendModes(), NewBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart(), TestBackendModesList()

### Community 77 - "time.Time"
Cohesion: 0.09
Nodes (32): How to add a probe kind, nodeAddr(), nodeResult(), TestNodeViewCloneIsDeep(), TestR17MateView(), TestR4VPNList(), TestR8Sample(), FailedSample() (+24 more)

### Community 78 - "stackFor"
Cohesion: 0.26
Nodes (10): ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost(), TestControlRejects() (+2 more)

### Community 79 - "sysinfo.go"
Cohesion: 0.09
Nodes (26): goodSys(), fdLimit(), openPipe(), osFdLimit(), osPipe(), osPortRange(), osSomaxconn(), pipeProbe() (+18 more)

### Community 80 - "kubernetes/config.yaml"
Cohesion: 0.07
Nodes (26): admin, bind, group, listeners, backend_port, bind, name, protocol (+18 more)

### Community 81 - "buildStatus"
Cohesion: 0.08
Nodes (34): addressesDoc, countersDoc, fakeListeners, holdDoc, listenerDoc, nodeDoc, outageClassDoc, outageDoc (+26 more)

### Community 82 - "newPathRig"
Cohesion: 0.10
Nodes (54): decoderText(), plain(), DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason() (+46 more)

### Community 83 - "env"
Cohesion: 0.27
Nodes (10): optCall, optionSetter, recordSetter, transparentOptions, platformTransparent(), newTransparentControl(), platformTransparent(), TestTransparentControlErrors() (+2 more)

### Community 87 - "secret_test.go"
Cohesion: 0.24
Nodes (4): TestSecretZeroValue(), embeds, exported, hidden

### Community 88 - "config-ha.yaml"
Cohesion: 0.08
Nodes (25): admin, bind, group, listeners, backend_port, bind, name, protocol (+17 more)

### Community 89 - "fixture"
Cohesion: 0.14
Nodes (10): hasLog(), orDash(), pairText(), parseResult(), siteKey(), checkRoundInvariants(), sameSiteEpisode(), fixture (+2 more)

### Community 90 - "config-dr-mixed.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 91 - "proxy.Listener"
Cohesion: 0.12
Nodes (36): 4.7 Hold and refusal (H7, A2), 4.9 Snapshot, 9. Admin endpoint, metrics, logs, NewSystemClock(), TestSystemClock(), NewListener(), StartListener(), awaitLog() (+28 more)

### Community 92 - "config-dr-single.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 93 - "5. Scenarios"
Cohesion: 0.11
Nodes (18): 5.4 HA with DR on one site only, 5.5 Several replicas, 5.6 Routes that target a standby node or the standby site, 5.7 Added scenarios, 5.9 Positive confirmation, 5. Scenarios, SC52 -- Slot availability, SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted (+10 more)

### Community 94 - "app.Process"
Cohesion: 0.11
Nodes (19): digest, fileFault, reloader, seen, Phase F -- Integration, WO-12 Metrics, admin endpoint, logging, WO-13a App wiring, startup, self-checks, WO-13b Shutdown and drain (+11 more)

### Community 95 - "labcapture/store.go"
Cohesion: 0.23
Nodes (9): fileEntry, manifest, manifestNode, runFlags, session, stopEntry, xmlText(), newSession() (+1 more)

### Community 96 - "io.Writer"
Cohesion: 0.28
Nodes (15): checkConfig(), complain(), configFlag(), execute(), healthcheck(), printLine(), runCmd(), appEnv() (+7 more)

### Community 97 - "sync.Once"
Cohesion: 0.07
Nodes (11): brokenSocket, gatedSocket, heldSocket, announcingConn, lateListener, oneConnListener, scriptedConn, secondAcceptFails (+3 more)

### Community 98 - "NewFakeClock"
Cohesion: 0.12
Nodes (31): NewLogging(), TestNewLoggingRefusesBadInput(), TestPackagesThatAddTheirOwnComponentGetOneAttributePerLine(), TestTimeComesFromTheInjectedClockInUTC(), TestBeatsReturnsACopy(), NewLogLimiter(), TestLogLimiter(), TestLogLimiterConcurrentUse() (+23 more)

### Community 99 - "model.Reading"
Cohesion: 0.17
Nodes (19): TestNodeViewID(), Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), OutageOf() (+11 more)

### Community 100 - "model.BuildInfo"
Cohesion: 0.40
Nodes (3): TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue()

### Community 101 - "newRig"
Cohesion: 0.05
Nodes (101): reloadLive, statusReload, get(), withConfig(), routeStates(), TestReadyStaysTrueWhileEveryRouteRefuses(), TestTargetChangeIsLoggedAndCountedOnce(), listenersCfg() (+93 more)

### Community 102 - "env"
Cohesion: 0.15
Nodes (12): env, modeFunc, output, TestForwardFlagErrors(), TestForwardTransparentSetupAndListenErrors(), defaultEnv(), dialWithin(), main() (+4 more)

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

### Community 108 - "AllVPNValues"
Cohesion: 0.25
Nodes (4): AllVPNValues(), lowerHyphen(), TestVPNValueLabel(), valueLabels()

### Community 109 - "withheld"
Cohesion: 0.31
Nodes (9): TestAdminBindRefusesWhatItCannotRead(), AdminBind(), decode(), lint(), lossy(), notYAML(), yamlProblem(), yamlProblems() (+1 more)

### Community 110 - "model.Ticker"
Cohesion: 0.29
Nodes (3): TestHeartbeat(), TestHeartbeatKeepsTheMonotonicReading(), stepClock

### Community 111 - "BrokerText"
Cohesion: 0.14
Nodes (12): BrokerText(), cutText(), TestBrokerText(), xmlWhere(), checkCookie(), cookieLeaf(), trimXML(), TestCheckCookieUnit() (+4 more)

### Community 112 - "net.Addr"
Cohesion: 0.08
Nodes (7): listenerThatFails, TestPeekRecorder(), addrConn, failingListener, addrConn, peekRecorder, peekScriptConn

### Community 113 - "The gates"
Cohesion: 0.10
Nodes (20): Budgets, Capacity, Fake brokers (broker host), Host prerequisites, L1: one instance, 20,000 connections for 30 minutes, L2a: reconnect storm, reset, L2b: reconnect storm, clean close, L3: failover under load (+12 more)

### Community 114 - "net/netip.Addr"
Cohesion: 0.06
Nodes (20): fakeResolver, recResolver, resolver, TestReloadHandsTheProbeSetToTheProberAndReadsTheCredentialsAgain(), DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), newFakeResolver(), newStuckResolver() (+12 more)

### Community 115 - ".connection"
Cohesion: 0.10
Nodes (16): endReason, engine, errKind, nodeSeen, slot, stats, classifyConnect(), classifyEarly() (+8 more)

### Community 116 - "loadgen/report.go"
Cohesion: 0.13
Nodes (19): connectionReport, gauge, latencies, latency, messageReport, proxyReport, report, settings (+11 more)

### Community 117 - "5.3 HA with DR"
Cohesion: 0.22
Nodes (9): 5.3 HA with DR, SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady, SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby, SC46 -- HA failover on the standby site (b1 to b2), SC47 -- HA failover and DR switch at the same time, SC48 -- SEMP lost on the HA-active node of the active site only, SC49 -- SEMP lost on both nodes of one site, or on all four nodes, SC50 -- No HA-active node at a site (+1 more)

### Community 118 - "mustParse"
Cohesion: 0.04
Nodes (104): NamedFile, WO-06 Config schema, strict parse, check-config, TestAdminBindReadsOnlyTheAdminKey(), Diff(), TestDiffBindAddedAndRemoved(), TestDiffNoChangeIsEmpty(), TestDiffReorderedListenersIsEmpty(), TestDiffRespellingABindIsARemovalAndAnAddition() (+96 more)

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
Cohesion: 0.05
Nodes (53): startServing(), TestHeadAnswersLikeGetWithoutBody(), TestHeadOverTheWireHasNoBody(), TestHealthzDoesNotDependOnBrokers(), TestHealthzFromHeartbeats(), TestMethodsOtherThanGetAndHeadAreRefused(), TestMetricsIsMounted(), TestNewRejectsMissingDependencies() (+45 more)

### Community 124 - "fakebroker.Node"
Cohesion: 0.14
Nodes (5): countListener, Counts, Node, Script, Sessions

### Community 125 - "3. How to read the timelines"
Cohesion: 0.29
Nodes (7): 3.1 What the proxy asks, 3.2 Samples, node states, site results, VPN values, 3.3 What a route does with them, 3.4 The cell notation in the scenario tables, 3.5 The refusal reasons, 3.6 What "refused", "held" and "dialled" mean for a client, 3. How to read the timelines

### Community 126 - "time.Duration"
Cohesion: 0.09
Nodes (18): notifyClock, ReloadSpec, ShutdownSpec, armedTimer, stepClock, fmtDur(), TestFormatting(), TestKeepaliveUserTimeout() (+10 more)

### Community 127 - "Recorder"
Cohesion: 0.22
Nodes (5): pick(), ours(), TestBadCallsAreDroppedNotPanics(), unknownID(), series

### Community 128 - "How to add a metric id"
Cohesion: 0.23
Nodes (12): New(), AllProbeKinds(), labelValues(), CounterDefs(), GaugeDefs(), HistogramDefs(), allDefs(), fixedLabel() (+4 more)

### Community 129 - "startHarness"
Cohesion: 0.14
Nodes (25): ftReloadStatus, TestIntegrationCaps(), TestIntegrationShutdownSpreadsTheCloses(), ftExpectRefusedDial(), ftLine(), ftOpen(), ftReload(), TestIntegrationReloadThatLowersTheIntervalLosesNoRound() (+17 more)

### Community 131 - "BindAddr"
Cohesion: 0.14
Nodes (21): config, nodeSpec, vpnSpec, BindAddr(), TestBindAddr(), Bool(), Enum(), bindCheck() (+13 more)

### Community 132 - "Deployment"
Cohesion: 0.11
Nodes (18): A read-only SEMP account, Certificates of the brokers, Deployment, Deployment shapes, Docker Compose, Host limits, Kubernetes, Network reach (+10 more)

### Community 133 - ".commitReload"
Cohesion: 0.16
Nodes (11): candidate, loaded, prepared, proxySettings(), stateSettings(), bindConflicts(), logConfig(), summary() (+3 more)

### Community 134 - "LoadFile"
Cohesion: 0.14
Nodes (20): badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret(), noContent(), TestErrorFormat() (+12 more)

### Community 135 - "How to add a metric id"
Cohesion: 0.26
Nodes (15): How to add a metric id, TestOperationsDocNamesEveryMetricAndReason(), labelsFor(), recordAll(), TestEveryDefinitionIsRegistered(), TestLabelValueListsGolden(), CounterIDs(), GaugeIDs() (+7 more)

### Community 136 - "rig"
Cohesion: 0.09
Nodes (17): closeFails, live, rig, groupListeners(), pairedPort(), TestSmokeStatusShowsARealListenerThatRelaysToTheActiveNode(), New(), TestSecretInSlog() (+9 more)

### Community 137 - "solace-proxy"
Cohesion: 0.13
Nodes (15): source, target, solace-proxy, cap_drop, depends_on, mem_limit, networks, ports (+7 more)

### Community 138 - "github.com/hafio/solace-proxy/internal/secret.Secret"
Cohesion: 0.18
Nodes (9): Files, Reader, newCredStore(), listed(), TestSessionBookkeeping(), credHash, credStore, session (+1 more)

### Community 139 - "session"
Cohesion: 0.11
Nodes (11): closeSpy, readCalls, session, stopRequest, tcpConn, writeFails, TestSystemDialFromASourceAddress(), longAgo() (+3 more)

### Community 140 - "newForwarder"
Cohesion: 0.13
Nodes (18): forwarder, errnoText(), familyName(), relay(), sameFamily(), newForwarder(), tcpAddr(), TestForwardDialFailureShowsErrno() (+10 more)

### Community 141 - "github.com/hafio/solace-proxy/internal/model.Clock"
Cohesion: 0.09
Nodes (14): clockHandler, LogSpec, checkConnections(), newHandler(), logLevel(), TestCountingTalliesOnlyRouteTargetChanges(), newCounting(), TestLogLevelMapping() (+6 more)

### Community 143 - ".runChecks"
Cohesion: 0.33
Nodes (3): lineLogger, queue, fdNeed()

### Community 144 - "asNet"
Cohesion: 0.22
Nodes (7): asNet(), TestErrorClassification(), TestIsRefusedIsECONNREFUSED(), TestResetBeforeHalfCloseIsENOTCONN(), asNet(), TestErrorClassification(), TestIsRefusedIsWSAECONNREFUSED()

### Community 145 - ".fail"
Cohesion: 0.20
Nodes (9): client, ftSNILog, ftExpectOtherSourceAdmitted(), ftDialRaw(), ftExpectOneReject(), ftExpectTLSNode(), ftTLS(), TestIntegrationSNIRoutingPassesTLSThrough() (+1 more)

### Community 151 - "AllVerdicts"
Cohesion: 0.29
Nodes (5): AllVerdicts(), TestVerdictLabel(), verdictLabels(), NewDebounce(), Debounce

### Community 152 - "github.com/hafio/solace-proxy/internal/model.Heartbeat"
Cohesion: 0.29
Nodes (3): fakeHeartbeats, beats, HeartbeatSource

### Community 153 - "services"
Cohesion: 0.18
Nodes (10): name, networks, stack, secrets, semp-password, semp-username, file, file (+2 more)

### Community 154 - "fake-a1"
Cohesion: 0.18
Nodes (11): cap_drop, command, mem_limit, networks, privileged, read_only, restart, security_opt (+3 more)

### Community 155 - "fileOps"
Cohesion: 0.20
Nodes (8): fakeFile, fileOps, osFileOps(), readBounded(), ReadFile(), opsFor(), TestReadBoundedRefusals(), TestReadFileOnTheRealFileSystem()

### Community 157 - "numbers.go"
Cohesion: 0.21
Nodes (11): Duration(), fmtDuration(), Int(), intValue(), Port(), portValue(), TestFmtDuration(), UserTimeout() (+3 more)

### Community 158 - "hist.go"
Cohesion: 0.26
Nodes (6): histogram, bucketOf(), ms(), upperOf(), TestHistogramBuckets(), TestHistogramSummary()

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
Cohesion: 0.19
Nodes (13): Host(), multiFlag, options, rawFlags, splitTarget(), parseEndpoint(), parseFlags(), parseSource() (+5 more)

### Community 166 - "Security"
Cohesion: 0.33
Nodes (5): Admin surface (`internal/admin`), Metrics (`internal/metrics`), Secrets at rest and container posture, Security, SEMP probing (`internal/probe`)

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
Cohesion: 0.31
Nodes (5): Deps, New(), pprofHandler(), writeJSON(), abort()

### Community 172 - "events"
Cohesion: 0.25
Nodes (3): events, running, newEvents()

### Community 174 - "sniRoute"
Cohesion: 0.11
Nodes (24): reachable(), TestReachableConnections(), AllSNIActions(), TestListenerSpecPortFor(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), listenerSettings(), newRouteTable(), NewRouteTables() (+16 more)

### Community 175 - "healthcheck"
Cohesion: 0.33
Nodes (6): interval, retries, start_period, test, timeout, healthcheck

### Community 176 - "fakebroker/reply.go"
Cohesion: 0.26
Nodes (14): CookieShape, Paging, boolText(), cookieXML(), elem(), esc(), executeOK(), goodCookie() (+6 more)

### Community 177 - "Compose example"
Cohesion: 0.40
Nodes (4): Before the first start, Compose example, Network reach, Operating

### Community 178 - "AllLogConnections"
Cohesion: 0.33
Nodes (4): TestEachLogConnectionsModeIsAccepted(), AllLogConnections(), rejectLevel(), TestRejectLevel()

### Community 179 - "ports"
Cohesion: 0.12
Nodes (15): apiVersion, kind, app.kubernetes.io/name, metadata, labels, name, name, port (+7 more)

### Community 180 - "spec"
Cohesion: 0.15
Nodes (13): apiVersion, kind, app.kubernetes.io/name, app.kubernetes.io/name, metadata, labels, name, matchLabels (+5 more)

### Community 181 - "github.com/hafio/solace-proxy/internal/model.DialSpec"
Cohesion: 0.13
Nodes (8): noDial, recDialer, recRedirect, redirectDial, fakeDialer, scriptDialer, newOneConnListener(), TestForwardFlagsReachTheHook()

### Community 182 - "checkConfigRun"
Cohesion: 0.19
Nodes (14): main(), osEnv(), checkConfigRun(), fileEnv(), redirect(), TestCheckConfigDefaultsToTheImagePath(), TestCheckConfigOutputWriteFailureExitsOne(), TestCheckConfigReportsEveryProblemAndExitsOne() (+6 more)

### Community 183 - ".Serve"
Cohesion: 0.40
Nodes (4): Phase D -- Data plane, WO-07 Relay, registry, limits, WO-08a SNI peek and route tables, WO-08b Listeners, accept path, dial

### Community 184 - "Phase B -- Lab spike (runs in parallel with C, D, E)"
Cohesion: 0.50
Nodes (4): LAB-01 Lab protocol run (human), Phase B -- Lab spike (runs in parallel with C, D, E), WO-04 Lab capture tool, WO-05 Lab findings and design delta

### Community 185 - ".report"
Cohesion: 0.24
Nodes (5): recConn, sniServer, firstRecord(), TestFirstRecord(), TestRecConnKeepsAtMostMaxHello()

### Community 186 - "pdb.yaml"
Cohesion: 0.20
Nodes (9): apiVersion, kind, app.kubernetes.io/name, metadata, name, matchLabels, spec, maxUnavailable (+1 more)

### Community 187 - "vpn.go"
Cohesion: 0.23
Nodes (17): What the store keeps, causeRank(), TestNextSettledVPN(), heldPicture(), NextSettledVPN(), noneReason(), pinnedResult(), reasonRank() (+9 more)

### Community 188 - "counting"
Cohesion: 0.18
Nodes (4): counting, statusSource, gatedSnaps, panicRecorder

### Community 189 - "containers"
Cohesion: 0.22
Nodes (9): env, image, name, ports, resources, volumeMounts, limits, requests (+1 more)

### Community 190 - "kustomization.yaml"
Cohesion: 0.22
Nodes (8): apiVersion, configMapGenerator, files, name, generatorOptions, disableNameSuffixHash, kind, resources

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

### Community 197 - "Accept"
Cohesion: 0.09
Nodes (23): announcing, Announcement(), startBackend(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), TestDialerDialsWithTheSpec(), Accept() (+15 more)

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

### Community 209 - "orderClock"
Cohesion: 0.25
Nodes (4): lastBefore(), TestTickerOriginIsTakenFirst(), orderClock, orderTicker

### Community 211 - "fakebroker/main.go"
Cohesion: 0.31
Nodes (8): main(), run(), runUntil(), say(), serve(), TestHelpIsNotAnError(), TestRunUsageError(), TestServeServesAndStops()

### Community 214 - "sync.Mutex"
Cohesion: 0.13
Nodes (9): listenerLimit(), Admission, closeLine, ConnInfo, Entry, listenerCount, rejection, shard (+1 more)

### Community 215 - "Operations"
Cohesion: 0.07
Nodes (28): readiness, `dr-conflict`, Guidance for client applications, `ha-conflict`, Logs, `none-active`, Operations, Reload (+20 more)

### Community 216 - "newStats"
Cohesion: 0.18
Nodes (11): dialFunc, env, newEngine(), load(), say(), TestReportHoldsEveryField(), TestReportWithoutStormOrRecovery(), newStats() (+3 more)

### Community 217 - ".Status"
Cohesion: 0.28
Nodes (4): siteStatus, status, vpnStatus, scTargetChanges()

### Community 219 - "labcapture/store_test.go"
Cohesion: 0.70
Nodes (4): repeatStep, driveRepeat(), TestRepeatEndsWhenASlowRunPassesTheEnd(), TestRepeatNumbersARunByItsTickAndDropsTheTicksOfASlowRun()

### Community 221 - "fakebroker.Script"
Cohesion: 0.13
Nodes (12): controller, controlRequest, controlVPN, Failure, Redundancy, AllLocalStatuses(), roles(), failureModes() (+4 more)

### Community 224 - "model/clock.go"
Cohesion: 0.18
Nodes (3): systemClock, systemTicker, systemTimer

### Community 225 - "Unreleased"
Cohesion: 0.40
Nodes (4): Added, Changelog, Not included yet, Unreleased

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 1048 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **24 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `instance` connect `instance` to `.commitReload`, `rig`, `github.com/hafio/solace-proxy/internal/model.Clock`, `.runChecks`, `github.com/hafio/solace-proxy/internal/model.Heartbeat`, `control.go`, `model.StatusHeader`, `Handler`, `context.Context`, `admin.Server`, `probe.Prober`, `sniRoute`, `Store`, `Snapshot`, `counting`, `RouteTable`, `WO-03 Shared model, validation gate, secret type`, `TestEnumTexts`, `Design`, `newPathRig`, `sync.Mutex`, `Operations`, `proxy.Listener`, `app.Process`, `sync.Once`, `newRig`, `newRig`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.1 - nodes in this community are weakly interconnected._
- **Why does `Design` connect `Design` to `model.StatusHeader`, `WO-03 Shared model, validation gate, secret type`, `4. Control plane`, `Store`, `proxy.Listener`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.02428620571035432 - nodes in this community are weakly interconnected._
- **Why does `lockedBuffer` connect `env` to `control.go`, `bytes.Buffer`, `sync.Mutex`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05405405405405406 - nodes in this community are weakly interconnected._