# Deployment

solace-proxy runs as a container. This document holds what has to be in place
before it starts and how to run it with Docker Compose, Podman quadlet and
Kubernetes. The config keys are in `configuration.md`; running it is in
`operations.md`; the design is `plan/design.md` (sections 3, 13 and 14).

The examples under `deploy/` are static files, edited by hand. They cover the
standard mode. The transparent-mode sets follow in a later work order.

## Deployment shapes

| Shape | Mode | Sites | Nodes per site | Config |
| --- | --- | --- | --- | --- |
| HA only | `ha` | 1 | 2 | `deploy/examples/config-ha.yaml` |
| DR only | `dr` | 2 | 1 and 1 | `deploy/examples/config-dr-single.yaml` |
| HA with DR | `dr` | 2 | 2 and 2 | `deploy/examples/config-dr.yaml` |
| HA with DR on one site only | `dr` | 2 | 2 and 1 | `deploy/examples/config-dr-mixed.yaml` |

These four are the complete list; a group of one broker is refused. The
`config.yaml` of each runtime example is the HA-only shape. To run another
shape, take the config of the table, keep the listener ports equal to what the
runtime publishes, and keep the `shutdown` values and, on Kubernetes, the
`reload` block of the runtime's own `config.yaml`. Before you raise a
`shutdown` value, raise the kill timeout of the runtime first:
`stop_grace_period` (Compose), `StopTimeout=` and above it `TimeoutStopSec=`
(quadlet; then `daemon-reload` and `restart`), or
`terminationGracePeriodSeconds` (Kubernetes).

## Version floors

| Runtime | Floor |
| --- | --- |
| Podman (quadlet) | 5.0 |
| Docker Compose | v2, with the long `secrets` syntax |
| Kubernetes | 1.25 |

Rootless Podman serves host ports of 1024 and above only, and is a
smaller-scale tier until it is measured: its networking has a flow ceiling
(131,071 flows for one pasta instance), read from one source and not measured
here.

## Prerequisites

### A read-only SEMP account

SEMP v1 is the only signal the proxy routes by. A read-only SEMP account on
every broker is mandatory in every mode, `ha` included. Its user name and
password are the two files of `probes.semp.username_file` and
`probes.semp.password_file` (`/run/secrets/semp-username` and
`/run/secrets/semp-password` in the examples), one value per file.

Give the account the global access level `read-only`. On a lab broker (10.26)
that is the lowest level that can run both `show redundancy` and
`show message-vpn *`, and it lists every Message VPN; with the global level
`none` the broker refuses `show redundancy`, whatever the account's VPN access
levels are (facts F-M12). Not measured: an account with an access-level
exception for single VPNs (facts U4 and U8).
A configured VPN that the account does not see is read as not up, is never
served, and is logged as an ERROR. Check `/status` (see Reaching the admin
endpoint) or the log for that ERROR after the first start.

### The SEMP service

Every broker serves SEMP on its management port: 1943 with TLS (the default,
`probes.semp.scheme: https`) or 8080 plain, which needs the named opt-in
`probes.semp.allow_plaintext` and sends the password unencrypted. With TLS the
certificate of every broker must be trusted: by the system roots of the image,
or by a PEM bundle named in `probes.tls.ca_file` (mounted like the two
credential files). It must also be valid for the name the proxy connects to:
`probe_host` when it is set, else `host` (an IP address needs an IP entry in
the certificate). Where the certificates do not carry that name, set
`probes.tls.server_name` to one name that the certificate of every broker
carries. Otherwise every SEMP request fails with the class `tls` and the proxy
refuses every connection. No health-check service or health-check port of a broker is
used.

### Network reach

The proxy connects to:

- the SEMP port of every broker (`probes.semp.port`), at `probe_host` when it
  is set, else at `host`;
- the client service ports its listeners name (`backend_port` and the
  overrides);
- the name servers, for name resolution.

Nothing else. A firewall, or an egress rule of a NetworkPolicy, that enforces
this is the operator's; the examples do not restrict egress.

### Certificates of the brokers

