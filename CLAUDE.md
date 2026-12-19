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
