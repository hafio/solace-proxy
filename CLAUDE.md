# solace-proxy -- project conventions

Cross-task conventions only. Per-feature mechanics live in `docs/`.

- Plan and design: `docs/plan/` (`README.md`, `design.md`, `work-orders.md`,
  `scenarios.md`, `facts.md`, `lab-spike.md`, `licence.md`). The work order
  in hand is the specification; if the design is unclear, the agent asks
  one targeted question and does not improvise semantics.
- Import rule: packages import only what `docs/plan/design.md` section 11
  allows (an architecture test parses the imports and fails on anything
  else). No cross-module imports, no global mutable state; factories take
  their dependencies.
- Validation gate: everything user-supplied that reaches a shell, a CLI
  call or an interpreter goes through the central validation package
  (`internal/validate`). The agent never hand-rolls security-sensitive
  parsing and never inlines ad-hoc validation.
- Gates: the standard gate is `./scripts/dev.sh all cov scan` (the PowerShell
  twin runs only in CI). While iterating: `./scripts/dev.sh test`. The
  agent edits files only; the human runs every gate, build, scan, image
  build, `go get` and `go mod tidy`.
- Hand-off: the agent names the gate; the human runs it and answers "gate
  done" (the agent reads `scripts/logs/<task>.log`) or pastes the footer
  line and the failing excerpt. The agent fixes only what the log shows
  and stops to ask after three failed rounds. A red gate is never
  committed. The agent commits only on the human's explicit request and
  never pushes or tags.
- ASCII: plain ASCII in every file (`--`, `->`, straight quotes, `...`).
- Writing: say "the agent" and "the human" for actors.

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

Rules:
- When graphify-out/graph.json exists, run `graphify query "<question>"` before your first grep, search or source-file read for a codebase question, and put this rule in every subagent prompt that explores code. Read raw files only for lines the graph or an earlier read already located. Use `graphify path "<A>" "<B>"` for relationships and `graphify explain "<concept>"` for focused concepts. When the answer is under a Markdown heading, `graphify section "<heading>"` prints that section's text, so the .md need not be opened. These return a scoped subgraph, usually much smaller than GRAPH_REPORT.md or raw grep output.
- If graphify-out/wiki/index.md exists, use it for broad navigation instead of raw source browsing.
- Read graphify-out/GRAPH_REPORT.md only for broad architecture review or when query/path/explain do not surface enough context.
- After modifying code, run `graphify update .` to keep the graph current (AST-only, no API cost).
- A committed graphify-out/graph.json is rewritten whole on every build, so a large diff to it in a pull request is expected. Do not flag it as churn or suggest skipping the graph rebuild or its hooks.
