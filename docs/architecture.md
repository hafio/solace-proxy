# Architecture

The target design is `docs/plan/design.md`; this file records what exists
in the tree and grows with each work order.

## Package map

Allowed internal imports (design section 11; a test parses every package's
imports and fails on anything else). Packages marked "planned" do not exist
yet.

| Package | May import (internal) |
| --- | --- |
| `internal/model`, `validate`, `secret` (exist) | nothing |
| `config` (planned) | `model`, `validate`, `secret` |
| `probe` (exists) | `model`, `secret`; its test files also `fakebroker` |
| `proxy` (exists), `state`, `admin`, `metrics`, `sysinfo` (planned) | `model` |
| `fakebroker` (exists) | `model` |
| `testkit` (exists) | `model`; imported by test files only |
| `app` (planned) | all of the above except `fakebroker` and `testkit` |
| `archtest`, `tools/fakebroker` (exist), `integration`, other `tools/*`, `deploy` tests (planned) | anything; nothing imports them |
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
  the `model.Dialer` on `net.Dialer`.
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
  so a reload swaps every table in one step. The package parses no TLS
  itself.
- `internal/probe`: asks every node what it is. One `http.Transport` per
  node (no environment proxy, no keep-alive, no compression, no redirects,
  HTTP/1.1, TLS 1.2 or later; name resolution and the handshake run inside
  the one request deadline). Two probers: P1 `show redundancy` and, in
  `dr` mode, P2a `show message-vpn *` with a paging loop whose cookie is
  checked against an allow-list before it is sent back. Every failure
  ends in one class (timeout, connect, tls, auth, redirect, http,
  execute, parse) and every text from a broker passes `model.BrokerText`.
  One goroutine, the round runner, owns all per-node state: it ticks on
  the injected clock, skips missed ticks, closes a round when every
  request has ended or at tick + interval - 1 s, and hands exactly one
  `model.RoundResult` per round to the sink. A rejected credential starts
  a per-node backoff shared by both request kinds; a reload ends it. A
  DNS task refreshes addresses (the last good answer is kept) and a
  watchdog emits synthetic results when nothing was published for
  `(fall + 1) * interval`. `app` drives it with `New`, `Start`, `Reload`
  and `Close`; `Close` joins every goroutine. Credentials never reach a
  log line, an error or a request URL.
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
7. In `internal/config` (WO-06), put the field in the struct with its yaml tag
   and call `reg.Check(path, text)`, or `reg.CheckList(path, texts)` for a
   list, with the text exactly as the file has it. Collect the errors with
   `errors.Join`; never hand-roll a check. The grammar functions also return
   the parsed value (`Int`, `Duration`, `Port`, `BindAddr`, `AllowSources`,
   `SNIHost`), which `config` uses instead of parsing again.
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
   `Kind` and `Labels`.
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
   `version` or `commit`.
6. `internal/metrics` (WO-12) registers by looping over `CounterIDs()`,
   `GaugeIDs()` and `HistogramIDs()` and reading `Def()`; it implements
   `model.Recorder` by looking the id up in that table, resolved once at
   construction (`Def()` rebuilds the table), and drops a call whose label
   count differs. A new id with existing label kinds needs no code
   there.
7. Callers record with the constant and the label values in the order of
   `Def().Labels`. Tests inject `testkit.NewRecorder()`, read `Counter`,
   `Gauge` and `Observations`, and assert that `Violations()` is empty: a
   wrong label count or a value outside a fixed list is a violation.
8. Document the name and its labels in `docs/operations.md` (it arrives with
   WO-12, whose test checks that every name and reason `model` lists appears
   there).
