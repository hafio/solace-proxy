# solace-proxy

A Layer 4 pass-through proxy for Solace PubSub+ software brokers. It fronts
one group of brokers, finds the node that is currently serving, and sends
every new TCP connection there. It never terminates TLS.

Status: in development, not released. The proxy runs in standard mode
(routing, reload, shutdown, status and metrics); transparent mode and the
capacity gates are still open work orders.

- Try it: `./scripts/dev.sh up` starts the proxy with four fake brokers
  (`deploy/dev/compose.yaml` says what it needs first)
- Deploy: `docs/deployment.md`; examples for Compose, Podman quadlet and
  Kubernetes are in `deploy/compose/`, `deploy/quadlet/` and
  `deploy/kubernetes/`
- Build, test and scan: `./scripts/dev.sh <task>...` (`dev.ps1` on Windows);
  `./scripts/dev.sh help` lists the tasks. The gate before a commit is
  `./scripts/dev.sh all cov scan`; logs land in `scripts/logs/`.
- Capacity, sizing and the load gates: `docs/capacity.md`
- Plan and design: `docs/plan/README.md`
- Architecture and package map: `docs/architecture.md`
- Licence: `LICENSE` (solace-proxy Non-Production License 1.0; production
  use needs a separate written agreement with the licensor)
