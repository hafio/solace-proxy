# Graph Report - solace-proxy  (2026-12-19)

## Corpus Check
- 114 files · ~186,708 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 6 file(s) not represented in the graph (top: (none) 6)

## Summary
- 1602 nodes · 5035 edges · 80 communities (70 shown, 10 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 857 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `324cb2b6`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- env
- Work orders
- solace-proxy/main_test.go
- 3. The rules
- dev.ps1
- dev.sh
- steps
- with
- Design
- updates
- grammars
- Facts the design rests on
- solace-proxy -- implementation plan
- Lab spike (LAB-01)
- tag.yml
- The licence of solace-proxy
- outputs
- solace-proxy -- project conventions
- README.md
- github.com/hafio/solace-proxy
- file_test.go
- Recorder
- FakeClock
- net_test.go
- control.go
- archtest_test.go
- settings.go
- wantErr
- records.go
- Heartbeat
- time.Time
- reasons_test.go
- RouteOutcome
- Snapshot
- testing.T
- t0
- TestEnumTexts
- testkit/clock_test.go
- registry_test.go
- image
- Target
- Secret
- Node
- relay_test.go
- steps
- binaries
- jobs
- proxy/registry_test.go
- AllVerdicts
- ListenerStatus
- ProbeResult
- NewError
- registry.go
- AllActivities
- StatusHeader
- fakebroker/main_test.go
- How to add a validated field
- 11. Module boundaries and style
- config
- time.Duration
- start
- go_pkg_strconv
- Backend
- model.NodeID
- RefusalReason
- net_test.go
- AllSNIPeekResults
- rig
- Error
- backend_test.go
- NewHeartbeat
- stack
- SnapshotData
- SelfSignedCert
- asNet
- NodeRole
- multiFlag
- AllConnectionResults
- AllCrossChecks
- SiteResultKind

## God Nodes (most connected - your core abstractions)
1. `newRig()` - 36 edges
2. `with` - 33 edges
3. `Snapshot` - 32 edges
4. `newRig()` - 31 edges
5. `Node` - 30 edges
6. `wantErr()` - 29 edges
7. `NewFakeClock()` - 29 edges
8. `newTestRegistry()` - 27 edges
9. `Registry` - 23 edges
10. `TestEnumTexts()` - 23 edges

## Surprising Connections (you probably didn't know these)
- `4.2 Probe rounds` --references--> `RoundResult`  [INFERRED]
  docs/plan/design.md → internal/model/round.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `4.9 Snapshot` --references--> `Snapshot`  [INFERRED]
  docs/plan/design.md → internal/model/snapshot.go
- `Boundaries` --references--> `Backend`  [INFERRED]
  docs/architecture.md → internal/fakebroker/backend.go
- `16. Engineering defaults chosen by the agent` --references--> `direction`  [INFERRED]
  docs/plan/design.md → internal/proxy/relay.go

## Import Cycles
- None detected.

## Communities (80 total, 10 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.05
Nodes (42): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase A -- Foundation, Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane (+34 more)

### Community 2 - "solace-proxy/main_test.go"
Cohesion: 0.12
Nodes (19): complain(), execute(), main(), printLine(), runArgs(), TestDefaultLinkTimeValues(), TestDiagnosticWriteFailureKeepsExitCode(), TestNoCommandAndUnknownCommandExitTwo() (+11 more)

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
Cohesion: 0.06
Nodes (33): 10. Security, 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 1. Principles, 2. Topology and modes, 3. Configuration (+25 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "grammars"
Cohesion: 0.24
Nodes (16): BindAddr(), TestBindAddr(), isDigit(), grammars(), allDigits(), Host(), host(), isHexNumber() (+8 more)

### Community 11 - "Facts the design rests on"
Cohesion: 0.17
Nodes (11): 1. HA activity, 2. Replication (DR), 3. Services, TLS and transport, 4. Go standard library (Go 1.27.5 source), 5. Linux and container runtimes, 5a. Measured on lab brokers, 2026-12-17, 5b. SEMP v1 schema (request and reply XSD, broker 10.26.0), 5c. Documentation research, 2026-12-17 (+3 more)

### Community 12 - "solace-proxy -- implementation plan"
Cohesion: 0.17
Nodes (11): 1. Scope, 2. Decisions taken by the human, 3. Assumptions (stated, not yet confirmed), 4. Architecture at a glance, 5. Phases and work orders, 6. Who does what, 7. Needs a decision, 8. Top risks (+3 more)

### Community 13 - "Lab spike (LAB-01)"
Cohesion: 0.18
Nodes (10): 0. Before starting, 1. Labs, 2. Preparation, 3. Commands, 4. States to capture, 5. Client checks, 6. Answer sheet, 7. Handling the output (+2 more)

### Community 14 - "tag.yml"
Cohesion: 0.22
Nodes (8): concurrency, cancel-in-progress, group, name, on, push, permissions, tags

### Community 15 - "The licence of solace-proxy"
Cohesion: 0.29
Nodes (6): 1. Why not the Business Source License, 2. What it does, 3. The text, 4. What the agent chose, and what a lawyer should check, 5. What it costs, The licence of solace-proxy

### Community 16 - "outputs"
Cohesion: 0.29
Nodes (7): plan, latest, ship_binaries, ship_image, ship_library, outputs, runs-on

### Community 20 - "file_test.go"
Cohesion: 0.13
Nodes (20): badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret(), noContent(), TestErrorFormat() (+12 more)

### Community 21 - "Recorder"
Cohesion: 0.07
Nodes (40): How to add a metric id, AllProbeKinds(), labelValues(), CounterDefs(), CounterIDs(), GaugeDefs(), GaugeIDs(), HistogramDefs() (+32 more)

### Community 22 - "FakeClock"
Cohesion: 0.16
Nodes (7): drain(), systemTicker, systemTimer, entry, FakeClock, fakeTicker, fakeTimer

### Community 23 - "net_test.go"
Cohesion: 0.17
Nodes (24): TestStartAfterClose(), TestNodeServesTLS(), DefaultPeerAddr(), TestDefaultPeerAddrNilConn(), Accept(), acceptWithin(), Addr(), dialWithin() (+16 more)

### Community 24 - "control.go"
Cohesion: 0.16
Nodes (7): BrokerText(), cutText(), SNIText(), TestBrokerText(), TestSNIText(), SnapshotSource, stringEnum

### Community 25 - "archtest_test.go"
Cohesion: 0.11
Nodes (27): checkCase, row, scanResult, How to add a package, The import test, checkCases(), findRoot(), ip() (+19 more)

### Community 26 - "settings.go"
Cohesion: 0.10
Nodes (16): AllFdChecks(), AllLogConnections(), AllProtocols(), AllSempSchemes(), AllSNIActions(), TestSettingsEnumTexts(), FdCheck, LimitsSpec (+8 more)

### Community 27 - "wantErr"
Cohesion: 0.18
Nodes (16): hostileValues(), wantErr(), wantHidden(), TestHostileInputInFieldPath(), TestHostileInputInLists(), TestHostileInputIsRefusedByEveryGrammar(), TestHost(), TestName() (+8 more)

### Community 28 - "records.go"
Cohesion: 0.14
Nodes (11): TestSiteAndVPNViewCloneAreDeep(), CheckView, Episode, SiteName, VPNEpisode, VPNName, VPNResult, VPNSiteValue (+3 more)

### Community 29 - "Heartbeat"
Cohesion: 0.24
Nodes (3): Heartbeat, heartbeat, HeartbeatSource

### Community 30 - "time.Time"
Cohesion: 0.20
Nodes (8): deadWriter, TestRoundResultNode(), NodeResult, P1Outcome, P2aOutcome, Reading, RoundResult, VPNEntry

### Community 31 - "reasons_test.go"
Cohesion: 0.13
Nodes (14): checkEnum(), AllDialErrorReasons(), AllRefusalReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestRefusalReasonValid(), TestStateTexts() (+6 more)

### Community 32 - "RouteOutcome"
Cohesion: 0.29
Nodes (3): RouteCounters, RouteOutcome, RouteStatus

### Community 33 - "Snapshot"
Cohesion: 0.17
Nodes (9): NewInitialSnapshot(), NewSnapshotHolder(), TestSnapshotHolder(), TestSnapshotHolderConcurrentUse(), TestSnapshotHolderNeverReturnsNil(), RouteIndex, RouteView, Snapshot (+1 more)

### Community 34 - "testing.T"
Cohesion: 0.10
Nodes (45): reply, TestBodiesAreMatchedExactly(), TestConnectionsAreCounted(), TestCookiesAreBoundToTheirNode(), TestGzipReply(), TestOutOfRangeStatusAnswers500(), TestPagingLimitCookies(), TestRequestRecordKeepsNoCredential() (+37 more)

### Community 35 - "t0"
Cohesion: 0.25
Nodes (18): DialOutcome(), RefuseOutcome(), t0(), TestRouteOutcomeAt(), TestRouteOutcomeConstructors(), TestRouteOutcomeDeadlineCause(), TestRouteOutcomeState(), TestVPNResultState() (+10 more)

### Community 36 - "TestEnumTexts"
Cohesion: 0.15
Nodes (10): AllByteDirections(), AllOutcomeKinds(), AllReadingKinds(), AllVPNValues(), TestEnumTexts(), TestVPNValueLabel(), valueLabels(), ByteDirection (+2 more)

### Community 37 - "testkit/clock_test.go"
Cohesion: 0.22
Nodes (19): TestDelayOnADeadConnectionEnds(), New(), TestCloseBeforeStart(), TestHangWithoutHijack(), TestRequestLogIsBounded(), DefaultStart(), NewFakeClock(), fired() (+11 more)

### Community 38 - "registry_test.go"
Cohesion: 0.25
Nodes (13): Key(), New(), samples(), TestEveryRuleHasASample(), TestOptional(), TestRegistriesAreIndependent(), TestRegistryDesignMessages(), TestRegistryKeysAreSortedAndNormalized() (+5 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "Target"
Cohesion: 0.20
Nodes (7): AllSlots(), DefaultTarget(), TestSlot(), TestTarget(), Selector, Slot, Target

### Community 41 - "Secret"
Cohesion: 0.12
Nodes (11): New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), TestSecretZeroValue(), embeds (+3 more)

### Community 42 - "Node"
Cohesion: 0.06
Nodes (47): controller, controlRequest, controlVPN, CookieShape, Counts, Failure, Node, Paging (+39 more)

### Community 43 - "relay_test.go"
Cohesion: 0.06
Nodes (72): 9. Admin endpoint, metrics, logs, TestKeepaliveUserTimeout(), abort(), closeWrite(), newNotifyClock(), newRig(), newTestRelayer(), pattern() (+64 more)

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
Nodes (52): awaitArmed(), dueAt(), NewRegistry(), reserve(), SourceKey(), admit(), ask(), checkCloses() (+44 more)

### Community 48 - "AllVerdicts"
Cohesion: 0.25
Nodes (5): AllVerdicts(), lowerHyphen(), TestVerdictLabel(), verdictLabels(), Verdict

### Community 49 - "ListenerStatus"
Cohesion: 0.22
Nodes (6): AllSourceModes(), AllTopologies(), ListenerStatus, ListenerStatusSource, SourceMode, Topology

### Community 50 - "ProbeResult"
Cohesion: 0.27
Nodes (7): AllProbeResults(), AllSamples(), FailureClasses(), TestProbeResultIsFailure(), NodeSample, ProbeResult, Sample

### Community 51 - "NewError"
Cohesion: 0.16
Nodes (18): cleanField(), echoName(), echoSafe(), isLower(), isUpper(), NewError(), newNameError(), safeByte() (+10 more)

### Community 52 - "registry.go"
Cohesion: 0.26
Nodes (11): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), Check (+3 more)

### Community 53 - "AllActivities"
Cohesion: 0.60
Nodes (3): AllActivities(), TestActivityKnown(), Activity

### Community 54 - "StatusHeader"
Cohesion: 0.14
Nodes (9): AllModes(), AllReloadResults(), Mode, Readiness, ReadinessSource, ReloadResult, ReloadStatus, StatusHeader (+1 more)

### Community 55 - "fakebroker/main_test.go"
Cohesion: 0.23
Nodes (15): ctlDo(), httpDo(), loop(), nodeSpecs(), stackFor(), TestControlActivityNeedsAMessagingRole(), TestControlContentType(), TestControlHost() (+7 more)

### Community 56 - "How to add a validated field"
Cohesion: 0.12
Nodes (24): How to add a validated field, errOf(), Bool(), Duration(), Enum(), fmtDuration(), Int(), intValue() (+16 more)

### Community 57 - "11. Module boundaries and style"
Cohesion: 0.17
Nodes (10): Boundaries, 11. Module boundaries and style, NewSystemClock(), TestSystemClock(), Clock, Dialer, LogLimiter, logLimiter (+2 more)

### Community 58 - "config"
Cohesion: 0.17
Nodes (14): 4.12 Rule map, backendSpec, config, nodeSpec, BackendModes(), TestBackendModesList(), parseBackend(), parseFlags() (+6 more)

### Community 59 - "time.Duration"
Cohesion: 0.26
Nodes (3): legUserTimeout(), SetUserTimeout(), notifyClock

### Community 60 - "start"
Cohesion: 0.22
Nodes (9): Auth, main(), run(), runUntil(), say(), TestHelpIsNotAnError(), TestRunUsageError(), authFrom() (+1 more)

### Community 61 - "go_pkg_strconv"
Cohesion: 0.33
Nodes (6): AllowSource(), AllowSources(), TestAllowSource(), TestAllowSources(), allowSourceCheck(), allowSourcesCheck()

### Community 62 - "Backend"
Cohesion: 0.21
Nodes (4): Backend, BackendMode, countListener, Announcement()

### Community 63 - "model.NodeID"
Cohesion: 0.10
Nodes (13): 16. Engineering defaults chosen by the agent, TestNodeViewCloneIsDeep(), TestNodeViewID(), RouteIDs(), TestListenerSpecPortFor(), TestRouteIDs(), Addresses, ListenerSpec (+5 more)

### Community 64 - "RefusalReason"
Cohesion: 0.21
Nodes (12): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), AllSiteStates(), NodeName, RefusalReason (+4 more)

