# Graph Report - solace-proxy  (2026-12-20)

## Corpus Check
- 171 files · ~279,970 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: (none) 15)

## Summary
- 2519 nodes · 10534 edges · 107 communities (91 shown, 16 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1725 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `73b74294`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- env
- Work orders
- How to add a validated field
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
- NewRecorder
- time.Duration
- Registry
- control.go
- archtest_test.go
- Boundaries
- runner
- VPNName
- Handler
- env
- Prober
- ListenerSpec
- net.TCPConn
- Listener
- t0
- tag.yml
- NewFakeClock
- registry_test.go
- image
- SiteName
- NodeSpec
- Error
- relay_test.go
- steps
- binaries
- jobs
- .allowSource
- .Handle
- SetLegOptions
- model.Activity
- NewError
- registry.go
- fakebroker.Node
- scenarios_dr_test.go
- Stopper
- grammars
- Boundaries
- config.go
- TestR23
- stackFor
- testing.T
- Secret
- model.NodeView
- RefusalReason
- write
- RouteTable
- Listen
- model.Clock
- net.Conn
- wantErr
- scenarios_ha_test.go
- solace-proxy/main_test.go
- execResult
- TestEnumTexts
- Design
- fakeTB
- model.Snapshot
- model.NodeID
- Store
- newPathRig
- time.Time
- connectError
- resolveError
- tlsError
- Script
- Listen
- fixture
- 6. Data plane
- logBuffer
- creds.go
- beatSignal
- Backend
- net.Conn
- start
- peekScriptConn
- Pair
- .plan
- fakebroker/reply.go
- NewInitialSnapshot
- TestPeekRecorder
- TestSettingsEnumTexts
- vpnSet
- lockedBuffer
- attached

## God Nodes (most connected - your core abstractions)
1. `newPathRig()` - 63 edges
2. `newEnv()` - 59 edges
3. `haSteady()` - 51 edges
4. `Store` - 43 edges
5. `newRig()` - 41 edges
6. `NewFakeClock()` - 40 edges
7. `newFixture()` - 36 edges
8. `newRig()` - 36 edges
9. `dr11()` - 34 edges
10. `SiteName` - 34 edges

## Surprising Connections (you probably didn't know these)
- `What the store keeps` --references--> `SelectionOf()`  [INFERRED]
  docs/architecture.md → internal/state/slots.go
- `How to change a rule` --references--> `TestStoreInvariants()`  [INFERRED]
  docs/architecture.md → internal/state/store_test.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `4. Go standard library (Go 1.27.5 source)` --references--> `ServerName()`  [INFERRED]
  docs/plan/facts.md → internal/validate/names.go
- `One round` --references--> `StepCheck()`  [INFERRED]
  docs/architecture.md → internal/state/checks.go

## Import Cycles
- None detected.

## Communities (107 total, 16 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.05
Nodes (42): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase A -- Foundation, Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane (+34 more)

### Community 2 - "How to add a validated field"
Cohesion: 0.29
Nodes (7): AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), TestBindAddr(), allowSourceCheck(), allowSourcesCheck()

