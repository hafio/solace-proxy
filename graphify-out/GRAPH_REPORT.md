# Graph Report - solace-proxy  (2026-12-19)

## Corpus Check
- 83 files · ~156,022 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 6 file(s) not represented in the graph (top: (none) 6)

## Summary
- 1176 nodes · 2838 edges · 70 communities (57 shown, 13 thin omitted)
- Extraction: 81% EXTRACTED · 19% INFERRED · 0% AMBIGUOUS · INFERRED: 542 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `16c09e7d`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- env
- Work orders
- execute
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
- time.Duration
- net_test.go
- archtest_test.go
- settings.go
- wantErr
- records.go
- Clock
- NodeID
- reasons_test.go
- RouteOutcome
- NewInitialSnapshot
- testing.T
- t0
- enums.go
- testkit/clock_test.go
- registry_test.go
- image
- Target
- Secret
- TestEnumTexts
- AllReloadResults
- steps
- binaries
- jobs
- text_test.go
- AllVerdicts
- status.go
- ProbeResult
- NewError
- registry.go
- AllActivities
- sources.go
- AllByteDirections
- Duration
- numbers.go
- AllProbeKinds
- Topology
- stringEnum
- go_pkg_strconv
- RouteID
- NodeID
- SiteResult
- Mode
- AllSNIPeekResults
- SourceMode
- Error
- DefaultPeerAddr

## God Nodes (most connected - your core abstractions)
1. `with` - 33 edges
2. `Snapshot` - 32 edges
3. `wantErr()` - 29 edges
4. `NewError()` - 23 edges
5. `TestEnumTexts()` - 23 edges
6. `11. Module boundaries and style` - 21 edges
7. `Recorder` - 20 edges
8. `MetricDef` - 19 edges
9. `CounterDefs()` - 19 edges
10. `t0()` - 19 edges

## Surprising Connections (you probably didn't know these)
- `Package map` --references--> `BuildInfo`  [INFERRED]
  docs/architecture.md → internal/model/buildinfo.go
- `4.2 Probe rounds` --references--> `RoundResult`  [INFERRED]
  docs/plan/design.md → internal/model/round.go
