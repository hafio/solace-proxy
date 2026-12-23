# Architecture

The target design is `docs/plan/design.md`; this file records what exists
in the tree and grows with each work order.

## Package map

Allowed internal imports (design section 11; a test parses every package's
imports and fails on anything else).

| Package | May import (internal) |
| --- | --- |
| `internal/model`, `validate`, `secret` (exist) | nothing |
| `config` (exists) | `model`, `validate`, `secret` |
| `probe` (exists) | `model`, `secret`; its test files also `fakebroker` |
| `proxy`, `state`, `admin`, `metrics`, `sysinfo` (exist) | `model` |
| `fakebroker` (exists) | `model` |
| `testkit` (exists) | `model`; imported by test files only |
| `app` (exists) | all of the above except `fakebroker` and `testkit`; its test files also `testkit` |
| `archtest`, `integration` (test files only), `tools/fakebroker`, `tools/labcapture`, `tools/loadgen`, `deploy` tests (exist) | anything; nothing imports them |
| `cmd/solace-proxy` (exists) | `app`, `config`, `model` |

Version and commit are the link-time variables `main.version` and
`main.commit`; `main` passes them down as a `model.BuildInfo` value.

## Boundaries

What exists so far, and what each package must not do:

- `internal/model`: plain types and the seams the other packages share
  (ids, enumerations, records, settings structs, `Snapshot`, `Recorder`,
  `Clock`, `Dialer`, `LogLimiter`, `BuildInfo`, and the source interfaces
  for the snapshot, heartbeats, readiness and the `/status` header) and the
  text helper that cuts broker
  text to 256 bytes. It does no I/O beyond the log limiter and the text
  helper, and imports nothing from this module.
- `internal/validate`: the central validation gate and the only place a
  grammar lives. Anything user-supplied that reaches a shell, a CLI call
  or an interpreter goes through it; no other package parses or checks such
  input itself. It imports nothing from this module.
- `internal/secret`: the masked `Secret` type and the file loader. A
  secret never reaches a log, an error or a format verb in clear text. It
  imports nothing from this module.
- `internal/config`: the one YAML file, typed and validated. `Parse(bytes)`
  does the strict decode (`gopkg.in/yaml.v3` with `KnownFields`), the
  defaults and every rule, reads no file and reports all problems in one
  error. Every scalar is read as text and judged by the rule registered in
  `internal/validate`; the rules that span fields (references, exclusivity,
  node counts per mode, uniqueness, the `semp.timeout` bound, the transparent
  rules) live in `loader.go` and `listeners.go`. The result holds the
  `model` settings structs, so the mapping that `app` does is a field read.
  `ResolveFiles` reads the credential and CA files through
  `internal/secret` and an injected `Reader`; `ReadFile` is the one bounded
  reader of the config file and the CA bundle (a regular file of at most 1 MiB,
  read with a limit) and is what `check-config`, `run` and reload use; `Hash` is the SHA-256 over the
  bytes of the config file only (no credential or CA content: `/status` shows it); `Diff` classifies a reload by bind address
  (design 7); `Report` is the text of `check-config`. The stage gate of
  WO-22 (`upstream_source: client`) is in the unexported `gates` of `parse`;
  `Parse` passes it closed. The warnings and notices of a load
  (`Config.Warnings`, `Config.OptIns`, and `Config.Notices` for every selector
  other than the default, `notices.go`) are returned, not logged: the
  package has no logger. The keys are documented in `docs/configuration.md`;
  a reflection test fails when a field has no rule or is missing from it.
- `internal/testkit`: fakes for tests only (fake clock, recording
  `Recorder`, loopback socket helpers). Only `_test.go` files import it;
  production code never does.
- `internal/fakebroker`: the fake broker of the tests and the dev stack.
  One `Node` is the SEMP v1 endpoint `POST /SEMP`, serving only the two
  probe bodies of design 4.1; any other path (`/health-check/...` and
  `/SEMP/v2/...` included) answers 404 and is counted, so a prober that
  asks for either fails its test. A `Script` sets the reply shapes (role,
  activities, VPN entries, paging and bad cookies, failures, delays, auth)
  and may be changed while the node runs. A `Backend` is the TCP side
  (echo, sink, announce). Delays and hangs wait on the injected
  `model.Clock`. Product code never imports it.
- `tools/fakebroker`: runs several fake nodes and backends from flags.
  `POST /control` on a loopback address (JSON: node, role, activity,
  mate_activity, vpn, failure) lets a running stack fail over; the tool
  refuses any other bind for it. The `fakebroker` stage of the
  `Dockerfile` builds it for the dev stack and sits before the runtime
  stage, which stays last.
