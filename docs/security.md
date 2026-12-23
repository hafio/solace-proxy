# Security

The controls of design section 10, as they stand in the code. This file
grows with each work order; it holds the admin endpoint, the logs, the metrics
and a pointer for secrets at rest so far. The threat table itself is `docs/plan/design.md` section 10.

## Admin surface (`internal/admin`)

- Read-only. Only `GET` and `HEAD` are served; every other method gets 405
  with `Allow: GET, HEAD`. There is no write endpoint and no control channel.
- Its own listener. The design (13) has the standard runtime examples never
  publish it, the transparent set bind it to a loopback or a named management
  address, and the Kubernetes example add a NetworkPolicy. The Compose,
  quadlet and Kubernetes examples are in the repository and
  `deploy/posture_test.go` pins that none of them publishes the port (the dev
  stack publishes it on `127.0.0.1` only); the transparent sets are not there
  yet. The configs in `deploy/examples` and of the three examples bind
  `0.0.0.0:9900`, which is safe only inside a container that does not publish
  the port. The config check refuses a wildcard `admin.bind` only while a
  listener has `upstream_source: client`. A named management address is
  exposure the operator owns.
- Server timeouts and limits: read-header 5 s, read 10 s, write 60 s, idle
  60 s, 16 KiB of headers. A slow client is cut; a cancelled context ends the
  listener and every connection at once.
- An exact path switch, not a `ServeMux`: no redirect, so no response ever
  repeats a request's path or query. Unknown paths and wrong methods get a
  fixed one-line JSON body. Every response is `Cache-Control: no-store` and
  `X-Content-Type-Options: nosniff`.
- `/debug/pprof` is mounted only when `admin.pprof` is true, which the config
  allows on a loopback bind only. `pprof` is reachable only through the admin
  listener; its `cmdline` shows the process arguments, which never hold a
  secret (secrets are files, never argv or environment). A local client can
  also ask for a CPU profile or an execution trace of as many seconds as it
  likes: Go extends the write deadline by that time itself, so the write
  timeout does not bound it, and it ends when the client goes away (loopback
  only, opt-in).
- `/status` is built from the `model` seams only. No type behind it has a
  field for a secret or a credential file path, so none can be rendered. Every
  string that came from a broker is cut to 256 bytes with invalid UTF-8
  replaced, then escaped by the JSON encoder (quotes, line feeds, `<`, `>`,
  `&`, U+2028 and U+2029), so broker text cannot break the document or inject
  markup into a page that renders it.
- The endpoint keeps no global state: the registry, the clock, the logger and
  the host name are injected. The server's own error log goes to the injected
  logger, never to the default one.

## Metrics (`internal/metrics`)

- An injected registry; never the default Prometheus registry.
- Every series is registered from the `model` tables. A call that does not fit
  its definition (unknown id, wrong label count, a value outside the fixed
  list of its label, a negative or NaN counter amount, invalid UTF-8) is
  dropped and reported; it never panics and never creates a series.
- Label values come from validated config or fixed words; broker text and
  client input (an SNI value, a role or status text) are never labels. A
  hostile text that reaches a label with a fixed list is refused by that
  check. The labels without one (site, node, VPN, listener, route, version,
  commit) take what the caller passes, escaped: there the rule rests on the
  callers passing config names only.
- The exposition escapes label values (backslash, double quote, line feed),
  so a VPN name with a space, a quote or a backslash stays one value on one
  line. Help texts are cut like broker text.
- At most 4 scrapes run at once; a further one gets 503.

## Logs (`internal/admin`, logging setup)

- `log/slog` text handler, so an attribute value with spaces, quotes, line
  feeds or invalid UTF-8 is quoted and escaped and cannot forge a line or an
  attribute. Callers cut broker text to 256 bytes first; an SNI value is cut
  to 255 bytes and quoted by `internal/proxy`.
- No secret value and no credential file content in any line: the `Secret`
  type masks itself in `String`, `GoString` and `LogValue`. A credential
  error names the file path (the operator needs it) but never the content;
  `/status` and the metrics never show the path.
- The time of a line is the injected clock in UTC; the rate limiter is one
  shared clock-driven instance, one line per key and minute, so a flood of
  rejects or panics cannot flood the log.
- The startup summary is written at every level through its own handler and
  carries `instance`, so the first line of a log names the process.

## SEMP probing (`internal/probe`)

- The credentials travel as Basic auth at a login, over TLS unless the named
  opt-in `probes.semp.allow_plaintext` is used. Later requests carry the
  broker's `Session` cookie instead, which is as good as the credentials for
  SEMP until the session ends. It is held in the `Secret` type, in memory
  only, and reaches no log line, error text, `/status` or metric.
- A kept connection and its cookie are given up when the node's address
  changes, so a cookie is not sent to a new address; a cookie is not used
  after the credentials in force have changed.

## Secrets at rest and container posture

Where the SEMP credentials rest with each runtime (host files, the Podman
secret store, etcd and a tmpfs; none of them encrypted by the examples) is in
`deployment.md`, section Secrets; the seccomp gap is in its section Seccomp.
The posture lines of the examples are in design 13, and
`deploy/posture_test.go` pins them.
