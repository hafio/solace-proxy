# Changelog

## Unreleased

### Added

- Layer 4 pass-through proxy for one group of Solace PubSub+ software
  brokers, in standard mode. TLS is never terminated.
- Deployment shapes: HA only, DR only, HA with DR, and HA with DR on one site
  only.
- Routing by what the brokers report over SEMP (a read-only account): new
  connections go to the serving node, per message VPN in DR mode, including
  VPNs pinned to a site. A route with no node to serve it resets new
  connections; established connections are never moved or closed by a routing
  change.
- A hold that keeps the last target for a limited time when the signal is
  lost or in conflict.
- Listeners for `tcp`, `tcps`, `ws`, `wss`, `http` and `https`, with per node
  backend port overrides.
- Routing by TLS server name (SNI) on `tcps`, `wss` and `https` listeners in
  DR mode.
- Role-targeted routes: the standby node, the standby site or a named site.
- Source allow-list per listener, connection caps (global, per listener, per
  source address), limits on handshake, dial and half-close time, and TCP
  keepalive on both legs.
- One strict YAML config file, checked by `solace-proxy check-config`;
  credentials and CA bundles are read from files.
- Reload on SIGHUP or by file watching, without closing established
  connections.
- Graceful shutdown: not ready first, then drain, then a spread close.
- Admin endpoint, read-only: `/healthz`, `/readyz`, `/status` and Prometheus
  `/metrics`; `solace-proxy healthcheck` for container health checks.
- Structured logs with optional per-connection lines, and start-up checks of
  the host limits.
- Container image build and examples for Docker Compose, Podman quadlet and
  Kubernetes.
- The SEMP probes keep their connection and the broker's session cookie
  between polls instead of logging in on a new connection every time, so that
  the proxy does not use up the SEMP sessions of a broker. A query that gets
  an error reply of its own does not make the proxy log in again every few
  polls; a query that is answered 401 or 403 still logs in at every attempt.

### Not included yet

- Transparent mode.
- Measured capacity figures: sizing and default limits are design figures.
