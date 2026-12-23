# solace-proxy

A Layer 4 pass-through proxy for Solace PubSub+ software brokers. It fronts
one group of brokers, finds the node that is currently serving (over SEMP),
and sends every new TCP connection there. It never terminates TLS.

## Status

In development, not released.

- Standard mode is built: routing, SNI routes, role-targeted routes, reload,
  shutdown, status and metrics.
- Transparent mode is not built.
- No load gate has been run, so the cap of 20,000 connections is a design
  figure, not a measured one.
- The test suite has not run on Windows.

## Deployment shapes

| Shape | Mode | Sites | Nodes per site | Example config |
| --- | --- | --- | --- | --- |
| HA only | `ha` | 1 | 2 | `deploy/examples/config-ha.yaml` |
| DR only | `dr` | 2 | 1 and 1 | `deploy/examples/config-dr-single.yaml` |
| HA with DR | `dr` | 2 | 2 and 2 | `deploy/examples/config-dr.yaml` |
| HA with DR on one site only | `dr` | 2 | 2 and 1 | `deploy/examples/config-dr-mixed.yaml` |

A group of one broker is refused.

## Quick start

The dev stack runs the proxy with four fake brokers; it needs Docker Compose
v2. From the repository root, create the two made-up credential files once:

    mkdir -p deploy/dev/secrets
    echo dev-user > deploy/dev/secrets/semp-username
    echo dev-password > deploy/dev/secrets/semp-password
    chmod 0644 deploy/dev/secrets/semp-username deploy/dev/secrets/semp-password

Then:

    ./scripts/dev.sh up
    curl -s http://127.0.0.1:9900/status
    ./scripts/dev.sh down

A connection to `127.0.0.1:55555` reaches the fake broker that is active.
For real brokers see `docs/deployment.md`, with examples in `deploy/compose/`,
`deploy/quadlet/` and `deploy/kubernetes/`.

## Build, test and scan

`./scripts/dev.sh <task>...` (`dev.ps1` on Windows); `./scripts/dev.sh help`
lists the tasks. The gate before a commit is `./scripts/dev.sh all cov scan`;
logs land in `scripts/logs/`.

## Documentation

- `docs/architecture.md`: package map, boundaries, how to extend
- `docs/behaviour.md`: what happens to a new connection, and when
- `docs/configuration.md`: every config key, default and reload behaviour
- `docs/deployment.md`: prerequisites and how to run it
- `docs/operations.md`: admin endpoint, metrics, logs, what to do
- `docs/security.md`: the security controls in the code
- `docs/capacity.md`: sizing and the load gates
- `docs/plan/README.md`: scope, decisions, phases and risks
- `docs/plan/design.md`: the target design
- `docs/plan/scenarios.md`: the decision logic and scenario catalogue
- `docs/plan/work-orders.md`: the work orders
- `docs/plan/facts.md`: the Solace, Go and Linux facts the design rests on
- `docs/plan/lab-spike.md`: the lab captures and drills the human runs
- `docs/plan/licence.md`: the licence decision

Changes are listed in `CHANGELOG.md`.

## Licence

solace-proxy Non-Production License 1.0
(`LicenseRef-solace-proxy-NonProduction-1.0`), see `LICENSE`. The source is
available; this is not an open source licence. Development, testing,
evaluation, demonstration and training are allowed. Production use needs a
separate written agreement with the licensor.
