# Architecture

Stub. The target design is `docs/plan/design.md`; this file records what
exists in the tree and grows with each work order.

## Package map

Allowed internal imports (design section 11; a test parses every package's
imports and fails on anything else). Packages marked "planned" do not exist
yet.

| Package | May import (internal) |
| --- | --- |
| `internal/model` (exists), `validate`, `secret` (planned) | nothing |
| `config` (planned) | `model`, `validate`, `secret` |
| `probe` (planned) | `model`, `secret` |
| `state`, `proxy`, `admin`, `metrics`, `sysinfo` (planned) | `model` |
| `fakebroker` (planned) | `model` |
| `testkit` (planned) | `model`; imported by test files only |
| `app` (planned) | all of the above except `fakebroker` and `testkit` |
| `archtest`, `integration`, `tools/*`, `deploy` tests (planned) | anything; nothing imports them |
| `cmd/solace-proxy` (exists) | `app`, `config`, `model` |

Version and commit are the link-time variables `main.version` and
`main.commit`; `main` passes them down as a `model.BuildInfo` value.
