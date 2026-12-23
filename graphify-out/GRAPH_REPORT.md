# Graph Report - solace-proxy  (2026-12-24)

## Corpus Check
- 320 files · ~589,006 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 20 file(s) not represented in the graph (top: (none) 16, .golden 2, .container 1)

## Summary
- 5527 nodes · 23200 edges · 227 communities (196 shown, 31 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 3850 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `4ab271f2`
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
- github.com/hafio/solace-proxy/internal/model.DialSpec
- solace-proxy -- implementation plan
- Lab spike (LAB-01)
- SetLegOptions
- The licence of solace-proxy
- outputs
- solace-proxy -- project conventions
- solace-proxy
- github.com/hafio/solace-proxy
- yaml_test.go
- testkit.Recorder
- await
- pathRig
- control.go
- archtest_test.go
- text
- ResolveFiles
- solace-proxy
- instance
- env
- scrub_test.go
- rig
- posture_test.go
- Handler
- proxy/registry_test.go
- tag.yml
- model.Clock
- loader
- image
- sniRoute
- context.Context
- Error
- relay_test.go
- probe.Prober
- binaries
- NewRouteTables
- rules_test.go
- harness
- config-dr.yaml
- Store
- labcapture/config.go
- TestEveryFieldHasARuleAndEveryRuleAField
- Diff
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
- validate/registry.go
- usage
- model.RouteOutcome
- wantErr
- testkit.FakeClock
- WO-03 Shared model, validation gate, secret type
- execResult
- TestEnumTexts
- Design
- net.Listener
- time.Time
- testing.T
- sysinfo.go
- kubernetes/config.yaml
- buildStatus
- newPathRig
- env
- connectError
- resolveError
- tlsError
- .plan
- config-ha.yaml
- fixture
- config-dr-mixed.yaml
- proxy.Listener
- config-dr-single.yaml
- 5. Scenarios
- reloader
- sampler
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
- model.RouteOutcome
- withheld
- RefuseOutcome
- .runChecks
- net.Addr
- The gates
- fakebroker/reply.go
- .connection
- loadgen/report.go
- 5.3 HA with DR
- mustParse
- quadlet/config.yaml
- 5.8 The conflict hold
- 7. What these rules cost
- compose/config.yaml
- running
- fakebroker.Node
- 3. How to read the timelines
- time.Duration
- Recorder
- How to add a metric id
- startHarness
- usageError
- BindAddr
- Deployment
- .C
- secret.Secret
- How to add a metric id
- eventually
- solace-proxy
- github.com/hafio/solace-proxy/internal/secret.Secret
- session
- newForwarder
- log/slog.Level
- fileOps
- Stopper
- Script
- .fail
- stringEnum
- deadlineError
- denyAll
- nodeChanged
- peekFault
- Facts the design rests on
- engine
- services
- fake-a1
- config/helpers_test.go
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
- AllVerdicts
- GOMEMLIMIT
- volumes
- multiFlag
- core
- interfaces
- net/http.ResponseWriter
- failReader
- model.ListenerSpec
- healthcheck
- resilience
- Compose example
- .report
- ports
- spec
- sync.Mutex
- checkConfigRun
- fakeInfo
- Critical review - solace-proxy
- net/netip.Addr
- pdb.yaml
- rig
- heartbeat
- containers
- kustomization.yaml
- cicd
- health_test.go
- spec
- Phase F -- Integration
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
- Findings by area
- design
- orderClock
- correctness
- fakebroker/main.go
- observability
- TestSettingsEnumTexts
- proxy.Registry
- Operations
- AllActivities
- .Status
- labcapture/store_test.go
- brokenFile
- quality
- tests
- fakebroker.Failure
- stack
- Unreleased
- model.RouteState

## God Nodes (most connected - your core abstractions)
1. `newEnv()` - 125 edges
2. `instance` - 104 edges
3. `harness` - 71 edges
4. `newPathRig()` - 71 edges
5. `NewFakeClock()` - 71 edges
6. `mustParse()` - 57 edges
7. `mut()` - 56 edges
8. `env` - 55 edges
9. `haSteady()` - 55 edges
10. `refuse()` - 51 edges

## Surprising Connections (you probably didn't know these)
- `Logs` --references--> `instance`  [INFERRED]
  docs/operations.md → internal/app/selfcheck.go
- `WO-12 Metrics, admin endpoint, logging` --references--> `instance`  [INFERRED]
  docs/plan/work-orders.md → internal/app/selfcheck.go
- `CR-0024 [nit] [new] Two operator texts mislead: the host name warning, and `to=/` for a route without a target` --references--> `instance`  [INFERRED]
  docs/review/2026-12-24-critical-review.md → internal/app/selfcheck.go
- `CR-0002 [minor] [new] Default branches read any new probe kind as P1 in three places` --references--> `backoff`  [INFERRED]
  docs/review/2026-12-24-critical-review.md → internal/probe/runner.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go

## Import Cycles
- None detected.

## Communities (227 total, 31 thin omitted)

### Community 0 - "env"
Cohesion: 0.16
Nodes (19): steps, BUILD_TARGETS, GH_TOKEN, LATEST, REF, SHIP_IMAGE, SHIP_LIBRARY, TAG (+11 more)

### Community 1 - "Work orders"
Cohesion: 0.09
Nodes (22): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase G -- Roles, Phase H -- Artifacts, Phase I -- Scale (+14 more)

### Community 2 - "testing.T"
Cohesion: 0.03
Nodes (119): CookieShapes(), NewVPN(), contains(), indexOf(), TestCredStoreErrors(), TestR6AuthBackoffSchedule(), TestR6BackoffEnds(), TestR6EitherKindBacksOffBoth() (+111 more)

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
Nodes (31): A rejected reload, Capacity alarms, Consistency checks, DR controlled failover, DR uncontrolled failover and the returning site, HA failover (unplanned), Loss of the SEMP path, Planned maintenance of an HA pair (+23 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "One round"
Cohesion: 0.11
Nodes (30): causeRank(), dial(), Earliest(), holdDeadline(), NodeOutcome(), SlotOutcome(), episodeConflict(), episodeQuiet() (+22 more)

### Community 11 - "github.com/hafio/solace-proxy/internal/model.DialSpec"
Cohesion: 0.10
Nodes (10): noDial, recDialer, recRedirect, redirectDial, reloadLive, sniHello(), TestConnectionsNeverMixTwoConfigurationsUnderRace(), TestReloadAddedVPNRouteStartsWithStarting() (+2 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "SetLegOptions"
Cohesion: 0.14
Nodes (19): osListen(), Listen(), KeepAliveConfig(), option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake() (+11 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 18 - "solace-proxy"
Cohesion: 0.25
Nodes (7): Build, test and scan, Deployment shapes, Documentation, Licence, Quick start, solace-proxy, Status

### Community 20 - "yaml_test.go"
Cohesion: 0.11
Nodes (26): withProbes(), withSemp(), TestEmptyStringMeansNotSet(), TestNamesAreValidated(), TestProbeRanges(), TestSempPortAndSchemeDefaults(), TestSempTimeoutBound(), TestWarningsAndOptIns() (+18 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.16
Nodes (7): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), Call, Op

### Community 22 - "await"
Cohesion: 0.11
Nodes (43): newRig(), TestReadinessTurnsToDrainingOnStop(), TestPrepareRefusesWhatTheCommitCouldNotApply(), TestQuiesceWaitsForACommitThatHasBegun(), TestShutdownAbandonsAReloadThatDoesNotEnd(), TestShutdownAStuckWatcherPollIsAnError(), TestShutdownLeavesAStuckHandOverToTheProbeRoundsBehind(), TestShutdownWaitsForAReloadInFlightAndLaterTriggersDoNothing() (+35 more)

### Community 23 - "pathRig"
Cohesion: 0.10
Nodes (11): fillUntilBlocked(), panicAfterTheDial(), panicInTheDial(), streamCopy(), legUserTimeout(), setTCPOption(), SetUserTimeout(), TestSetUserTimeoutReportsASocketItCannotReach() (+3 more)

### Community 24 - "control.go"
Cohesion: 0.14
Nodes (5): errorDoc, healthDoc, readyDoc, step, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.12
Nodes (27): checkCase, row, scanResult, How to add a package, The import test, checkCases(), findRoot(), ip() (+19 more)

### Community 26 - "text"
Cohesion: 0.16
Nodes (24): keyProblem, problemKind, rawAdmin, rawConfig, rawDefault, rawKeepalive, rawLeg, rawLimits (+16 more)

### Community 27 - "ResolveFiles"
Cohesion: 0.15
Nodes (15): Files, NamedFile, Reader, 3. Configuration, 4.1 Probes, OSReader(), ReferencedFiles(), ResolveFiles() (+7 more)

### Community 28 - "solace-proxy"
Cohesion: 0.04
Nodes (47): create_host_path, GOMEMLIMIT, TZ, interval, retries, start_period, test, timeout (+39 more)

### Community 29 - "instance"
Cohesion: 0.05
Nodes (28): candidate, instance, loaded, prepared, step, Run(), closer(), start() (+20 more)

### Community 30 - "env"
Cohesion: 0.05
Nodes (11): Site, newSinkBuf(), defaultProbes(), shorterTimeout(), slowInterval(), ProbeSpec, countBeat, env (+3 more)

### Community 31 - "scrub_test.go"
Cohesion: 0.06
Nodes (64): scrubber, scrubClass, scrubKey, scrubMap, TestForwardFlagErrors(), TestForwardFlagsReachTheHook(), TestForwardTransparentSetupAndListenErrors(), listenerFor() (+56 more)

### Community 32 - "rig"
Cohesion: 0.07
Nodes (15): Deps, fakeHeartbeats, fakeReady, fakeStatus, rig, Startup, beats, 11. Module boundaries and style (+7 more)

### Community 33 - "posture_test.go"
Cohesion: 0.05
Nodes (82): Figures, gates, composeSet, artifactFiles(), asList(), asMap(), asString(), bindPort() (+74 more)

### Community 34 - "Handler"
Cohesion: 0.08
Nodes (20): armedTimer, sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), dialErrorReason(), TestDialErrorReason(), reserve(), SourceKey() (+12 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.14
Nodes (44): awaitArmed(), dueAt(), admit(), ask(), checkCloses(), closedCount(), newSignalCtx(), newTestRegistry() (+36 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "model.Clock"
Cohesion: 0.16
Nodes (4): TestHeartbeatKeepsTheMonotonicReading(), logLimiter, stepClock, systemClock

### Community 38 - "loader"
Cohesion: 0.17
Nodes (7): AdminSpec, loader, named, refs, structErr(), vpnErr(), count()

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): env, DOCKERFILE, NO_COLOR, PLATFORMS, env, if, needs, outputs (+3 more)

### Community 40 - "sniRoute"
Cohesion: 0.24
Nodes (13): ordersRef(), routePlainListener(), routeTableFor(), sniRoute(), sniRouteListener(), TestRouteTablePolicies(), TestRouteTablesBuildErrors(), TestRouteTablesFollowRouteIDs() (+5 more)

### Community 41 - "context.Context"
Cohesion: 0.08
Nodes (27): How to add a probe kind, utcTime(), BrokerText(), TestBrokerText(), lookup(), stateOf(), xmlWhere(), checkCookie() (+19 more)

### Community 43 - "relay_test.go"
Cohesion: 0.22
Nodes (40): abort(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern(), result(), startRelay() (+32 more)

### Community 44 - "probe.Prober"
Cohesion: 0.08
Nodes (17): loadCAPool(), newTLSConfig(), parseCAPool(), TestCAFileErrors(), New(), newVPNAcc(), newVPNSet(), latest() (+9 more)

### Community 45 - "binaries"
Cohesion: 0.10
Nodes (21): if, needs, permissions, runs-on, strategy, needs, uses, permissions (+13 more)

### Community 46 - "NewRouteTables"
Cohesion: 0.17
Nodes (7): TestReloadAppliesANewAllowListToNewConnectionsOnly(), NewRouteTables(), NewRouteTableStore(), routeTablesOrEmpty(), TestRouteTableStore(), RouteTables, Settings

### Community 47 - "rules_test.go"
Cohesion: 0.10
Nodes (50): Checks, logs and metrics, How to change a rule, One round, Reload, The state machine (`internal/state`), What the store keeps, HeldResult(), ResolvedResult() (+42 more)

### Community 48 - "harness"
Cohesion: 0.09
Nodes (5): fakeNode, harness, logBuffer, tickBefore, booked()

### Community 49 - "config-dr.yaml"
Cohesion: 0.05
Nodes (41): admin, bind, group, listeners, allow_sources, backend_port, bind, name (+33 more)

### Community 50 - "Store"
Cohesion: 0.09
Nodes (23): Boundaries, 16. Engineering defaults chosen by the agent, TestStateTexts(), TestVPNStatesExcludeRouteOnlyReasons(), RouteIDs(), RouteSpecs(), TestRouteIDs(), AllRouteStates() (+15 more)

### Community 51 - "labcapture/config.go"
Cohesion: 0.13
Nodes (22): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError(), newNameError() (+14 more)

### Community 52 - "TestEveryFieldHasARuleAndEveryRuleAField"
Cohesion: 0.50
Nodes (3): diffKeys(), fieldKeys(), TestEveryFieldHasARuleAndEveryRuleAField()

### Community 53 - "Diff"
Cohesion: 0.13
Nodes (11): Phase C -- Configuration, WO-06 Config schema, strict parse, check-config, byBind(), Diff(), TestDiffBindAddedAndRemoved(), TestDiffNoChangeIsEmpty(), TestDiffReorderedListenersIsEmpty(), TestDiffRespellingABindIsARemovalAndAnAddition() (+3 more)

### Community 54 - "scenarios_ha_test.go"
Cohesion: 0.03
Nodes (125): defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node() (+117 more)

### Community 55 - "Stopper"
Cohesion: 0.11
Nodes (19): Dial errors, Metrics, Refusal reasons, Reject reasons, closeFailed(), TestCloseFailed(), startStoppable(), AllCloseReasons() (+11 more)

### Community 56 - "newHarness"
Cohesion: 0.06
Nodes (62): CheckMoreCookie(), TestCheckMoreCookie(), harness, recordingServer, syncBuf, timeoutErr, newRecordingServer(), okReply() (+54 more)

### Community 57 - ".T"
Cohesion: 0.23
Nodes (37): scDR(), scHeldUntil(), scResult(), scStartDR(), scValues(), TestIntegrationDRAsymmetricGroup(), TestIntegrationDROneNodePerSite(), TestIntegrationSC32() (+29 more)

### Community 58 - "Snapshot"
Cohesion: 0.06
Nodes (17): Driving the store, TestReadinessNeedsBoundListenersAWarmUpAndNoDrain(), TestSiteAndVPNViewCloneAreDeep(), NewInitialSnapshot(), NewSnapshotHolder(), TestSnapshotHolder(), TestSnapshotHolderConcurrentUse(), TestSnapshotHolderNeverReturnsNil() (+9 more)

### Community 59 - "startRun"
Cohesion: 0.04
Nodes (85): 13. Image and deploy examples, dialFunc, endpoint, env, events, TestServeFailedAcceptEndsTheHandlers(), sampleTimes(), scripted() (+77 more)

### Community 60 - "config_test.go"
Cohesion: 0.07
Nodes (53): capturer, credentials, exchange, fileEntry, labConfig, manifest, manifestNode, masker (+45 more)

### Community 61 - "Listen"
Cohesion: 0.07
Nodes (43): rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestDropConnections(), TestGzipReply(), TestHeaderPadding(), TestOutOfRangeStatusAnswers500() (+35 more)

### Community 62 - "dev/config.yaml"
Cohesion: 0.06
Nodes (30): admin, bind, group, limits, max_connections, listeners, backend_port, bind (+22 more)

### Community 63 - "runner"
Cohesion: 0.12
Nodes (13): reqKey, kindIndex(), kinds(), newRunner(), timeoutResult(), endEvent, flight, nodeState (+5 more)

### Community 64 - "5.1 HA only"
Cohesion: 0.06
Nodes (31): 5.1 HA only, SC10 -- Failed node returns as standby, SC11 -- Both nodes down, SC12 -- Both nodes report active, SC13 -- Neither node reports active, SC14 -- Monitor node configured by mistake, SC15 -- SEMP down on the active node only, SC16 -- SEMP down on both nodes, no broker event (+23 more)

### Community 65 - "SNIText"
Cohesion: 0.14
Nodes (26): cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck() (+18 more)

### Community 66 - "validate/registry.go"
Cohesion: 0.09
Nodes (35): Architecture, How to add a listener option, How to add a validated field, Package map, TestEveryFieldIsDocumented(), AllowSource(), AllowSources(), TestAllowSource() (+27 more)

### Community 68 - "usage"
Cohesion: 0.67
Nodes (3): modeFunc, modes(), usage()

### Community 69 - "model.RouteOutcome"
Cohesion: 0.15
Nodes (5): AllSourceModes(), AllTopologies(), RouteCounters, RouteStatus, SourceMode

### Community 70 - "wantErr"
Cohesion: 0.09
Nodes (30): 4. Go standard library (Go 1.27.5 source), errOf(), grammars(), hostileValues(), wantErr(), wantHidden(), TestHostileInputInLists(), TestHostileInputIsRefusedByEveryGrammar() (+22 more)

### Community 71 - "testkit.FakeClock"
Cohesion: 0.26
Nodes (4): drain(), entry, fakeTicker, fakeTimer

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.13
Nodes (11): 10. Security, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type, Admin surface (`internal/admin`), Logs (`internal/admin`, logging setup), Metrics (`internal/metrics`) (+3 more)

### Community 73 - "execResult"
Cohesion: 0.17
Nodes (12): reply, countRequest, countShow, countVPN, pageDoc, execResult, p1Doc, p2aDoc (+4 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.07
Nodes (18): AllByteDirections(), AllCrossChecks(), AllModes(), AllNodeRoles(), AllProbeResults(), AllReadingKinds(), AllSamples(), AllSiteResultKinds() (+10 more)

### Community 75 - "Design"
Cohesion: 0.11
Nodes (17): 12. Portability, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 5. Role-targeted listeners (H4), 6.1 Connection path, 6.2 Listeners and accept (+9 more)

### Community 76 - "net.Listener"
Cohesion: 0.11
Nodes (12): Phase D -- Data plane, WO-07 Relay, registry, limits, WO-08a SNI peek and route tables, WO-08b Listeners, accept path, dial, announcing, Announcement(), BackendModes(), NewBackend() (+4 more)

### Community 77 - "time.Time"
Cohesion: 0.10
Nodes (26): nodeResult(), TestNodeViewCloneIsDeep(), TestRoundResultNode(), NewDebounce(), TestR3PendingSample(), TestR8Sample(), FailedSample(), IsAnswer() (+18 more)

### Community 78 - "testing.T"
Cohesion: 0.03
Nodes (115): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), readDoc(), TestDocsArePlainASCII(), TestOperationsDocSaysWhatToDoAboutSourceDenied() (+107 more)

### Community 79 - "sysinfo.go"
Cohesion: 0.09
Nodes (26): goodSys(), fdLimit(), openPipe(), osFdLimit(), osPipe(), osPortRange(), osSomaxconn(), pipeProbe() (+18 more)

### Community 80 - "kubernetes/config.yaml"
Cohesion: 0.07
Nodes (26): admin, bind, group, listeners, backend_port, bind, name, protocol (+18 more)

### Community 81 - "buildStatus"
Cohesion: 0.11
Nodes (34): addressesDoc, countersDoc, fakeListeners, holdDoc, listenerDoc, nodeDoc, outageClassDoc, outageDoc (+26 more)

### Community 82 - "newPathRig"
Cohesion: 0.09
Nodes (57): DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), NewDialer(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails() (+49 more)

### Community 83 - "env"
Cohesion: 0.18
Nodes (11): fakeRaw, optCall, optionSetter, recordSetter, transparentOptions, platformTransparent(), newTransparentControl(), platformTransparent() (+3 more)

### Community 87 - ".plan"
Cohesion: 0.17
Nodes (10): controller, controlRequest, controlVPN, Redundancy, AllLocalStatuses(), roles(), newController(), ownOther() (+2 more)

### Community 88 - "config-ha.yaml"
Cohesion: 0.08
Nodes (25): admin, bind, group, listeners, backend_port, bind, name, protocol (+17 more)

### Community 89 - "fixture"
Cohesion: 0.11
Nodes (16): AllSlots(), TestSlot(), hasLog(), orDash(), pairText(), parseResult(), siteKey(), holdStartOf() (+8 more)

### Community 90 - "config-dr-mixed.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 91 - "proxy.Listener"
Cohesion: 0.11
Nodes (35): NewSystemClock(), TestSystemClock(), NewListener(), nextAcceptBackoff(), StartListener(), awaitLog(), closeWithin(), joinWithin() (+27 more)

### Community 92 - "config-dr-single.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 93 - "5. Scenarios"
Cohesion: 0.11
Nodes (18): 5.4 HA with DR on one site only, 5.5 Several replicas, 5.6 Routes that target a standby node or the standby site, 5.7 Added scenarios, 5.9 Positive confirmation, 5. Scenarios, SC52 -- Slot availability, SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted (+10 more)

### Community 94 - "reloader"
Cohesion: 0.23
Nodes (6): digest, fileFault, reloader, seen, section(), takeDigest()

### Community 95 - "sampler"
Cohesion: 0.14
Nodes (10): gauge, proxyReport, reading, sampler, TestGrowTakesALowerCounterAsStartedAgain(), TestReadingLeavesOutWhatIsNotFinite(), addReason(), adminURL() (+2 more)

### Community 96 - "io.Writer"
Cohesion: 0.28
Nodes (15): checkConfig(), complain(), configFlag(), execute(), healthcheck(), printLine(), runCmd(), appEnv() (+7 more)

### Community 97 - "sync.Once"
Cohesion: 0.05
Nodes (17): listenerThatFails, brokenSocket, gatedSocket, heldSocket, announcingConn, stalledNode(), addrConn, failingListener (+9 more)

### Community 98 - "NewFakeClock"
Cohesion: 0.05
Nodes (65): NewLogging(), TestNewLoggingRefusesBadInput(), TestPackagesThatAddTheirOwnComponentGetOneAttributePerLine(), TestTimeComesFromTheInjectedClockInUTC(), testCAPEM(), TestBeatsReturnsACopy(), TestProcessNamesEveryMissingField(), TestStartFailsBeforeBindingAnything() (+57 more)

### Community 99 - "model.Reading"
Cohesion: 0.12
Nodes (26): TestNodeViewID(), Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), OutageOf() (+18 more)

### Community 100 - "model.BuildInfo"
Cohesion: 0.40
Nodes (3): TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue()

### Community 101 - "newRig"
Cohesion: 0.06
Nodes (50): statusReload, get(), withConfig(), routeStates(), TestReadyStaysTrueWhileEveryRouteRefuses(), TestReadyzFollowsTheWarmUp(), TestTargetChangeIsLoggedAndCountedOnce(), listenersCfg() (+42 more)

### Community 102 - "env"
Cohesion: 0.15
Nodes (4): env, failFS, output, checkOutNotInIn()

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

### Community 108 - "model.RouteOutcome"
Cohesion: 0.07
Nodes (10): AllOutcomeKinds(), checkEnum(), AllDialErrorReasons(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid() (+2 more)

### Community 109 - "withheld"
Cohesion: 0.20
Nodes (13): TestAdminBindReadsOnlyTheAdminKey(), TestAdminBindRefusesWhatItCannotRead(), AdminBind(), decode(), decoderText(), lint(), lossy(), notYAML() (+5 more)

### Community 110 - "RefuseOutcome"
Cohesion: 0.09
Nodes (44): New(), TestHeadAnswersLikeGetWithoutBody(), TestHealthzDoesNotDependOnBrokers(), TestHealthzFromHeartbeats(), TestMethodsOtherThanGetAndHeadAreRefused(), TestMetricsIsMounted(), TestNewRejectsMissingDependencies(), TestNoSecretIsEchoed() (+36 more)

### Community 111 - ".runChecks"
Cohesion: 0.33
Nodes (3): lineLogger, queue, fdNeed()

### Community 112 - "net.Addr"
Cohesion: 0.15
Nodes (3): TestPeekRecorder(), peekRecorder, peekScriptConn

### Community 113 - "The gates"
Cohesion: 0.10
Nodes (20): Budgets, Capacity, Fake brokers (broker host), Host prerequisites, L1: one instance, 20,000 connections for 30 minutes, L2a: reconnect storm, reset, L2b: reconnect storm, clean close, L3: failover under load (+12 more)

### Community 114 - "fakebroker/reply.go"
Cohesion: 0.32
Nodes (12): boolText(), cookieXML(), elem(), esc(), executeOK(), executeResult(), goodCookie(), redundancyReply() (+4 more)

### Community 115 - ".connection"
Cohesion: 0.14
Nodes (15): endReason, errKind, nodeSeen, slot, stats, stopRequest, classifyConnect(), classifyEarly() (+7 more)

### Community 116 - "loadgen/report.go"
Cohesion: 0.19
Nodes (15): connectionReport, latencies, latency, messageReport, report, settings, stallReport, stormReport (+7 more)

### Community 117 - "5.3 HA with DR"
Cohesion: 0.22
Nodes (9): 5.3 HA with DR, SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady, SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby, SC46 -- HA failover on the standby site (b1 to b2), SC47 -- HA failover and DR switch at the same time, SC48 -- SEMP lost on the HA-active node of the active site only, SC49 -- SEMP lost on both nodes of one site, or on all four nodes, SC50 -- No HA-active node at a site (+1 more)

### Community 118 - "mustParse"
Cohesion: 0.09
Nodes (47): How to add a selector, TestSingleBrokerHAIsRefused(), mustParse(), mut(), refuse(), TestAConfigNeedsAListenerAndAnSNIBlockARoute(), TestAllowSources(), TestAWildcardAndAnotherAddressOnOnePortAreRefused() (+39 more)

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

### Community 124 - "fakebroker.Node"
Cohesion: 0.15
Nodes (5): countListener, Counts, abort(), newRequest(), respond()

### Community 125 - "3. How to read the timelines"
Cohesion: 0.29
Nodes (7): 3.1 What the proxy asks, 3.2 Samples, node states, site results, VPN values, 3.3 What a route does with them, 3.4 The cell notation in the scenario tables, 3.5 The refusal reasons, 3.6 What "refused", "held" and "dialled" mean for a client, 3. How to read the timelines

### Community 126 - "time.Duration"
Cohesion: 0.09
Nodes (17): notifyClock, ReloadSpec, ShutdownSpec, stepClock, newNotifyClock(), fmtDur(), TestFormatting(), TestKeepaliveUserTimeout() (+9 more)

### Community 127 - "Recorder"
Cohesion: 0.22
Nodes (5): pick(), ours(), TestBadCallsAreDroppedNotPanics(), unknownID(), series

### Community 128 - "How to add a metric id"
Cohesion: 0.20
Nodes (12): New(), AllProbeKinds(), labelValues(), CounterDefs(), GaugeDefs(), HistogramDefs(), allDefs(), fixedLabel() (+4 more)

### Community 129 - "startHarness"
Cohesion: 0.13
Nodes (26): ftReloadStatus, options, TestIntegrationCaps(), TestIntegrationShutdownSpreadsTheCloses(), ftExpectRefusedDial(), ftLine(), ftOpen(), ftReload() (+18 more)

### Community 131 - "BindAddr"
Cohesion: 0.07
Nodes (43): backendSpec, config, nodeSpec, vpnSpec, BindAddr(), TestBindAddr(), Host(), Name() (+35 more)

### Community 132 - "Deployment"
Cohesion: 0.11
Nodes (18): A read-only SEMP account, Certificates of the brokers, Deployment, Deployment shapes, Docker Compose, Host limits, Kubernetes, Network reach (+10 more)

### Community 134 - "secret.Secret"
Cohesion: 0.07
Nodes (27): failingLoad(), TestCredentialFileErrorsDuringBackoff(), flakyLoad(), TestBackoffSurvivesAFailedReread(), badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened() (+19 more)

### Community 135 - "How to add a metric id"
Cohesion: 0.23
Nodes (15): How to add a metric id, TestOperationsDocNamesEveryMetricAndReason(), labelsFor(), recordAll(), TestEveryDefinitionIsRegistered(), TestLabelValueListsGolden(), CounterIDs(), GaugeIDs() (+7 more)

### Community 136 - "eventually"
Cohesion: 0.12
Nodes (23): rig, startReloadWith(), TestReloadHandsTheProbeSetToTheProberAndReadsTheCredentialsAgain(), countReads(), heldReload(), holdFirstRead(), TestReloadFollowsTheWatchIntervalOfTheNewConfig(), TestReloadGoesOnWhenARemovedAcceptLoopDoesNotEnd() (+15 more)

### Community 137 - "solace-proxy"
Cohesion: 0.13
Nodes (15): source, target, solace-proxy, cap_drop, depends_on, mem_limit, networks, ports (+7 more)

### Community 138 - "github.com/hafio/solace-proxy/internal/secret.Secret"
Cohesion: 0.11
Nodes (13): newCredStore(), listed(), TestSessionBookkeeping(), TestSessionSettle(), addrCache, credHash, credStore, link (+5 more)

### Community 139 - "session"
Cohesion: 0.13
Nodes (9): closeSpy, readCalls, session, tcpConn, writeFails, TestSystemDialFromASourceAddress(), longAgo(), systemDial() (+1 more)

### Community 140 - "newForwarder"
Cohesion: 0.32
Nodes (11): newForwarder(), tcpAddr(), TestForwardDialFailureShowsErrno(), TestForwardPlainDialsWithoutSourceOrHook(), TestForwardTransparentChecksTheClientBeforeLookingUp(), TestForwardTransparentPeerNotIPAndPort(), TestForwardTransparentRefusesBeforeAnyDial(), TestForwardTransparentSourceAndFamilyFilter() (+3 more)

### Community 141 - "log/slog.Level"
Cohesion: 0.07
Nodes (13): clockHandler, LogSpec, checkConnections(), newHandler(), TestEachLogConnectionsModeIsAccepted(), AllLogConnections(), NewRegistry(), rejectLevel() (+5 more)

### Community 142 - "fileOps"
Cohesion: 0.20
Nodes (8): fakeFile, fileOps, osFileOps(), readBounded(), ReadFile(), opsFor(), TestReadBoundedRefusals(), TestReadFileOnTheRealFileSystem()

### Community 143 - "Stopper"
Cohesion: 0.19
Nodes (8): attached(), NewStopper(), stopReads(), TestStopBeforeSetUpstreamReachesTheUpstreamLeg(), TestStopperKeepsItsDeadlineOverTheDeadlinesOfTheHandshake(), TestStopperRunsTheRegisteredFunctionOnce(), stopGuard, Stopper

### Community 144 - "Script"
Cohesion: 0.18
Nodes (9): Auth, CookieShape, Paging, Script, Sessions, VPN, credentialOK(), TestCredentialAlwaysComparesBoth() (+1 more)

### Community 145 - ".fail"
Cohesion: 0.20
Nodes (9): client, ftSNILog, ftExpectOtherSourceAdmitted(), ftDialRaw(), ftExpectOneReject(), ftExpectTLSNode(), ftTLS(), TestIntegrationSNIRoutingPassesTLSThrough() (+1 more)

### Community 151 - "Facts the design rests on"
Cohesion: 0.13
Nodes (13): readiness, /status, The admin endpoint, 1. HA activity, 2. Replication (DR), 3. Services, TLS and transport, 5. Linux and container runtimes, 5a. Measured on lab brokers, 2026-12-17 (+5 more)

### Community 153 - "services"
Cohesion: 0.18
Nodes (10): name, networks, stack, secrets, semp-password, semp-username, file, file (+2 more)

### Community 154 - "fake-a1"
Cohesion: 0.18
Nodes (11): cap_drop, command, mem_limit, networks, privileged, read_only, restart, security_opt (+3 more)

### Community 155 - "config/helpers_test.go"
Cohesion: 0.22
Nodes (11): TestDiffSameBindIsATableChange(), indent(), mustParseGates(), refuseGates(), clientHA(), nonEmpty(), TestARefusedAllowSourcesIsNotTheEmptyList(), TestClientListenerRefusesAWildcardAdminBind() (+3 more)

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
Cohesion: 0.42
Nodes (7): options, parseFlags(), base(), TestFlagDefaults(), TestFlagHelp(), TestFlagRules(), TestFlagValues()

### Community 166 - "AllVerdicts"
Cohesion: 0.15
Nodes (7): AllVerdicts(), AllVPNValues(), lowerHyphen(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels()

### Community 167 - "GOMEMLIMIT"
Cohesion: 0.43
Nodes (8): GOMEMLIMIT, TZ, environment, environment, environment, environment, environment, environment

### Community 168 - "volumes"
Cohesion: 0.29
Nodes (7): create_host_path, volumes, bind, read_only, source, target, type

### Community 170 - "core"
Cohesion: 0.29
Nodes (7): ulimits, ulimits, ulimits, ulimits, ulimits, core, ulimits

### Community 171 - "interfaces"
Cohesion: 0.20
Nodes (10): CR-0040 [major] [new] Loader accepts two nodes with the same probe address, one broker named twice, CR-0041 [minor] [new] sni.default loads although no policy uses it, so the default route is never taken, CR-0042 [minor] [new] Values that cannot take effect load without a warning, and one gives a misleading reject reason, CR-0043 [minor] [new] solace_proxy_semp_plaintext reports the opt-in flag, not plain HTTP as its help and docs say, CR-0044 [minor] [new] SNI routes are identified only by list position in metrics, logs and /status, CR-0045 [minor] [new] No compatibility promise for config version, /status schema, metric names or alarmed log lines, CR-0046 [minor] [new] healthcheck turns a healthy container unhealthy when a reload rejects a changed admin.bind, CR-0047 [minor] [new] --help is an unknown command and -h of a subcommand exits 2; no text describes the commands (+2 more)

### Community 174 - "model.ListenerSpec"
Cohesion: 0.13
Nodes (10): TestListenerSpecPortFor(), listenerSettings(), newRouteTable(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision (+2 more)

### Community 175 - "healthcheck"
Cohesion: 0.33
Nodes (6): interval, retries, start_period, test, timeout, healthcheck

### Community 176 - "resilience"
Cohesion: 0.22
Nodes (9): CR-0014 [major] [new] One request kind failing for good logs a node in twice every 2 to 3 rounds, and no log line says so, CR-0015 [minor] [new] Three standing states send a Basic login at every poll without the WARN that should say so, CR-0016 [minor] [new] Credential files are read on the round runner, so a stalled mount stops the probes of every node, CR-0017 [minor] [new] The state store writes log lines to stderr under its mutex, against its `never waits` contract, CR-0018 [minor] [new] An accept error on the admin port that net/http does not retry stops the whole proxy, CR-0019 [minor] [new] SNI peek memory (264 KiB times max_peeks per listener) is missing from the memory budget, CR-0020 [minor] [new] A panic in the second relay goroutine ends the process, against the promise of E60, CR-0021 [minor] [new] Admin endpoint has no connection cap and its connections are not in the descriptor budget (+1 more)

### Community 177 - "Compose example"
Cohesion: 0.40
Nodes (4): Before the first start, Compose example, Network reach, Operating

### Community 178 - ".report"
Cohesion: 0.22
Nodes (6): recConn, sniServer, abort(), firstRecord(), TestFirstRecord(), TestRecConnKeepsAtMostMaxHello()

### Community 179 - "ports"
Cohesion: 0.12
Nodes (15): apiVersion, kind, app.kubernetes.io/name, metadata, labels, name, name, port (+7 more)

### Community 180 - "spec"
Cohesion: 0.15
Nodes (13): apiVersion, kind, app.kubernetes.io/name, app.kubernetes.io/name, metadata, labels, name, matchLabels (+5 more)

### Community 181 - "sync.Mutex"
Cohesion: 0.09
Nodes (7): syncBuf, counting, recResolver, statusSource, syncBuffer, syncBuffer, logBuffer

### Community 182 - "checkConfigRun"
Cohesion: 0.19
Nodes (13): main(), osEnv(), checkConfigRun(), fileEnv(), redirect(), TestCheckConfigDefaultsToTheImagePath(), TestCheckConfigOutputWriteFailureExitsOne(), TestCheckConfigReportsEveryProblemAndExitsOne() (+5 more)

### Community 184 - "Critical review - solace-proxy"
Cohesion: 0.15
Nodes (12): Accepted (not re-litigated), Coverage, CR-0007 [major] [new] A `parse` failure never drops the session cookie, so one form of expired session never heals, CR-0009 [major] [new] A 401 or 403 on one request kind only never backs off, logs an ERROR about every round and uses up the SEMP sessions, CR-0029 [minor] [new] Two tests give real sockets 200 ms of wall time and can fail on a loaded runner, CR-0038 [minor] [new] The generated release notes carry neither the licence id nor the changes of the release, Critical review - solace-proxy, Dynamic checks (+4 more)

### Community 185 - "net/netip.Addr"
Cohesion: 0.06
Nodes (21): fakeResolver, resolver, nodeAddr(), DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), newFakeResolver(), newStuckResolver(), dialOrder() (+13 more)

### Community 186 - "pdb.yaml"
Cohesion: 0.20
Nodes (9): apiVersion, kind, app.kubernetes.io/name, metadata, name, matchLabels, spec, maxUnavailable (+1 more)

### Community 189 - "containers"
Cohesion: 0.22
Nodes (9): env, image, name, ports, resources, volumeMounts, limits, requests (+1 more)

### Community 190 - "kustomization.yaml"
Cohesion: 0.22
Nodes (8): apiVersion, configMapGenerator, files, name, generatorOptions, disableNameSuffixHash, kind, resources

### Community 191 - "cicd"
Cohesion: 0.25
Nodes (8): cicd, CR-0031 [major] [new] The image goes live under latest and the version tags before the trivy gate that may reject it, CR-0032 [major] [new] No step starts the released image or compares its version; the arm64 image is never checked, CR-0033 [minor] [new] Re-running tag.yml for a released version replaces its image but keeps the old release notes, CR-0034 [minor] [new] A hotfix on an older line moves the major image tag back to the older release, CR-0035 [minor] [new] The gate on Dependabot PRs runs none of the seven actions that only tag.yml uses, CR-0036 [minor] [new] scan skips the image half and passes when docker info prints anything but 'linux' first, CR-0037 [minor] [new] scan fails on a vulnerability without a fix, which the dev-script contract says must pass

### Community 192 - "health_test.go"
Cohesion: 0.29
Nodes (11): Health, healthRig, Healthcheck(), osGet(), readyURL(), newHealthRig(), TestHealthcheckAsksReadyzOnTheAdminAddress(), TestHealthcheckFailures() (+3 more)

### Community 193 - "spec"
Cohesion: 0.25
Nodes (8): podAntiAffinity, requiredDuringSchedulingIgnoredDuringExecution, affinity, automountServiceAccountToken, enableServiceLinks, hostNetwork, terminationGracePeriodSeconds, spec

### Community 194 - "Phase F -- Integration"
Cohesion: 0.33
Nodes (6): Phase F -- Integration, WO-12 Metrics, admin endpoint, logging, WO-13a App wiring, startup, self-checks, WO-13b Shutdown and drain, WO-14 Hot reload, WO-15 Integration suite

### Community 195 - "volumes"
Cohesion: 0.29
Nodes (7): name, defaultMode, secretName, volumes, configMap, name, secret

### Community 196 - "securityContext"
Cohesion: 0.29
Nodes (7): type, fsGroup, runAsGroup, runAsNonRoot, runAsUser, seccompProfile, securityContext

### Community 197 - "Listen"
Cohesion: 0.07
Nodes (46): closeFails, live, startServing(), TestHeadOverTheWireHasNoBody(), TestOptionsStarIsRefused(), TestServeAnswersAndStopsWhenTheContextEnds(), TestSlowHeaderClientIsCut(), TestReloadRejectedChangesNothingAndSaysSo() (+38 more)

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

### Community 207 - "Findings by area"
Cohesion: 0.29
Nodes (7): build, conventions, CR-0039 [minor] [new] The image's Go version is not tied to go.mod, and Dependabot image bumps fail on a test literal, CR-0054 [minor] [new] The dev scripts set GOTOOLCHAIN, which the dev-script contract forbids, CR-0055 [nit] [new] up and down still treat the dev stack as future work and pass when its file is missing, CR-0056 [nit] [new] design.md says go.mod comments give the reason for each dependency; go.mod has no comments, Findings by area

### Community 208 - "design"
Cohesion: 0.29
Nodes (7): CR-0001 [minor] [new] listenerSettings drops any new listener field silently on the connection path, CR-0002 [minor] [new] Default branches read any new probe kind as P1 in three places, CR-0003 [minor] [new] internal/state/store.go holds seven jobs; each gauge's labels are written twice by hand, CR-0004 [minor] [new] Rule registry is bypassed for five key types although its contract says it is the only gate, CR-0005 [nit] [new] The default of admin.bind is written twice, CR-0006 [nit] [new] Two texts still say node names are unique per site, against H42, design

### Community 210 - "correctness"
Cohesion: 0.33
Nodes (6): correctness, CR-0008 [major] [new] loadgen counts any bytes as a good echo, so L1, L5, L6 and L7 pass on corrupted data, CR-0010 [minor] [new] L2, L3-hold and L4 pass with hung relays, and L4 does not check that the route changed, CR-0011 [minor] [new] fakebroker backend stops accepting for good, silently, on any accept error, CR-0012 [minor] [new] labcapture drops the reply to a refused session cookie and times both requests as one, CR-0013 [nit] [new] The address of a dial that no request took is not recorded, against design 4.1

### Community 211 - "fakebroker/main.go"
Cohesion: 0.36
Nodes (7): main(), run(), runUntil(), say(), serve(), TestHelpIsNotAnError(), TestRunUsageError()

### Community 212 - "observability"
Cohesion: 0.33
Nodes (6): CR-0049 [minor] [new] Failed dials leave /status looking healthy and cannot be tied to a route or node in metrics, CR-0050 [minor] [new] Reject, dial error and connections_open series are absent until their first event, CR-0051 [minor] [new] Effective limits and timings are not visible after start, and a reload can log an empty change list, CR-0052 [minor] [new] Accept failures, panics and failed prefaces have no metric, and a failing accept loop stays healthy, CR-0053 [minor] [new] The operations guide recommends no alarm for clients being refused, observability

### Community 213 - "TestSettingsEnumTexts"
Cohesion: 0.13
Nodes (11): reachable(), TestReachableConnections(), AllFdChecks(), AllProtocols(), AllSempSchemes(), AllSNIActions(), TestSettingsEnumTexts(), FdCheck (+3 more)

### Community 214 - "proxy.Registry"
Cohesion: 0.12
Nodes (7): listenerLimit(), Admission, ConnInfo, Entry, listenerCount, panicRecorder, shard

### Community 215 - "Operations"
Cohesion: 0.12
Nodes (15): `dr-conflict`, Guidance for client applications, `ha-conflict`, Logs, `none-active`, Operations, Reload, Role-targeted routes (+7 more)

### Community 217 - ".Status"
Cohesion: 0.28
Nodes (4): siteStatus, status, vpnStatus, scTargetChanges()

### Community 219 - "labcapture/store_test.go"
Cohesion: 0.70
Nodes (4): repeatStep, driveRepeat(), TestRepeatEndsWhenASlowRunPassesTheEnd(), TestRepeatNumbersARunByItsTickAndDropsTheTicksOfASlowRun()

### Community 221 - "quality"
Cohesion: 0.40
Nodes (5): CR-0022 [minor] [new] Handler.Handle does the whole connection path in one function of 228 lines, CR-0023 [nit] [new] checkCredentialFiles reads the files again per node and drops the error, CR-0024 [nit] [new] Two operator texts mislead: the host name warning, and `to=/` for a route without a target, CR-0025 [nit] [new] The locked log buffer and the poll helper are written again in most test packages, quality

### Community 222 - "tests"
Cohesion: 0.40
Nodes (5): CR-0026 [minor] [new] Lab fixture tests keep skipping after fixtures arrive, against the work order, CR-0027 [minor] [new] A reply cut or stalled inside its body is untested, and its class contradicts the runbook, CR-0028 [minor] [new] Log texts the runbook tells operators to search for are pinned by no test, CR-0030 [nit] [new] The uncovered comment on stateOf is wrong: a named test runs that line, tests

### Community 225 - "Unreleased"
Cohesion: 0.40
Nodes (4): Added, Changelog, Not included yet, Unreleased

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 1110 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **31 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `instance` connect `instance` to `eventually`, `4. Control plane`, `log/slog.Level`, `await`, `Facts the design rests on`, `control.go`, `ResolveFiles`, `rig`, `Handler`, `context.Context`, `net/http.ResponseWriter`, `probe.Prober`, `NewRouteTables`, `Store`, `sync.Mutex`, `Phase F -- Integration`, `Listen`, `WO-03 Shared model, validation gate, secret type`, `newPathRig`, `Operations`, `proxy.Listener`, `quality`, `reloader`, `sync.Once`, `newRig`, `newRecorder`, `.runChecks`?**
  _High betweenness centrality (0.057) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.08695652173913043 - nodes in this community are weakly interconnected._
- **Why does `env` connect `env` to `testing.T`, `proxy/registry_test.go`, `testing.T`, `proxy.Registry`, `control.go`, `net/netip.Addr`, `Snapshot`, `time.Duration`, `runner`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.029454884712781553 - nodes in this community are weakly interconnected._
- **Why does `harness` connect `harness` to `startHarness`, `Listen`, `time.Time`, `testing.T`, `.fail`, `sync.Mutex`, `control.go`, `.Status`, `running`, `config_test.go`, `instance`, `time.Duration`, `runner`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05405405405405406 - nodes in this community are weakly interconnected._