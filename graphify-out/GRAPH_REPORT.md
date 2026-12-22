# Graph Report - solace-proxy  (2026-12-23)

## Corpus Check
- 260 files · ~469,461 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 17 file(s) not represented in the graph (top: (none) 15, .golden 2)

## Summary
- 4235 nodes · 18602 edges · 164 communities (135 shown, 29 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 3019 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `38932eea`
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
- BrokerText
- Facts the design rests on
- solace-proxy -- implementation plan
- Lab spike (LAB-01)
- SetLegOptions
- The licence of solace-proxy
- outputs
- solace-proxy -- project conventions
- README.md
- github.com/hafio/solace-proxy
- readSecret
- testkit.Recorder
- github.com/hafio/solace-proxy/internal/testkit.FakeClock
- Registry
- control.go
- archtest_test.go
- text
- runner
- VPNName
- instance
- env
- scrub_test.go
- model.StatusHeader
- Boundaries
- Handler
- proxy/registry_test.go
- tag.yml
- requestResult
- loader
- image
- SiteName
- context.Context
- Error
- relay_test.go
- probe.Prober
- binaries
- newScrubber
- SiteResult
- net.TCPConn
- config-dr.yaml
- state.Store
- error.go
- validate/registry.go
- fakebroker.Node
- scenarios_dr_test.go
- Stopper
- newHarness
- .commitReload
- config
- model.ListenerSpec
- runRESTProbe
- newRig
- mut
- newForwarder
- 5.1 HA only
- SNIText
- RouteTable
- time.Duration
- RefuseOutcome
- model.RouteOutcome
- wantErr
- testkit.FakeClock
- WO-03 Shared model, validation gate, secret type
- execResult
- TestEnumTexts
- Design
- net/netip.Addr
- model.NodeView
- stackFor
- sysinfo.go
- awaitArmed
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
- bytes.Buffer
- io.Writer
- BindAddr
- Listen
- SocketsConflict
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
- github.com/hafio/solace-proxy/internal/model.DialSpec
- net.Conn
- model.DialSpec
- Deps
- Keys
- 5.3 HA with DR
- newTestEnv
- drain
- 5.8 The conflict hold
- 7. What these rules cost
- orderClock
- fakeInfo
- fakebroker/reply.go
- 3. How to read the timelines
- github.com/hafio/solace-proxy/internal/model.Snapshot
- Recorder
- How to add a metric id
- checkConfigRun
- usageError
- Script
- NewRecorder
- counting
- health_test.go
- model.Clock
- github.com/hafio/solace-proxy/internal/model.RoundResult
- Operations
- credStore
- Config
- DialErrorReason
- Logging
- proxy.RouteTables
- Server
- model.ProbeKind
- TestPeekStandardLibraryParsing
- stringEnum
- deadlineError
- denyAll
- nodeChanged
- peekFault
- failFS
- RoleFromText
- fakeTB
- timeoutErr
- fileOps
- closeCounter
- TestPlainReplacementAcceptsPlaceholders
- .C
- TestSettingsEnumTexts
- labcapture/store_test.go
- NewRegistry
- multiFlag
- failReader

## God Nodes (most connected - your core abstractions)
1. `instance` - 99 edges
2. `newEnv()` - 85 edges
3. `newPathRig()` - 69 edges
4. `newRig()` - 61 edges
5. `NewFakeClock()` - 54 edges
6. `haSteady()` - 53 edges
7. `mut()` - 51 edges
8. `mustParse()` - 49 edges
9. `refuse()` - 47 edges
10. `Listen()` - 47 edges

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

## Communities (164 total, 29 thin omitted)

### Community 0 - "env"
Cohesion: 0.16
Nodes (19): steps, BUILD_TARGETS, GH_TOKEN, LATEST, REF, SHIP_IMAGE, SHIP_LIBRARY, TAG (+11 more)

### Community 1 - "Work orders"
Cohesion: 0.08
Nodes (24): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase G -- Roles, Phase H -- Artifacts (+16 more)

### Community 2 - "testing.T"
Cohesion: 0.02
Nodes (170): runArgs(), TestDefaultLinkTimeValues(), TestNoCommandAndUnknownCommandExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), New(), startServing(), TestHeadAnswersLikeGetWithoutBody() (+162 more)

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