- `tools/labcapture`: the lab capture tool of the lab spike (WO-04). Modes
  `capture`, `tcp-probe`, `rest-probe`, `sni-listen`, `forward` and
  `scrub`; every invocation is printed in `docs/plan/lab-spike.md`
  section 3. `capture` asks the two requests of design 4.1 (P1, P2a) and
  follows the paging cookie with `probe.CheckMoreCookie`, the prober's own
  check, which `internal/probe` exports for it together with the request
  bodies, the path and the page cap. `forward -transparent` is
  `transparent_linux.go` (option numbers and `setsockopt` from
  `golang.org/x/sys/unix`) plus a stub elsewhere; the hook and the dial
  logic take both as values, so the tests need no capability. It is built
  by the module's `go build ./...` and is not part of the image.
- `tools/loadgen`: the load generator of the capacity gates (WO-18).
  `loadgen -h` lists its flags and `docs/capacity.md` has the commands. It
  takes its error classes from `internal/proxy` and its flag checks from
  `internal/validate`. It is not part of the image.
- `internal/proxy`: the data plane. `Listen` binds one bind address with
  a `net.ListenConfig` (client keepalive, MPTCP off). `StartListener`
  runs its accept loop, which ends only when the socket is closed, backs
  off from 5 ms to 1 s on every other error and ticks its heartbeat
  through a listener deadline. `Handler.Handle` runs the connection path
  of design 6.1 for one accepted connection: the source allow-list on
  the address the `PeerAddr` hook returns, the caps of the `Registry`,
  the absolute handshake deadline, a peek slot of the listener and
  `Peek` on an SNI listener, the route's outcome from the snapshot in
  force at that moment (`Snapshot.Decide`), a dial slot of the node and
  the dial of the snapshot's addresses (last good first, `backend_port`
  or the node's override), then `Relayer.Relay`. Every refusal resets
  the client, counts `connection_rejects_total` and writes a
  rate-limited line; a close adds the byte counts and writes the close
  line. The settings the path reads per connection (`Settings`: limits,
  keepalive, `log.connections`, topology) travel with the route tables
  (`RouteTables.WithSettings`), so one atomic pointer publishes both and
  a reload applies to new connections only. `Handler` is also the
  `model.ListenerStatusSource` of the admin endpoint, and `NewDialer` is
  the `model.Dialer` on `net.Dialer`. A node address that connected
  last is tried first until a dial to it fails, and each address but the
  last gets at most the time left to the handshake deadline divided by
  the addresses left (`dialShare`). A panic in the path of one connection
  is recovered by its connection goroutine, which logs it at ERROR with
  the stack, at most one line per listener and minute, the next line
  carrying the count held back; `Handle` closes both sockets in a deferred step, so the
  panic ends only that connection. A shutdown stop reaches a connection
  in its handshake too: the peek sets its read deadline through the
  `Stopper`, which keeps the deadline of a stop, and the dial registers
  the cancel of its context with `Stopper.OnStop`.
  `Relayer` relays one connection on two raw
  `*net.TCPConn` and reports the bytes each way and a close reason; the
  copy step is a function value. A `Stopper` is the handle through which
  shutdown ends a connection at a clean point (a FIN after the last
  relayed byte) instead of closing its sockets. `Registry` holds the open
  connections in 64 shards, applies the global, listener and per-source
  caps that come with each admission, sets `connections_open`, and is the
  handle for shutdown (`Wait`, `CloseAll`). `SetLegOptions` sets keepalive
  and `TCP_USER_TIMEOUT` on a leg; `IsReset`, `IsRefused` and `IsPortExhausted` hide
  the errno difference between Linux and Windows. `Peek` reads a
  client's ClientHello through `crypto/tls` over a recording connection
  that never writes, closes or moves a deadline. It reads at most 66 KiB
  under one absolute deadline, returns every byte it read for replay, and
  reports one of four classes (not TLS, timeout, hello without SNI, hello
  with SNI). The server name is client input: it is logged only through
  `model.SNIText` and never becomes a metric label. `NewRouteTables`
  builds one immutable `RouteTable` per bind address, indexed in the
  order of `model.RouteIDs`; `RouteTable.Decide` turns a peek result into
  a route or a reject reason with the `sni_peek_total` result label.
  `RouteTableStore` publishes the whole set through one atomic pointer,
  so a reload swaps every table in one step. The tables carry the
  configured nodes as well: a `Dial` of a node that the snapshot
  describes otherwise is refused with `starting` (E52), so a backend port
  and an address are never of two configurations. The package parses no
  TLS itself.