### Community 65 - "net_test.go"
Cohesion: 0.18
Nodes (4): syncBuffer, failsWith(), TestPairRoundTrip(), fakeTB

### Community 67 - "rig"
Cohesion: 0.21
Nodes (7): result, rig, rawClient(), TestDefaultScriptRequiresAuth(), TestHeaderPadding(), TestRawBody(), TestReadTimeoutDoesNotCancelADelay()

### Community 69 - "backend_test.go"
Cohesion: 0.36
Nodes (9): NewBackend(), startBackend(), TestAnnounceWriteFailureEndsConnection(), TestBackendCloseBeforeStart(), TestBackendCloseDropsConnections(), TestBackendModes(), TestBackendSetModeAndAccepted(), Dial() (+1 more)

### Community 70 - "NewHeartbeat"
Cohesion: 0.24
Nodes (9): NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), TestHeartbeatKeepsTheMonotonicReading(), NewLogLimiter(), TestLogLimiter(), TestLogLimiterConcurrentUse(), TestLogLimiterPrunesExpiredKeys() (+1 more)

### Community 72 - "SnapshotData"
Cohesion: 0.33
Nodes (4): NodeClass, Round, SempOutage, SnapshotData

### Community 73 - "SelfSignedCert"
Cohesion: 0.40
Nodes (3): SelfSignedCert(), TestSelfSignedCert(), tlsConfig()

### Community 74 - "asNet"
Cohesion: 0.40
Nodes (4): asNet(), TestErrorClassification(), asNet(), TestErrorClassification()

### Community 75 - "NodeRole"
Cohesion: 0.40
Nodes (4): AllNodeRoles(), RoleFromText(), TestRoleFromText(), NodeRole

## Knowledge Gaps
- **2 isolated node(s):** `NO_COLOR`, `github.com/hafio/solace-proxy`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 336 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **10 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Node` connect `Node` to `rig`, `testkit/clock_test.go`, `stack`, `SelfSignedCert`, `proxy/registry_test.go`, `control.go`, `11. Module boundaries and style`, `time.Duration`, `Backend`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **What connects `NO_COLOR`, `github.com/hafio/solace-proxy` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `Design` connect `Design` to `11. Module boundaries and style`, `relay_test.go`, `model.NodeID`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.046511627906976744 - nodes in this community are weakly interconnected._
- **Why does `11. Module boundaries and style` connect `11. Module boundaries and style` to `solace-proxy/main_test.go`, `config`, `Design`, `relay_test.go`, `ListenerStatus`, `StatusHeader`, `control.go`, `settings.go`, `Heartbeat`, `time.Time`, `model.NodeID`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `solace-proxy/main_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._