- `4.7 Hold and refusal (H7, A2)` --references--> `Dial()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go
- `4.9 Snapshot` --references--> `Snapshot`  [INFERRED]
  docs/plan/design.md → internal/model/snapshot.go
- `8. Lifecycle` --references--> `Accept()`  [INFERRED]
  docs/plan/design.md → internal/testkit/net.go

## Import Cycles
- None detected.

## Communities (70 total, 13 thin omitted)

### Community 0 - "env"
Cohesion: 0.14
Nodes (15): env, BUILD_TARGETS, DOCKERFILE, GH_TOKEN, LATEST, NO_COLOR, PLATFORMS, REF (+7 more)

### Community 1 - "Work orders"
Cohesion: 0.05
Nodes (42): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase A -- Foundation, Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane (+34 more)

### Community 2 - "execute"
Cohesion: 0.23
Nodes (9): complain(), execute(), main(), printLine(), TestVersionOutputWriteFailureExitsOne(), TestBuildInfoLong(), TestBuildInfoShort(), TestBuildInfoZeroValue() (+1 more)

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
Nodes (33): 10. Security, 12. Portability, 13. Image and deploy examples, 14. Capacity, 1. Principles, 2. Topology and modes, 3. Configuration, 4.10 Data model (+25 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "grammars"
Cohesion: 0.26
Nodes (16): isDigit(), isLower(), isUpper(), safeByte(), grammars(), allDigits(), Host(), host() (+8 more)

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
Cohesion: 0.12
Nodes (20): badContent(), TestLoadFileRefusesAFIFOWithoutBlocking(), LoadFile(), loadOpened(), osReason(), readSecret(), noContent(), TestErrorFormat() (+12 more)

### Community 21 - "Recorder"
Cohesion: 0.09
Nodes (33): How to add a metric id, labelValues(), CounterDefs(), CounterIDs(), GaugeDefs(), GaugeIDs(), HistogramDefs(), HistogramIDs() (+25 more)

### Community 22 - "time.Duration"
Cohesion: 0.05
Nodes (27): Architecture, Boundaries, Package map, TestHeartbeatKeepsTheMonotonicReading(), NewLogLimiter(), TestLogLimiter(), TestLogLimiterConcurrentUse(), TestLogLimiterPrunesExpiredKeys() (+19 more)

### Community 23 - "net_test.go"
Cohesion: 0.14
Nodes (24): Accept(), acceptWithin(), Addr(), Dial(), dialWithin(), ExpectClosed(), Listen(), listen() (+16 more)

### Community 25 - "archtest_test.go"
Cohesion: 0.12
Nodes (27): checkCase, row, scanResult, How to add a package, The import test, checkCases(), findRoot(), ip() (+19 more)

### Community 26 - "settings.go"
Cohesion: 0.12
Nodes (23): 11. Module boundaries and style, 15. Testing, AllFdChecks(), AllLogConnections(), AllProtocols(), AllSempSchemes(), AllSNIActions(), TestListenerSpecPortFor() (+15 more)

### Community 27 - "wantErr"
Cohesion: 0.16
Nodes (17): hostileValues(), wantErr(), wantHidden(), TestHostileInputInFieldPath(), TestHostileInputInLists(), TestHostileInputIsRefusedByEveryGrammar(), TestHost(), TestName() (+9 more)

### Community 28 - "records.go"
Cohesion: 0.15
Nodes (11): TestSiteAndVPNViewCloneAreDeep(), CheckView, Round, SiteName, SiteView, Snapshot, SnapshotData, VPNName (+3 more)

### Community 29 - "Clock"
Cohesion: 0.16
Nodes (9): NewSystemClock(), TestSystemClock(), NewHeartbeat(), TestHeartbeat(), TestHeartbeatConcurrentUse(), Clock, Heartbeat, heartbeat (+1 more)

### Community 30 - "NodeID"
Cohesion: 0.17
Nodes (17): TestNodeViewCloneIsDeep(), Addresses, Episode, MateView, NodeResult, NodeSample, NodeView, P1Outcome (+9 more)

### Community 31 - "reasons_test.go"
Cohesion: 0.13
Nodes (13): checkEnum(), AllDialErrorReasons(), AllRejectReasons(), TestEveryRefusalIsARejectReason(), TestReasonTexts(), TestStateTexts(), TestVPNStatesExcludeRouteOnlyReasons(), AllSiteStates() (+5 more)

### Community 32 - "RouteOutcome"
Cohesion: 0.17
Nodes (7): TestRouteOutcomeState(), AllRefusalReasons(), TestRefusalReasonValid(), AllRouteStates(), RefusalReason, RouteOutcome, RouteState

### Community 33 - "NewInitialSnapshot"
Cohesion: 0.33
Nodes (6): NewInitialSnapshot(), NewSnapshotHolder(), TestSnapshotHolder(), TestSnapshotHolderConcurrentUse(), TestSnapshotHolderNeverReturnsNil(), SnapshotHolder

### Community 34 - "testing.T"
Cohesion: 0.10
Nodes (29): runArgs(), TestDefaultLinkTimeValues(), TestDiagnosticWriteFailureKeepsExitCode(), TestNoCommandAndUnknownCommandExitTwo(), TestUnimplementedCommandsExitTwo(), TestVersionFlagPrintsVersionAlone(), TestVersionSubcommandPrintsTwoLines(), TestRoleFromText() (+21 more)

### Community 35 - "t0"
Cohesion: 0.24
Nodes (18): DialOutcome(), RefuseOutcome(), t0(), TestRouteOutcomeAt(), TestRouteOutcomeConstructors(), TestRouteOutcomeDeadlineCause(), TestVPNResultState(), TestRoundResultNode() (+10 more)

### Community 36 - "enums.go"
Cohesion: 0.16
Nodes (11): AllCrossChecks(), AllNodeRoles(), AllOutcomeKinds(), AllReadingKinds(), AllSiteResultKinds(), RoleFromText(), CrossCheck, NodeRole (+3 more)

### Community 37 - "testkit/clock_test.go"
Cohesion: 0.32
Nodes (14): DefaultStart(), NewFakeClock(), fired(), mustPanic(), TestFakeClockConcurrentUse(), TestFakeClockFiresInDeadlineOrder(), TestFakeClockStartAndAdvance(), TestFakeClockStopDiscardsAWaitingValue() (+6 more)

### Community 38 - "registry_test.go"
Cohesion: 0.24
Nodes (14): How to add a validated field, Key(), New(), samples(), TestEveryRuleHasASample(), TestOptional(), TestRegistriesAreIndependent(), TestRegistryDesignMessages() (+6 more)

### Community 39 - "image"
Cohesion: 0.18
Nodes (11): permissions, if, needs, outputs, permissions, runs-on, image, ref (+3 more)

### Community 40 - "Target"
Cohesion: 0.20
Nodes (7): AllSlots(), DefaultTarget(), TestSlot(), TestTarget(), Selector, Slot, Target

### Community 41 - "Secret"
Cohesion: 0.11
Nodes (11): New(), TestSecretInSlog(), TestSecretInStructs(), TestSecretMarshal(), TestSecretMasksEveryVerb(), TestSecretMethods(), TestSecretZeroValue(), embeds (+3 more)

### Community 42 - "TestEnumTexts"
Cohesion: 0.20
Nodes (8): AllConnectionResults(), AllLocalStatuses(), AllSamples(), AllVPNValues(), TestEnumTexts(), TestVPNValueLabel(), ConnectionResult, LocalStatus

### Community 43 - "AllReloadResults"
Cohesion: 0.50
Nodes (3): AllReloadResults(), ReloadResult, ReloadStatus

### Community 44 - "steps"
Cohesion: 0.39
Nodes (9): steps, steps, steps, steps, id, if, name, run (+1 more)

### Community 45 - "binaries"
Cohesion: 0.25
Nodes (8): if, needs, runs-on, strategy, binaries, target, fail-fast, matrix

### Community 46 - "jobs"
Cohesion: 0.25
Nodes (8): needs, uses, jobs, gates, release, if, needs, runs-on

### Community 47 - "text_test.go"
Cohesion: 0.39
Nodes (5): BrokerText(), cutText(), SNIText(), TestBrokerText(), TestSNIText()

### Community 48 - "AllVerdicts"
Cohesion: 0.29
Nodes (4): AllVerdicts(), lowerHyphen(), TestVerdictLabel(), Verdict

### Community 49 - "status.go"
Cohesion: 0.31
Nodes (6): ListenerName, ListenerStatus, ListenerStatusSource, RouteCounters, RouteName, RouteStatus

### Community 50 - "ProbeResult"
Cohesion: 0.53
Nodes (4): AllProbeResults(), FailureClasses(), TestProbeResultIsFailure(), ProbeResult

### Community 51 - "NewError"
Cohesion: 0.18
Nodes (14): cleanField(), echoName(), echoSafe(), NewError(), newNameError(), TestCleanField(), TestEchoPolicy(), TestErrorFormat() (+6 more)

### Community 52 - "registry.go"
Cohesion: 0.24
Nodes (12): buildRules(), durationCheck(), enumCheck(), intCheck(), noRule(), Optional(), sempFile(), sniHostCheck() (+4 more)

### Community 53 - "AllActivities"
Cohesion: 0.60
Nodes (3): AllActivities(), TestActivityKnown(), Activity

### Community 54 - "sources.go"
Cohesion: 0.24
Nodes (6): HeartbeatSource, Readiness, ReadinessSource, SnapshotSource, StatusHeader, StatusSource

### Community 56 - "Duration"
Cohesion: 0.18
Nodes (12): errOf(), Duration(), fmtDuration(), TestDuration(), TestDurationZeroForms(), TestFmtDuration(), TestInt(), TestIntUnbounded() (+4 more)

### Community 57 - "numbers.go"
Cohesion: 0.24
Nodes (11): Bool(), Enum(), Int(), intValue(), Port(), portValue(), TestEnumBoolVersion(), TestPort() (+3 more)

### Community 61 - "go_pkg_strconv"
Cohesion: 0.22
Nodes (9): AllowSource(), AllowSources(), BindAddr(), TestAllowSource(), TestAllowSources(), TestBindAddr(), allowSourceCheck(), allowSourcesCheck() (+1 more)

### Community 62 - "RouteID"
Cohesion: 0.21
Nodes (6): 16. Engineering defaults chosen by the agent, RouteIDs(), TestRouteIDs(), RouteID, RouteIndex, RouteView

### Community 63 - "NodeID"
Cohesion: 0.18
Nodes (5): TestNodeViewID(), NodeClass, NodeID, NodeSpec, SempOutage

### Community 64 - "SiteResult"
Cohesion: 0.50
Nodes (7): HeldResult(), ResolvedResult(), TestSiteResultConstructors(), TestSiteStateLabelsAreInTheFixedList(), UnresolvedResult(), NodeName, SiteResult

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/solace-proxy`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 304 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **13 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Snapshot` connect `records.go` to `NewInitialSnapshot`, `t0`, `Design`, `recorder_test.go`, `RouteID`, `NodeID`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **What connects `github.com/hafio/solace-proxy`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.14285714285714285 - nodes in this community are weakly interconnected._
- **Why does `Design` connect `Design` to `settings.go`, `RouteID`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.046511627906976744 - nodes in this community are weakly interconnected._
- **Why does `TestEnumTexts()` connect `TestEnumTexts` to `Mode`, `testing.T`, `AllSNIPeekResults`, `enums.go`, `SourceMode`, `AllReloadResults`, `AllVerdicts`, `ProbeResult`, `AllActivities`, `AllByteDirections`, `recorder_test.go`, `AllProbeKinds`, `Topology`, `reasons_test.go`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `3. The rules` be split into smaller, more focused modules?**
  _Cohesion score 0.05555555555555555 - nodes in this community are weakly interconnected._