- `internal/probe`: asks every node what it is. One `http.Transport` per
  node (no environment proxy, no compression, no redirects, HTTP/1.1, TLS
  1.2 or later; name resolution and the handshake run inside the one request
  deadline). Connections are kept, and so is the broker's SEMP session
  cookie, which a request carries instead of Basic auth: a refused cookie
  is followed by a new login in the same request, a failing reply gives the
  cookie up only for a request kind that had worked with it, and a change of
  the node's address or of the credentials gives up what was kept
  (`session.go`). Two probers: P1 `show redundancy` and, in
  `dr` mode, P2a `show message-vpn *` with a paging loop whose cookie is
  checked against an allow-list before it is sent back. Every failure
  ends in one class (timeout, connect, tls, auth, redirect, http,
  execute, parse) and every text from a broker passes `model.BrokerText`.
  One goroutine, the round runner, owns all per-node state: it ticks on
  the injected clock, skips missed ticks, closes a round when every
  request has ended or at tick + interval - 1 s, and hands exactly one
  `model.RoundResult` per round to the sink. A request's time limit is
  counted from its round's tick, and at a tick or a round close the runner
  first ends every request whose limit has been reached, so with the
  timeout equal to the interval a request starts at every tick. The
  runner books every request exactly once and alone observes its duration
  and logs its failure; a result that ended after the limit is the
  timeout, and a report that arrives after the runner ended the request
  is dropped. A rejected credential starts
  a per-node backoff shared by both request kinds; a reload ends it. A
  DNS task refreshes addresses (the last good answer is kept) and a
  watchdog emits synthetic results when nothing was published for
  `(fall + 1) * interval`. `app` drives it with `New`, `Start`, `Prepare`,
  `Apply` and `Close`; `Close` joins every goroutine. Credentials never reach a
  log line, an error or a request URL.
- `internal/state`: pure rule functions plus the store; no I/O, no
  goroutine, no clock but the injected one; the only writer of node, site
  and VPN state. See "The state machine" below.
- `internal/metrics`: `New(registry, onDrop)` registers every id of the
  `model` tables, the Go collector and the process collector on an injected
  registry (`NewRegistry` makes one) and returns the `model.Recorder`;
  `Handler` serves the registry as the Prometheus text format. A call that
  does not fit its definition is dropped and handed to `onDrop`, never a
  panic and never a new series. No global registry.
- `internal/admin`: the read-only admin server (`New(Deps)`, `Serve(ctx,
  listener)`; GET and HEAD only, server timeouts, an exact path switch) with
  `/healthz` (heartbeats), `/readyz`, `/status` (`status.go`: the JSON of
  design 9, built from the `model` seams) and `/metrics` (a handler that
  `app` takes from `internal/metrics`); `/debug/pprof` only when enabled.
  It also holds the logging setup (`logging.go`): `NewLogging` builds the
  `slog` text handler (UTC, injected clock, one `component` per line), the
  shared `model.LogLimiter` (one minute window) and the `log.connections`
  value that `internal/proxy` reads; `LogStartup` writes the one line every
  level shows. Design 11 names no package for the logging setup; it lives
  here until the human decides otherwise.
- `internal/sysinfo`: the reads of the self-checks of design 8 -- the hard
  `RLIMIT_NOFILE`, the ephemeral port range, the pipe probe (one pipe
  created, `fs.pipe-user-pages-soft` and `-hard` read), `somaxconn`, and
  `GOMEMLIMIT` and `GOMAXPROCS` -- held in one `Reader` of functions, so a
  test injects any answer or failure. The reads are in `sysinfo_linux.go`;
  every other build has stubs (`sysinfo_other.go`) that return an error
  wrapping `errors.ErrUnsupported`. It decides nothing: `app` compares and
  logs.
- `internal/app`: the wiring of the process (WO-13a). `Run(ctx, Process)`
  takes everything from the operating system through the `Process` struct
  (config path and reader, credential files, host name, `Listen`, the signal
  channel, the control-plane clock and the wall clock of the data plane, the
  log writer, the dialer, the resolver and the `sysinfo.Reader`), so the
  tests fail each seam in turn; `OSProcess` fills it with the real ones, and
  `RunOS` and `HealthcheckOS` are what `main` calls. The start is a list of
  named stages in the order of design 8 (`build.go`): load and parse the
  config, read the credential files, logging, metrics, the self-checks
  (`selfcheck.go`, whose figures and queued lines wait for the summary), the
  startup summary with their results and the opt-ins in use, the opt-in
  gauges and warnings, the state store, the route tables (with the proxy settings: a table set
  without them admits nothing), the relayer, the registry, the connection
  handler, the prober, the admin endpoint, then the binds (admin first, then
  every listener, so a failed bind leaves nothing open), the probe rounds,
  the admin server, the accept loops and last the "listeners bound" fact of
  `/readyz`. Every stage that brings something up registers its teardown, and
  both a failed start and `stop` run them last first (`stop.go`); every wait
  of the stop is bounded on the process clock. The state store owns the
  target-change log line and `route_target_changes_total`; `app` wraps the
  recorder (`counting`) to give `/status` its per-route count from the same
  event. The round results go straight into `Store.Apply`, which is safe for
  concurrent use and never blocks past the prober's `Close`. `stop` (`stop.go`)
  runs the shutdown sequence of design 8 on the control clock -- not ready,
  `pre_stop_delay`, close the listening sockets, `drain_timeout`, then
  `registry.CloseAll(close_spread)` and a final wait of 2 s -- before the
  teardowns run in reverse start order, so the admin endpoint and the probe
  rounds run through it; the accept loops' heartbeats leave `/healthz` once
  the loops have ended on purpose; a further signal is a logged no-op (E70).
  `reload.go` is the hot reload of design 7: one goroutine takes SIGHUP
  (`Process.Reload`) and the file watcher (a ticker on the control clock, a
  SHA-256 over the config file and the files it names, kept in memory), so
  reloads are serialized and waiting triggers coalesce. An attempt validates
  (`loadCandidate`), prepares (`prepareReload`: route tables, probe set, new
  sockets and their unstarted accept loops) and commits (`commitReload`),
  which calls only what prepare has checked: `state.Store.Reload`,
  `probe.Prober.Apply` (from `Prepare`) and `admin.Logging.Apply`. The config
  and its hash are one atomic pointer (`instance.cur`); the route tables carry
  their settings and are another. The connection path reads those tables and
  the state store's snapshot, which follows at `Store.Reload`; a connection
  whose route selects another VPN or target than the snapshot's route is
  refused with `starting`. In the commit everything that cannot block runs
  before the hand-over to the round runner; the wait for removed accept loops
  is bounded, and a hand-over that lasts longer than that bound is one ERROR.
  The accept loops read the interval in force and are woken by
  `Listener.Wake`; their heartbeats are named by the bind. The registry forgets
  the `connections_open` series of a removed listener
  (`Registry.SetListeners`). The watcher's first digest is taken before the
  start reads the files, and the watcher stops once shutdown has started.
  Shutdown step 1 waits for a reload in flight, at most 10 s (E71).
  `healthcheck` (`health.go`) reads only `admin.bind` from the config
  (`config.AdminBind`) and asks `/readyz`. Two clocks: the control clock also
  decides a connection's route (valid_until and the holds are stamped on it,
  through `proxy.HandlerOptions.DecisionClock`) and paces the registry; the
  wall clock only sets socket deadlines.