The proxy passes TLS through and never terminates it: a client sees the
broker's certificate. The server certificates of the brokers must therefore
cover the names by which clients reach the proxy (the VIP, the DNS name, the
Service name), and every SNI route name of a shared TLS port. The proxy itself
checks another name, on the SEMP port: see The SEMP service.

### Host limits

- **File descriptors.** The proxy needs a hard limit of at least
  `6 * limits.max_connections + 1024` (121,024 at the default cap of 20,000)
  and does not start below it (`limits.fd_check: enforce`). The Compose and
  quadlet examples set 262,144; with rootless Podman the user's hard limit
  must allow that. Kubernetes has no pod field: the limit is the one of the
  node's container runtime.
- **Core dumps.** Off (a dump copies the process memory, which holds the SEMP
  password). Compose and quadlet set the limit to 0; on Kubernetes it is a
  node setting.
- **Conntrack.** On a host that translates addresses (bridge networking with
  published ports, a Kubernetes node) each proxied connection costs about two
  entries of the host's table: about 40,000 at 20,000 connections. The table
  size is a host setting. The figure is derived, not measured.

## Sizing and replicas

One instance with the default limits carries at most 20,000 connections, with
2 CPUs, 1.5 GiB of memory and `GOMEMLIMIT=900MiB`. These figures are
provisional until the capacity gates have run. With quadlet the CPU quota sits
on the service's cgroup, which the Go runtime does not see, so the unit sets
`GOMAXPROCS=2`; keep it equal to `CPUQuota=` / 100%.

- With N instances and a peak of P connections, one instance down must still
  fit: `P / (N - 1) <= cap`. For 50,000 at a cap of 20,000 that is 4
  instances. The Kubernetes example has 3 replicas: up to 40,000.
- One config on every host: replicas read the same file unchanged, which
  holds nothing that names one host. A change is rolled out to all of them.
- Replicas are stateless and all active: no shared state, no leader, no
  coordination. Each polls the brokers and decides alone.
- Clients are spread over the replicas outside the proxy: a VIP, a DNS name
  with several addresses, a load balancer or a Kubernetes Service. The proxy
  does not know its peers and cannot move a client.
- In a failover two replicas can disagree for a short time, at the defaults by
  up to one probe interval (3 s; derived, not measured). A replica that cannot
  read SEMP holds its last target longer and then refuses on its own. A client
  that is sent to the old node is rejected or gets no answer and retries. No
  established connection is touched.
- Each instance needs its own source address toward the brokers, for its own
  port budget: separate hosts or nodes, or routed pod addresses. Replicas on
  one host behind a bridge network share the host's address and so one port
  budget: their caps add up against it, and they count as one instance for the
  sizing rule (derived, not measured).
- Source ports: toward one broker `ip:port`, `live connections + 60 s *
  clean closes per second` must stay under the local port range (28,232 by
  default) (derived, not measured).

## Secrets

Secrets are files, never environment variables or command-line arguments.

| Runtime | Given as | Where the bytes rest |
| --- | --- | --- |
| Compose | host files under `secrets/`, mounted at `/run/secrets/` | the host files themselves, not encrypted |
| Quadlet | `Secret=` of the Podman secret store of the runtime user | the store's file driver and, while the container exists, a copy in the container's own directory under the Podman storage (rootful: `/var/lib/containers/storage`); neither is encrypted on disk |
| Kubernetes | a Secret volume, `defaultMode: 0400`; with `fsGroup` 65532 the kubelet adds read for that group (effective 0440, owner root) | etcd (enable encryption at rest) and a tmpfs on the node |

**Compose file ownership.** Compose ignores `uid`, `gid` and `mode` for file
secrets, so the host files are mounted with their own: they must be owned by
65532 with mode 0400. With rootless Docker, uid 65532 of the container is a
subordinate uid of the host; own the files with that uid instead.

## Seccomp: a known gap

The Compose and quadlet examples run under the container engine's default
seccomp profile and do not name one of their own, because naming a profile
needs a file on the host. Do not switch seccomp off. The Kubernetes example
asks for `RuntimeDefault`.

## Reload, every runtime

