# Graph Report - solace-proxy  (2026-12-23)

## Corpus Check
- 288 files · ~523,712 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 20 file(s) not represented in the graph (top: (none) 16, .golden 2, .container 1)

## Summary
- 5030 nodes · 21315 edges · 213 communities (182 shown, 31 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 3477 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `e3506a04`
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
- model.NodeSpec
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
- time.Duration
- defaultEnv
- control.go
- archtest_test.go
- text
- runner
- solace-proxy
- instance
- env
- scrub_test.go
- StatusHeader
- posture_test.go
- Handler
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
- SiteResult
- harness
- config-dr.yaml
- Store
- error.go
- validate/registry.go
- fakebroker.Node
- state/scenarios_dr_test.go
- Stopper
- newHarness
- .T
- Snapshot
- RefuseOutcome
- config_test.go
- newRig
- dev/config.yaml
- sync.Mutex
- 5.1 HA only
- SNIText
- RouteTable
- newTestEnv
- decode
- model.RouteOutcome
- wantErr
- testkit.FakeClock
- WO-03 Shared model, validation gate, secret type
- execResult
- TestEnumTexts
- Design
- SocketsConflict
- nodeState
- stackFor
- sysinfo.go
- kubernetes/config.yaml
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
- net.Conn
- io.Writer
- requestResult
- NewFakeClock
- model.Reading
- model.BuildInfo
- newRig
- fakebroker.Backend
- 5.2 DR only
- 4. The rules in plain words
- newRecorder
- brokenWriter
- solace-proxy -- behaviour and scenarios
- AllVPNValues
- withheld
- Deps
- Listen
- file_test.go
- .SetDeadline
- sync.Mutex
- NewHeartbeat
- Keys
- 5.3 HA with DR
- github.com/hafio/solace-proxy/internal/model.DialSpec
- quadlet/config.yaml
- 5.8 The conflict hold
- 7. What these rules cost
- compose/config.yaml
- .commitReload
- fakebroker/reply.go
- 3. How to read the timelines
- net.TCPConn
- Recorder
- How to add a metric id
- startHarness
- usageError
- BindAddr
- Deployment
- github.com/hafio/solace-proxy/internal/model.Clock
- health_test.go
- How to add a metric id
- log/slog.Level
- solace-proxy
- TestR30ConflictHold
- LimitsSpec
- newForwarder
- counting
- .runChecks
- Server
- model.ProbeKind
- .fail
- stringEnum
- deadlineError
- denyAll
- nodeChanged
- peekFault
- failFS
- net.Addr
- services
- fake-a1
- fileOps
- closeCounter
- numbers.go
- fakeInfo
- networkpolicy.yaml
- fake-a2
- fake-b1
- fake-b2
- x-fake
- context
- Phase F -- Integration
- t0
- GOMEMLIMIT
- volumes
- multiFlag
- core
- controller
- newRig
- failReader
- sniRoute
- healthcheck
- Boundaries
- Compose example
- labcapture/store_test.go
- ports
- spec
- beatSignal
- model/clock.go
- .C
- model.ListenerSpec
- .report
- pdb.yaml
- .ServeHTTP
- orderClock
- containers
- kustomization.yaml
- .Status
- TestSettingsEnumTexts
- spec
- fakebroker.Script
- volumes
- securityContext
- rig
- TestPeekStandardLibraryParsing
- .Serve
- livenessProbe
- readinessProbe
- securityContext
- startupProbe
- strategy
- Kubernetes example
- Podman quadlet example
- AllActivities
- RoleFromText
- fakeTB
- lockedBuffer
- SetUserTimeout
- logLimiter

## God Nodes (most connected - your core abstractions)
1. `instance` - 103 edges
2. `newEnv()` - 94 edges
3. `harness` - 71 edges
4. `newPathRig()` - 71 edges
5. `mustParse()` - 57 edges
6. `mut()` - 56 edges
7. `NewFakeClock()` - 56 edges
8. `haSteady()` - 54 edges
9. `env` - 50 edges
10. `refuse()` - 50 edges

## Surprising Connections (you probably didn't know these)
- `Logs` --references--> `instance`  [INFERRED]
  docs/operations.md → internal/app/selfcheck.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `4. Go standard library (Go 1.27.5 source)` --references--> `ServerName()`  [INFERRED]
  docs/plan/facts.md → internal/validate/names.go
- `WO-08a SNI peek and route tables` --references--> `FuzzPeek()`  [INFERRED]
  docs/plan/work-orders.md → internal/proxy/peek_fuzz_test.go
- `WO-12 Metrics, admin endpoint, logging` --references--> `instance`  [INFERRED]
  docs/plan/work-orders.md → internal/app/selfcheck.go

## Import Cycles
- None detected.

## Communities (213 total, 31 thin omitted)

### Community 0 - "env"
Cohesion: 0.16
Nodes (19): steps, BUILD_TARGETS, GH_TOKEN, LATEST, REF, SHIP_IMAGE, SHIP_LIBRARY, TAG (+11 more)

### Community 1 - "Work orders"
Cohesion: 0.08
Nodes (23): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase G -- Roles, Phase H -- Artifacts (+15 more)

### Community 2 - "testing.T"
Cohesion: 0.03
Nodes (154): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), readDoc(), TestDocsArePlainASCII(), TestOperationsDocSaysWhatToDoAboutSourceDenied() (+146 more)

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