- `internal/integration`: test files only. `TestSmoke...` starts the whole
  proxy in process over the fake brokers and checks `/status` against a real
  listener; nothing imports the package.
- `internal/archtest`: the import test. It holds the rule table
  (`rules.go`) and the tree walk (`archtest_test.go`); nothing imports it.
- `cmd/solace-proxy`: flags and subcommands, and the stamped version. It
  reaches the rest only through `app`, `config` and `model`.

Rules of design section 11, in short:

- No cross-module imports: packages talk through the types and seams in
  `model`. A type two packages need moves to `model`.
- No global mutable state and no `init` wiring. Each package exports
  `New...(deps)` returning a small interface or a struct of functions, and
  the caller passes what it needs (clock, recorder, dialer).
- Errors are wrapped with `%w` and say what failed, the offending value
  (secrets masked) and what to do next.
- Code that needs an OS lives in a `_linux.go` file plus a stub with the
  opposite build tag, each with its own test.
- Plain ASCII in every file.

## The state machine (`internal/state`)

`internal/state` turns the round results of the prober into the snapshot
that the data plane and the admin endpoint read. The rules are R8 to R30
of `docs/plan/scenarios.md` section 3; how the store keeps them is
`docs/plan/design.md` sections 4.3 to 4.11 and 7. This section records
what is in the tree and does not restate the rules.

### Driving the store

| Call | What it does |
| --- | --- |
| `state.New(state.Deps)` | takes the clock, the recorder, the logger, the log limiter and the settings; validates the settings; publishes the initial snapshot (every route `Refuse(starting)`, `valid_until` not set) |
| `(*Store).Apply(model.RoundResult) bool` | applies one round, real or synthetic, and publishes at once; false means the result was dropped because its round number is at or below the last one applied |
| `(*Store).Reload(state.Settings) error` | commits changed settings (R27): a re-evaluation, not a round; an error means the reload was refused (invalid settings, a changed `mode`) and the running settings stay in force |
| `(*Store).Snapshot() *model.Snapshot` | the snapshot published last, never nil, read without a lock (`model.SnapshotSource`) |

`state.Settings` is what the store needs of the configuration, as plain
`model` structs (`Mode`, `Nodes`, `VPNs`, `Listeners`, `Probes`,
`Resolution`); `app` maps the loaded configuration to it. `Apply` and
`Reload` are serialised by one mutex, and a published snapshot is never
changed. The store starts no goroutine and owns no timer: the prober owns
the ticker and the watchdog and hands in every result, the synthetic ones
included. The watchdog's wait counts from `Snapshot().Round().Published`, or
from a later restart of the ticker.

### One round

`Apply` works in this order. Every deadline is judged against the round's
tick, not against the time of publication.