### Community 3 - "3. The rules"
Cohesion: 0.06
Nodes (35): 1. Purpose and how to read it, 2.1 The requests, 2.2 What each request tells, per kind of node, 2.3 Role reading: `local-status` only (decided), 2.4 The four-way picture, 2.5 The measurements (M1 to M11), 2. The signals, 3.1 Terms (+27 more)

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
Cohesion: 0.16
Nodes (16): 16. Engineering defaults chosen by the agent, 4.10 Data model, 4.11 Consistency checks (R4, R18), 4.12 Rule map, 4.1 Probes, 4.2 Probe rounds, 4.3 Node sample (R8, R11, R12), 4.4 Debounce (R10) (+8 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "asNet"
Cohesion: 0.27
Nodes (7): asNet(), TestErrorClassification(), TestIsRefusedIsECONNREFUSED(), TestResetBeforeHalfCloseIsENOTCONN(), asNet(), TestErrorClassification(), TestIsRefusedIsWSAECONNREFUSED()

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
Cohesion: 0.05
Nodes (79): TestNewRedundancyF_M4(), DefaultScript(), NewRedundancy(), NewVPN(), TestNodeID(), TestNodeIDKeysAMap(), TestRouteIDString(), TestHistogramBuckets() (+71 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.13
Nodes (20): badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret(), noContent(), TestErrorFormat() (+12 more)

### Community 21 - "NewRecorder"
Cohesion: 0.06
Nodes (40): How to add a metric id, AllByteDirections(), AllProbeKinds(), AllReloadResults(), AllSNIPeekResults(), labelValues(), CounterDefs(), CounterIDs() (+32 more)

### Community 22 - "time.Duration"
Cohesion: 0.05
Nodes (55): TestKeepaliveUserTimeout(), awaitArmed(), nextAcceptBackoff(), TestNextAcceptBackoff(), dueAt(), admit(), ask(), checkCloses() (+47 more)

### Community 23 - "Registry"
Cohesion: 0.10
Nodes (12): newFakeResolver(), dialOrder(), addrs(), TestDialOrderPutsTheLastGoodAddressFirst(), listenerLimit(), addrCache, fakeResolver, Admission (+4 more)

### Community 24 - "control.go"
Cohesion: 0.20
Nodes (5): stringEnum, deadlineError, denyAll, nodeChanged, stateKey

### Community 25 - "archtest_test.go"
Cohesion: 0.11
Nodes (27): checkCase, row, scanResult, How to add a package, The import test, checkCases(), findRoot(), ip() (+19 more)

### Community 26 - "Boundaries"
Cohesion: 0.19
Nodes (21): peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing(), NewRouteTables(), NewRouteTableStore() (+13 more)

### Community 27 - "runner"
Cohesion: 0.11
Nodes (17): AllModes(), TestStaleEndEventsAreIgnored(), kindIndex(), kinds(), newRunner(), TestR3RequestEndingAtATickHasEnded(), TestSchedulerSkipsMissedTicks(), Mode (+9 more)

### Community 28 - "VPNName"
Cohesion: 0.13
Nodes (31): AllCrossChecks(), Escalates(), JudgeAbsent(), JudgeActiveVPNNotUp(), JudgeInactiveVPNUp(), JudgeSameRole(), JudgeSiteTwoNodesUp(), StepCheck() (+23 more)

### Community 29 - "Handler"
Cohesion: 0.10
Nodes (10): NewHandler(), TestNewHandlerRejectsMissingDependencies(), reserve(), countBeat, dialRequest, Handler, HandlerOptions, nodeDial (+2 more)

### Community 30 - "env"
Cohesion: 0.11
Nodes (9): AllSempSchemes(), TestR6BackoffEnds(), newTLSConfig(), NodeSpec, ProbeSpec, SempSpec, env, nodeClient (+1 more)

### Community 31 - "Prober"
Cohesion: 0.13
Nodes (13): loadCAPool(), lookup(), stateOf(), TestCAFileIsADirectory(), timedOut(), withDeadline(), TestCAFileErrors(), Resolver (+5 more)

### Community 32 - "ListenerSpec"
Cohesion: 0.10
Nodes (14): Architecture, Package map, 11. Module boundaries and style, AllSourceModes(), TestListenerSpecPortFor(), BuildInfo, ListenerSpec, Protocol (+6 more)

### Community 33 - "net.TCPConn"
Cohesion: 0.12
Nodes (12): tcp(), TestRejectResetsCountsAndLogs(), streamCopy(), receive(), legUserTimeout(), setTCPOption(), SetUserTimeout(), TestSetUserTimeoutReportsASocketItCannotReach() (+4 more)

### Community 34 - "Listener"
Cohesion: 0.18
Nodes (19): StartListener(), closeWithin(), listenerOptions(), newFakeSocket(), newServed(), startTestListener(), TestListenerBacksOffOnAcceptErrors(), TestListenerCloseEndsABackoffWait() (+11 more)

### Community 35 - "t0"
Cohesion: 0.22
Nodes (18): RefuseOutcome(), t0(), TestRouteOutcomeAt(), TestRouteOutcomeConstructors(), TestRouteOutcomeDeadlineCause(), TestVPNResultState(), NewSnapshot(), a1() (+10 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "NewFakeClock"
Cohesion: 0.09
Nodes (37): SelfSignedCert(), TestDelayOnADeadConnectionEnds(), New(), TestCloseBeforeStart(), TestHangWithoutHijack(), TestRequestLogIsBounded(), TestNodeServesTLS(), TestSelfSignedCert() (+29 more)

### Community 38 - "registry_test.go"
Cohesion: 0.24
Nodes (14): How to add a validated field, Key(), New(), samples(), TestEveryRuleHasASample(), TestOptional(), TestRegistriesAreIndependent(), TestRegistryDesignMessages() (+6 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "SiteName"
Cohesion: 0.11
Nodes (35): One round, AllSlots(), DefaultTarget(), TestSlot(), TestTarget(), ApplyStarting(), dial(), Earliest() (+27 more)

### Community 41 - "NodeSpec"
Cohesion: 0.15
Nodes (15): TestNodeViewID(), BrokerText(), TestBrokerText(), checkCookie(), cookieLeaf(), TestSmallTypesAndErrors(), newFailure(), parseFailure() (+7 more)

### Community 43 - "relay_test.go"
Cohesion: 0.25
Nodes (38): abort(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern(), result(), startRelay() (+30 more)

### Community 44 - "steps"
Cohesion: 0.39
Nodes (9): steps, steps, steps, steps, id, if, name, run (+1 more)

### Community 45 - "binaries"
Cohesion: 0.25
Nodes (8): if, needs, runs-on, strategy, binaries, target, fail-fast, matrix

### Community 46 - "jobs"
Cohesion: 0.25
Nodes (8): needs, uses, jobs, gates, release, if, needs, runs-on

### Community 47 - ".allowSource"
Cohesion: 0.33
Nodes (5): sourceAllowed(), TestSourceAllowed(), TestSourceAllowedUnreadablePeer(), SourceKey(), TestSourceKeyUnmapsAndDropsTheZone()

### Community 48 - ".Handle"
Cohesion: 0.12
Nodes (12): AllLogConnections(), rejectLevel(), resetConn(), sniAttr(), TestRejectLevel(), TestSNIAttr(), LogConnections, closeLine (+4 more)

### Community 49 - "SetLegOptions"
Cohesion: 0.18
Nodes (15): option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake(), TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(), TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg(), TestUserTimeoutDefaultIs10000msOnBothLegs(), TestUserTimeoutZeroLeavesTheOptionUnset() (+7 more)

### Community 51 - "NewError"
Cohesion: 0.12
Nodes (29): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError(), newNameError() (+21 more)

### Community 52 - "registry.go"
Cohesion: 0.22
Nodes (13): bindCheck(), buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile() (+5 more)

### Community 53 - "fakebroker.Node"
Cohesion: 0.24
Nodes (6): Counts, Request, abort(), newRequest(), respond(), executeResult()

### Community 54 - "scenarios_dr_test.go"
Cohesion: 0.07
Nodes (62): defaultProbes(), dr11Settings(), dr21Settings(), dr22Settings(), drSettings(), haSettings(), newFixture(), node() (+54 more)

### Community 55 - "Stopper"
Cohesion: 0.12
Nodes (18): closeFailed(), TestCloseFailed(), startStoppable(), AllCloseReasons(), NewRelayer(), stopReads(), TestCloseReasonsAreDistinctWords(), TestNewRelayerChecksItsOptions() (+10 more)

### Community 56 - "grammars"
Cohesion: 0.13
Nodes (20): Bool(), Duration(), Enum(), fmtDuration(), Int(), intValue(), Port(), portValue() (+12 more)

### Community 57 - "Boundaries"
Cohesion: 0.12
Nodes (26): Boundaries, cutText(), SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek() (+18 more)

### Community 58 - "config.go"
Cohesion: 0.19
Nodes (14): backendSpec, config, multiFlag, nodeSpec, BindAddr(), Name(), parseBackend(), parseFlags() (+6 more)

### Community 59 - "TestR23"
Cohesion: 0.32
Nodes (15): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), TestR13Rule1FreshAnswers(), TestR12OneNodeSite(), TestR15Standby() (+7 more)

### Community 60 - "stackFor"
Cohesion: 0.29
Nodes (11): Announcement(), ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost() (+3 more)

### Community 61 - "testing.T"
Cohesion: 0.07
Nodes (43): result, rig, rawClient(), TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestDefaultScriptRequiresAuth(), TestGzipReply() (+35 more)

### Community 62 - "Secret"
Cohesion: 0.13
Nodes (11): New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), TestSecretZeroValue(), embeds (+3 more)

### Community 63 - "model.NodeView"
Cohesion: 0.08
Nodes (37): AllSamples(), AllVerdicts(), lowerHyphen(), RoleFromText(), TestRoleFromText(), TestVerdictLabel(), verdictLabels(), TestNodeViewCloneIsDeep() (+29 more)

### Community 64 - "RefusalReason"
Cohesion: 0.13
Nodes (11): checkEnum(), TestRouteOutcomeState(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid(), TestStateTexts() (+3 more)

### Community 65 - "write"
Cohesion: 0.32
Nodes (12): hello(), sniListener(), TestCloseCountsBytesAndLogs(), TestConcurrentConnectionsEachRelayAndRelease(), TestEveryCapResetsAndCounts(), TestIdleLongerThanPeekTimeoutStillRelays(), TestPeekTimeoutAndHandshakeTimeout(), TestSlowSendersOnOneListenerLeaveAnotherAccepting() (+4 more)

### Community 66 - "RouteTable"
Cohesion: 0.10
Nodes (13): AllTopologies(), listenerSettings(), newRouteTable(), routeTablesOrEmpty(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower() (+5 more)

### Community 67 - "Listen"
Cohesion: 0.16
Nodes (20): TestStartAfterClose(), TestTLSNodeConnectRefused(), TestR5Connect(), TestDialerDialsWithTheSpec(), TestListenReportsABindFailure(), Accept(), acceptWithin(), Addr() (+12 more)

### Community 68 - "model.Clock"
Cohesion: 0.09
Nodes (16): NewSystemClock(), TestSystemClock(), NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), NewLogLimiter(), TestLogLimiter() (+8 more)

### Community 69 - "net.Conn"
Cohesion: 0.26
Nodes (7): NewDialer(), newScriptDialer(), DialControl, Dialer, DialSpec, netDialer, scriptDialer

### Community 70 - "wantErr"
Cohesion: 0.15
Nodes (20): errOf(), grammars(), hostileValues(), wantErr(), wantHidden(), TestHostileInputInLists(), TestHostileInputIsRefusedByEveryGrammar(), TestHost() (+12 more)

### Community 71 - "scenarios_ha_test.go"
Cohesion: 0.07
Nodes (51): TestR17MateView(), TestR24Deadlines(), TestR6RejectedCredentials(), ha(), haSteady(), TestSC10FailedNodeReturnsAsStandby(), TestSC11BothNodesDown(), TestSC12BothNodesReportActive() (+43 more)

### Community 72 - "solace-proxy/main_test.go"
Cohesion: 0.14
Nodes (16): complain(), execute(), main(), printLine(), runArgs(), TestDefaultLinkTimeValues(), TestDiagnosticWriteFailureKeepsExitCode(), TestNoCommandAndUnknownCommandExitTwo() (+8 more)

### Community 73 - "execResult"
Cohesion: 0.22
Nodes (9): reply, execResult, p1Doc, p2aDoc, redundancyXML, replyDoc, routerStatus, vpnListXML (+1 more)

### Community 74 - "TestEnumTexts"
Cohesion: 0.13
Nodes (13): AllNodeRoles(), AllOutcomeKinds(), AllProbeResults(), AllReadingKinds(), AllSiteResultKinds(), FailureClasses(), TestEnumTexts(), TestProbeResultIsFailure() (+5 more)

### Community 75 - "Design"
Cohesion: 0.15
Nodes (12): 10. Security, 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration (+4 more)

### Community 77 - "model.Snapshot"
Cohesion: 0.06
Nodes (16): Checks, logs and metrics, Driving the store, How to change a rule, Reload, The state machine (`internal/state`), What the store keeps, OutageOf(), causeRank() (+8 more)

### Community 80 - "model.NodeID"
Cohesion: 0.15
Nodes (5): TestRoundResultNode(), newSinkBuf(), NodeResult, RoundResult, sinkBuf

### Community 81 - "Store"
Cohesion: 0.09
Nodes (22): AllVPNValues(), TestVPNValueLabel(), valueLabels(), TestVPNStatesExcludeRouteOnlyReasons(), RouteIDs(), TestRouteIDs(), AllSiteStates(), AllVPNStates() (+14 more)

### Community 82 - "newPathRig"
Cohesion: 0.11
Nodes (32): DialOutcome(), TestDefaultPeerHookIsTheRemoteAddress(), TestEmptyAllowListAllowsEverySource(), TestReloadAppliesANewAllowListToNewConnectionsOnly(), TestDialFailureResetsAndCountsItsReason(), TestDialOfANodeWithoutAddressFails(), TestDialRefusedByTheNode(), TestDialStopsAtTheHandshakeDeadline() (+24 more)

### Community 83 - "time.Time"
Cohesion: 0.14
Nodes (20): deadWriter, TestSiteAndVPNViewCloneAreDeep(), episodeConflict(), episodeQuiet(), heldNode(), LowerEnd(), NextPrevious(), ResolveSite() (+12 more)

### Community 87 - "Script"
Cohesion: 0.15
Nodes (11): CookieShape, Failure, Paging, Redundancy, Script, VPN, pageLayout(), CookieShapes() (+3 more)

### Community 88 - "Listen"
Cohesion: 0.40
Nodes (3): Listen(), KeepAliveConfig(), TestKeepAliveConfigCarriesTheLeg()

### Community 89 - "fixture"
Cohesion: 0.16
Nodes (9): hasLog(), orDash(), pairText(), parseResult(), siteKey(), checkInvariants(), fixture, nodeIn (+1 more)

### Community 90 - "6. Data plane"
Cohesion: 0.25
Nodes (8): 6.1 Connection path, 6.2 Listeners and accept, 6.3 SNI peek, 6.4 Dial and relay, 6.5 Registry and limits, 6.6 What the operator must know, 6.7 Transparent mode (H15), 6. Data plane

### Community 92 - "creds.go"
Cohesion: 0.43
Nodes (3): newCredStore(), credHash, credStore

### Community 94 - "Backend"
Cohesion: 0.18
Nodes (8): Backend, BackendMode, BackendModes(), NewBackend(), startBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart(), TestBackendModesList()

### Community 95 - "net.Conn"
Cohesion: 0.17
Nodes (6): countListener, DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), acceptResult, fakeSocket, peekTeeConn

### Community 96 - "start"
Cohesion: 0.17
Nodes (12): Auth, stack, credentialOK(), TestCredentialAlwaysComparesBoth(), main(), run(), runUntil(), say() (+4 more)

### Community 98 - "Pair"
Cohesion: 0.23
Nodes (14): TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), Dial(), Pair(), ReadFull(), readFullWithin(), readUntilClosed() (+6 more)

### Community 99 - ".plan"
Cohesion: 0.22
Nodes (9): controller, controlRequest, controlVPN, AllLocalStatuses(), LocalStatus, newController(), planVPN(), reply() (+1 more)

### Community 100 - "fakebroker/reply.go"
Cohesion: 0.35
Nodes (11): boolText(), cookieXML(), elem(), esc(), executeOK(), goodCookie(), redundancyReply(), router() (+3 more)

### Community 101 - "NewInitialSnapshot"
Cohesion: 0.29
Nodes (5): NewInitialSnapshot(), NewSnapshotHolder(), TestSnapshotHolder(), TestSnapshotHolderConcurrentUse(), TestSnapshotHolderNeverReturnsNil()

### Community 103 - "TestSettingsEnumTexts"
Cohesion: 0.22
Nodes (5): AllFdChecks(), AllProtocols(), AllSNIActions(), TestSettingsEnumTexts(), FdCheck

### Community 104 - "vpnSet"
Cohesion: 0.40
Nodes (5): TestDuplicateNodeAndVPNInSettings(), newVPNAcc(), newVPNSet(), vpnAcc, vpnSet

### Community 106 - "attached"
Cohesion: 0.67
Nodes (3): attached(), NewStopper(), TestStopBeforeSetUpstreamReachesTheUpstreamLeg()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 384 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **16 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `env` connect `env` to `lockedBuffer`, `model.Snapshot`, `testing.T`, `model.NodeID`, `time.Duration`, `Registry`, `control.go`, `Handler`, `Prober`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `4. Control plane` connect `4. Control plane` to `Design`?**
  _High betweenness centrality (0.020) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.046511627906976744 - nodes in this community are weakly interconnected._
- **Why does `pathRig` connect `net.TCPConn` to `RefusalReason`, `write`, `Listen`, `net.Conn`, `NewInitialSnapshot`, `testing.T`, `newPathRig`, `time.Time`, `NewRecorder`, `time.Duration`, `Registry`, `control.go`, `Backend`, `logBuffer`, `Handler`, `env`, `net.Conn`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05555555555555555 - nodes in this community are weakly interconnected._