The reload command, or the watcher, only starts the attempt; it reports success
even when the proxy refuses the file. Look for `reload accepted` or
`reload rejected` in the log. A rejected file changes nothing in the running
proxy, but one that is invalid stops the next start. `mode`, `group`,
`admin.bind` and `admin.pprof` need a restart (`operations.md`, Reload).

## Docker Compose

Files and steps: `deploy/compose/README.md`.

- Reload: edit `config.yaml` in place, then
  `docker compose -f compose.yaml kill -s HUP solace-proxy`.
- Upgrade: set the new tag and digest in `.env`, then
  `docker compose -f compose.yaml up -d`. The container is stopped and created
  again; connections are drained and then closed. Upgrade one host at a time.

## Podman quadlet

Files and steps, rootful and rootless: `deploy/quadlet/README.md`.

- Reload: edit the installed `config.yaml` in place, then
  `sudo systemctl reload solace-proxy.service`
  (`systemctl --user reload` when rootless). A file that was replaced, not
  edited, needs a restart of the service. The command succeeds even when the
  file is refused; the log line `reload accepted` or `reload rejected` tells.
- Upgrade: `podman pull` the new tag and digest first; when that succeeds, set
  them in `Image=`, then `daemon-reload` and `restart`. Upgrade one host at a
  time.

## Kubernetes

Files and steps: `deploy/kubernetes/README.md`.

- Reload: change `config.yaml` and `kubectl apply -k`. The ConfigMap keeps its
  name (no hash), so no pod is rolled: after the kubelet's delay, typically up
  to a minute or two (not measured), each pod's watcher
  (`reload.watch_interval: 10s`) reloads. A rejected file stays in the
  ConfigMap and a pod that starts reads it and exits: correct it and apply again
  at once. `mode` and `group` need
  `kubectl -n solace-proxy rollout restart deployment/solace-proxy`;
  `admin.bind` stays on the wildcard address for the probes, so `admin.pprof`
  cannot be used.
- Upgrade: set the new tag and digest and apply. The rollout replaces one pod
  at a time, with no surge; a stopping pod accepts for `pre_stop_delay`, drains
  and then closes what is left, and the clients reconnect.
- Each replica takes a node of its own (required anti-affinity), so at least
  three schedulable nodes are needed.
- The Service is `ClusterIP`. Access from outside the cluster is the
  operator's to add. With the default `externalTrafficPolicy` (`Cluster`) of a
  LoadBalancer or NodePort Service the proxy sees a node's address instead of
  the client's; `externalTrafficPolicy: Local` keeps it. Check the client
  address in the logs before relying on `allow_sources` or
  `limits.max_per_source`. With `Local`, `shutdown.pre_stop_delay` must cover
  the external load balancer's health check, and
  `terminationGracePeriodSeconds` must stay above the sum of the `shutdown`
  values.
- The NetworkPolicy opens the listener ports and allows the admin port from
  the namespace `monitoring` only; it needs a network plugin that enforces
  policies.

## Reaching the admin endpoint

The admin port is not published; `/status` and `/metrics` are read from the
host.

- Rootful Podman:
  `ip=$(sudo podman inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' solace-proxy)`,
  then `curl -s http://$ip:9900/status`.
- Rootless Podman: the same inspect without `sudo`, then
  `podman unshare --rootless-netns curl -s http://$ip:9900/status`.
- Rootful Docker:
  `ip=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' $(docker compose -f compose.yaml ps -q solace-proxy))`,
  then `curl -s http://$ip:9900/status`.
- Rootless Docker: the address is inside the RootlessKit namespace and is not
  reachable from the host without `nsenter`.
- Kubernetes:
  `kubectl -n solace-proxy port-forward deployment/solace-proxy 9900:9900`,
  then `curl -s http://127.0.0.1:9900/status` (one pod at a time).

The container address changes when the container is created again, so a
Prometheus on another host cannot scrape the Compose and quadlet examples as
shipped.

## Probes and health

`/healthz` is liveness and `/readyz` is readiness; neither depends on a
broker (`operations.md`). Compose and quadlet run
`solace-proxy healthcheck`, which asks `/readyz`, because the image has no
shell. The admin port is never published by the examples.