| Step | Rules | Code |
| --- | --- | --- |
| sample of each node | R8, R11, R12 | `SampleOf`, `FailedSample` (`sample.go`) |
| debounce, verdict | R10, R11 | `Debounce.Next` (`debounce.go`) |
| latest answer and claim end, readings, mate's view | R30, R29, R17 | `applyNode` (`store.go`), `CurrentReadings`, `KeptReadings` (`vpn.go`), `MateOf` (`site.go`) |
| site result, hold, standby node, HA episode, seen settled | R13 to R15, R30 | `ResolveSite`, `StandbyOf`, `NextPrevious`, `NextSettled` (`site.go`) |
| warm-up count | R26 | `Apply` (`store.go`) |
| VPN values, VPN result, DR episode, seen settled | R19 to R22, R29, R30 | `SiteValue`, `ResolveVPN`, `NextSettledVPN` (`vpn.go`) |
| the four slots of each VPN | R23 rows 2 to 8 | `SlotsOf` (`slots.go`), `SlotOutcome` (`route.go`) |
| round record with `valid_until` | R28 | `Apply` (`store.go`) |
| route outcomes and deadlines | R23, R24 | `SelectionOf` (`slots.go`), `NodeOutcome`, `ApplyStarting`, `Earliest` (`route.go`) |
| consistency checks | R4, R18 | `Judge...`, `StepCheck`, `OutageOf` (`checks.go`) |
| snapshot and gauges | design 4.9, 9 | `publish`, `gauges` (`store.go`) |

The functions of `sample.go`, `debounce.go`, `site.go`, `vpn.go`,
`route.go`, `slots.go` and `checks.go` are pure: values in, values out, no
clock and no log. `store.go` keeps the state between rounds, calls them
and writes the log lines and the metrics.

### What the store keeps

- Per node: the verdict with its rise count and fall run, the latest
  sample that is not `pending`, the latest answer with its tick, the claim
  end of the last `A`, the hold start, the readings of its last P2a
  answer, the mate's view and the last P1 and P2a outcomes.
- Per site: the result (`Resolved`, `Held` with its deadline and cause, or
  `Unresolved` with a reason), the standby node, the previous target,
  the HA conflict episode and the mark "seen settled" (below).
- Per VPN (`dr` mode): the site values, the result with the active and the
  standby site, the DR conflict episode, the mark "seen settled" and the
  four slots. A route is an
  index into the slots, or a named site; `SelectionOf` maps a route's
  selector once, at `New` and at `Reload`.
- A dial carries one deadline and its cause: the earliest of the site's
  hold, the deadline of a conflict-held result and the end of a kept
  reading it rests on. `model.Snapshot.Decide` compares it, and
  `valid_until`, with the clock for every connection.
- Per node the store also keeps whether the node is the site's resolved
  node; when it stops being that, outside an HA conflict, its kept
  readings end at that tick (`endKept`, `EndKept`), so they are not in
  force again when the node is the resolved node again.
- Every slot of a VPN rests on the active site: a slot on the standby site
  carries the hold of the active site as well, and no slot dials while the
  active site's value is not `Up`. A standby-site slot does not dial either
  once the kept reading of the standby site has ended: `signal-lost` until
  the next round, then `standby-unavailable`. During a conflict-held result a
  site in an HA conflict is the exception to both.
- Seen settled (R30 point 2, design E64): one mark per site and one per
  VPN, kept by the store only and not part of a snapshot. `NextSettled`
  sets a site's mark in a round whose result is a dial while another
  node of the site has the sample `N`; `NextSettledVPN` sets a VPN's in a
  round whose result names an active site while the other site has a
  current value other than `Up`. Every result that is not a dial clears
  it. `ResolveSite` and `ResolveVPN` take the mark as input: a conflict
  that opens or returns with the mark unset has no held target and is
  refused at once, and the outcome says so (`NotSettled`) for the ERROR
  line, whose held target then reads `HeldNotSettled`.

### Reload

`Reload` never rebuilds the state (R27, design 7). A node whose identity
is unchanged keeps everything; a changed or new node starts `UNKNOWN` and
keeps only its latest answer and claim end, for the claim; removed nodes,
VPNs and routes drop their state and their metric series. Claim ends, the
ends of kept readings and episode deadlines are lowered to the new `fall`,
`interval` and `hold`, never raised. A site whose nodes changed, and a VPN
whose inputs changed, is computed again at the tick of the round the
snapshot rests on, without samples: it opens, continues and closes no
episode, a conflict it meets is refused at once with nothing held, and it
loses the mark "seen settled", which a re-evaluation never sets. The
snapshot keeps the round number, tick, publish time and `valid_until`.

A hold of R14 is judged at the commit with the `hold` in force until then,
so only a hold that still runs takes the new value; one that has run out
by the clock is not revived. A kept VPN takes its new spec when the
settings are installed, so a `pinned_site` changed before the first round
applies to that round.

### Checks, logs and metrics

The checks of design 4.11 change no route. They are judged on answers of
the same round; a round that does not carry the answers leaves a condition
as it was. The log messages are the exported `Msg...` constants of
`store.go`; a test asserts level and message. The store records the
gauges and counters of design 9 that describe nodes, sites, VPNs, routes
and cross-checks, and forgets the series of a removed node, site, VPN or
route.

### How to change a rule

1. Change `scenarios.md` section 3 and `design.md` section 4 first.
2. Change the pure function named in the table above, and its rule test
   in `rules_test.go` (`TestR13/rule4`, `TestR23/row6`, ...).