### Community 10 - "BrokerText"
Cohesion: 0.14
Nodes (10): AllSempSchemes(), BrokerText(), TestBrokerText(), checkCookie(), cookieLeaf(), trimXML(), TestCheckCookieUnit(), deref() (+2 more)

### Community 11 - "Facts the design rests on"
Cohesion: 0.14
Nodes (13): 1. HA activity, 2. Replication (DR), 3. Services, TLS and transport, 4. Go standard library (Go 1.27.5 source), 5. Linux and container runtimes, 5a. Measured on lab brokers, 2026-12-17, 5b. SEMP v1 schema (request and reply XSD, broker 10.26.0), 5c. Documentation research, 2026-12-17 (+5 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "SetLegOptions"
Cohesion: 0.16
Nodes (17): KeepAliveConfig(), option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetLegOptionsTriesTheUserTimeoutAfterAKeepaliveError(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake(), TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(), TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg() (+9 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "readSecret"
Cohesion: 0.17
Nodes (9): fakeFile, badContent(), loadOpened(), osReason(), readSecret(), TestLoadOpened(), TestOSReason(), TestReadSecretOversizeStream() (+1 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.14
Nodes (7): TestMetricDefOutOfRange(), defAt(), seriesKey(), TestRecorderIdsOutsideTheTables(), TestRecorderViolations(), Call, Op

### Community 22 - "github.com/hafio/solace-proxy/internal/testkit.FakeClock"
Cohesion: 0.28
Nodes (3): notifyClock, heldTimerClock, notifyClock

### Community 23 - "Registry"
Cohesion: 0.11
Nodes (11): readiness, listenerLimit(), reserve(), Admission, closeLine, ConnInfo, Entry, listenerCount (+3 more)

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
Cohesion: 0.23
Nodes (5): kindIndex(), kinds(), newRunner(), runner, schedule

### Community 28 - "VPNName"
Cohesion: 0.10
Nodes (30): TestDuplicateNodeAndVPNInSettings(), newVPNAcc(), newVPNSet(), Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole() (+22 more)

### Community 29 - "instance"
Cohesion: 0.09
Nodes (6): instance, step, closer(), up(), round(), newReloader()

### Community 30 - "env"
Cohesion: 0.08
Nodes (7): Site, TestR6BackoffEnds(), stalledNode(), ProbeSpec, countBeat, env, Settings

### Community 31 - "scrub_test.go"
Cohesion: 0.25
Nodes (20): fullMap(), runScrubMode(), scrubWith(), storedExchange(), TestScrubCancelled(), TestScrubDirectoryCreateFailure(), TestScrubDirectoryNameLeakIsNotCreated(), TestScrubEveryClass() (+12 more)

### Community 32 - "model.StatusHeader"
Cohesion: 0.15
Nodes (6): fakeReady, fakeStatus, rig, deadWriter, Readiness, StatusHeader

### Community 33 - "Boundaries"
Cohesion: 0.08
Nodes (23): Process, rig, Files, Reader, Boundaries, Error format, Loading and checking, 3. Configuration (+15 more)

### Community 34 - "Handler"
Cohesion: 0.10
Nodes (12): closeFailed(), TestCloseFailed(), resetConn(), sniAttr(), TestSNIAttr(), AllCloseReasons(), TestCloseReasonsAreDistinctWords(), dialRequest (+4 more)

### Community 35 - "proxy/registry_test.go"
Cohesion: 0.26
Nodes (28): admit(), ask(), newSignalCtx(), newTestRegistry(), noViolations(), openGauge(), refused(), startWait() (+20 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "requestResult"
Cohesion: 0.25
Nodes (6): endEvent, flight, nodeState, openRound, requestResult, slot

### Community 38 - "loader"
Cohesion: 0.15
Nodes (7): loader, named, refs, byBind(), structErr(), vpnErr(), count()

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): env, DOCKERFILE, NO_COLOR, PLATFORMS, env, if, needs, outputs (+3 more)

### Community 40 - "SiteName"
Cohesion: 0.06
Nodes (18): AllOutcomeKinds(), AllSlots(), TestSlot(), TestSiteAndVPNViewCloneAreDeep(), ApplyStarting(), causeRank(), dial(), Earliest() (+10 more)

### Community 41 - "context.Context"
Cohesion: 0.13
Nodes (18): utcTime(), stateOf(), xmlWhere(), TestSmallTypesAndErrors(), itoa(), newFailure(), parseFailure(), statusFailure() (+10 more)

### Community 43 - "relay_test.go"
Cohesion: 0.21
Nodes (42): abort(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern(), result(), startRelay() (+34 more)

### Community 44 - "probe.Prober"
Cohesion: 0.13
Nodes (10): loadCAPool(), newTLSConfig(), parseCAPool(), TestCAFileErrors(), config, dnsName, Prepared, Prober (+2 more)

### Community 45 - "binaries"
Cohesion: 0.10
Nodes (21): if, needs, permissions, runs-on, strategy, needs, uses, permissions (+13 more)

### Community 46 - "newScrubber"
Cohesion: 0.15
Nodes (14): scrubber, scrubClass, scrubKey, scrubMap, asciiLower(), checkOutNotInIn(), newScrubber(), readLimited() (+6 more)

### Community 47 - "SiteResult"
Cohesion: 0.11
Nodes (49): One round, HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), NewDebounce(), TestR13Rule1FreshAnswers() (+41 more)

### Community 48 - "net.TCPConn"
Cohesion: 0.09
Nodes (18): attached(), fillUntilBlocked(), tcp(), panicAfterTheDial(), panicInTheDial(), NewStopper(), stopReads(), streamCopy() (+10 more)

### Community 49 - "config-dr.yaml"
Cohesion: 0.05
Nodes (41): admin, bind, group, listeners, allow_sources, backend_port, bind, name (+33 more)

### Community 50 - "state.Store"
Cohesion: 0.09
Nodes (31): What the store keeps, 16. Engineering defaults chosen by the agent, RouteIDs(), TestRouteIDs(), TestR29KeptReadings(), HoldRuns(), KeepFor(), LowerEnd() (+23 more)

### Community 51 - "error.go"
Cohesion: 0.11
Nodes (34): How to add a validated field, sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), AllowSource(), AllowSources(), cleanField(), echoName() (+26 more)

### Community 52 - "validate/registry.go"
Cohesion: 0.12
Nodes (21): Duration(), fmtDuration(), TestDuration(), TestFmtDuration(), TestUserTimeout(), UserTimeout(), allowSourceCheck(), allowSourcesCheck() (+13 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.16
Nodes (9): Auth, Counts, Request, Script, stack, credentialOK(), newRequest(), TestCredentialAlwaysComparesBoth() (+1 more)

### Community 54 - "scenarios_dr_test.go"
Cohesion: 0.04
Nodes (118): defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node() (+110 more)

### Community 55 - "Stopper"
Cohesion: 0.14
Nodes (13): Dial errors, Metrics, Refusal reasons, Reject reasons, NewRelayer(), TestNewRelayerChecksItsOptions(), TestRelayTakesAndPassesOnlyTCPConn(), CloseReason (+5 more)

### Community 56 - "newHarness"
Cohesion: 0.07
Nodes (58): waitFor(), NewVPN(), CheckMoreCookie(), TestCheckMoreCookie(), harness, recordingServer, newRecordingServer(), okReply() (+50 more)

### Community 57 - ".commitReload"
Cohesion: 0.10
Nodes (19): SelfChecks, candidate, lineLogger, loaded, prepared, queue, Delta, Phase F -- Integration (+11 more)

### Community 58 - "config"
Cohesion: 0.18
Nodes (14): BackendMode, backendSpec, config, nodeSpec, BackendModes(), TestBackendModesList(), parseBackend(), parseFlags() (+6 more)

### Community 59 - "model.ListenerSpec"
Cohesion: 0.22
Nodes (15): TestReloadAppliesANewAllowListToNewConnectionsOnly(), NewRouteTables(), routePlainListener(), routeTableFor(), sniRoute(), sniRouteListener(), TestRouteTablePolicies(), TestRouteTablesBuildErrors() (+7 more)

### Community 60 - "runRESTProbe"
Cohesion: 0.07
Nodes (52): capturer, credentials, exchange, fileEntry, labConfig, manifest, manifestNode, masker (+44 more)

### Community 61 - "newRig"
Cohesion: 0.07
Nodes (43): result, rig, rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestHeaderPadding() (+35 more)

### Community 62 - "mut"
Cohesion: 0.05
Nodes (88): plain(), Diff(), TestDiffBindAddedAndRemoved(), TestDiffNoChangeIsEmpty(), TestDiffRespellingABindIsARemovalAndAnAddition(), TestDiffRestartKeys(), TestDiffSameBindIsATableChange(), TestDiffSwappedBindsAreTableChangesOnTheExistingSockets() (+80 more)

### Community 63 - "newForwarder"
Cohesion: 0.14
Nodes (17): forwarder, errnoText(), familyName(), relay(), sameFamily(), newForwarder(), tcpAddr(), TestForwardDialFailureShowsErrno() (+9 more)

### Community 64 - "5.1 HA only"
Cohesion: 0.06
Nodes (31): 5.1 HA only, SC10 -- Failed node returns as standby, SC11 -- Both nodes down, SC12 -- Both nodes report active, SC13 -- Neither node reports active, SC14 -- Monitor node configured by mistake, SC15 -- SEMP down on the active node only, SC16 -- SEMP down on both nodes, no broker event (+23 more)

### Community 65 - "SNIText"
Cohesion: 0.13
Nodes (26): cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck() (+18 more)

### Community 66 - "RouteTable"
Cohesion: 0.15
Nodes (9): listenerSettings(), newRouteTable(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision, RouteRef (+1 more)

### Community 67 - "time.Duration"
Cohesion: 0.18
Nodes (7): TestKeepaliveUserTimeout(), dialShare(), TestDialShare(), legUserTimeout(), setTCPOption(), SetUserTimeout(), TestSetUserTimeoutReportsASocketItCannotReach()

### Community 68 - "RefuseOutcome"
Cohesion: 0.05
Nodes (57): TestHealthzFromHeartbeats(), TestMethodsOtherThanGetAndHeadAreRefused(), TestNoSecretIsEchoed(), TestReadyz(), TestReadyzIgnoresRoutes(), TestSecurityHeadersAndFixedErrors(), addr(), at() (+49 more)

### Community 69 - "model.RouteOutcome"
Cohesion: 0.17
Nodes (5): AllSourceModes(), AllTopologies(), RouteCounters, RouteStatus, SourceMode

### Community 70 - "wantErr"
Cohesion: 0.07
Nodes (41): diffKeys(), fieldKeys(), TestEveryFieldHasARuleAndEveryRuleAField(), TestEveryFieldIsDocumented(), TestAllowSource(), TestAllowSources(), Key(), TestKey() (+33 more)

### Community 71 - "testkit.FakeClock"
Cohesion: 0.30
Nodes (3): entry, fakeTicker, fakeTimer

### Community 72 - "WO-03 Shared model, validation gate, secret type"
Cohesion: 0.14
Nodes (9): 10. Security, Phase A -- Foundation, WO-01 Repo skeleton, WO-02 Dev scripts and CI through init-devops, WO-03 Shared model, validation gate, secret type, Admin surface (`internal/admin`), Logs (`internal/admin`, logging setup), Metrics (`internal/metrics`) (+1 more)

### Community 73 - "execResult"
Cohesion: 0.15
Nodes (13): reply, countRequest, countShow, countVPN, pageDoc, execResult, p1Doc, p2aDoc (+5 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.06
Nodes (19): AllActivities(), AllByteDirections(), AllCrossChecks(), AllModes(), AllProbeResults(), AllReadingKinds(), AllReloadResults(), AllSamples() (+11 more)

### Community 75 - "Design"
Cohesion: 0.11
Nodes (18): 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 5. Role-targeted listeners (H4), 6.1 Connection path (+10 more)

### Community 76 - "net/netip.Addr"
Cohesion: 0.07
Nodes (16): fakeResolver, resolver, nodeAddr(), nodeResult(), TestNodeViewCloneIsDeep(), newFakeResolver(), dialOrder(), addrs() (+8 more)

### Community 77 - "model.NodeView"
Cohesion: 0.11
Nodes (7): TestNodeViewID(), TestRoundResultNode(), TestListenerSpecPortFor(), OutageOf(), OwnActivity(), SampleOf(), NodeClass

### Community 78 - "stackFor"
Cohesion: 0.29
Nodes (11): Announcement(), ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost() (+3 more)

### Community 79 - "sysinfo.go"
Cohesion: 0.09
Nodes (27): goodSys(), fdLimit(), openPipe(), osFdLimit(), osPipe(), osPortRange(), osSomaxconn(), pipeProbe() (+19 more)

### Community 80 - "awaitArmed"
Cohesion: 0.25
Nodes (15): awaitArmed(), dueAt(), checkCloses(), closedCount(), startCloseAll(), TestDueAtIsExactAndDoesNotOverflow(), TestRegistryCloseAllClosesWhatIsDueAfterALateTick(), TestRegistryCloseAllEndsAtOnceWhenNoConnectionIsLeft() (+7 more)

### Community 81 - "time.Time"
Cohesion: 0.05
Nodes (42): addressesDoc, countersDoc, fakeListeners, holdDoc, listenerDoc, nodeDoc, outageClassDoc, outageDoc (+34 more)

### Community 82 - "newPathRig"
Cohesion: 0.09
Nodes (51): NewLogLimiter(), DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestDialBlackholedLastGoodAddressLeavesTimeForTheNext(), TestDialClearsTheLastGoodAddressOnlyWhenItFails(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails() (+43 more)

### Community 83 - "env"
Cohesion: 0.11
Nodes (15): env, fakeRaw, optCall, optionSetter, output, recordSetter, transparentOptions, platformTransparent() (+7 more)

### Community 87 - "secret_test.go"
Cohesion: 0.18
Nodes (10): New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), TestSecretZeroValue(), embeds (+2 more)

### Community 88 - "config-ha.yaml"
Cohesion: 0.08
Nodes (25): admin, bind, group, listeners, backend_port, bind, name, protocol (+17 more)

### Community 89 - "fixture"
Cohesion: 0.08
Nodes (23): Checks, logs and metrics, Driving the store, How to change a rule, Reload, The state machine (`internal/state`), hasLog(), orDash(), pairText() (+15 more)

### Community 90 - "config-dr-mixed.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 91 - "proxy.Listener"
Cohesion: 0.11
Nodes (37): newNotifyClock(), NewSystemClock(), TestSystemClock(), Listen(), NewListener(), nextAcceptBackoff(), StartListener(), awaitLog() (+29 more)

### Community 92 - "config-dr-single.yaml"
Cohesion: 0.09
Nodes (22): admin, bind, group, listeners, backend_port, bind, name, protocol (+14 more)

### Community 93 - "5. Scenarios"
Cohesion: 0.11
Nodes (18): 5.4 HA with DR on one site only, 5.5 Several replicas, 5.6 Routes that target a standby node or the standby site, 5.7 Added scenarios, 5.9 Positive confirmation, 5. Scenarios, SC52 -- Slot availability, SC53 -- VPN active on B (the one-node site); b1 is lost; A is promoted (+10 more)

### Community 94 - "reloader"
Cohesion: 0.21
Nodes (5): digest, reloader, NamedFile, section(), ReferencedFiles()

### Community 95 - "bytes.Buffer"
Cohesion: 0.09
Nodes (8): syncBuf, recResolver, syncBuffer, syncBuffer, syncBuf, lockedBuffer, logBuffer, waitFor()

### Community 96 - "io.Writer"
Cohesion: 0.20
Nodes (19): checkConfig(), complain(), configFlag(), execute(), healthcheck(), main(), osEnv(), printLine() (+11 more)

### Community 97 - "BindAddr"
Cohesion: 0.10
Nodes (27): BindAddr(), TestBindAddr(), Int(), intValue(), Port(), portValue(), TestPort(), portCheck() (+19 more)

### Community 98 - "Listen"
Cohesion: 0.04
Nodes (99): closeFails, live, TestBeatsReturnsACopy(), TestReloadAllowSourcesDeniesNewConnectionsAndKeepsOpenOnes(), TestReloadOfAChangedNodeResetsItsRouteAtOnceAndKeepsTheProxyReady(), expectReset(), TestConnectionsAreDecidedOnTheControlClock(), TestEachAcceptLoopBeatsOnItsOwnAccept() (+91 more)

### Community 99 - "SocketsConflict"
Cohesion: 0.67
Nodes (3): SocketsConflict(), TestSocketsConflict(), socketKey()

### Community 100 - "model.BuildInfo"
Cohesion: 0.40
Nodes (3): TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue()

### Community 101 - "newRig"
Cohesion: 0.04
Nodes (104): reloadLive, statusReload, get(), newRig(), testCAPEM(), withConfig(), routeStates(), TestReadinessTurnsToDrainingOnStop() (+96 more)

### Community 102 - "Backend"
Cohesion: 0.11
Nodes (7): Phase D -- Data plane, WO-07 Relay, registry, limits, WO-08a SNI peek and route tables, WO-08b Listeners, accept path, dial, Backend, countListener, failingListener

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
Nodes (16): AllVerdicts(), AllVPNValues(), lowerHyphen(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels(), TestStateTexts() (+8 more)

### Community 109 - "withheld"
Cohesion: 0.17
Nodes (14): gates, TestAdminBindReadsOnlyTheAdminKey(), TestAdminBindRefusesWhatItCannotRead(), AdminBind(), decode(), decoderText(), lint(), lossy() (+6 more)

### Community 111 - "AllRejectReasons"
Cohesion: 0.20
Nodes (7): checkEnum(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid(), TestRefuseOutcomeResetsForEveryRefusalReason()

### Community 112 - "github.com/hafio/solace-proxy/internal/model.DialSpec"
Cohesion: 0.21
Nodes (5): noDial, recDialer, recRedirect, redirectDial, fakeDialer

### Community 113 - "net.Conn"
Cohesion: 0.04
Nodes (22): listenerThatFails, brokenSocket, gatedSocket, heldSocket, DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), addrConn, lateListener (+14 more)

### Community 114 - "model.DialSpec"
Cohesion: 0.23
Nodes (5): NewDialer(), TestDialerDialsWithTheSpec(), newScriptDialer(), netDialer, scriptDialer

### Community 115 - "Deps"
Cohesion: 0.27
Nodes (7): Deps, 11. Module boundaries and style, HeartbeatSource, ReadinessSource, SnapshotSource, StatusSource, nilSnapshots

### Community 116 - "Keys"
Cohesion: 0.15
Nodes (12): Configuration, Deployment shapes, Keys, Limits, keepalive, admin, log, reload, shutdown, Listeners, Probes, Resolution and transparent topology, Sites and nodes (+4 more)

### Community 117 - "5.3 HA with DR"
Cohesion: 0.22
Nodes (9): 5.3 HA with DR, SC44 -- Controlled HA failover on the active site (a1 to a2), DR steady, SC45 -- Uncontrolled HA failover on the active site (a1 crashes), B standby, SC46 -- HA failover on the standby site (b1 to b2), SC47 -- HA failover and DR switch at the same time, SC48 -- SEMP lost on the HA-active node of the active site only, SC49 -- SEMP lost on both nodes of one site, or on all four nodes, SC50 -- No HA-active node at a site (+1 more)

### Community 118 - "newTestEnv"
Cohesion: 0.12
Nodes (24): modeFunc, newOneConnListener(), TestForwardFlagErrors(), TestForwardFlagsReachTheHook(), TestForwardTransparentSetupAndListenErrors(), listenerFor(), defaultEnv(), dialWithin() (+16 more)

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
Cohesion: 0.18
Nodes (17): CookieShape, Paging, VPN, logBuffer, boolText(), cookieXML(), elem(), esc() (+9 more)

### Community 125 - "3. How to read the timelines"
Cohesion: 0.29
Nodes (7): 3.1 What the proxy asks, 3.2 Samples, node states, site results, VPN values, 3.3 What a route does with them, 3.4 The cell notation in the scenario tables, 3.5 The refusal reasons, 3.6 What "refused", "held" and "dialled" mean for a client, 3. How to read the timelines

### Community 127 - "Recorder"
Cohesion: 0.22
Nodes (5): pick(), ours(), TestBadCallsAreDroppedNotPanics(), unknownID(), series

### Community 128 - "How to add a metric id"
Cohesion: 0.14
Nodes (27): How to add a metric id, TestOperationsDocNamesEveryMetricAndReason(), labelsFor(), recordAll(), TestEveryDefinitionIsRegistered(), TestLabelValueListsGolden(), AllProbeKinds(), labelValues() (+19 more)

### Community 129 - "checkConfigRun"
Cohesion: 0.29
Nodes (9): checkConfigRun(), fileEnv(), redirect(), TestCheckConfigDefaultsToTheImagePath(), TestCheckConfigOutputWriteFailureExitsOne(), TestCheckConfigReportsEveryProblemAndExitsOne(), TestCheckConfigUnreadableFileAndBadCommandLine(), TestCheckConfigWithFiles() (+1 more)

### Community 131 - "Script"
Cohesion: 0.14
Nodes (14): controller, controlRequest, controlVPN, Redundancy, TestRedundancyReplies(), AllLocalStatuses(), Bool(), Enum() (+6 more)

### Community 132 - "NewRecorder"
Cohesion: 0.22
Nodes (9): NewRecorder(), TestRecorderAddWithBadLabelsIsNotCounted(), TestRecorderCalls(), TestRecorderConcurrentUse(), TestRecorderCounters(), TestRecorderGauges(), TestRecorderHistograms(), TestRecorderInvalidCallsAreNotCounted() (+1 more)

### Community 133 - "counting"
Cohesion: 0.22
Nodes (5): counting, statusSource, TestCountingTalliesOnlyRouteTargetChanges(), newCounting(), panicRecorder

### Community 134 - "health_test.go"
Cohesion: 0.29
Nodes (11): Health, healthRig, Healthcheck(), osGet(), readyURL(), newHealthRig(), TestHealthcheckAsksReadyzOnTheAdminAddress(), TestHealthcheckFailures() (+3 more)

### Community 137 - "Operations"
Cohesion: 0.25
Nodes (7): Logs, Operations, Reload, Shutdown, Start, self-checks and stop, /status, The admin endpoint

### Community 138 - "credStore"
Cohesion: 0.52
Nodes (3): newCredStore(), credHash, credStore

### Community 139 - "Config"
Cohesion: 0.11
Nodes (12): AdminSpec, Figures, ReloadSpec, ShutdownSpec, probeSettings(), proxySettings(), stateSettings(), reachable() (+4 more)

### Community 140 - "DialErrorReason"
Cohesion: 0.40
Nodes (3): dialErrorReason(), TestDialErrorReason(), DialErrorReason

### Community 141 - "Logging"
Cohesion: 0.07
Nodes (16): clockHandler, LogConfig, Logging, Startup, LogSpec, checkConnections(), newHandler(), NewLogging() (+8 more)

### Community 143 - "Server"
Cohesion: 0.29
Nodes (4): pprofHandler(), writeJSON(), abort(), respond()

### Community 145 - "TestPeekStandardLibraryParsing"
Cohesion: 0.60
Nodes (6): peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing()

### Community 152 - "RoleFromText"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

### Community 155 - "fileOps"
Cohesion: 0.28
Nodes (7): fileOps, osFileOps(), readBounded(), ReadFile(), opsFor(), TestReadBoundedRefusals(), TestReadFileOnTheRealFileSystem()

### Community 157 - "TestPlainReplacementAcceptsPlaceholders"
Cohesion: 0.50
Nodes (4): addressReplacement(), hostReplacement(), plainReplacement(), TestPlainReplacementAcceptsPlaceholders()

### Community 159 - "TestSettingsEnumTexts"
Cohesion: 0.18
Nodes (6): AllFdChecks(), AllProtocols(), AllSNIActions(), TestSettingsEnumTexts(), FdCheck, Protocol

### Community 160 - "labcapture/store_test.go"
Cohesion: 0.70
Nodes (4): repeatStep, driveRepeat(), TestRepeatEndsWhenASlowRunPassesTheEnd(), TestRepeatNumbersARunByItsTickAndDropsTheTicksOfASlowRun()

### Community 167 - "NewRegistry"
Cohesion: 0.50
Nodes (3): NewRegistry(), TestNewRegistryChecksItsOptions(), RegistryOptions

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 675 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **29 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `instance` connect `instance` to `counting`, `4. Control plane`, `Operations`, `Logging`, `Registry`, `control.go`, `model.StatusHeader`, `Boundaries`, `Handler`, `NewRegistry`, `probe.Prober`, `.commitReload`, `model.ListenerSpec`, `WO-03 Shared model, validation gate, secret type`, `TestEnumTexts`, `proxy.Listener`, `reloader`, `bytes.Buffer`, `Listen`, `newRig`, `Deps`, `net.Conn`?**
  _High betweenness centrality (0.049) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.08 - nodes in this community are weakly interconnected._
- **Why does `pathRig` connect `net.TCPConn` to `testing.T`, `DialErrorReason`, `proxy.RouteTables`, `github.com/hafio/solace-proxy/internal/testkit.FakeClock`, `Registry`, `control.go`, `model.StatusHeader`, `Handler`, `proxy/registry_test.go`, `SiteName`, `net/netip.Addr`, `newPathRig`, `proxy.Listener`, `bytes.Buffer`, `Listen`, `Backend`, `AllRejectReasons`, `net.Conn`, `model.DialSpec`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.02115372544096416 - nodes in this community are weakly interconnected._
- **Why does `env` connect `env` to `testing.T`, `proxy/registry_test.go`, `requestResult`, `github.com/hafio/solace-proxy/internal/model.RoundResult`, `net/netip.Addr`, `probe.Prober`, `github.com/hafio/solace-proxy/internal/testkit.FakeClock`, `Registry`, `control.go`, `github.com/hafio/solace-proxy/internal/model.Snapshot`, `bytes.Buffer`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05405405405405406 - nodes in this community are weakly interconnected._