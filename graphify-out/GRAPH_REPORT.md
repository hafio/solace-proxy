# Graph Report - solace-proxy  (2026-12-19)

## Corpus Check
- 21 files · ~110,608 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 6 file(s) not represented in the graph (top: (none) 6)

## Summary
- 409 nodes · 528 edges · 20 communities (17 shown, 3 thin omitted)
- Extraction: 98% EXTRACTED · 2% INFERRED · 0% AMBIGUOUS · INFERRED: 11 edges (avg confidence: 0.87)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `ebba57a2`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- env
- Work orders
- main_test.go
- 3. The rules
- dev.ps1
- dev.sh
- steps
- with
- Design
- updates
- 4. Control plane
- Facts the design rests on
- solace-proxy -- implementation plan
- Lab spike (LAB-01)
- tag.yml
- The licence of solace-proxy
- outputs
- solace-proxy -- project conventions
- README.md
- github.com/hafio/solace-proxy

## God Nodes (most connected - your core abstractions)
1. `with` - 33 edges
2. `Design` - 17 edges
3. `env` - 15 edges
4. `Work orders` - 13 edges
5. `4. Control plane` - 13 edges
6. `dev.sh script` - 12 edges
7. `Invoke-Logged()` - 11 edges
8. `execute()` - 11 edges
9. `Facts the design rests on` - 11 edges
10. `solace-proxy -- implementation plan` - 11 edges

## Surprising Connections (you probably didn't know these)
- `Package map` --references--> `BuildInfo`  [INFERRED]
  docs/architecture.md → internal/model/buildinfo.go
- `11. Module boundaries and style` --references--> `BuildInfo`  [INFERRED]
  docs/plan/design.md → internal/model/buildinfo.go
- `execute()` --references--> `BuildInfo`  [EXTRACTED]
  cmd/solace-proxy/main.go → internal/model/buildinfo.go
- `runArgs()` --calls--> `execute()`  [INFERRED]
  cmd/solace-proxy/main_test.go → cmd/solace-proxy/main.go
- `TestDiagnosticWriteFailureKeepsExitCode()` --calls--> `execute()`  [INFERRED]
  cmd/solace-proxy/main_test.go → cmd/solace-proxy/main.go

## Import Cycles
- None detected.

## Communities (20 total, 3 thin omitted)

### Community 0 - "env"
Cohesion: 0.05
Nodes (53): env, if, needs, permissions, runs-on, steps, strategy, BUILD_TARGETS (+45 more)

### Community 1 - "Work orders"
Cohesion: 0.05
Nodes (42): Definition of done for v1, LAB-01 Lab protocol run (human), LAB-02 Load gates run (human), LAB-03 Transparent-mode lab run and load gate L9 (human), Phase A -- Foundation, Phase B -- Lab spike (runs in parallel with C, D, E), Phase C -- Configuration, Phase D -- Data plane (+34 more)

### Community 2 - "main_test.go"
Cohesion: 0.10
Nodes (20): complain(), execute(), main(), printLine(), runArgs(), TestDefaultLinkTimeValues(), TestDiagnosticWriteFailureKeepsExitCode(), TestNoCommandAndUnknownCommandExitTwo() (+12 more)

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
Cohesion: 0.09
Nodes (22): 10. Security, 12. Portability, 13. Image and deploy examples, 14. Capacity, 15. Testing, 16. Engineering defaults chosen by the agent, 1. Principles, 2. Topology and modes (+14 more)

### Community 9 - "updates"
Cohesion: 0.12
Nodes (16): update-types, prefix, patterns, actions-minor, docker-images, dependency-name, update-types, interval (+8 more)

### Community 10 - "4. Control plane"
Cohesion: 0.15
Nodes (13): 4.10 Data model, 4.11 Consistency checks (R4, R18), 4.12 Rule map, 4.1 Probes, 4.2 Probe rounds, 4.3 Node sample (R8, R11, R12), 4.4 Debounce (R10), 4.5 Site HA resolution (R13 to R15, R17, R26) (+5 more)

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
Cohesion: 0.40
Nodes (5): latest, ship_binaries, ship_image, ship_library, outputs

## Knowledge Gaps
- **2 isolated node(s):** `NO_COLOR`, `github.com/hafio/solace-proxy`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 242 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `jobs` connect `env` to `tag.yml`?**
  _High betweenness centrality (0.048) - this node is a cross-community bridge._
- **What connects `NO_COLOR`, `github.com/hafio/solace-proxy` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `env` be split into smaller, more focused modules?**
  _Cohesion score 0.050072568940493466 - nodes in this community are weakly interconnected._
- **Why does `with` connect `with` to `env`?**
  _High betweenness centrality (0.040) - this node is a cross-community bridge._
- **Should `Work orders` be split into smaller, more focused modules?**
  _Cohesion score 0.046511627906976744 - nodes in this community are weakly interconnected._
- **Why does `dev.sh script` connect `dev.sh` to `tag.yml`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **Should `main_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1006006006006006 - nodes in this community are weakly interconnected._