3. Replay the scenarios that cite the rule: `scenarios_ha_test.go` (SC1 to
   SC30), `scenarios_dr_test.go` (SC31 to SC53), `scenarios_more_test.go`
   (SC54 to SC71), `tm_test.go` (TM1 to TM12). A scenario is a list of
   steps on the fake clock (`harness_test.go`): a step feeds a round and
   compares the published snapshot; `reload`, `watchdog`, `lag`, `clock`
   with `decide`, `logs` and `nologs` cover the rest.
4. `TestStoreInvariants` (seeded, randomized) must stay green: it checks
   the invariants of design 15 on every published snapshot.

## The import test

`internal/archtest` parses every Go file under the module root with
`go/parser` (imports only) and checks each import of this module against
the table above. The walk skips `.git` and other hidden directories, `dist`,
`graphify-out`, `scripts`, `docs` and `testdata`.

- A package may import what its row allows and nothing else.
- The `_test.go` files of a package follow its row plus `internal/testkit`.
  An external test package (`package x_test`) may import `x`.
- `internal/testkit` is imported by test files only.
- Nothing imports `internal/archtest`, `internal/integration`, `tools/*` or
  `deploy`.
- The table names top-level packages. A directory with Go files that has no
  row, a sub-package such as `internal/proxy/wire` included, fails the test
  and the message names the directory.
- Every failure names the file, the forbidden import and the row that
  forbids it. Fix it by moving the shared type to `model`, or by changing
  the table (next section) in the same change.

### How to add a package

1. Add its row to the table in `docs/plan/design.md` section 11.
2. Add the same row to `lookup` in `internal/archtest/rules.go`, and the
   cases for it to `checkCases` in `internal/archtest/archtest_test.go`.
3. Update the package map above.

The two tables are changed together, in the same change as the package; the
test only reads `rules.go`, so a row that exists in one place only is drift
the reviewer has to catch.

## How to add a validated field

1. Take the field's config path as design section 3 writes it, for example
   `limits.max_peeks` or `listeners[0].sni.routes[2].host`.
2. Work out the registry key: `validate.Key` empties every bracket pair, so
   the key is `listeners[].sni.routes[].host`. A map entry is
   `listeners[].backend_port_overrides[]`; an entry of a list field uses the
   list's key.
3. Reuse a grammar that exists in `internal/validate` (`Name`, `Host`, `Int`,
   `Duration`, `Enum`, `FilePath`, `BindAddr`, `AllowSource`, ...). If none
   fits, add one function `Foo(field, value string) error` next to the related
   ones.
   - It reports every failure with `NewError(field, value, rule, hint)`, never
     `fmt.Errorf`.
   - It never copies the value into the rule or the hint; `NewError` decides
     whether the value is safe to echo.
   - It rejects and never repairs.
4. Register the rule in `buildRules()` in `internal/validate/registry.go`:
   `add("<key>", "<one-line grammar>", <Check>)`. Wrap it in `Optional(...)`
   only where the design says an empty string means "not set". A list field
   sets `CheckList` as well (see `listeners[].allow_sources`). A range is an
   `IntRange` or `DurationRange` value from the design table.
5. Add one row to `samples()` in `registry_test.go` (key, a good value, a bad
   value). `TestEveryRuleHasASample` fails when a key has no row or a row has
   no key.
6. For a new grammar, add a table test in the matching `*_test.go` and one
   entry in `grammars()` in `helpers_test.go`, so the shared hostile-input
   test (newline, NUL, shell characters, `%`, angle brackets, invisible
   Unicode, invalid UTF-8) covers it.
7. In `internal/config`, add the field to its raw type in `raw.go` as a
   `text` with its yaml tag, and load it in `loader.go` or `listeners.go`
   with `l.value(path, text, default)` (or `l.dur`, `l.count`, `l.flag`),
   which applies the registered rule to the text exactly as the file has it
   and records the error; never hand-roll a check. The grammar functions also
   return the parsed value (`Duration`, `BindAddr`, `AllowSources`,
   `SNIHost`), which `config` uses instead of parsing again. Document the key
   in `docs/configuration.md`: a reflection test fails when a field has no
   rule, a rule has no field, or a key is missing from that file.
8. Rules that need more than one field (references, exclusivity,
   `semp.timeout` against `interval`, uniqueness across entries) stay in
   `internal/config`. They build their errors with `validate.NewError`, so the
   format and the echo policy stay the same.

## How to add a metric id

1. Put the series in design section 9 first: full name, label set, and any
   fixed label-value list.
2. In `internal/model/metrics_ids.go`, add one constant to the `CounterID`,
   `GaugeID` or `HistogramID` block, before the unexported `...Count`
   sentinel. The iota value is the index into the table.
3. In the same file, add the entry at that index in `CounterDefs`, `GaugeDefs`
   or `HistogramDefs`: `Name` (`solace_proxy_` prefix; counters end in
   `_total`, histograms in `_seconds`), `Help` (one line of plain ASCII),
   `Kind` and `Labels`, and `Buckets` for a histogram.
4. Use `openLabel(name)` only for a label whose values are validated config
   names (site, node, vpn, listener, route) or the build's version and
   commit, and `fixedLabel(name, labelValues(AllX()))` for every other one.
   A fixed word list is an enumeration with an `AllX()` function in `enums.go`,
   `reasons.go` or `states.go`; new words go there, and callers never write
   the strings.
