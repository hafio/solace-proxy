# solace-proxy

A Layer 4 pass-through proxy for Solace PubSub+ software brokers. It fronts
one group of brokers, finds the node that is currently serving, and sends
every new TCP connection there. It never terminates TLS.

Status: skeleton only. Nothing is implemented yet except `--version` and
the `version` subcommand.

- Build, test and scan: `./scripts/dev.sh <task>...` (`dev.ps1` on Windows);
  `./scripts/dev.sh help` lists the tasks. The gate before a commit is
  `./scripts/dev.sh all cov scan`; logs land in `scripts/logs/`.
- Plan and design: `docs/plan/README.md`
- Architecture and package map: `docs/architecture.md`
- Licence: `LICENSE` (solace-proxy Non-Production License 1.0; production
  use needs a separate written agreement with the licensor)