### Community 10 - "model.NodeSpec"
Cohesion: 0.12
Nodes (8): AllSempSchemes(), deref(), newVPNAcc(), TLSSpec, VPNEntry, vpnAcc, vpnListXML, vpnXML

### Community 11 - "Facts the design rests on"
Cohesion: 0.09
Nodes (20): readiness, Logs, Operations, Reload, Role-targeted routes, Shutdown, Start, self-checks and stop, /status (+12 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "SetLegOptions"
Cohesion: 0.14
Nodes (19): selfLines(), TestFdCheckInBothModes(), TestPipeProbeWarnings(), TestPortRangeWarning(), option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError() (+11 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "asNet"
Cohesion: 0.22
Nodes (7): asNet(), TestErrorClassification(), TestIsRefusedIsECONNREFUSED(), TestResetBeforeHalfCloseIsENOTCONN(), asNet(), TestErrorClassification(), TestIsRefusedIsWSAECONNREFUSED()

### Community 21 - "testkit.Recorder"
Cohesion: 0.16
Nodes (7): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), Call, Op

### Community 22 - "time.Duration"
Cohesion: 0.10
Nodes (15): notifyClock, ReloadSpec, ShutdownSpec, armedTimer, stepClock, fmtDur(), TestFormatting(), TestKeepaliveUserTimeout() (+7 more)

### Community 23 - "defaultEnv"
Cohesion: 0.10
Nodes (7): syncBuf, recResolver, syncBuffer, syncBuffer, syncBuf, logBuffer, waitFor()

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

### Community 28 - "solace-proxy"
Cohesion: 0.04
Nodes (47): create_host_path, GOMEMLIMIT, TZ, interval, retries, start_period, test, timeout (+39 more)

### Community 29 - "instance"
Cohesion: 0.08
Nodes (12): instance, step, Run(), closer(), start(), up(), round(), osListen() (+4 more)

### Community 30 - "env"
Cohesion: 0.07
Nodes (10): Site, TestR6BackoffEnds(), newSinkBuf(), defaultProbes(), shorterTimeout(), slowInterval(), ProbeSpec, env (+2 more)

### Community 31 - "scrub_test.go"
Cohesion: 0.24
Nodes (21): writeTestFile(), fullMap(), runScrubMode(), scrubWith(), storedExchange(), TestScrubCancelled(), TestScrubDirectoryCreateFailure(), TestScrubDirectoryNameLeakIsNotCreated() (+13 more)

### Community 32 - "StatusHeader"
Cohesion: 0.13
Nodes (6): fakeReady, fakeStatus, rig, Startup, deadWriter, Readiness

### Community 33 - "posture_test.go"
Cohesion: 0.07
Nodes (67): Figures, composeSet, artifactFiles(), asList(), asMap(), asString(), bindPort(), composeConfigProblems() (+59 more)

### Community 34 - "Handler"
Cohesion: 0.08
Nodes (15): sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), reserve(), SourceKey(), TestSourceKeyUnmapsAndDropsTheZone(), resetConn(), sniAttr() (+7 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.14
Nodes (44): awaitArmed(), dueAt(), admit(), ask(), checkCloses(), closedCount(), newSignalCtx(), newTestRegistry() (+36 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "mustParse"
Cohesion: 0.04
Nodes (103): Error format, Loading and checking, TestAdminBindReadsOnlyTheAdminKey(), byBind(), Diff(), TestDiffBindAddedAndRemoved(), TestDiffNoChangeIsEmpty(), TestDiffReorderedListenersIsEmpty() (+95 more)

### Community 38 - "loader"
Cohesion: 0.17
Nodes (7): AdminSpec, loader, named, refs, structErr(), vpnErr(), count()

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): env, DOCKERFILE, NO_COLOR, PLATFORMS, env, if, needs, outputs (+3 more)

### Community 40 - "model.RouteOutcome"
Cohesion: 0.07
Nodes (11): AllOutcomeKinds(), AllDialErrorReasons(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid(), dialErrorReason() (+3 more)

### Community 41 - "context.Context"
Cohesion: 0.09
Nodes (26): utcTime(), BrokerText(), TestBrokerText(), lookup(), stateOf(), xmlWhere(), checkCookie(), cookieLeaf() (+18 more)

### Community 43 - "relay_test.go"
Cohesion: 0.19
Nodes (46): TestCloseCountsBytesAndLogs(), abort(), attached(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern() (+38 more)

### Community 44 - "probe.Prober"
Cohesion: 0.09
Nodes (13): options, loadCAPool(), newTLSConfig(), parseCAPool(), TestDuplicateNodeAndVPNInSettings(), TestCAFileErrors(), newVPNSet(), latest() (+5 more)

### Community 45 - "binaries"
Cohesion: 0.10
Nodes (21): if, needs, permissions, runs-on, strategy, needs, uses, permissions (+13 more)

### Community 46 - "newScrubber"
Cohesion: 0.10
Nodes (32): scrubber, scrubClass, scrubKey, scrubMap, countBody(), firstError(), parseRunFlags(), runForward() (+24 more)

### Community 47 - "SiteResult"
Cohesion: 0.10
Nodes (56): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), NewDebounce(), TestR13Rule1FreshAnswers(), activeA() (+48 more)

### Community 48 - "harness"
Cohesion: 0.08
Nodes (7): fakeNode, harness, logBuffer, reqKey, appListen(), booked(), scAuditAtB()

### Community 49 - "config-dr.yaml"
Cohesion: 0.05
Nodes (41): admin, bind, group, listeners, allow_sources, backend_port, bind, name (+33 more)

### Community 50 - "Store"
Cohesion: 0.09
Nodes (23): 16. Engineering defaults chosen by the agent, AllVerdicts(), TestVerdictLabel(), verdictLabels(), TestRouteOutcomeState(), TestStateTexts(), TestVPNStatesExcludeRouteOnlyReasons(), RouteIDs() (+15 more)

### Community 51 - "error.go"
Cohesion: 0.10
Nodes (35): AllowSource(), TestAllowSource(), cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper() (+27 more)

### Community 52 - "validate/registry.go"
Cohesion: 0.10
Nodes (30): How to add a validated field, diffKeys(), fieldKeys(), TestEveryFieldHasARuleAndEveryRuleAField(), TestEveryFieldIsDocumented(), Key(), TestKey(), buildRules() (+22 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.21
Nodes (3): Request, stack, tickBefore

### Community 54 - "state/scenarios_dr_test.go"
Cohesion: 0.04
Nodes (114): defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node() (+106 more)

### Community 55 - "Stopper"
Cohesion: 0.08
Nodes (23): Dial errors, Metrics, Refusal reasons, Reject reasons, closeFailed(), TestCloseFailed(), startStoppable(), AllCloseReasons() (+15 more)

### Community 56 - "newHarness"
Cohesion: 0.06
Nodes (58): waitFor(), CheckMoreCookie(), TestCheckMoreCookie(), harness, recordingServer, timeoutErr, newRecordingServer(), okReply() (+50 more)

### Community 57 - ".T"
Cohesion: 0.23
Nodes (37): scDR(), scHeldUntil(), scResult(), scStartDR(), scValues(), TestIntegrationDRAsymmetricGroup(), TestIntegrationDROneNodePerSite(), TestIntegrationSC32() (+29 more)

### Community 58 - "Snapshot"
Cohesion: 0.05
Nodes (28): TestReadinessNeedsBoundListenersAWarmUpAndNoDrain(), TestSiteAndVPNViewCloneAreDeep(), NewInitialSnapshot(), NewSnapshot(), a1(), sampleData(), TestSnapshotDecide(), TestSnapshotDuplicateIDsResolveToTheFirst() (+20 more)

### Community 59 - "RefuseOutcome"
Cohesion: 0.11
Nodes (26): One round, TestNoSecretIsEchoed(), TestReadyzIgnoresRoutes(), addr(), fullListeners(), fullSnapshot(), nodeID(), routeID() (+18 more)

### Community 60 - "config_test.go"
Cohesion: 0.06
Nodes (52): capturer, credentials, exchange, fileEntry, labConfig, manifest, manifestNode, masker (+44 more)

### Community 61 - "newRig"
Cohesion: 0.07
Nodes (44): Redundancy, TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestOutOfRangeStatusAnswers500(), TestPagingLimitCookies(), TestRequestRecordKeepsNoCredential() (+36 more)

### Community 62 - "dev/config.yaml"
Cohesion: 0.06
Nodes (30): admin, bind, group, limits, max_connections, listeners, backend_port, bind (+22 more)

### Community 63 - "sync.Mutex"
Cohesion: 0.12
Nodes (9): listenerLimit(), Admission, closeLine, ConnInfo, Entry, listenerCount, panicRecorder, rejection (+1 more)

### Community 64 - "5.1 HA only"
Cohesion: 0.06
Nodes (31): 5.1 HA only, SC10 -- Failed node returns as standby, SC11 -- Both nodes down, SC12 -- Both nodes report active, SC13 -- Neither node reports active, SC14 -- Monitor node configured by mistake, SC15 -- SEMP down on the active node only, SC16 -- SEMP down on both nodes, no broker event (+23 more)

### Community 65 - "SNIText"
Cohesion: 0.12
Nodes (30): cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck() (+22 more)

### Community 66 - "RouteTable"
Cohesion: 0.13
Nodes (9): NewRouteTableStore(), routeTablesOrEmpty(), sniIsLabel(), sniPolicyDecision(), TestRouteTableStore(), RouteDecision, RouteRef, RouteTable (+1 more)

### Community 67 - "newTestEnv"
Cohesion: 0.11
Nodes (25): modeFunc, newOneConnListener(), TestForwardFlagErrors(), TestForwardFlagsReachTheHook(), TestForwardTransparentSetupAndListenErrors(), listenerFor(), defaultEnv(), dialWithin() (+17 more)

### Community 68 - "decode"
Cohesion: 0.28
Nodes (13): TestHealthzFromHeartbeats(), TestMethodsOtherThanGetAndHeadAreRefused(), TestReadyz(), TestSecurityHeadersAndFixedErrors(), at(), decode(), expect(), TestStatusEveryFieldOfDesign9() (+5 more)

### Community 69 - "model.RouteOutcome"
Cohesion: 0.15
Nodes (5): AllSourceModes(), AllTopologies(), RouteCounters, RouteStatus, SourceMode

### Community 70 - "wantErr"
Cohesion: 0.13
Nodes (23): AllowSources(), TestAllowSources(), errOf(), hostileValues(), wantErr(), wantHidden(), TestHostileInputInLists(), TestHostileInputIsRefusedByEveryGrammar() (+15 more)

### Community 71 - "testkit.FakeClock"
Cohesion: 0.26
Nodes (4): drain(), entry, fakeTicker, fakeTimer

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.14
Nodes (10): 10. Security, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type, Admin surface (`internal/admin`), Logs (`internal/admin`, logging setup), Metrics (`internal/metrics`) (+2 more)

### Community 73 - "execResult"
Cohesion: 0.18
Nodes (11): reply, countRequest, countShow, countVPN, pageDoc, execResult, p1Doc, p2aDoc (+3 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.06
Nodes (19): AllByteDirections(), AllConnectionResults(), AllCrossChecks(), AllModes(), AllProbeResults(), AllReadingKinds(), AllReloadResults(), AllSamples() (+11 more)

### Community 75 - "Design"
Cohesion: 0.10
Nodes (19): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration, 5. Role-targeted listeners (H4) (+11 more)

### Community 76 - "SocketsConflict"
Cohesion: 0.67
Nodes (3): SocketsConflict(), TestSocketsConflict(), socketKey()

### Community 77 - "nodeState"
Cohesion: 0.09
Nodes (17): nodeResult(), TestNodeViewCloneIsDeep(), TestNodeViewID(), TestRoundResultNode(), OutageOf(), OwnActivity(), SampleOf(), Claims() (+9 more)

### Community 78 - "stackFor"
Cohesion: 0.23
Nodes (11): Announcement(), ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost() (+3 more)

### Community 79 - "sysinfo.go"
Cohesion: 0.09
Nodes (26): goodSys(), fdLimit(), openPipe(), osFdLimit(), osPipe(), osPortRange(), osSomaxconn(), pipeProbe() (+18 more)

### Community 80 - "kubernetes/config.yaml"
Cohesion: 0.07
Nodes (26): admin, bind, group, listeners, backend_port, bind, name, protocol (+18 more)

### Community 81 - "time.Time"
Cohesion: 0.06
Nodes (37): addressesDoc, countersDoc, fakeListeners, holdDoc, listenerDoc, nodeDoc, outageClassDoc, outageDoc (+29 more)

### Community 82 - "newPathRig"
Cohesion: 0.10
Nodes (52): NewLogLimiter(), DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails() (+44 more)

### Community 83 - "env"
Cohesion: 0.11
Nodes (15): env, fakeRaw, optCall, optionSetter, output, recordSetter, transparentOptions, platformTransparent() (+7 more)

### Community 87 - "secret_test.go"
Cohesion: 0.17
Nodes (9): newCredStore(), flakyLoad(), TestBackoffSurvivesAFailedReread(), TestSecretZeroValue(), credHash, credStore, embeds, exported (+1 more)

### Community 88 - "config-ha.yaml"
Cohesion: 0.08
Nodes (25): admin, bind, group, listeners, backend_port, bind, name, protocol (+17 more)

### Community 89 - "fixture"
Cohesion: 0.08
Nodes (21): Checks, logs and metrics, Driving the store, How to change a rule, Reload, The state machine (`internal/state`), AllSlots(), TestSlot(), hasLog() (+13 more)

### Community 90 - "config-dr-mixed.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 91 - "proxy.Listener"
Cohesion: 0.12
Nodes (35): newNotifyClock(), NewSystemClock(), TestSystemClock(), Listen(), NewListener(), StartListener(), awaitLog(), closeWithin() (+27 more)

### Community 92 - "config-dr-single.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 93 - "5. Scenarios"
Cohesion: 0.11
Nodes (18): 5.4 HA with DR on one site only, 5.5 Several replicas, 5.6 Routes that target a standby node or the standby site, 5.7 Added scenarios, 5.9 Positive confirmation, 5. Scenarios, SC52 -- Slot availability, SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted (+10 more)

### Community 94 - "reloader"
Cohesion: 0.19
Nodes (8): digest, fileFault, reloader, seen, NamedFile, section(), takeDigest(), ReferencedFiles()

### Community 95 - "net.Conn"
Cohesion: 0.08
Nodes (11): heldSocket, announcingConn, DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), lateListener, oneConnListener, scriptedConn, secondAcceptFails (+3 more)

### Community 96 - "io.Writer"
Cohesion: 0.07
Nodes (42): checkConfig(), complain(), configFlag(), execute(), healthcheck(), main(), osEnv(), printLine() (+34 more)

### Community 97 - "requestResult"
Cohesion: 0.18
Nodes (8): stalledNode(), timeoutResult(), endEvent, flight, nodeState, openRound, requestResult, slot

### Community 98 - "NewFakeClock"
Cohesion: 0.13
Nodes (28): NewLogging(), TestNewLoggingRefusesBadInput(), TestPackagesThatAddTheirOwnComponentGetOneAttributePerLine(), TestTimeComesFromTheInjectedClockInUTC(), testCAPEM(), TestBeatsReturnsACopy(), TestTheCAFileIsReadThroughTheFileSeam(), TestR27Reload() (+20 more)

### Community 99 - "model.Reading"
Cohesion: 0.18
Nodes (21): Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), StepCheck(), ptr() (+13 more)

### Community 100 - "model.BuildInfo"
Cohesion: 0.40
Nodes (3): TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue()

### Community 101 - "newRig"
Cohesion: 0.04
Nodes (111): rig, WO-06 Config schema, strict parse, check-config, get(), newRig(), withConfig(), routeStates(), TestReadinessTurnsToDrainingOnStop(), TestReadyStaysTrueWhileEveryRouteRefuses() (+103 more)

### Community 102 - "fakebroker.Backend"
Cohesion: 0.16
Nodes (4): countListener, announcing, BackendModes(), TestBackendModesList()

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

### Community 108 - "AllVPNValues"
Cohesion: 0.25
Nodes (4): AllVPNValues(), lowerHyphen(), TestVPNValueLabel(), valueLabels()

### Community 109 - "withheld"
Cohesion: 0.24
Nodes (11): TestAdminBindRefusesWhatItCannotRead(), AdminBind(), decode(), decoderText(), lint(), lossy(), notYAML(), plain() (+3 more)

### Community 111 - "Listen"
Cohesion: 0.04
Nodes (73): closeFails, live, recDialer, reloadLive, statusReload, sniHello(), TestConnectionsNeverMixTwoConfigurationsUnderRace(), TestReloadAddedVPNRouteStartsWithStarting() (+65 more)

### Community 112 - "file_test.go"
Cohesion: 0.13
Nodes (22): failingLoad(), TestCredentialFileErrorsDuringBackoff(), badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret() (+14 more)

### Community 114 - "sync.Mutex"
Cohesion: 0.07
Nodes (19): fakeResolver, resolver, nodeAddr(), newFakeResolver(), dialOrder(), addrs(), TestDialOrderPutsTheLastGoodAddressFirst(), KeepAliveConfig() (+11 more)

### Community 116 - "Keys"
Cohesion: 0.14
Nodes (13): Configuration, Deployment shapes, Keys, Limits, keepalive, admin, log, reload, shutdown, Listeners, Probes, Resolution and transparent topology, Sites and nodes (+5 more)

### Community 117 - "5.3 HA with DR"
Cohesion: 0.22
Nodes (9): 5.3 HA with DR, SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady, SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby, SC46 -- HA failover on the standby site (b1 to b2), SC47 -- HA failover and DR switch at the same time, SC48 -- SEMP lost on the HA-active node of the active site only, SC49 -- SEMP lost on both nodes of one site, or on all four nodes, SC50 -- No HA-active node at a site (+1 more)

### Community 118 - "github.com/hafio/solace-proxy/internal/model.DialSpec"
Cohesion: 0.16
Nodes (5): noDial, recRedirect, redirectDial, fakeDialer, scriptDialer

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

### Community 123 - ".commitReload"
Cohesion: 0.15
Nodes (9): candidate, loaded, prepared, probeSettings(), proxySettings(), stateSettings(), bindConflicts(), logConfig() (+1 more)

### Community 124 - "fakebroker/reply.go"
Cohesion: 0.30
Nodes (13): VPN, boolText(), cookieXML(), elem(), esc(), executeOK(), goodCookie(), pageLayout() (+5 more)

### Community 125 - "3. How to read the timelines"
Cohesion: 0.29
Nodes (7): 3.1 What the proxy asks, 3.2 Samples, node states, site results, VPN values, 3.3 What a route does with them, 3.4 The cell notation in the scenario tables, 3.5 The refusal reasons, 3.6 What "refused", "held" and "dialled" mean for a client, 3. How to read the timelines

### Community 126 - "net.TCPConn"
Cohesion: 0.09
Nodes (13): allowRig(), TestAllowListAdmitsListedPeers(), TestAllowListResetsADeniedSourceBeforeEverythingElse(), fillUntilBlocked(), tcp(), panicAfterTheDial(), panicInTheDial(), streamCopy() (+5 more)

### Community 127 - "Recorder"
Cohesion: 0.22
Nodes (5): pick(), ours(), TestBadCallsAreDroppedNotPanics(), unknownID(), series

### Community 128 - "How to add a metric id"
Cohesion: 0.16
Nodes (19): How to add a metric id, New(), AllProbeKinds(), labelValues(), CounterDefs(), GaugeDefs(), HistogramDefs(), allDefs() (+11 more)

### Community 129 - "startHarness"
Cohesion: 0.16
Nodes (24): ftReloadStatus, TestIntegrationCaps(), TestIntegrationShutdownSpreadsTheCloses(), ftExpectRefusedDial(), ftLine(), ftOpen(), ftReload(), TestIntegrationReloadThatLowersTheIntervalLosesNoRound() (+16 more)

### Community 131 - "BindAddr"
Cohesion: 0.19
Nodes (14): backendSpec, config, nodeSpec, vpnSpec, BindAddr(), TestBindAddr(), Bool(), Enum() (+6 more)

### Community 132 - "Deployment"
Cohesion: 0.11
Nodes (18): A read-only SEMP account, Certificates of the brokers, Deployment, Deployment shapes, Docker Compose, Host limits, Kubernetes, Network reach (+10 more)

### Community 133 - "github.com/hafio/solace-proxy/internal/model.Clock"
Cohesion: 0.11
Nodes (13): clockHandler, Deps, 11. Module boundaries and style, newHandler(), NewRegistry(), HeartbeatSource, ReadinessSource, StatusSource (+5 more)

### Community 134 - "health_test.go"
Cohesion: 0.29
Nodes (11): Health, healthRig, Healthcheck(), osGet(), readyURL(), newHealthRig(), TestHealthcheckAsksReadyzOnTheAdminAddress(), TestHealthcheckFailures() (+3 more)

### Community 135 - "How to add a metric id"
Cohesion: 0.36
Nodes (10): TestOperationsDocNamesEveryMetricAndReason(), labelsFor(), readGolden(), recordAll(), TestEveryDefinitionIsRegistered(), TestLabelValueListsGolden(), TestMetricNamesGolden(), CounterIDs() (+2 more)

### Community 136 - "log/slog.Level"
Cohesion: 0.14
Nodes (8): LogSpec, checkConnections(), TestEachLogConnectionsModeIsAccepted(), logLevel(), TestLogLevelMapping(), AllLogConnections(), rejectLevel(), TestRejectLevel()

### Community 137 - "solace-proxy"
Cohesion: 0.13
Nodes (15): source, target, solace-proxy, cap_drop, depends_on, mem_limit, networks, ports (+7 more)

### Community 138 - "TestR30ConflictHold"
Cohesion: 0.19
Nodes (20): What the store keeps, causeRank(), episodeConflict(), episodeQuiet(), ShortenDeadline(), TestR30ConflictHold(), heldPicture(), NextSettledVPN() (+12 more)

### Community 139 - "LimitsSpec"
Cohesion: 0.20
Nodes (6): reachable(), TestReachableConnections(), AllFdChecks(), FdCheck, LimitsSpec, Settings

### Community 140 - "newForwarder"
Cohesion: 0.32
Nodes (11): newForwarder(), tcpAddr(), TestForwardDialFailureShowsErrno(), TestForwardPlainDialsWithoutSourceOrHook(), TestForwardTransparentChecksTheClientBeforeLookingUp(), TestForwardTransparentPeerNotIPAndPort(), TestForwardTransparentRefusesBeforeAnyDial(), TestForwardTransparentSourceAndFamilyFilter() (+3 more)

### Community 141 - "counting"
Cohesion: 0.27
Nodes (4): counting, statusSource, TestCountingTalliesOnlyRouteTargetChanges(), newCounting()

### Community 142 - ".runChecks"
Cohesion: 0.33
Nodes (3): lineLogger, queue, fdNeed()

### Community 143 - "Server"
Cohesion: 0.29
Nodes (5): New(), pprofHandler(), TestNewRejectsMissingDependencies(), writeJSON(), abort()

### Community 145 - ".fail"
Cohesion: 0.20
Nodes (9): client, ftSNILog, ftExpectOtherSourceAdmitted(), ftDialRaw(), ftExpectOneReject(), ftExpectTLSNode(), ftTLS(), TestIntegrationSNIRoutingPassesTLSThrough() (+1 more)

### Community 152 - "net.Addr"
Cohesion: 0.15
Nodes (4): listenerThatFails, addrConn, failingListener, addrConn

### Community 153 - "services"
Cohesion: 0.18
Nodes (10): name, networks, stack, secrets, semp-password, semp-username, file, file (+2 more)

### Community 154 - "fake-a1"
Cohesion: 0.18
Nodes (11): cap_drop, command, mem_limit, networks, privileged, read_only, restart, security_opt (+3 more)

### Community 155 - "fileOps"
Cohesion: 0.18
Nodes (8): fakeFile, fileOps, osFileOps(), readBounded(), ReadFile(), opsFor(), TestReadBoundedRefusals(), TestReadFileOnTheRealFileSystem()

### Community 157 - "numbers.go"
Cohesion: 0.16
Nodes (15): Duration(), fmtDuration(), Int(), intValue(), Port(), portValue(), TestDuration(), TestFmtDuration() (+7 more)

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

### Community 165 - "Phase F -- Integration"
Cohesion: 0.33
Nodes (6): Phase F -- Integration, WO-12 Metrics, admin endpoint, logging, WO-13a App wiring, startup, self-checks, WO-13b Shutdown and drain, WO-14 Hot reload, WO-15 Integration suite

### Community 166 - "t0"
Cohesion: 0.16
Nodes (12): TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), TestLogLimiter(), TestLogLimiterConcurrentUse(), TestLogLimiterPrunesExpiredKeys(), t0(), TestRouteOutcomeAt() (+4 more)

### Community 167 - "GOMEMLIMIT"
Cohesion: 0.43
Nodes (8): GOMEMLIMIT, TZ, environment, environment, environment, environment, environment, environment

### Community 168 - "volumes"
Cohesion: 0.29
Nodes (7): create_host_path, volumes, bind, read_only, source, target, type

### Community 170 - "core"
Cohesion: 0.29
Nodes (7): ulimits, ulimits, ulimits, ulimits, ulimits, core, ulimits

### Community 171 - "controller"
Cohesion: 0.28
Nodes (6): controller, controlRequest, controlVPN, roles(), newController(), reply()

### Community 172 - "newRig"
Cohesion: 0.12
Nodes (16): startServing(), TestHeadAnswersLikeGetWithoutBody(), TestHeadOverTheWireHasNoBody(), TestHealthzDoesNotDependOnBrokers(), TestMetricsIsMounted(), TestOptionsStarIsRefused(), TestPprofOnlyWhenEnabled(), TestServeAnswersAndStopsWhenTheContextEnds() (+8 more)

### Community 174 - "sniRoute"
Cohesion: 0.24
Nodes (13): ordersRef(), routePlainListener(), routeTableFor(), sniRoute(), sniRouteListener(), TestRouteTablePolicies(), TestRouteTablesBuildErrors(), TestRouteTablesFollowRouteIDs() (+5 more)

### Community 175 - "healthcheck"
Cohesion: 0.33
Nodes (6): interval, retries, start_period, test, timeout, healthcheck

### Community 176 - "Boundaries"
Cohesion: 0.15
Nodes (15): gates, Boundaries, HealthcheckOS(), OSProcess(), RunOS(), TestHealthcheckOSAsksARunningEndpoint(), TestOSListenBindsAndReportsAFailureAsAnError(), TestOSProcessHasEverySeam() (+7 more)

### Community 177 - "Compose example"
Cohesion: 0.40
Nodes (4): Before the first start, Compose example, Network reach, Operating

### Community 178 - "labcapture/store_test.go"
Cohesion: 0.70
Nodes (4): repeatStep, driveRepeat(), TestRepeatEndsWhenASlowRunPassesTheEnd(), TestRepeatNumbersARunByItsTickAndDropsTheTicksOfASlowRun()

### Community 179 - "ports"
Cohesion: 0.12
Nodes (15): apiVersion, kind, app.kubernetes.io/name, metadata, labels, name, name, port (+7 more)

### Community 180 - "spec"
Cohesion: 0.15
Nodes (13): apiVersion, kind, app.kubernetes.io/name, app.kubernetes.io/name, metadata, labels, name, matchLabels (+5 more)

### Community 184 - "model.ListenerSpec"
Cohesion: 0.20
Nodes (9): RouteSpecs(), TestListenerSpecPortFor(), TestRouteIDs(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), listenerSettings(), newRouteTable(), NewRouteTables(), sniLower() (+1 more)

### Community 185 - ".report"
Cohesion: 0.22
Nodes (6): recConn, sniServer, abort(), firstRecord(), TestFirstRecord(), TestRecConnKeepsAtMostMaxHello()

### Community 186 - "pdb.yaml"
Cohesion: 0.20
Nodes (9): apiVersion, kind, app.kubernetes.io/name, metadata, name, matchLabels, spec, maxUnavailable (+1 more)

### Community 187 - ".ServeHTTP"
Cohesion: 0.36
Nodes (5): credentialOK(), newRequest(), respond(), TestCredentialAlwaysComparesBoth(), executeResult()

### Community 188 - "orderClock"
Cohesion: 0.29
Nodes (4): lastBefore(), TestTickerOriginIsTakenFirst(), orderClock, orderTicker

### Community 189 - "containers"
Cohesion: 0.22
Nodes (9): env, image, name, ports, resources, volumeMounts, limits, requests (+1 more)

### Community 190 - "kustomization.yaml"
Cohesion: 0.22
Nodes (8): apiVersion, configMapGenerator, files, name, generatorOptions, disableNameSuffixHash, kind, resources

### Community 191 - ".Status"
Cohesion: 0.28
Nodes (4): siteStatus, status, vpnStatus, scTargetChanges()

### Community 192 - "TestSettingsEnumTexts"
Cohesion: 0.22
Nodes (6): checkEnum(), AllProtocols(), AllSNIActions(), TestSettingsEnumTexts(), Protocol, SNIAction

### Community 193 - "spec"
Cohesion: 0.25
Nodes (8): podAntiAffinity, requiredDuringSchedulingIgnoredDuringExecution, affinity, automountServiceAccountToken, enableServiceLinks, hostNetwork, terminationGracePeriodSeconds, spec

### Community 194 - "fakebroker.Script"
Cohesion: 0.29
Nodes (4): CookieShape, Paging, CookieShapes(), TestR4CookieShapes()

### Community 195 - "volumes"
Cohesion: 0.29
Nodes (7): name, defaultMode, secretName, volumes, configMap, name, secret

### Community 196 - "securityContext"
Cohesion: 0.29
Nodes (7): type, fsGroup, runAsGroup, runAsNonRoot, runAsUser, seccompProfile, securityContext

### Community 198 - "TestPeekStandardLibraryParsing"
Cohesion: 0.60
Nodes (6): peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing()

### Community 199 - ".Serve"
Cohesion: 0.40
Nodes (4): Phase D -- Data plane, WO-07 Relay, registry, limits, WO-08a SNI peek and route tables, WO-08b Listeners, accept path, dial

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

### Community 208 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

### Community 211 - "SetUserTimeout"
Cohesion: 0.50
Nodes (4): legUserTimeout(), setTCPOption(), SetUserTimeout(), TestSetUserTimeoutReportsASocketItCannotReach()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 981 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **31 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `instance` connect `instance` to `github.com/hafio/solace-proxy/internal/model.Clock`, `log/slog.Level`, `4. Control plane`, `Facts the design rests on`, `counting`, `.runChecks`, `Server`, `defaultEnv`, `control.go`, `StatusHeader`, `Handler`, `Phase F -- Integration`, `newRig`, `probe.Prober`, `Store`, `WO-03 Shared model, validation gate, secret type`, `TestEnumTexts`, `Design`, `proxy.Listener`, `reloader`, `net.Conn`, `newRig`, `newRecorder`, `Deps`, `Listen`, `NewHeartbeat`, `.commitReload`?**
  _High betweenness centrality (0.033) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.08333333333333333 - nodes in this community are weakly interconnected._
- **Why does `harness` connect `harness` to `startHarness`, `testing.T`, `newRig`, `Listen`, `.fail`, `time.Time`, `time.Duration`, `defaultEnv`, `control.go`, `.commitReload`, `config_test.go`, `instance`, `.Status`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.025236844200302522 - nodes in this community are weakly interconnected._
- **Why does `Design` connect `Design` to `WO-03 Shared model, validation gate, secret type`, `4. Control plane`, `Store`, `github.com/hafio/solace-proxy/internal/model.Clock`?**
  _High betweenness centrality (0.011) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05405405405405406 - nodes in this community are weakly interconnected._