5. Add the metric to the golden table in `TestMetricTablesMatchDesign`
   (`metrics_ids_test.go`), and a new fixed list to
   `TestFixedLabelValueLists`. `TestMetricTablesAreConsistent` fails on a
   table gap, a duplicate or badly formed name or help text, or a wrong kind;
   `TestOpenLabels` fails on an open label that is not a config name,
   `version` or `commit`. In `internal/metrics/testdata/` add the line
   `<name> <kind>` to `metric_names.golden`
   (`TestMetricNamesGolden` fails without it) and, for a new fixed list on a
   counter or gauge, the line `<name> <label>=<values>` to
   `label_values.golden` (`TestLabelValueListsGolden` checks only the lines
   that are there).
6. `internal/metrics` registers by looping over `CounterIDs()`,
   `GaugeIDs()` and `HistogramIDs()` and reading `Def()`; it implements
   `model.Recorder` by looking the id up in that table, resolved once at
   construction (`Def()` rebuilds the table), and drops a call whose label
   count differs. A new id with existing label kinds needs no code
   there.
   A series of something a reload can remove is also dropped by its owner
   (`Recorder.Forget`, which takes gauges only).
7. Callers record with the constant and the label values in the order of
   `Def().Labels`. Tests inject `testkit.NewRecorder()`, read `Counter`,
   `Gauge` and `Observations`, and assert that `Violations()` is empty: a
   wrong label count or a value outside a fixed list is a violation.
8. Document the name and its labels in `docs/operations.md`, as a table row
   that begins with the name in backticks;
   `TestOperationsDocNamesEveryMetricAndReason` (`internal/admin/docs_test.go`)
   fails when a name or a reason `model` lists has no such row.

## How to add a probe kind

The two kinds today are P1 (`model.ProbeRedundancy`, `show redundancy`) and
P2a (`model.ProbeMessageVPN`, `show message-vpn *`, `dr` mode only). The code
handles exactly two: several places treat "not P2a" as P1, so a third kind
that skips one of them is silently read as P1.

1. Design first: the request, its reply, paging and failure classes in
   design section 4.1, the label value in section 9, and, when the answer
   changes a route, the rule in `docs/plan/scenarios.md` section 3.
2. `internal/model/enums.go`: a `ProbeKind` constant, added to
   `AllProbeKinds()`, which is the `probe` label of
   `solace_proxy_probe_total` and `solace_proxy_probe_duration_seconds`.
   Update `enums_test.go`, the two `probe` cases of `TestFixedLabelValueLists`
   in `metrics_ids_test.go`, and the `probe=` line of
   `internal/metrics/testdata/label_values.golden`.
3. `internal/model`: an outcome type beside `P1Outcome` and `P2aOutcome`
   (`records.go`), its field on `NodeResult` (`round.go`) with a presence flag
   like `HasP2a` when not every mode asks it, and on `NodeView`
   (`records.go`; copy any slice in `NodeView.clone`).
4. `internal/probe`, the request:
   - `probe.go`: the constant request body beside `bodyRedundancy` and
     `bodyMessageVPN` (nothing from config or a broker goes into it), and
     `kindIndex`, which answers 0 for every kind but P2a.
   - `reply.go`: the XML document type with `execResult()` and the function
     that turns it into the outcome, like `p1Doc` and `readP1`.
   - `semp.go`: the outcome fields of `requestResult`, a method like
     `p1Outcome`, a request method like `nodeClient.p1` that calls
     `nodeClient.fetch`, and its case in `nodeClient.run`, whose `default` is
     P1.
   - `labexport.go`: only when `tools/labcapture` is to send the request too.
5. `internal/probe/runner.go`, the round: the length of `nodeState.slots`
   (2), `kinds(mode)`, `dropUnusedKinds` when a mode does not ask the kind,
   and `closeRound`, which assigns `NodeResult.P1` for every kind but P2a.
6. `internal/fakebroker`: the same body in `classify`, the reply in
   `ServeHTTP` and `reply.go`, and its fields on `Script`; `Failure.Kind`
   then limits a failure to the new kind. `tools/fakebroker/control.go` when a
   running stack is to change it.
7. `internal/state/store.go`: the outcome on `nodeState`, filled in
   `applyNode` (a synthetic round carries no result) and copied into the
   `NodeView` of the snapshot. A node's sample comes from P1 alone
   (`SampleOf`, `sample.go`).
8. `internal/admin/status.go`: one more `requestStatus` entry in the node's
   `requests`. `TestStatusInitialGolden` compares with
   `testdata/status_initial.golden.json`; update the file when fields are
   added.
9. `internal/config/report.go`: the line `requests asked of every node per
   round` of `check-config`, and `report_test.go`. A kind with a setting of
   its own also follows "How to add a validated field".
