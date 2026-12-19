# Graph Report - solace-proxy  (2026-12-20)

## Corpus Check
- 120 files · ~202,163 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 15 file(s) not represented in the graph (top: (none) 15)

## Summary
- 1740 nodes · 5709 edges · 76 communities (67 shown, 9 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 986 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `80cc0205`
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
- Design
- updates
- asNet
- Facts the design rests on
- solace-proxy -- implementation plan
- Lab spike (LAB-01)
- setBothLegs
- The licence of solace-proxy
- outputs
- solace-proxy -- project conventions
- README.md
- github.com/hafio/solace-proxy
- file_test.go
- testkit.Recorder
- time.Duration
- net_test.go
- control.go
- archtest_test.go
- sniRoute
- Dial
- Snapshot
- time.Time
- Boundaries
- 4. Control plane
- RouteOutcome
- NewInitialSnapshot
- testkit.FakeClock
- t0
- tag.yml
- testkit/clock_test.go
- registry_test.go
- image
- Target
- 6. Data plane
- Error
- relay_test.go
- steps
- binaries
- jobs
- proxy/registry_test.go
- AllVerdicts
- TestEnumTexts
- NewError
- registry.go
- Node
- StatusHeader
- fakebroker/main_test.go
- grammars
- Boundaries
- config
- RouteTables
- start
- testing.T
- Backend
- model.NodeID
- RefusalReason
- time.Time
- RouteTable
- Listen
- TestSettingsEnumTexts
- wantErr
- TestPeekRecorder
- solace-proxy/main_test.go
- rig
- fakeTB
- multiFlag

## God Nodes (most connected - your core abstractions)
1. `newRig()` - 41 edges
2. `newRig()` - 36 edges
3. `with` - 33 edges
4. `Snapshot` - 32 edges
5. `newTestRegistry()` - 32 edges
6. `Node` - 30 edges
7. `NewFakeClock()` - 30 edges
8. `newTestRelayer()` - 30 edges
9. `wantErr()` - 29 edges
10. `Registry` - 27 edges

## Surprising Connections (you probably didn't know these)
- `4.9 Snapshot` --references--> `Snapshot`  [INFERRED]
  docs/plan/design.md → internal/model/snapshot.go
- `4.12 Rule map` --references--> `config`  [INFERRED]
  docs/plan/design.md → tools/fakebroker/config.go
- `4. Go standard library (Go 1.27.5 source)` --references--> `ServerName()`  [INFERRED]
  docs/plan/facts.md → internal/validate/names.go
- `Boundaries` --references--> `Peek()`  [INFERRED]
  docs/architecture.md → internal/proxy/peek.go
- `Boundaries` --references--> `RouteTable`  [INFERRED]
  docs/architecture.md → internal/proxy/routes.go

## Import Cycles
- None detected.

## Communities (76 total, 9 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.05
Nodes (42): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase A -- Foundation, Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane (+34 more)

### Community 2 - "How to add a validated field"
Cohesion: 0.22
Nodes (9): Architecture, How to add a validated field, Package map, AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), allowSourceCheck() (+1 more)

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