10. Tests in `internal/probe`, in the style of `p1_test.go` and `p2a_test.go`
    (reply shapes), `failures_test.go`, `runner_test.go` and
    `labexport_test.go`; in `internal/fakebroker/node_test.go`; and the rule
    and scenario tests of `internal/state`.
11. Docs: `docs/operations.md` (`/status`, the `probe` label),
    `docs/behaviour.md`, `docs/configuration.md` where it names the requests,
    and the SEMP account note of `docs/deployment.md`.

## How to add a selector

A selector is the `target` block of a route: `site` (`active`, `standby` or a
site name) and `node` (`active` or `standby`). The role targets were enabled
by WO-16 (commit `2377170`), which shows the config, state and test side of
such a change. A new word goes through these, in order.

1. Design first: design section 5, and the R23 row in
   `docs/plan/scenarios.md` section 3 that says what the slot dials or
   refuses.
2. `internal/validate/registry.go`: the rules of `target.site` and
   `target.node` (`targetNode` is the enum), registered three times each
   (listener, `sni.default`, `sni.routes[]`), with `registry_test.go`.
3. `internal/model/enums.go`: the `Selector` constant, `Target.Slot`,
   `Target.NamesSite`, and for a new slot `Slot`, `SlotCount`, `Slot.String`
   and `AllSlots` (`TestSlot`, `TestTarget`). `RouteSelection`
   (`settings.go`) carries the target as a value, so the proxy's comparison in
   `Snapshot.Decide` needs no change.
4. `internal/config/listeners.go`: `target`; `servable`, which refuses a
   selector that no broker of the group can ever serve; `vpnRef`, the rules
   of a pinned VPN; `route` for SNI routes and the default.
5. `internal/config/notices.go`: the text of `targetNotice`. `Report` prints
   the notices and `loadWarnings` (`internal/app/selfcheck.go`) logs them.
6. `internal/state`: `SelectionOf` and `Selection` (`slots.go`), `SlotOutcome`
   or `NodeOutcome` (`route.go`), `SlotsOf` for a new slot, and the check of
   `target.node` and `target.site` in the settings validation of `store.go`.
7. Tests: `internal/config/listeners_test.go`
   (`TestDesign5EverySelectorIsAccepted`, `TestDesign5SelectorsInModeHA`) and
   `notices_test.go` (`TestDesign5NoticePerSelector`),
   `internal/state/role_targets_test.go` and `rules_test.go`,
   `TestSelectorNoticesAreLoggedAtEveryLoad`
   (`internal/app/start_test.go`), and end to end
   `internal/integration/scenarios_role_test.go`. A new refusal reason also
   goes into `model` and `docs/operations.md` (Refusal reasons).
8. Docs: `docs/configuration.md` (Target selectors), `docs/operations.md`
   (Role-targeted routes), `docs/behaviour.md`.

## How to add a listener option

The example is `listeners[].allow_sources`.

1. Design first: design section 3 (the key), section 6.2 (what the data plane
   does with it) and the change class in section 7.
2. The grammar and the key follow "How to add a validated field":
   `AllowSource` and `AllowSources` (`internal/validate/addr.go`), the rule
   `listeners[].allow_sources` (`registry.go`), the field of `rawListener`
   (`internal/config/raw.go`) and the load in `loader.listener`, here through
   `loader.allowSources` (`listeners.go`). A rule that spans fields sits in
   `listeners.go` too (`loader.transparent`).
3. `internal/model/settings.go`: the field of `ListenerSpec`. `app` passes the
   listeners on whole (`mapping.go`).
4. `internal/proxy/handle.go`: add the field to `listenerSettings`, which
   copies a `ListenerSpec` field by field into the route table. A field left
   out there loads without error and is its zero value on the connection
   path. Then use it in `Handler.Handle` (`allowSource` in `allow.go`); a new
   way to refuse needs a reject reason in `internal/model/reasons.go`.
5. An option of the socket or the accept loop, not of the connection path,
   goes through `listenerOptions` (`internal/app/build.go`) and
   `proxy.ListenerOptions` instead. A reload keeps the socket and the accept
   loop of a kept bind, so such an option needs its own step in
   `internal/app/reload.go`.
6. `internal/config/diff.go`: `Diff` compares the whole `ListenerSpec`, so a
   change is `Delta.Changed` without code; add the key to the comment on
   `Changed`.
7. Tests: `addr_test.go` and `registry_test.go` (`validate`);
   `listeners_test.go` (`TestAllowSources`,
   `TestARefusedAllowSourcesIsNotTheEmptyList`) and `diff_test.go`
   (`config`); `allow_test.go` or a new file beside it, including
   `TestReloadAppliesANewAllowListToNewConnectionsOnly` as the pattern for
   reload (`proxy`); `TestReloadAllowSourcesDeniesNewConnectionsAndKeepsOpenOnes`
   (`internal/app/reload_test.go`).
8. Docs: the Listeners table of `docs/configuration.md`
   (`TestEveryFieldIsDocumented` fails without the key),
   `docs/operations.md` (Reload, and Reject reasons for a new reason) and
   the examples under `deploy/` that should show it.