### Community 8 - "Design"
Cohesion: 0.14
Nodes (13): 10. Security, 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration (+5 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "asNet"
Cohesion: 0.33
Nodes (5): asNet(), TestErrorClassification(), TestResetBeforeHalfCloseIsENOTCONN(), asNet(), TestErrorClassification()

### Community 11 - "Facts the design rests on"
Cohesion: 0.17
Nodes (11): 1. HA activity, 2. Replication (DR), 3. Services, TLS and transport, 4. Go standard library (Go 1.27.5 source), 5. Linux and container runtimes, 5a. Measured on lab brokers, 2026-12-17, 5b. SEMP v1 schema (request and reply XSD, broker 10.26.0), 5c. Documentation research, 2026-12-17 (+3 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "setBothLegs"
Cohesion: 0.15
Nodes (17): KeepAliveConfig(), option(), setBothLegs(), TestSetLegOptionsSetsTheKeepaliveOfTheLeg(), TestSetUserTimeoutRefusesAValueTheKernelCannotTake(), TestSetUserTimeoutRoundsAFractionOfAMillisecondUp(), TestUserTimeoutAutoFollowsTheKeepaliveOfTheLeg(), TestUserTimeoutDefaultIs10000msOnBothLegs() (+9 more)

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.06
Nodes (33): Auth, badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret(), noContent() (+25 more)

### Community 21 - "testkit.Recorder"
Cohesion: 0.07
Nodes (43): How to add a metric id, AllProbeKinds(), labelValues(), CounterDefs(), CounterIDs(), GaugeDefs(), GaugeIDs(), HistogramDefs() (+35 more)

### Community 22 - "time.Duration"
Cohesion: 0.14
Nodes (7): TestKeepaliveUserTimeout(), legUserTimeout(), SetUserTimeout(), DialControl, DialSpec, KeepaliveSpec, systemClock

### Community 23 - "net_test.go"
Cohesion: 0.21
Nodes (12): DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), Accept(), acceptWithin(), Pair(), readFullWithin(), readUntilClosed(), TestDeadlineErrorsOnClosedSockets() (+4 more)

### Community 25 - "archtest_test.go"
Cohesion: 0.12
Nodes (27): checkCase, row, scanResult, How to add a package, The import test, checkCases(), findRoot(), ip() (+19 more)

### Community 26 - "sniRoute"
Cohesion: 0.20
Nodes (16): AllSNIActions(), peekHandHello(), peekHelloExt(), peekSNIEntry(), peekSNIExt(), TestPeekLargestHello(), TestPeekStandardLibraryParsing(), routeTableFor() (+8 more)

### Community 27 - "Dial"
Cohesion: 0.23
Nodes (11): 4.7 Hold and refusal (H7, A2), 9. Admin endpoint, metrics, logs, Announcement(), startBackend(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), Dial() (+3 more)

### Community 28 - "Snapshot"
Cohesion: 0.13
Nodes (14): TestSiteAndVPNViewCloneAreDeep(), CheckView, Episode, SempOutage, SiteEpisode, SiteName, SiteView, Snapshot (+6 more)

### Community 29 - "time.Time"
Cohesion: 0.11
Nodes (15): NewSystemClock(), TestSystemClock(), NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), NewLogLimiter(), TestLogLimiter() (+7 more)

### Community 30 - "Boundaries"
Cohesion: 0.29
Nodes (10): Boundaries, RouteIDs(), TestRouteIDs(), NewRouteTables(), routePlainListener(), TestRouteTablesBuildErrors(), TestRouteTablesFollowRouteIDs(), TestRouteTableSingleRoute() (+2 more)

### Community 31 - "4. Control plane"
Cohesion: 0.18
Nodes (11): 4.10 Data model, 4.11 Consistency checks (R4, R18), 4.12 Rule map, 4.1 Probes, 4.3 Node sample (R8, R11, R12), 4.4 Debounce (R10), 4.5 Site HA resolution (R13 to R15, R17, R26), 4.6 VPN value and slots (dr mode) (+3 more)

### Community 32 - "RouteOutcome"
Cohesion: 0.09
Nodes (12): AllOutcomeKinds(), AllSourceModes(), AllTopologies(), ListenerStatus, ListenerStatusSource, OutcomeKind, RouteCounters, RouteOutcome (+4 more)

### Community 33 - "NewInitialSnapshot"
Cohesion: 0.29
Nodes (6): NewInitialSnapshot(), NewSnapshotHolder(), TestSnapshotHolder(), TestSnapshotHolderConcurrentUse(), TestSnapshotHolderNeverReturnsNil(), SnapshotHolder

### Community 34 - "testkit.FakeClock"
Cohesion: 0.24
Nodes (4): drain(), entry, fakeTicker, fakeTimer

### Community 35 - "t0"
Cohesion: 0.21
Nodes (18): DialOutcome(), RefuseOutcome(), t0(), TestRouteOutcomeAt(), TestRouteOutcomeConstructors(), TestRouteOutcomeDeadlineCause(), TestRouteOutcomeState(), TestVPNResultState() (+10 more)

### Community 36 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 37 - "testkit/clock_test.go"
Cohesion: 0.32
Nodes (14): DefaultStart(), NewFakeClock(), fired(), mustPanic(), TestFakeClockConcurrentUse(), TestFakeClockFiresInDeadlineOrder(), TestFakeClockStartAndAdvance(), TestFakeClockStopDiscardsAWaitingValue() (+6 more)

### Community 38 - "registry_test.go"
Cohesion: 0.25
Nodes (13): Key(), New(), samples(), TestEveryRuleHasASample(), TestOptional(), TestRegistriesAreIndependent(), TestRegistryDesignMessages(), TestRegistryKeysAreSortedAndNormalized() (+5 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "Target"
Cohesion: 0.20
Nodes (7): AllSlots(), DefaultTarget(), TestSlot(), TestTarget(), Selector, Slot, Target

### Community 41 - "6. Data plane"
Cohesion: 0.25
Nodes (8): 6.1 Connection path, 6.2 Listeners and accept, 6.3 SNI peek, 6.4 Dial and relay, 6.5 Registry and limits, 6.6 What the operator must know, 6.7 Transparent mode (H15), 6. Data plane

### Community 43 - "relay_test.go"
Cohesion: 0.09
Nodes (68): abort(), attached(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern(), read() (+60 more)

### Community 44 - "steps"
Cohesion: 0.39
Nodes (9): steps, steps, steps, steps, id, if, name, run (+1 more)

### Community 45 - "binaries"
Cohesion: 0.25
Nodes (8): if, needs, runs-on, strategy, binaries, target, fail-fast, matrix

### Community 46 - "jobs"
Cohesion: 0.25
Nodes (8): needs, uses, jobs, gates, release, if, needs, runs-on

### Community 47 - "proxy/registry_test.go"
Cohesion: 0.06
Nodes (57): syncBuffer, awaitArmed(), dueAt(), listenerLimit(), NewRegistry(), reserve(), SourceKey(), admit() (+49 more)

### Community 48 - "AllVerdicts"
Cohesion: 0.14
Nodes (10): AllVerdicts(), AllVPNValues(), lowerHyphen(), TestVerdictLabel(), TestVPNValueLabel(), valueLabels(), verdictLabels(), Verdict (+2 more)

### Community 50 - "TestEnumTexts"
Cohesion: 0.08
Nodes (16): AllByteDirections(), AllConnectionResults(), AllCrossChecks(), AllNodeRoles(), AllReadingKinds(), AllSiteResultKinds(), AllSNIPeekResults(), RoleFromText() (+8 more)

### Community 51 - "NewError"
Cohesion: 0.14
Nodes (27): cleanField(), echoName(), echoSafe(), isDigit(), isLower(), isUpper(), NewError(), newNameError() (+19 more)

### Community 52 - "registry.go"
Cohesion: 0.26
Nodes (11): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), Check (+3 more)

### Community 53 - "Node"
Cohesion: 0.05
Nodes (47): controller, controlRequest, controlVPN, CookieShape, Counts, Failure, Node, Paging (+39 more)

### Community 54 - "StatusHeader"
Cohesion: 0.09
Nodes (15): 11. Module boundaries and style, AllModes(), AllReloadResults(), Dialer, HeartbeatSource, LogLimiter, Mode, Readiness (+7 more)

### Community 55 - "fakebroker/main_test.go"
Cohesion: 0.33
Nodes (10): ctlDo(), httpDo(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost(), TestControlRejects() (+2 more)

### Community 56 - "grammars"
Cohesion: 0.11
Nodes (26): errOf(), grammars(), SiteName(), Bool(), Duration(), Enum(), fmtDuration(), Int() (+18 more)

### Community 57 - "Boundaries"
Cohesion: 0.14
Nodes (25): SNIText(), TestSNIText(), FuzzPeek(), peekSeedHello(), TestPeekSeedHello(), Peek(), peekCheck(), peekCheckFixture() (+17 more)

### Community 58 - "config"
Cohesion: 0.29
Nodes (10): backendSpec, config, nodeSpec, BindAddr(), TestBindAddr(), Name(), bindCheck(), parseBackend() (+2 more)

### Community 59 - "RouteTables"
Cohesion: 0.36
Nodes (5): NewRouteTableStore(), routeTablesOrEmpty(), TestRouteTableStore(), RouteTables, RouteTableStore

### Community 60 - "start"
Cohesion: 0.11
Nodes (20): SelfSignedCert(), TestNewRedundancyF_M4(), TestRedundancyReplies(), DefaultScript(), NewRedundancy(), TestSelfSignedCert(), parseFlags(), main() (+12 more)

### Community 61 - "testing.T"
Cohesion: 0.09
Nodes (47): reply, TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestOutOfRangeStatusAnswers500(), TestPagingLimitCookies(), TestRequestRecordKeepsNoCredential() (+39 more)

### Community 62 - "Backend"
Cohesion: 0.15
Nodes (8): Backend, BackendMode, countListener, BackendModes(), NewBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart(), TestBackendModesList()

### Community 63 - "model.NodeID"
Cohesion: 0.07
Nodes (24): 16. Engineering defaults chosen by the agent, 4.2 Probe rounds, AllProbeResults(), AllSamples(), FailureClasses(), TestProbeResultIsFailure(), TestNodeViewCloneIsDeep(), TestNodeViewID() (+16 more)

### Community 64 - "RefusalReason"
Cohesion: 0.08
Nodes (24): checkEnum(), AllDialErrorReasons(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid(), TestStateTexts() (+16 more)

### Community 65 - "time.Time"
Cohesion: 0.13
Nodes (5): deadWriter, Round, systemTicker, systemTimer, peekScriptConn

### Community 66 - "RouteTable"
Cohesion: 0.18
Nodes (8): newRouteTable(), sniIsLabel(), sniLower(), sniPolicyDecision(), TestSNILower(), RouteDecision, RouteRef, RouteTable

### Community 67 - "Listen"
Cohesion: 0.16
Nodes (22): TestDefaultScriptRequiresAuth(), TestDelayOnADeadConnectionEnds(), TestReadTimeoutDoesNotCancelADelay(), TestStartAfterClose(), New(), TestCloseBeforeStart(), TestHangWithoutHijack(), TestRequestLogIsBounded() (+14 more)

### Community 69 - "TestSettingsEnumTexts"
Cohesion: 0.12
Nodes (13): AllFdChecks(), AllLogConnections(), AllProtocols(), AllSempSchemes(), TestSettingsEnumTexts(), FdCheck, LimitsSpec, LogConnections (+5 more)

### Community 70 - "wantErr"
Cohesion: 0.18
Nodes (16): hostileValues(), wantErr(), wantHidden(), TestHostileInputInFieldPath(), TestHostileInputInLists(), TestHostileInputIsRefusedByEveryGrammar(), TestHost(), TestName() (+8 more)

### Community 71 - "TestPeekRecorder"
Cohesion: 0.24
Nodes (3): TestPeekRecorder(), addrConn, peekRecorder

### Community 72 - "solace-proxy/main_test.go"
Cohesion: 0.14
Nodes (17): complain(), execute(), main(), printLine(), runArgs(), TestDefaultLinkTimeValues(), TestDiagnosticWriteFailureKeepsExitCode(), TestNoCommandAndUnknownCommandExitTwo() (+9 more)

### Community 73 - "rig"
Cohesion: 0.22
Nodes (5): result, rig, rawClient(), TestHeaderPadding(), TestRawBody()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 348 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **9 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Node` connect `Node` to `Listen`, `rig`, `proxy/registry_test.go`, `time.Duration`, `control.go`, `start`, `time.Time`, `Backend`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `Design` connect `Design` to `6. Data plane`, `StatusHeader`, `Dial`, `model.NodeID`, `4. Control plane`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.046511627906976744 - nodes in this community are weakly interconnected._
- **Why does `11. Module boundaries and style` connect `StatusHeader` to `RouteOutcome`, `TestSettingsEnumTexts`, `solace-proxy/main_test.go`, `Design`, `time.Duration`, `config`, `time.Time`, `Boundaries`, `model.NodeID`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05555555555555555 - nodes in this community are weakly interconnected._