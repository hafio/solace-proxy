# Work orders

Rules for every work order:

- The executing agent reads `README.md`, the sections of `design.md` named
  under "Design", and the files under "Read first" before it writes code.
  "Read first" paths that start with `../` are sibling checkouts next to
  this repo; they are patterns to learn from, never code to copy. If a
  sibling is absent, skip it.
- The agent edits files only. The human runs every gate, every `go get` and
  `go mod tidy`, every image build, every tool under `tools/` (`go run
  ./tools/<name> ...`) and every lab or load run.
- Gate hand-off: the agent names the gate. The human runs it and answers
  "gate done" (the agent then reads `scripts/logs/<task>.log`) or pastes the
  footer line and the failing excerpt. The agent fixes only what the log
  shows. After three failed rounds on the same failure the agent stops and
  asks. A red gate is never committed.
- Standard gate, from WO-02 on: `./scripts/dev.sh all cov scan`. No
  Windows machine is available (D10, H19), so the PowerShell twin runs only
  in CI: at the end of every phase the human starts the `ci.yml` workflow
  by hand (it runs both legs) and reports the result; the phase is closed
  when both legs are green. Both scripts still vet for both operating
  systems on either host. While iterating: `./scripts/dev.sh test`.
- Tests and docs land in the same change as the behaviour. The coverage
  total must not fall below the floor in `scripts/logs/cov.log` without a
  stated reason.
- Plain ASCII in every file. No global state. Imports follow `design.md`
  section 11. Errors are actionable. Counters and gauges go through
  `model.Recorder`; tests inject the recording fake.
- A work order is done when its gate is green on Linux, its
  "Done when" list holds, and it is committed: one commit per work order,
  made by the human, or by the agent only on the human's explicit request.
  Pushes, pulls, fetches and tags are always the human's; the agent never
  creates a tag.
- If the design is wrong or unclear, the agent stops and asks one targeted
  question; it does not improvise semantics. Changes to `design.md` are made
  in the same change that needs them.
- Signal captures confirm; they never block (H33). A control-plane work
  order is built and closed on `design.md` and `scenarios.md`. When the
  human has a lab capture, the agent compares it with the fixtures and the
  fake-broker replies; a difference opens a follow-up item that names the
  rule or the design section it touches. The transparent-mode drills (U15
  to U19, U22) and the load gates keep their stop conditions.
- Scenario tests are named after their id (`TestSC21...`), rule tests after
  the rule (`TestR13...`), and both assert what `scenarios.md` states, on a
  fake clock. A work order never names a test by ticket, PR or commit.

Tiers: T1 Fable 5.2 high (xhigh where stated), T2 Sonnet 5.5 high (medium
where stated), T3 Haiku 5.5. See `README.md` section 6. The agent judges
the type of work and may adjust the tier of a work order when the work turns
out lighter or heavier (H20); the change is stated in that work order.

---

## Phase A -- Foundation

### WO-01 Repo skeleton

- Tier: T2 (medium). Depends on: nothing.
- Design: 11, 13.
- Read first: `../msg-utility/docker/Dockerfile` (stages, digest pins, scratch
  runtime, numeric user, licence files).
- Deliverables:
  - `go.mod`: `module github.com/hafio/solace-proxy`, `go 1.27`,
    `toolchain go1.27.5`.
  - `cmd/solace-proxy/main.go`: link-time variables `version` (default
    `dev`) and `commit` (default `unknown`); subcommands `run`,
    `check-config`, `healthcheck`, `version`, and `--version`. Only
    `version` and `--version` work; the others exit 2 with "not implemented
    yet".
  - `internal/model/buildinfo.go`: `BuildInfo{Version, Commit}`, with a
    test. `--version` prints the version alone on one line; the `version`
    subcommand prints version and commit on two lines.
  - `Dockerfile` as in design 13, without the `/licenses` copy (WO-17a
    adds it). The builder image digest comes from the human (`docker
    buildx imagetools inspect golang:1.27.5-alpine`); the agent never
    invents one. Until then the line carries `@sha256:REPLACE_DIGEST`.
  - `.dockerignore` (`.git`, `dist/`, `docs/`, `scripts/logs/`,
    `graphify-out/`, `.claude/`); `.gitignore` (`dist/`, `scripts/logs/`,
    coverage files); `.gitattributes` (`* text=auto eol=lf`).
  - `CLAUDE.md` with the cross-task conventions only: where the plan and
    design live, the import rule, the validation-gate rule, the gate
    invocations and the hand-off rule, ASCII.
  - `README.md` stub and `docs/architecture.md` stub with the package map.
  - `LICENSE`: the `LICENSE` block of `licence.md` section 3 (the
    solace-proxy Non-Production License 1.0, SPDX
    `LicenseRef-solace-proxy-NonProduction-1.0`, H36; Licensor Solace
    Professional Services, H35), written unchanged except that `<year>` is
    replaced by the year of first publication. It waits for no decision. It
    must exist before WO-17a.
- Gate: none yet. The first gate runs at the end of WO-02.
- Done when: `go.mod` and `main.go` are as stated, the Dockerfile has both
  `ARG` lines, the stamp flags and the digest the human recorded, and every
  file is ASCII.

### WO-02 Dev scripts and CI through init-devops

- Tier: T2. Depends on: WO-01. D5, D6 and D10 are answered (H17, H26,
  H18, H19).
- How: the human invokes `/init-devops` (shape: image; mode Automatic, H17). The
  skill surveys the repo, presents its plan and waits for approval.
  Workflows and the Dependabot config are copied from the skill's assets,
  never written by hand. In either mode the agent only writes files; the
  human runs the skill's commands (`repin.py --check`, `graphify claude
  install`).
- Deliverables: `scripts/dev.sh` and `scripts/dev.ps1` from the skeletons,
  behaviourally identical, with these task bodies:
  - Version: `VERSION` and `IMAGE_TAG` as the skill states; `COMMIT` from
    `git rev-parse HEAD`.
  - `build`: `go build ./...` (compile check of every package, tools
    included), then the product binary: `CGO_ENABLED=0`, target from
    `TARGET_OS`/`TARGET_ARCH`, `-trimpath -ldflags "-s -w -X
    main.version=$VERSION -X main.commit=$COMMIT" -o dist/<name>
    ./cmd/solace-proxy`.
  - `vet`: `go vet ./...` once with `GOOS=linux` and once with
    `GOOS=windows` (on either host), `gofmt -l`, `go tool staticcheck
    ./...`, `go tool errcheck ./...`.
  - `test`, `cov`: as the contract states (race detector, floor logic).
  - `scan`: `go tool govulncheck ./...`; then the image half of the
    skeleton, run when `docker info --format '{{.OSType}}'` prints `linux`.
    A daemon of another OS type skips the image half with a warning in
    `scan.log`; no daemon at all is a failure (D6, H18).
  - `image`: `docker build --progress=plain --build-arg VERSION=$VERSION
    --build-arg COMMIT=$COMMIT -t solace-proxy:dev .`
  - `up`, `down`: `docker compose -f deploy/dev/compose.yaml up -d --build`
    and `... down`; warn and skip while that file is absent (it arrives in
    WO-17a).
- Also from the skill: `.github/workflows/tag.yml` verbatim; `ci.yml`
  verbatim except one line, the `Dockerfile` path added to its
  `pull_request` paths, which the skill's image-shape note directs together
  with the `docker` entry in `.github/dependabot.yml`; graphify wiring (D5
  answered yes, H17; check the `settings.json` file name and the bare `graphify`
  command; add `.graphifyignore`).
- Human runs: `go get -tool` for `govulncheck` (named by the skill) and for
  `staticcheck` and `errcheck` (added by this plan, as in
  `../solace-semp-exporter/go.mod`, whose pins are the default versions);
  `go mod tidy`; `chmod +x scripts/dev.sh`;
  after `git add`, `git ls-files -s scripts/dev.sh` must show `100755`;
  `./scripts/dev.sh all cov scan`; after phase A, the `ci.yml` workflow
  started by hand (both legs; no Windows machine, H19);
  `./scripts/dev.sh image`; `docker run --rm solace-proxy:dev --version`;
  `./dist/solace-proxy-linux-amd64 --version`.
- Done when: the Linux gate is green on the skeleton; the `ci.yml` run
  started by hand at the end of phase A is green on both legs (the Windows
  leg skips only the image half of `scan`, and `scan.log` says so); both
  `--version` outputs equal `git describe --tags --always --dirty`;
  `scripts/logs/cov.log` holds the first floor.
- Carried to the skill, not solved here: `tag.yml` does not compare the
  binary version with the tag (D6).

### WO-03 Shared model, validation gate, secret type

- Tier: T2. Depends on: WO-02.
- Design: 3 (validation), 4 (the vocabulary), 10, 11.
- Read first: `../msg-utility/go-web-proxy/dial.go:34-45` (masked secret);
  `../msg-utility/go-web-proxy/main.go:241-317` (strict parsing style).
- Deliverables:
  - `internal/model`: ids; enums for mode, node sample (`A`, `N`, `U`,
    `X`), verdict (`UNKNOWN`, `ACTIVE`, `NOT_ACTIVE`, `EXCLUDED`), request
    kind (`redundancy`, `message-vpn`), request result (`ok`, `pending`,
    `backoff` and the failure classes of `scenarios.md` R5: `timeout`,
    `connect`, `tls`, `auth`, `redirect`, `http`, `execute`, `parse`),
    node role (`Primary`, `Backup`, other), VPN value (`Up`, `Standby`,
    `not-up`, `none`), site result (`Resolved`, `Held`, `Unresolved`),
    route outcome (`Dial`, `Refuse`), slot, cross-check kind and refusal
    reason (all values of design 4.1, 4.6, 4.11 and 9); the records of
    design 4.10; `RoundResult` with the P1 and P2a outcomes; immutable
    `Snapshot` with `valid_until`, the route outcomes with their deadlines
    (end of a hold, end of a kept reading) and route lookup; the settings
    structs, `Recorder` (typed metric ids, fixed label sets and the fixed
    label-value lists of design 9), `Heartbeat`, `ListenerStatusSource`,
    `LogLimiter` with its implementation, `Clock`, `Dialer` and DNS
    resolver seams of design 11. The `Dialer` dial spec already carries
    the optional local address and control hook, and `ListenerSpec` the
    allow-list and source mode (design 11), so WO-22 needs no new seam.
    The `PeerAddr` hook type of design 11, defined for use in WO-08b.
    Every reject reason (design 6.2, 6.7, 9; `source-denied` and
    `source-not-routable` included), every dial error reason (design 6.4,
    6.7; `transparent-denied` and `no-address-family` included), every
    metric id of design 9 (the signal ids `probe_total`,
    `probe_malformed_items_total`, `probe_auth_backoff`, `semp_outage`,
    `crosscheck_total`, `vpn_site_value`, `vpn_site_value_kept` and
    `vpn_absent` among them; the gauge `solace_proxy_transparent_listeners`
    included) and every listener status field (the source mode included).
  - In `internal/model`, the text helper of design 10: it cuts a string
    taken from a broker reply or a TLS error to 256 bytes and replaces
    invalid UTF-8; every sink of broker text (logs, errors, `/status`,
    metric help text) goes through it.
  - `internal/testkit` (imported by tests only): fake clock, recording
    `Recorder`, loopback socket helpers.
  - `internal/validate`: one function per grammar in design 3 and a
    registry of rules keyed by config field path. Each rule returns a typed
    error with path, value (echoed only when it is safe: a name, a number or
    a fixed word), rule and hint.
  - `internal/secret`: `Secret` with masked `String`, `GoString`,
    `LogValue`; `LoadFile` (size cap 4 KiB, one trailing newline trimmed,
    empty and control characters refused, content never in an error).
  - `internal/archtest`: a test that parses every package's imports with
    `go/parser` and enforces the table in design 11.
- Tests: table tests with hostile input for every grammar (newline, NUL,
  shell metacharacters, percent and angle brackets, invisible Unicode,
  over-long values, `..` paths); masking through `%v`, `%+v`, `%#v`, `%s`
  and a `slog` record. The VPN-name grammar (design 3: 1 to 32
  characters, printable ASCII only, 0x20 to 0x7E, not `*`, not `?`, no
  leading or trailing space) is tested by what it states: a name with an
  inner space is accepted; `*`, `?`, a control character, a non-ASCII
  letter, a zero-width character, invalid UTF-8, a leading space, a
  trailing space, an empty name and 33 characters are each refused with
  an error that names the key and the quoted value. Its hostile input
  tests do not expect an inner space to be refused, and a `%`, an angle
  bracket or a quote in a VPN name is accepted by the grammar (the name is
  never sent to a broker; WO-12 tests that every sink escapes it).
- Docs: `docs/architecture.md` -- boundaries; "how to add a validated
  field"; "how to add a metric id".
- Gate: standard.
- Done when: no later work order needs a new seam, reason, metric id or
  status field in `model` to respect the import table (the agent checks
  the deliverables of WO-07 to WO-14 and WO-22 against the seams and
  enumerations and lists any gap before closing).

---

## Phase B -- Lab spike (runs in parallel with C, D, E)

### WO-04 Lab capture tool

- Tier: T2. Depends on: WO-03.
- Design: 4.1 (the two requests, paging), 6.7 (the transparent dial);
  `lab-spike.md`.
- Human runs first: `go get golang.org/x/sys@<version>` only (the latest
  stable release at that time, pinned exactly; the agent never invents the
  version). After the agent has written the importing code, the human runs
  `go mod tidy`, then the gate.
- Deliverables: `tools/labcapture`, standard library only (plus
  `golang.org/x/sys/unix` for `forward -transparent`), with modes:
  - `capture -config <file> -label <state> -out <dir> [-every <dur> -for
    <dur>] [-count <n>]`: against all nodes in parallel, exactly two SEMP
    v1 requests per node (`lab-spike.md` section 3): `show redundancy`
    (P1) and `show message-vpn *` (P2a). P2a is followed through every
    `more-cookie` page (the cookie checks of design 4.1, the same node,
    at most 100 pages), one stored exchange per page. `-count <n>` (an
    integer, 1 to 100) sends the VPN-list request with that `count`, for
    the paging capture only (C9 of `scenarios.md` 6.2); nothing else
    varies a request. Each exchange is stored with a UTC timestamp in
    milliseconds, node, request line, status, selected headers, body and
    duration, plus one manifest per run of a mode. With `-every` and `-for` the capture
    repeats (the 1 s runs of C2, C4, C5, C7 and C10).
  - `tcp-probe` (same flags): connects to each listed client port on each
    node and records refused, accepted, closed after accept, or timeout,
    and whether the peer sends bytes first.
  - `rest-probe` (same flags): one REST publish per interval to each
    listed REST client port, with client credentials from files; records
    the HTTP status and body. It is the login check of the "during" rows.
  - `sni-listen -bind <addr> [-reset] [-dump <dir> -label <api>]`: prints
    the SNI name and ALPN list of each ClientHello (or "no SNI", "not
    TLS"), then closes. `-dump` writes the raw ClientHello bytes as a
    fixture; it refuses an SNI name that does not end in `.test`, so
    fixtures never hold a real host name. `-reset` resets every connection
    right after accept.
  - `forward -bind <addr> -to <host:port> [-transparent [-skip-option]]`:
    a plain TCP forwarder for the certificate check. With `-transparent`
    (Linux, in `_linux.go` files; a stub elsewhere refuses the flag) it
    dials the broker exactly as design 6.7: local address the unmapped
    client IP with port 0, the control hook setting `IP_TRANSPARENT` or
    `IPV6_TRANSPARENT` and `IP_BIND_ADDRESS_NO_PORT`, the family filter,
    a loopback or link-local client closed before any dial with
    `source-not-routable` printed, no fallback. Per connection it prints
    client address, upstream local address, and on failure the dial error
    with its errno. `-skip-option` binds the client IP without setting the
    transparent option, to record that errno (U16).
  - `scrub -map <file> -in <dir> -out <dir>`: replaces host names,
    addresses, router names, VPN names, client user names and client
    names, queue and topic names, certificate subjects, serial numbers and
    licence details through a mapping file that stays outside the repo.
- Rules: the tool's config is JSON, checked through `internal/validate`;
  credentials come from files through `internal/secret` and are never
  written. The tool sends no VPN name to a broker: the path is the
  constant `/SEMP`, the P1 and P2a bodies are constants, the `count` body
  is made by marshalling a typed struct with `encoding/xml` from the
  validated integer, and a next-page body is the broker's own cookie,
  decoded and re-encoded (design 4.1). The VPN names of the lab config are
  compared with reply text for the summary only.
- Tests: against `httptest` servers; the exact request line and body of P1,
  P2a, the `count` form and a next-page request asserted; no request line
  or body holds a VPN name from the lab config; `-count` of `0`, `101`,
  `x` and `1;2` refused and no request made; a cookie that is not a
  `show message-vpn` request, is over 64 KiB or repeats, and a reply
  chain of more than 100 pages, each stop the capture of that node and are
  recorded; every scrub class; a planted credential appears in
  no output file; the dump refusal; `forward -transparent` without any
  capability: the option, level and value per family through an injected
  control hook, the family filter, a loopback or link-local client closed
  with no dial, `-skip-option` sets nothing, the errno is printed, a
  non-Linux build refuses `-transparent`.
- Gate: standard.
- Done when: every invocation printed in `lab-spike.md` runs against test
  servers (the `-transparent` dial itself is proven only in the lab).

### LAB-01 Lab protocol run (human)

- Depends on: WO-04.
- Input: `lab-spike.md`. Two kinds of run, neither waiting for the other:
  - Part A: the transparent-mode drills of its section 8 (U15 to U19 and
    U22) and the client checks of its section 5 (U5 to U7, U14). Only the
    section 8 drills keep their stop conditions: WO-22 and WO-23 wait for
    them. The client checks are findings that confirm during the build and
    block no work order (H33).
  - Part B: the signal confirmations of its sections 3, 4 and 6: the
    captures C1 to C10 of `scenarios.md` 6.2 (C6 is removed) and the L-SA
    drills (U3 second half, C5). They confirm the design basis and block
    no work order (H33); the human runs them when the labs are free.
- Output: capture directories and the filled answer sheet, handed to the
  agent of WO-05 in as many parts as the runs. The human scrubs every
  capture directory with the capture tool's `scrub` command and reviews
  the scrubbed output before it is handed over; the agent receives only
  scrubbed output.

### WO-05 Lab findings and design delta

- Tier: T1. Depends on: LAB-01 (the part of it it reads). Two parts. Part A
  (the transparent drills and the client findings): only its transparent
  answers (U15 to U19, U22) gate anything, WO-22 and WO-23 read them; the
  client findings (U5 to U7, U14) gate no work order. Part B (the signal
  confirmations) gates no work order;
  WO-10, WO-11 and WO-16 do not wait for WO-05 (H33).
- Deliverables:
  - `docs/lab-findings.md`, part A: an answer for U15 to U19 and U22
    (`facts.md` section 6); the SNI table per client API (U6), refusal and
    standby behaviour per client API and per protocol (U5, U7), open
    connections on a release, a demotion and a node stop (U14), the
    broker versions tested, and the rows marked "not tested". U21, the
    idle dead-peer time at a 10 s `user_timeout`, is not a LAB-01
    question: it stays listed as open and LAB-02 closes it.
  - Part B, per capture C1 to C10 (C6 is removed) of `scenarios.md` 6.2
    and `lab-spike.md` section 4: the answer for the unknown it serves
    (U3 second half, U4, U8 to U12, U23, U25, U26), the
    paths and strings of `lab-spike.md` section 4 (the activity path and
    both activity strings, the monitor-node reply, `local-status` on the
    HA-standby node of each site, the paging capture), and for each one
    of three verdicts: "confirms the design", "differs: follow-up item"
    (naming the rule, TM figure or design section it touches, with the
    quoted reply), or "not run". A difference changes no work order that
    is closed; it opens a follow-up. U1 and U2 are obsolete, U13 and U20
    answered; U24 was proposed in `scenarios.md` together with readiness
    and removed with it, and it was never added to `facts.md`
    (2026-12-17, section 6); no id is renumbered.
  - Scrubbed fixtures under `internal/probe/testdata/lab/` (replies to
    `show redundancy` and `show message-vpn *`: HA-active, HA-standby,
    monitor, standalone, paged, a VPN absent, a VPN `Down`, `Disabled`
    and `Standby`); ClientHello fixtures under
    `internal/proxy/testdata/clienthello/`, one per client API tested.
  - Every `[LAB]` mark of `design.md` that part A settles is resolved (for
    transparent mode the host recipe with what `rp_filter`, `ip_forward`
    and firewalld need, the option pair and its errnos, ambient `NET_RAW`
    under no-new-privileges, `NET_RAW` under root Docker (U22), the
    broker's view of the client address, the return route); signal items
    carry no mark (H33); `facts.md` section 6 updated; U7 evidence
    recorded for H23, and U19 recorded against the topology of H37 (U17 and
    U22 decide only whether the quadlet set and the Compose set are built,
    WO-23).
  - Fake-broker replies brought in line with the fixtures where they
    differ. If WO-09, WO-08a or WO-10 is not built yet when WO-05 closes,
    that work order takes over its part (fake replies, fixture tests).
- The human reviews every fixture for private data before it is committed.
- Gate: standard. The fixture-driven tests of WO-08a, WO-10 and WO-11
  stop skipping, each as soon as its fixtures exist.
- Done when (part A): no `[LAB]` mark of the transparent items is left
  (U21 stays open for LAB-02), each "not tested" row keeps its conservative
  default, and the human has accepted the deltas. Part B is never a
  condition: a confirmation not yet run is listed as "not run" and
  appears in the `v0.1.0` proposal of WO-21.

---

## Phase C -- Configuration

### WO-06 Config schema, strict parse, check-config

- Tier: T2. Depends on: WO-03.
- Design: 2, 3 (the probe and resolution blocks, the VPN-name grammar, the
  cross-field rules, `check-config`), 6.2 (`allow_sources`), 6.7
  (`upstream_source`), 7 (socket identity table); `scenarios.md` 3.9.
- Read first: `../msg-utility/go-web-proxy/configfile.go:623-637` (strict
  YAML decode); `../msg-utility/go-web-proxy/live.go:8-79`.
- Human runs first: `go get gopkg.in/yaml.v3@v3.0.1` only. After the agent
  has written the importing code, the human runs `go mod tidy`, then the
  gate.
- Deliverables:
  - `internal/config`: types; `Parse(bytes)` with `KnownFields(true)`,
    duplicate-key refusal, defaults and every rule of design 3, all
    problems collected, no file access. The probe block follows design 3:
    `probes.semp` with `username_file` and `password_file` is required in
    every mode, `ha` included; `probes.interval` 2s..60s; `probes.rise`
    2..10 (a floor: a node that turns active is confirmed only in a round
    after its first `A`, `scenarios.md` 3.9) and `probes.fall` 1..10; `probes.semp.timeout`
    1s..30s and at most `2 * interval - 1s` (the error names both keys and
    both values); `resolution.hold` 0..10m (default 15s; the key's comment says it times the hold of a silent target, R14, and the conflict hold, R30); a VPN name is
    1 to 32 characters of printable ASCII (0x20 to 0x7E), not `*`, not `?`,
    no leading or trailing space, an inner space allowed (through
    `internal/validate`); `pinned_site` names a declared site; an empty
    string means "not set" for `probe_host`, `ca_file` and `server_name`;
    `probes.semp.port` defaults to 1943 with `https` and 8080 with
    `http`. The removed keys `probes.timeout`, `probes.ha_signal`,
    `probes.health_check`, `probes.semp.enabled`, `resolution.dr_role_hold`
    and `resolution.require_vpn_up` have no field: the strict parse refuses
    each as an unknown key; `ResolveFiles(cfg)` reading the
    credential and CA files; `Hash`; `Diff(old, new)` by bind address,
    producing the change classes of design 7; the mapping to the `model`
    settings structs. `allow_sources` is parsed with `net/netip` into
    canonical prefixes under the rules of design 3; `upstream_source`
    accepts only `proxy` until WO-22 lifts the rule. WO-06 also owns the
    cross-field rule that a role-targeted standby slot which the site of
    a pinned VPN can never provide is a load error (unit-tested on the
    validator here; the end-to-end case comes with the lifting of the
    selector rule in WO-16); it owns the
    cross-field rule that a config with any `upstream_source: client`
    listener refuses a wildcard `admin.bind` (`0.0.0.0`, `::`,
    `::ffff:0.0.0.0`), with an error that names the fix; it takes effect
    together with the key. WO-06 also owns the topology rule of H24:
    `mode: ha` needs exactly one site of exactly two nodes, so a config that
    names a single broker in total is a load error that says what failed
    (the group names one broker), why (the proxy needs at least two brokers
    to choose between) and the fix (add the second node of the HA pair, or
    use `mode: dr` with two sites; design 3). WO-06 also owns the
    transparent topology of H37 (E47): the top-level key
    `transparent.topology` (enum `active-passive`, the default, and
    `multi-active`; reloadable, it only validates), and the rule that with
    `multi-active` every listener with `upstream_source: client` needs a
    non-empty `allow_sources`, otherwise the load fails with `config:
    listeners[<i>].allow_sources []: required on a transparent listener
    when transparent.topology is multi-active; list the client networks of
    this instance, or set transparent.topology to active-passive` (the
    listener named); one WARN at each successful load (start or reload)
    when the value is `multi-active` and no listener has `upstream_source:
    client`; an explicit `active-passive`, or the key absent, never warns.
    The rule runs inside the validator whatever the stage gate says, and
    takes effect together with `client` (WO-22), as
    the admin-bind rule does; it is unit-tested on the validator here.
  - `check-config` subcommand (`--files` adds `ResolveFiles`): it always
    requires the SEMP block and both credential keys, and checks that the
    files exist and are readable only with `--files`; its output
    is the one design 3 describes: the requests asked of every node per
    round for the mode of the file (`ha`: `show redundancy`; `dr`:
    `show redundancy` and `show message-vpn *`), the derived figures (round
    close, time to confirm a node, time to leave `ACTIVE`, end of the hold
    and of kept readings, warm-up; 2 s, 3 to 6 s, 6 s, 21 s and 3 to 5 s at
    defaults; and the refusal of a conflict, `hold` after its declaration,
    TM12), the notice for `hold: 0s` (a silent target is refused from its
    verdict on and a conflict from its declaration), the named opt-ins in use, and the warning when
    `fall * interval + hold` exceeds 120 s.
  - `deploy/examples/`, one config per named shape (H16): `config-ha.yaml`
    (HA only), `config-dr-single.yaml` (DR only), `config-dr.yaml` (HA with
    DR), `config-dr-mixed.yaml` (HA with DR on one site only). Every example
    carries `probes.semp` with both credential files (the `ha` example too:
    SEMP is the only signal), and every `dr` example declares under `vpns`
    each VPN its listeners and routes use.
- Tests: one failing case per rule; a reflection test that fails when a
  config field has no registered rule or is missing from
  `docs/configuration.md`; the error format; all problems reported in one
  run; unknown and duplicate keys refused; each removed key (the six above)
  refused as an unknown key; all four examples parse although their secret
  paths do not exist, each carries `probes.semp`, and each `dr` example
  declares every VPN it references (a test lists `deploy/examples/` and
  fails when a named shape has no file); a config without the `probes.semp`
  block, without `username_file` or without `password_file` refused in `ha`
  and in `dr` mode, the error naming the missing key and saying that SEMP is
  the only signal (design 3); `probes.interval` of `1s` refused by its range,
  with the message of design 3, and `2s` and `60s` accepted; `probes.rise`
  of `1` refused with the actionable message of design 3 (the key, the
  value, why and `set 2 or more`), `2` and `10` accepted, `11` refused;
  `semp.timeout`
  `5s` with `interval` `2s` refused with an error that names both keys and
  both values, `3s` accepted, `1s` and `30s` at the range edges (30s only
  with `interval` 16s or more), `0s` and `31s` refused; `hold` of `0s`
  accepted and `check-config` prints the notice (silent target and conflict), `10m` accepted, `11m`
  refused; the VPN-name grammar: a name with an inner space accepted, a name of
  32 characters accepted, 33 refused, `*`, `?`, a control character, a
  non-ASCII letter, a zero-width character, a leading space and a trailing
  space each refused with an error that names the key and the quoted value
  (`%q`), a duplicate refused; an empty `probe_host`, `ca_file` and
  `server_name` read as not set; the default `probes.semp.port` 1943 with
  `https` and 8080 with `http`; `check-config` without `--files` on a file
  whose credential files do not exist succeeds, and fails without the SEMP
  block or either credential key; with `--files` a missing or unreadable
  file fails; a role-targeted standby slot that a pinned VPN's site can
  never provide refused as a load error; `pinned_site` naming an
  undeclared site refused; a `dr` config
  with one node per site, and one with 2 + 1 nodes, load; a one-node `ha` config is refused with the
  message above (`config-ha.yaml` with one node removed is the case), and
  a `ha` config with two sites or with three nodes is refused too; the
  keepalive defaults (idle 15 s, interval
  5 s, count 3, `user_timeout` 10s) and the three forms of `user_timeout`
  (a duration, `auto`, `0`) with their ranges (design 3); `allow_plaintext`,
  `pprof` on a
  non-loopback bind, the warning above 120 s (a `hold` of `10m`),
  `backend_port_overrides`; the `check-config` output for `ha` and for `dr`
  (the requests per round, the five derived figures at defaults and at a
  changed `interval`, `rise`, `fall` and `hold`);
  every row of the design 7 table through `Diff`, the bind swap included;
  the "default selector only" rule (lifted in WO-16); `allow_sources` --
  host bits set (the error prints the canonical form), a duplicate (also an
  address next to its /32 or /128 form), 257 entries, an IPv4-mapped
  entry, an empty list; `upstream_source: client` refused until WO-22; a
  `client` listener with `admin.bind` `0.0.0.0` and with `::` reports the
  wildcard error next to the WO-22 refusal (all problems are collected),
  and a loopback bind reports only the refusal; `transparent.topology`
  (validator level): the default is `active-passive`, an unknown value is
  refused, `multi-active` with a transparent listener that lacks
  `allow_sources` fails with that listener named, and passes with it (a
  single address included), `active-passive` with the same listener passes,
  `multi-active` with no transparent listener logs the one WARN, an
  explicit `active-passive` with no transparent listener logs no WARN, and
  the key absent logs no WARN; until WO-22 accepts `upstream_source:
  client`, the multi-active test expects the topology error reported next
  to the refusal of `client` (all problems are collected), the way the
  admin-bind case above does.
- Docs: `docs/configuration.md` -- every key, default, range and reload
  behaviour; that SEMP credentials are required in every mode and the
  bounds of `interval`, `semp.timeout` and `rise` (at least 2, and why); the hold (15 s, one key for two holds: the
  grace of a silent target, R14, and the conflict hold, R30, H34) and the
  figure `fall * interval + hold` (21 s) as the time a silent target stays
  dialled; the VPN-name grammar (printable ASCII, 1 to 32
  characters, no `*` or `?`, no leading or trailing space); the empty-string
  rule, the `probes.semp.port` defaults and what `check-config` checks with
  and without `--files`; the six removed keys and that
  they are refused; the four
  deployment shapes with their mode and node counts (H16) as the complete
  list of valid topologies, and that a single-broker config is refused
  (H24); for `allow_sources` the limits of design 6.2 (last hop behind NAT, per
  listener only); `transparent.topology` and the rule of H37 (design 3,
  E47), with the multi-active config-per-instance exception to H25.
- Gate: standard.

---

## Phase D -- Data plane

### WO-07 Relay, registry, limits

- Tier: T1. Depends on: WO-03.
- Design: 6.4, 6.5, 8 (shutdown steps 4 and 5), 12.
- Read first: `../msg-utility/go-web-proxy/smf.go:199-222` (two-way copy);
  `../msg-utility/go-web-proxy/sockets.go:9-118` (registry shape; its
  per-add linear scan must not be repeated); `facts.md` F-G1..F-G8, F-G11,
  F-L14.
- Deliverables in `internal/proxy`:
  - `relay.go`: `Relay(client, upstream *net.TCPConn, preface []byte)`
    returning bytes each way and a close reason. The copy step is one
    function value so it can be swapped (WO-19). The preface is written
    under a write deadline; all deadlines are cleared before the copy.
    Close semantics and half-close timeout as design 6.4.
  - `sockopt_linux.go` and `sockopt_other.go`: `TCP_USER_TIMEOUT` (constant
    18 with a comment citing the kernel header), keepalive helpers. The
    default `user_timeout` is 10s (D12, H21); `auto` resolves to `idle +
    interval * count` of the leg and `0` sets no option.
  - `errclass_unix.go` and `errclass_windows.go`: reset and port-exhaustion
    classification.
  - `registry.go`: sharded table, atomic counters; global, listener and
    per-source caps; `CloseAll(spread)` (graceful); `Wait(ctx)`.
- Tests (loopback sockets, `-race`): a clean close from either side becomes
  a half close on the other; a reset from either side becomes an abortive
  close on the other (asserted through the classification helper); the
  half-close timeout ends a connection whose second direction never ends;
  the preface arrives first and intact; an upstream that never reads fails
  the preface within its deadline; byte counts are exact; each cap refuses
  at the limit and frees on close; drain and spread close on the fake
  clock; on Linux the option values are read back with `getsockopt`: the
  default gives 10000 ms on both legs, `auto` gives 30000 ms at the default
  keepalive (and follows a changed idle, interval or count), `0` leaves the
  option unset.
- Gate: standard.
- Done when: the relay takes and passes only `*net.TCPConn` (no wrapper can
  compile in), and the tests hold on both operating systems.

### WO-08a SNI peek and route tables

- Tier: T1. Depends on: WO-03. Its fixture test is skipped until WO-05
  part A delivers the ClientHello fixtures; the work order closes without
  it.
- Design: 6.3, 5 (selectors index slots or site results).
- Read first: `facts.md` F-G5, F-G6.
- Deliverables in `internal/proxy`:
  - `peek.go`: the recording connection and the `crypto/tls` recipe; one
    absolute deadline; the 66 KiB limit; outcome classification.
  - `routes.go`: immutable route table per bind address (single route, or
    exact and wildcard SNI maps, policies, default), swapped atomically.
- Tests: ClientHello cases -- SNI present, absent, ALPN present, written one
  byte at a time, split across records, plain HTTP, an SSLv2 hello, more
  than 66 KiB of junk, a sender that stalls past the deadline; every
  recorded byte is returned for replay; wildcard table (`*.a.b` matches
  `x.a.b`, not `a.b`, not `x.y.a.b`; case-insensitive); policies `no_sni`
  and `unknown_sni`; a test over `testdata/clienthello/` that skips while
  the directory is empty; `FuzzPeek` with a seed corpus (no panic, reads
  bounded).
- Human may also run: `go test -fuzz=FuzzPeek -fuzztime=5m ./internal/proxy`.
- Gate: standard.

### WO-08b Listeners, accept path, dial

- Tier: T1. Depends on: WO-07, WO-08a.
- Design: 6.1, 6.2 (the source allow-list included), 6.4 (dial), 4.7 and
  4.9 (what `Refuse` and the deadlines mean on the wire; `scenarios.md`
  R14 deadline, R24, R25, R28).
- Read first: `facts.md` F-G9, F-G10; `$GOROOT/src/net/http/server.go` (the
  accept backoff in `Serve`).
- Deliverables in `internal/proxy`:
  - `listener.go`: `net.ListenConfig` (keepalive, MPTCP off); accept loop
    that ends only on `net.ErrClosed`, backs off on every other error and
    ticks its heartbeat through a listener deadline.
  - `handle.go`: the connection path of design 6.1 with the absolute
    handshake deadline, peek slots per listener and dial slots per node.
    The snapshot is loaded at decision time, after the peek and just
    before the dial, and the deadlines are checked then. Before the first
    snapshot is published every route resets with `starting`, and the
    validity backstop (`valid_until`) is not applied until the first
    publish.
  - `allow.go`: the source allow-list of design 6.2, the first step after
    accept (unmap, zone dropped, prefix match, reset with `source-denied`,
    counted only in `connection_rejects_total`).
  - The `PeerAddr` hook on the handler options (type declared in `model`
    by WO-03; default: the connection's remote address). The allow-list
    and `max_per_source` both key on the unmapped, zone-free address it
    returns.
  - `reject.go`: reset with a reason, rate-limited log line.
  - `dial.go`: dial from snapshot addresses, last good first; the port
    from `backend_port` or the node's override; error reasons.
  - `status.go`: implements `model.ListenerStatusSource` (open count, and
    per route the state, node, reason, deadline and counters).
  - The per-connection check of design 4.7: the route outcome's deadline
    (the end of a hold, the end of a kept reading) and the snapshot's
    `valid_until` are compared with the clock for every connection.
- Tests: a peek that outlasts a hold deadline (the snapshot is read after
  the peek, so the route resets with `signal-lost`, R24); before the
  first publish every route resets with `starting` and no
  `valid_until` is applied; the backend completes a real TLS handshake
  with the client through the proxy; a connection that stays idle longer
  than `peek_timeout` after the handshake still relays; a `Refuse` outcome for every refusal reason
  (design 4.6), an expired hold (old snapshot, clock past `until`, R24), a
  route whose kept reading has ended (the clock past the end of the kept
  reading, a `Dial` outcome, no new snapshot: reset with `signal-lost`,
  R24; the test sits next to the expired-hold test), a snapshot past
  `valid_until` (even with a `Dial` outcome, R28) and a dial failure each
  reset the client, counted under their reason; a refusal never closes an
  established connection (R25); a node with a
  port override is dialled on that port; the status source reports a live
  listener; every cap;
  slow senders that fill the peek slots of listener A leave listener B
  accepting; a blackholed node does not delay connections to another node;
  accept backoff with a fake listener that returns `EMFILE`, `ENOMEM` and
  `ENOBUFS`; `port-exhausted` from an injected dial error; the heartbeat
  ticks without traffic; the SNI value never appears in a metric label;
  the allow-list, with peers presented through the `PeerAddr` hook
  (`192.0.2.10`, `2001:db8::10`, `::ffff:192.0.2.10`) -- a denied source
  is reset and no dial happens (the injected dialer records no call), it
  takes no cap or peek slot, it increments `source-denied` and not
  `connections_total`, and logs through the rate limiter; an IPv4-mapped
  peer is unmapped and a zone dropped before the match; an empty list
  allows every source; `max_per_source` counts `192.0.2.10` and
  `::ffff:192.0.2.10` as one source; the default hook returns the remote
  address.
- Docs: `docs/operations.md` -- only extends the `source-denied` entry
  (the behaviour of design 6.2, the NAT caveat). WO-12 creates
  `docs/operations.md` and owns that entry; if the file does not exist when
  WO-08b closes, WO-08b puts its text for the entry into its hand-off and
  WO-12 writes it.
- Gate: standard.
- Then: the human runs `/code-review high` in a T1 session (phase D).

---

## Phase E -- Control plane

### WO-09 Fake broker

- Tier: T2 (medium). Depends on: WO-03.
- Design: 4.1, 15. Scope: shrinks (the health-check endpoint and the SEMP
  v2 endpoint are gone); grows by the paging and failure cases.
- Deliverables:
  - `internal/fakebroker`: one fake node = SEMP v1 `POST /SEMP` serving the
    two requests of design 4.1 and nothing else: `show redundancy` (P1) and
    `show message-vpn *` (P2a), matched against the two constant bodies;
    Basic auth, optional TLS, request counters per kind, and a TCP backend
    that can echo, sink, or announce its node name. A request to
    `/health-check/...` or `/SEMP/v2/...` gets 404 and is counted, so a
    prober that asks for either fails its test. Scriptable: the role string
    (`Primary`, `Backup`, `Monitor`, other), the activity of both virtual
    routers (the five strings of F-H8 and others), a monitor-node reply
    without an own-role router, per VPN entry its `name`, `local-status`
    text, `down-reason`, `enabled`, `operational` and `locally-configured`,
    extra entries (a system VPN such as `#config-sync`, names with spaces),
    malformed and duplicate entries, an entry with an empty
    `local-status`, a VPN-list reply with `ok` and no `message-vpn`
    element and one with the element and no entries, a `show redundancy`
    reply with `ok` and no `redundancy` element, status, role and activity
    text with surrounding whitespace or another case, paging (page size, a
    `more-cookie` per page, a bad cookie in each shape that WO-10 lists as
    refused, a repeated cookie, a chain of more than 100 pages),
    an `execute-result` other than `ok` (with a `reason`), a fixed HTTP
    status, a 3xx with `Location`, auth on or off with a settable accepted
    credential (rejected credentials, then a changed credential file), a
    request that hangs past the timeout, and a scripted answer delay (2.5 s
    and 4 s, for the `pending` rules; the 4 s delay is used with
    `semp.timeout` set to `5s`), waited on the injected clock.
  - `tools/fakebroker`: runs several fake nodes from flags, each on its own
    address or port, with a control endpoint on a loopback address given by
    flag (`POST /control`, JSON: node, role, activity, VPN, `local-status`,
    failure mode) so a running stack can fail over.
  - The `fakebroker` stage in the `Dockerfile`, placed before the runtime
    stage (the runtime stage stays last).
- Reply bodies follow `facts.md` F-H7, F-H8, F-M1, F-M4 and F-M7 to F-M9;
  where a lab capture differs, the difference is a follow-up item (H33).
- Tests: each scripted state gives the documented reply; each paging and
  failure case gives the reply it is scripted to give, and each reply
  shape above (no `message-vpn` element, an empty list, an empty
  `local-status`, a duplicate entry, no `redundancy` element, padded and
  mixed-case text) is what it is scripted to be; a request for a
  health-check or SEMP v2 path is counted and answered 404; the control
  endpoint changes state; it refuses a non-loopback bind.
- Gate: standard.

### WO-10 Probes

- Tier: T2. Depends on: WO-09. Its fixture test skips until WO-05 part B delivers
  fixtures; the work order closes without it (H33).
- Design: 4.1, 4.2, 10; `scenarios.md` R1 to R6, R17, R20, R27, R28.
- Read first (patterns only; that code uses global state and skips TLS
  verification, which this project must not):
  `../solace-semp-exporter/internal/semp/semp1Request.go:37-62`,
  `getRedundancySemp1.go:10-70`, `http.go:45-82`, `golden_test.go:209-296`.
- Deliverables in `internal/probe`: the HTTP client factory (one transport
  per node: no environment proxy, no cookie jar, TLS 1.2 or later,
  HTTP/1.1, keep-alive off so that every request opens a fresh connection
  (replaced on 2026-12-23 by H44: connections and SEMP sessions are reused,
  `design.md` 4.1, E20),
  compression disabled, the response-header size bounded, redirects
  refused, a 4 MiB limit on the decoded body); the P1 and P2a probers (the two
  constant bodies, the parsing and checks of design 4.1, the paging loop
  with the cookie checks, the failure classes of R5; the role string and
  activities are returned as read, the sample is the state store's); the
  auth backoff (R6: one ERROR naming the file paths, the files re-read at
  once, the next attempt at the next tick, then waits of 6, 12, 24, 48
  and 60 s, so the cap is reached 93 s after the first rejection; a
  rejection on either request kind backs off both kinds of that node; a
  hash of both credential files at each tick while it lasts, an end on
  success, on a changed file and on any reload); the DNS task; the round
  runner (the ticker: the first tick fires at start, the tick time is the
  scheduled tick on the monotonic clock, and missed ticks are skipped, not
  replayed; one request per kind per node in flight, the round close,
  `pending`, one `model.RoundResult` per round); the watchdog. Every string
  taken from a broker reply or a TLS error goes through the text helper
  of WO-03 (cut to 256 bytes, invalid UTF-8 replaced) before it reaches a
  log line or an error.
- Tests, named by rule (`TestR3...`) against the fake broker:
  - R1: `ha` mode sends P1 only and `dr` mode P1 and P2a to every node;
    the fake broker's counters show no health-check and no SEMP v2 request
    and no other body; no request body or path ever contains a configured
    VPN name (design 15).
  - R2, R3 (fake clock): the round closes at tick + `interval` - 1 s; a
    request that ends at or before the close counts; at most one request
    per kind per node in flight and none starts at a tick while one runs; a
    request ending exactly at a tick has ended; answers of 2.5 s, and of
    4 s with `semp.timeout` set to `5s`, give the `pending` rounds and
    results the rules state (at the defaults `pending` only in the first
    slow round, then every answer one round late; a request that times
    out counts as a failure in the next round unless that round's own
    request has ended by its close), never two
    `pending` rounds in a row at the bounds of design 3; a result is at most
    `2 * interval - 1 s` old at the close of the round that uses it; the
    result carries the tick time.
  - R4 and the cookie check of design 4.1: a paged reply is followed to its
    last page under one deadline; names de-duplicated (the first entry
    wins, a later duplicate with another `local-status` logs a WARN);
    malformed entries skipped and counted while the reply stays an answer;
    names not configured dropped; a repeated cookie, more than 100 pages
    and a failing page each end the request as a failure for every VPN of
    that node, never an absence; a cookie is sent only to the node that
    issued it.
  - The paging cookie is accepted only if its root is `rpc` (the
    `semp-version` attribute allowed, design 4.1) with exactly
    one child `show`, which has exactly one child `message-vpn`, below
    which only `vpn-name`, `following`, `following-vpn-name`, `count` and
    `num-elements` occur, without attributes or nesting, each text at most
    64 bytes, the whole at most 64 KiB. A well-formed cookie is followed,
    to the same node only; a cookie with a second command under `rpc`, a
    second element under `show`, an element outside the list, an
    attribute, an over-long text, or more than 64 KiB each ends the
    request with class `parse`, and no further request is sent.
  - Reply shapes: a VPN-list reply with `ok` and no `message-vpn` element
    is `parse`; with the element and no entries it is a complete reply in
    which every configured VPN is absent; a malformed entry of a
    configured VPN reads `not-up` and is not "absent"; an empty
    `local-status` is `not-up`; for a duplicate entry the first wins and
    the duplicate is counted as malformed; a `show redundancy` reply with
    `ok` and no `redundancy` element is `parse`; status, role and activity
    text are compared exactly and case-sensitively after trimming
    surrounding whitespace.
  - R5, each class with what it logs and no credential or body in the log:
    `timeout` (with the step reached), `connect`, `tls` (verification
    failure; the CA file path named), `auth`, `redirect` (the redirect
    target receives no request; `Location` cut to 256 bytes), `http`,
    `execute` (with `reason`), `parse` (malformed XML, a decoded body over
    4 MiB, a missing `execute-result`, a `show redundancy` reply with no
    `redundancy` element, a missing `active-standby-role`, a missing
    own-role activity); a role of `Monitor` or other is still an answer; an
    activity text outside the five of F-H8 is an answer and a rate-limited
    WARN; `insecure_skip_verify` accepts a bad certificate and the default
    does not; with `HTTPS_PROXY` set in the test environment the proxy
    receives nothing.
  - HTTP client: no `Accept-Encoding` is sent, and a compressed reply
    that the fake broker sends anyway is not decompressed (it ends as
    class `parse`); a decoded body over the 4 MiB cap ends as `parse`; a
    reply with an over-size header (above 64 KiB) ends the request as a
    failure and its body is never read; a redirect is refused (class
    `redirect`).
  - Broker text: an over-long (300 bytes) and an invalid-UTF-8
    `down-reason`, role string and certificate name (a `tls` failure)
    reach the log line and the error cut to 256 bytes and valid UTF-8.
  - Connections and names: a fresh connection per request (the fake
    broker's accepted-connection count equals its request count; replaced on
    2026-12-23 by H44: one connection and one login per request kind);
    name resolution runs inside the one request deadline (a resolver that
    blocks ends the request with `timeout` at the step `resolve`); the DNS
    task keeps the last good answer on a failed lookup, logs a WARN and
    cannot stall a round; a node whose name never resolved fails with
    `connect`.
  - R6: rejected credentials give one ERROR naming both paths, the files
    re-read at once, then a backoff (the fake broker counts the requests
    over enough rounds to show the next attempt at the next tick, then
    waits of 6, 12, 24, 48 and 60 s at defaults, the cap reached 93 s
    after the first rejection, and no wait above 60 s); a rejection on
    either request kind backs off both kinds of that node; both files are
    hashed at each tick during the backoff and a changed file ends it at
    once; a reload ends it whether or not a file
    changed; a success ends it; a round without an attempt gives result
    `backoff` and no WARN.
  - R17, R20: the mate's view fields are read when present and their
    absence is no failure; every `local-status` text of the lab and of the
    documentation (`Up`, `Standby`, `Down`, `Disabled`, `Unconfigured`,
    another text, an absent entry, a malformed entry) comes back as read
    for the state store to value.
  - Scheduler (fake clock): the first tick fires at start; the tick time
    is the scheduled tick on the monotonic clock; after a stall of several
    intervals the missed ticks are skipped, not replayed; a reload with a
    changed `interval` or `semp.timeout` restarts the ticker, and the new
    value applies from the next tick.
  - R27: on reload a request in flight for a node whose identity changed is
    cancelled and its result dropped; for an unchanged node it runs on and
    counts; a changed `semp.timeout` applies to the next request.
  - R28: the watchdog emits a synthetic result, marked synthetic, in which
    every node is a failed `U` (not `pending`), when no round result
    arrived within `(fall + 1) * interval` (9 s at defaults), counted from
    the last publish, and repeats it every `interval` until real rounds
    resume; the state store counts it as a failure (WO-11).
  - One-node site: its node is asked like any node (P1; in `dr` mode P2a
    too).
  - Fixture tests (skip while `internal/probe/testdata/lab/` is empty):
    the lab replies parse into the same outcomes as the fake broker's.
- Gate: standard.

### WO-11 State store and resolver

- Tier: T1, xhigh effort. Depends on: WO-03. Built and closed on the design
  and `scenarios.md`; no capture blocks it (H33), and its fixture test
  skips until WO-05 part B delivers fixtures; the work order closes
  without it.
- Design: 4.3 to 4.12, 5 (slots are computed from the start), 7 (state on
  reload), 9 and 10 (what it logs and counts), 15; `scenarios.md` section
  3 (the rules), 3.7 (TM1 to TM12) and section 4 (SC1 to SC71).
- Deliverables in `internal/state`, pure functions over `model` types plus
  the store: `sample.go` (R8, R11, R12), `debounce.go` (R10), `site.go`
  (R13 to R15, the hold R14, the mate's view R17, the conflict hold R30), `vpn.go` (readings,
  value, VPN result and pinned VPN: R19 to R22, R29, the conflict hold R30), `route.go` (route
  outcome and its deadline: R23), `slots.go`, `checks.go` (the consistency
  checks of design 4.11: R4 absent from every reply, R18), and `store.go`
  applying a round result, keeping hold start times, conflict episodes (R30, E41) and kept-reading
  ticks on the injected clock, handling warm-up (R26), the watchdog's synthetic
  results (R28), publishing the snapshot with its `valid_until`, and
  carrying state across a changed node and VPN set (R27). The store is
  the only writer of node and VPN state. The store owns
  the data records of design 4.10 and the consistency checks of design
  4.11, so it takes an injected logger (`log/slog`), the `LogLimiter` and
  `model.Recorder`, besides the clock.
- Tests, per design 15 and the rule map of design 4.12:
  - One table-driven test per rule of `scenarios.md` section 3 that `state`
    implements (design 4.12): R4 (the absent-from-every-reply check), R8,
    R10, R11, R12, R13, R14, R15, R17, R18, R19, R20, R21, R22, R23 (one
    row of the table per case, rows 1 to 8), R26 (during warm-up every
    route whose outcome is not a dial resets with `starting`, whatever
    reason it would otherwise have; a route that resolves to a dial is
    served; O5 item 27), R27, R28 (the synthetic result is a failed `U`,
    not `pending`: it resets a rise run and counts toward a fall run, O5
    item 28; `valid_until`), R29 and R30; the conflict hold (R30, design 15) has one test for each of its points 1 to 9: the episode, its deadline
    and its close (after `hold` and `fall` rounds without the conflict, the
    residual of a new hold after a gap of `hold`); the held target, every
    case without one (a refusal by a reload's re-evaluation that computes
    the site again included, not a kept hold it publishes as `Unresolved`
    past its lowered deadline), and the return rule (the held side is the side served by the result published last before the
    conflict returned); the result at the round's tick and per connection
    by the clock, and no hysteresis after the deadline (a conflict that ends
    on an answer is served at once); the lower deadlines (a VPN's hold ended
    first by the held site's hold of R14 or kept reading; an HA conflict hold
    never bounded by the hold of R14, which the other node's being `ACTIVE`
    does not end during a run); the kept claim in
    its three sequences (both nodes unread, the claimer unread, the held node
    unread: SC66 to SC68, E45), `N` then a failure not bringing the conflict
    back, a kept claim never starting a conflict or bringing one back after a
    round without it (the crash-failover case of SC64), the fresh-answer
    rule of H38 (R13 rule 1, E48: a dead-host crash with a takeover inside
    one interval, whose `pending` round is no fresh answer, declares no
    conflict; from SC64 the takeover at 10 in the tail of an episode,
    inconclusive at 12 with `Resolved(a2)`, the node with the fresh `A`
    (H40), a1 `UNKNOWN` at 15 without a hold, the episode closing at 21,
    and the
    quick failback X -> Y -> X, at defaults with no inconclusive round
    (`Resolved(a2)` at 6 and 9, `Resolved(a1)` at 12) and with `fall: 3`
    inconclusive at 9 with `Resolved(a1)` at once, no episode; an
    inconclusive round resolving the node with the fresh `A` at once (H40,
    E62) and, when neither node gave one, keeping the result published
    last with its deadline, a `Held` on a
    constructed state, and counting as a round without the conflict but
    never closing an episode (last conflict round 6; a2 `N` at 9, 12 and
    15, `A` at 18 and confirmed at 21 while a1, in its first slow round,
    is `pending` at 21: `Resolved(a2)`, no close at 21; at 24 a return
    inside the episode
    past its deadline, refused at once); a `pending` round inside a run
    still a conflict round; a real conflict with one node in its first
    slow round declared one
    round later, SC12 inconclusive at 6 with `Resolved(a2)` and declared
    at 9 with `Held(a2, until 24)`, and with the two
    nodes out of step, SC12 declared at 9 with `Held(a2, until 24)` and no
    flip back to a1; the cost of H38
    (`scenarios.md` 5.2, SC68): a1's SEMP cut after its `A` at 3,
    inconclusive at 6 with `Resolved(a2)`, a1 `UNKNOWN` at 9 without a
    hold and `Resolved(a2)` by rule 2 with no ERROR; the same with a1's
    SEMP back for the round at 9, declared at 9 with `Held(a2, until 24)`,
    and back at 12, declared at 15 with
    `Held(a2, until 30)`; the mirror, a1 in its first slow round
    `pending` at 6, a2 confirmed at 6 (`Resolved(a2)`) and failing at once
    from 9,
    `Resolved(a1)` and never declared while a2 fails, and with a2's
    request of 9 hanging instead, declared at 9 by the out-of-step test
    with `Held(a2, until 24)`, refused from 24 until a2's claim ends at
    27, then `Resolved(a1)`; a return whose
    running answer ends in a failure, the takeover at 10 above (the same
    samples whether a1 died or is alive behind a cut path); the known case
    of `scenarios.md` 5.2, never declared, the target changing every
    round; two `pending` rounds in a row
    across a ticker restart on reload (E38, with `semp.timeout: 5s` and
    `fall: 3` set: a1's request of 9 still
    running at 11.5 and a2 `pending` in its first slow round,
    inconclusive again with no fresh `A`, `Resolved(a2)` standing, a1's
    failure at 14.5 resolving
    a2 by rule 2); positive confirmation (H40, E62): SC71, inconclusive at
    6 with `Resolved(a2)`, a1 `UNKNOWN` at 9 without a hold while the
    suspect a2, the previous target, is still dialled,
    `Unresolved(signal-lost)` from 12; R13 rule 3 passing over a lone
    suspect that is not the previous target, and a suspect not ending the
    hold of a silent target (the conflict of SC12 declared at 6; a1
    `pending` at 9 and `UNKNOWN` at 12 while a2 reads `N` at 12: rule 5
    gives `Held(a1, until 27)` by R14, also at 15 with a2 `NOT_ACTIVE`);
    a return inside an episode only on fresh answers from both nodes;
    the inconclusive mark kept across a reload), a reload that
    changes `fall`,
    `interval` or `hold` lowering a node's claim end when the new formula is
    earlier and never raising it, also over two reloads (`hold` 15s -> 60s ->
    30s keeps the first end, SC70), and a watchdog round judged at its scheduled tick (E46); `hold: 0s`
    and the reload cases of SC70 (a changed `hold` only shortens; the
    re-evaluation is not a round; an unrelated reload leaves a running
    conflict hold and its deadline as they are, a changed standby node b2
    at the other site of a DR conflict included; a kept hold whose deadline
    a shorter `hold` moved to or before the commit is published as
    `Unresolved(ha-conflict)` at the commit; a changed node identity, and
    a pin removed, also within an open episode after being set, refused at
    once with no held target for the rest of the run; E44); the
    standby slots; an HA and a DR conflict at once (SC69), with the reading of
    a node of the conflict that is not the resolved node kept for R21 rule 1
    for up to 21 s after its last current round and ending then (R29, R21
    rule 1), and the default slot resetting with `ha-conflict` while the held
    active site counts `Up` only through the other node of its HA conflict
    (R23); the mark of H41 (R30 point 2, E64), per site and per VPN: set
    by one fresh `N` of the other node beside a dial, or by one current
    reading other than `Up` at the other site beside a served site; not
    by the dialled node's own `N`, a kept reading, a watchdog round or a
    reload's re-evaluation; kept through a `Held`, an H40 switch, a held
    picture and a change of the target; cleared by each kind of
    `Unresolved` and by a VPN refusal; on reload cleared for a site or
    VPN computed again, kept otherwise; a conflict that opens or returns
    with the mark unset refused at once, the ERROR saying that the pair
    was not seen as active and standby: the staggered starts of SC65
    (nodes confirmed one round apart, variants A and B refused at 6,
    variant C at 9, the `dr` table at 6; the counter-cases with one `N`
    or one `Standby` first, held until 24), SC27 after a reload that
    points a2 at a1, SC35 with the VPN `Up` from the node's
    confirmation, SC39 with the other site unread, SC66 and SC67 after
    the episode closed; and the log, metric
    and `/status` lines of E43: an ERROR at the opening and at each return,
    the WARN once per episode in the first conflict round at or after the
    deadline with a held target (also when the conflict is absent at the
    deadline and returns later, and when only a return set the held target),
    and none when nothing was held; E41 to E46, E48, E62 and E64 are named in those tests; each case named by rule and row (`TestR13/rule4`). The timing
    figures TM1 to TM12 on a fake clock, each with its stated range.
  - One test per scenario SC1 to SC71 that is not a "removed" stub (SC25
    and SC26 are; 69 live scenarios), named after its id, SC63 to SC70 (the
    conflict hold) and SC71 (positive confirmation, H40) included and SC3, SC12, SC21, SC27, SC34 to SC36, SC39,
    SC47, SC51, SC53 to SC57 and SC59 asserting the held target and the deadline
    as H34 changed them, asserting at the times the scenario
    gives, on a fake clock fed with scripted round results: the node
    states, the site result, the VPN result, the route outcome and its
    reason code (and the deadline of a held or kept route). A scenario that
    only the broker or the network decides (SC8, SC58) asserts that
    nothing changes. The scenarios that depend on request behaviour (SC21
    to SC24, SC30) feed `pending`, failure-class and `backoff` results.
  - A seeded randomized test of the invariants of design 15 (one target per
    route; the default slot dials only a node that P1 resolves as active
    and whose own reading is `Up`; `*/active` and `*/standby` slot
    targets; the four slots of one VPN never share a node; an
    `Unresolved` conflict refuses every slot, while a conflict hold follows
    the held target or picture until its deadline; no slot dials a node of
    the conflict after the deadline while the conflict lasts, unless it ended on an answer or a claim or a kept reading ended (R30 points 3 to 5); a conflict hold implies that its pair was seen settled, and a conflict round whose pair was not seen settled is never a dial (E64); an excluded node is never a target; no node has two
    `pending` rounds in a row except across a ticker restart on reload
    (E38); past `valid_until`, a hold deadline or the
    end of a kept reading the route refuses).
  - The slots: one test per row of R23; a named-site selector uses rows 1
    and 5 to 8 only (no VPN rows, no role read of a VPN); the standby slots
    do not check the node's own reading and still refuse on `dr-conflict`
    and on no active site (O5 item 16), and during a conflict hold follow
    the held picture (O5 item 33; during an HA conflict hold the site has no
    standby node: `standby-unavailable`); `valid_until` on every snapshot;
    snapshot immutability under `-race`.
  - Carry-over (R27): an unchanged node keeps its state, a changed node
    starts `UNKNOWN` and its route is `signal-lost` and never held, or
    `ha-conflict` while its site is in a run of conflict rounds and both
    nodes claim (R27), a
    removed node or VPN drops its state, a changed `hold` applies to a
    running hold; an open conflict episode is kept while its site or VPN
    exists, a changed `hold` gives the earlier of the current deadline and the
    opening tick plus the new value (it never lengthens an episode's
    deadline, and a deadline that has passed stays passed), a held node
    whose identity changed is no longer held and keeps its claim until its
    first answer, and
    a reload neither opens an episode nor lengthens an episode's deadline or a claim end (E44, E45, SC70); a reload with a changed `interval`, `rise`, `fall` or
    timeout keeps the runs and judges them against the new values, and a
    kept reading keeps the end stored when it was last current, which a
    changed `fall`, `interval` or `hold` lowers to the new formula when that
    is earlier and never raises, also over two reloads (`hold` 15s -> 60s ->
    30s keeps the first end; R29, E38, SC70); the previous target
    survives `Unresolved` results except `Unresolved(ha-conflict)`, which
    clears it until the next `Resolved` (E33); it is also cleared when its
    node is removed or changes identity.
  - Store and watchdog: the store drops a real result for a round that the
    watchdog already marked; in a watchdog round the VPN readings are
    kept (not turned into absences); the watchdog's 9 s counts from the
    last publish.
  - Reply shapes through the store: an absent entry in a complete reply
    reads `not-up`, an empty list is a complete reply in which every
    configured VPN is absent, a malformed entry of a configured VPN reads
    `not-up` and is not absent, an empty `local-status` reads `not-up`,
    and status, role and activity text are compared exactly and
    case-sensitively after trimming whitespace.
  - Pinned VPN (R22): the other site's readings are read and shown in
    `/status` but not used for routing; the cross-checks apply to the
    pinned site only.
  - Fixture test (skips while `internal/probe/testdata/lab/` is empty):
    the resolver's parsing-to-verdict path replayed over the captured
    replies of WO-05 part B -- each fixture goes through the WO-10 parser
    and the store, and the node samples, site results and VPN values equal
    those of the fake broker's replies for the same state.
  - One-node sites: a `dr` group with one node per site resolves
    `active/active` and the `standby` node slots give
    `Refuse(standby-unavailable)` (R23 row 6); an asymmetric `dr` group
    (2 + 1 nodes) resolves the HA result of the two-node site by its
    election and of the one-node site from its node alone, and of the two
    `standby` node slots only the one on the two-node site resolves
    (`active/standby` while it is the active site, `standby/standby` while
    it is the standby site).
  - Logs and metrics through the injected logger and recording fake:
    one INFO line per state change of design 9; the `semp-outage` ERROR and
    gauge set and cleared; the conflict ERROR at the opening of the episode
    and at each return within it (the held target and the deadline, or
    "none: refused at once"), the WARN once per episode in the first conflict
    round at or after the deadline in which the episode has a held target
    (none when nothing was held) and the INFO at the close of the episode (E43); the "two configured nodes answer as one broker"
    ERROR; each cross-check a rate-limited WARN, an ERROR after `fall`
    rounds in a row, counted in `crosscheck_total`; the absent-VPN ERROR
    and `vpn_absent` only in a round in which every site the VPN is read at
    has a complete reply (E23); the excluded-node ERROR; the metrics of
    design 9 with their label-value lists, `conflict-held` and the gauge
    `solace_proxy_vpn_conflict_hold_until_timestamp_seconds{vpn}` included.
- Docs: `docs/architecture.md` -- the state machine, kept in step with
  `design.md` section 4 and `scenarios.md` section 3.
- Gate: standard.
- Done when: every rule of the list above, every figure TM1 to TM12 and
  every scenario SC1 to SC71 that is not a stub has a test that names it.
- Then: the human runs `/code-review high` in a T1 session (phase E; it
  covers WO-10 as well).

---

## Phase F -- Integration

### WO-12 Metrics, admin endpoint, logging

- Tier: T2. Depends on: WO-03.
- Design: 9, 10.
- Read first: `../msg-utility/go-web-proxy/logging.go:10-26`.
- Human runs first (D7 is answered: `client_golang`, H27):
  `go get github.com/prometheus/client_golang@v1.25.0` only. After the
  agent has written the importing code, the human runs `go mod tidy`, then
  the gate.
- Deliverables: `internal/metrics` (implements `model.Recorder` on an
  injected registry that also carries the Go and process collectors);
  `internal/admin` (handlers over the `model` seams:
  snapshot, listener status, heartbeats, readiness; server timeouts; GET
  and HEAD only; `/status` and the startup summary carry `instance`, the
  host name read once at start, design 3 and 9); the logging setup with
  the rate limiter and the `log.connections` policy.
- Tests: `/status` golden (schema 1, with `instance`) from a fake
  snapshot that fills every field of design 9: the last round and the
  `semp-outage` flag; per node the identity, cached addresses, role string
  and both activity strings, `mate_active` and `mate-router-name` (display
  only, R17), latest sample with detail, verdict and suspect flag, per
  request kind the result class, duration and age, the backoff deadline,
  and in `dr` mode the reading of every configured VPN (text,
  `down-reason`, value, current or kept, age); per site the result, reason,
  resolved and standby node and the hold deadline with the seconds left,
  the hold's cause (`signal-lost` or `ha-conflict`) and an open conflict
  episode (opening tick, deadline, held node), and per route the deadline
  with its cause;
  per VPN the value per site with its node, current or kept and the end of
  a kept reading, the result with its detail, while conflict-held the held
  active and standby site, the deadline and the seconds left, an open
  conflict episode, and the four slots; per
  listener the source mode and each route's outcome; a planted secret value
  and a credential file path appear in no response and no log line; broker
  text with a quote, a newline and `</script>` in it comes out as an
  escaped JSON string; metric names golden, and the label-value lists of
  design 9 golden (`probe`, `result`, `verdict`, `check`, site `state`,
  `value`, VPN `state`, route `state`), `conflict-held` among the site and
  VPN `state` values and `solace_proxy_vpn_conflict_hold_until_timestamp_seconds{vpn}`
  by name, a conflict hold adding no reset reason (E43); label escaping: a VPN name with a
  space, and one with a quote and a backslash, reach `vpn_site_value` and
  the other VPN-labelled metrics escaped as the exposition format requires,
  and a hostile role or status text from a broker never becomes a label
  value (it is mapped to a fixed word first); logs: broker text and VPN
  names are quoted attributes and broker text is cut to 256 bytes
  (design 9, 10); an over-long (300 bytes) and an invalid-UTF-8
  `down-reason`, role string and certificate name reach a log line,
  `/status` and a metric help text cut to 256 bytes and valid UTF-8; a test that every metric name and
  every refusal, reject and dial error
  reason that `model` enumerates appears in `docs/operations.md`; POST
  answers 405; a slow-header client is cut;
  pprof absent unless enabled; each `log.connections` mode; rate limiting;
  liveness from fake heartbeats (fresh, stale beyond `10 * interval`).
- Docs: `docs/operations.md` (status, metrics, logs; the conflict
  lines: ERROR at the opening and at each return, WARN once per episode in
  the first conflict round at or after the deadline in which the episode
  has a held target (none when nothing was held), INFO at the close, the
  label value `conflict-held`, the gauge), `docs/security.md`.
  WO-12 documents every metric name and every reason that `model`
  enumerates at that point (WO-03 defines them all, the H15 ones
  included); WO-08b and WO-22 only extend those entries.
- Gate: standard.

### WO-13a App wiring, startup, self-checks

- Tier: T1 by plan; written on T2 and reviewed on T1 afterwards (H20). Depends on: WO-06 to WO-12.
- Design: 8, 11, 12.
- Read first: `../msg-utility/go-web-proxy/main.go:365-399` (process struct
  of injected seams).
- Deliverables: `internal/app` (process struct with config path, listen
  function, signal channel, clock, log writer, dialer, limit reader;
  `Run`; startup order; readiness with warm-up); `internal/sysinfo` (Linux
  and stub: fd limit, port range, pipe probe, `somaxconn`); the `run` and
  `healthcheck` subcommands.
- Tests: startup failures (bad config, bind failure, fd check in both modes
  through the injected limit reader); the port-range and pipe warnings; the
  warning and gauge of each named opt-in; the warning when
  `fall * interval + hold` exceeds 120 s (design 3);
  readiness transitions with warm-up; readiness stays true while every
  route refuses; `healthcheck` exit codes; the target-change log line; a
  smoke test with fake brokers in which `/status` shows a real listener.
- Gate: standard.

### WO-13b Shutdown and drain

- Tier: T1. Depends on: WO-13a.
- Design: 8 (shutdown).
- Deliverables: the shutdown sequence in `internal/app`.
- Tests on the fake clock: not ready first; still accepting during
  `pre_stop_delay`; listeners closed; drain; the rest closed gracefully and
  spread over `close_spread`.
- Gate: standard.

### WO-14 Hot reload

- Tier: T1. Depends on: WO-13b.
- Design: 7, 4.2 (reload), 4.1 (backoff); `scenarios.md` R6, R27. D9 is
  answered (H28): the file watcher stays as designed, and
  the Kubernetes example sets `reload.watch_interval: 10s`.
- Deliverables: reload in `internal/app` -- triggers (signal channel, file
  watcher), validation with self-checks, prepare, the commit order,
  `config.Diff`, state carry-over, memory of a rejected hash for the
  watcher only; the commit re-evaluates and publishes at once; shutdown
  step 1 of design 8 (triggers off, a reload in flight awaited).
- Tests: every row of the design 7 table; a prepare failure (port already
  bound) leaves listeners, routes and probes exactly as before; established
  connections survive every accepted reload; credential rotation; the
  watch needs two equal polls; coalescing; `mode` change rejected; a
  reload that raises `max_connections` beyond the fd limit is rejected
  under `enforce`; SIGHUP after a watcher-rejected hash runs a full
  attempt; config and route tables swap as one (no connection sees a mix,
  under `-race`); a change of `admin.bind` is rejected; shutdown waits for
  a reload in flight, and a trigger after shutdown start is a logged
  no-op; a changed `allow_sources` resets a new connection from a
  now-denied source while an established one from it stays; a reload ends
  every SEMP backoff, whether or not a credential file changed (R6, R27),
  and a changed credential file is re-read; a request in flight for a
  changed node is dropped and one for an unchanged node runs on; a changed
  `semp.timeout` applies to the next request and not to one in flight; a
  changed `hold` applies to a running hold (start plus the new value) and
  can shorten an open conflict episode's deadline, never lengthen it (the
  earlier of the current deadline and the opening tick plus the new value;
  a deadline that has passed stays passed); a changed `fall`, `interval` or
  `hold` lowers a node's claim end, never raises it; an open episode is kept
  across the reload, the commit's re-evaluation is not a round (it neither
  continues nor breaks a run nor counts toward closing an episode), a
  reload that changes nothing a site or VPN rests on leaves its running
  conflict hold and deadline as they are, and one that changes a site's
  nodes or a VPN's pin and meets a conflict refuses it at once, whether or
  not an episode is open (a held node whose identity changed, or a pin set
  and removed again within an open episode), with no held target for the
  rest of the run; a kept hold whose deadline the reload moved to or
  before the commit is published as `Unresolved` with its cause at the
  commit; a reload never opens an episode nor lengthens an episode's
  deadline (R27, R30 point 6, E44, SC70); a
  node whose identity changed starts `UNKNOWN` and a route that pointed at
  it resets with `signal-lost` at once, or `ha-conflict` while its site is
  in a run of conflict rounds and both nodes claim (the state rows are WO-11's
  `TestSC3`; the app-level wiring is tested here by design 7 row); the
  commit re-evaluates and publishes at once, so a route changes without
  waiting for a tick; a VPN added by a reload resets with `starting` until
  the first round after the reload is published; a route added over an
  existing VPN follows the rules at once; warm-up is not re-entered; a
  changed `interval`, `rise`, `fall` or timeout restarts the ticker, keeps
  the runs and lowers, never raises, the end of kept readings (E38; the
  state rows are WO-11's).
- Docs: `docs/operations.md` -- reload.
- Carried from the reviews of WO-06 and WO-12 (2026-12-22), each with a
  test:
  - a pure reorder of listeners gives an empty `Delta` from `config.Diff`,
    so every route table is rebuilt and published whole on each reload, not
    only those of changed binds;
  - `Diff` identity is the bind as written in canonical form: a wildcard
    bind respelled (`0.0.0.0:P` to `[::]:P`) is a removal plus an addition
    of one socket and cannot be bound while the old socket is open; the
    reload is rejected with a message that says so and names the restart,
    not with the bare OS error;
  - a reload that lowers `probes.interval` must not make `/healthz` stale:
    an accept loop reads the interval in force (not the one it was started
    with) and is woken by the reload, and the watchdog is woken by the
    reload as well;
  - `connections_open` of a listener that a reload removed is forgotten
    once its count reaches 0 (counters and the histogram keep their series
    until a restart, as `docs/operations.md` says).
- Gate: standard.

### WO-15 Integration suite

- Tier: T2. Depends on: WO-12, WO-14.
- Design: 15; `scenarios.md` section 4.
- Deliverables: `internal/integration` (tests only): four fake nodes and
  the real app. One end-to-end test for each of SC4, SC6, SC15, SC16,
  SC32, SC34, SC35, SC39, SC44, SC61 and SC63 (design 15), named after its id
  (`TestIntegrationSC4`): the fake broker is driven through the scenario,
  a real client connects at the times the scenario gives, and the test
  asserts where the connection went or the reason it was reset (SC63: an
  overlap that clears inside the conflict hold refuses nothing; these eleven
  are the end-to-end layer; the timelines themselves are WO-11's tests of
  the same ids). Also: steady state and resolution of a `dr` group with one
  node per site and of an asymmetric group (2 + 1 nodes); SNI
  routing with a real TLS client and TLS backend (the client validates the
  backend certificate, the backend sees the client's SNI); a stalled round
  runner (watchdog, hold, refusal); reload under traffic; shutdown spread;
  caps.
- Carried from the review of WO-12 (2026-12-22): the secret test of
  `internal/admin` can only catch an echo of the request, because no
  `model` type can hold a secret. The end-to-end property belongs here: a
  planted SEMP password and user name appear in no `/status` or `/metrics`
  response and in no log line of a whole run against the fake brokers, the
  auth failure and the reload included; a planted credential file path
  appears in no `/status` or `/metrics` response, and in the log only in
  the lines that design 4.1 and 9 name (the first rejected credential of a
  node, a credential file that cannot be read).
- Gate: standard.
- Then: the human runs `/code-review high` in a T1 session (phase F).

---

## Phase G -- Roles

### WO-16 Role-targeted listeners

- Tier: T1. Depends on: WO-15. (The edge to WO-05 is gone: no signal
  capture gates it, H33.)
- Design: 3 (cross-field rules), 5, 4.6 (pinned VPN, slots); `scenarios.md`
  R23, R15, R21, R22.
- Deliverables: config accepts every selector with the rules of design 5;
  routes index the selected slot, or the HA result of the named site;
  load-time notices. (`/status` already shows the role string and the VPN
  readings of every node since WO-12.)
- Tests, named by rule and design section (the scenario timelines are
  WO-11's): each slot resolves, holds and refuses per R23 rows 1 to 8 and
  design 4.7, with the end of a hold and of a kept reading as the deadline
  (R24); the `Up` gate on the target node applies to the default slot only,
  and the standby slots refuse on `dr-conflict` (once its hold is over) and on no
  active site (R23 rows 2 and 3, O5 item 16); during a DR conflict hold they
  follow the held picture, and during an HA conflict hold the site has no
  standby node so a slot that needs one gives `standby-unavailable` (R30
  points 3 and 7, O5 item 33); a `standby/active` route follows the switch of the
  active site (a VPN value of `Standby` becoming `Up`, R21 rule 2); an
  `active/standby` route follows an HA failover (R15); a named-site
  selector on a listener, on an SNI route and on the SNI default resolves
  from the HA result of that site alone, with no VPN gate (R23 rows 1 and
  5 to 8); load errors (a `standby` node selector on a
  named one-node site (a `dr` site) and as a role selector in a `dr` group
  with one node per site; standby site on a pinned VPN; `vpn`
  together with a named site on a listener, an SNI route and the SNI
  default); on an asymmetric group a role selector with `node: standby`
  loads with a notice, gives `Refuse(standby-unavailable)` while the
  site it selects has one node, and resolves after the role moves to the
  two-node site (R23 row 6, design 5); a pinned VPN reads and shows the
  other site's values but routes by its own site only, and the load error
  for a role-targeted standby slot that the pinned VPN's site can never
  provide holds end to end (the rule test is WO-06's).
- Docs: `docs/configuration.md`, `docs/operations.md` -- use cases and the
  broker behaviour table.
- Carried from the review of WO-06 (2026-12-22): a listener's own `target`
  next to `sni` is validated and then dropped (the routes get the default
  selector). While the gate refuses every non-default target nothing wrong
  happens; when this work order lifts the gate it either refuses a
  listener `target` beside `sni` ("write target on each route and on
  sni.default") or defines that the routes inherit it, with a test.
- Gate: standard.

---

## Phase H -- Artifacts

### WO-17a Image, Compose example, dev stack

- Tier: T2. Depends on: WO-14, and on the `LICENSE` file of WO-01
  (the image ships the licence texts).
- Design: 13, 8 (shutdown sum).
- Read first: `../msg-utility/docker/compose.gateway.yaml`;
  `../msg-utility/docs/deployment.md:225-275`; the house container checklist
  (`~/.claude/skills/critical-review/references/stacks/containers.md`).
- Deliverables:
  - Final `Dockerfile` with `/licenses`.
  - `deploy/compose/`: `compose.yaml`, `config.yaml`, `README.md` (it
    states the network reach: the SEMP port of every broker, at
    `probe_host` when set, the client service ports, and name resolution;
    nothing else). The
    `config.yaml` is instance-agnostic (design 3): wildcard binds and no
    host-specific value, so replicas on several hosts read one file (H25).
    It carries `probes.semp` with both credential files under
    `/run/secrets`, and `compose.yaml` lists both as secrets.
  - `deploy/dev/`: `compose.yaml` (four fake nodes and the proxy, the admin
    port published on `127.0.0.1` only), `config.yaml` (with `probes.semp`
    and its two credential files; the fake nodes serve SEMP only, so the
    dev config uses `scheme: http` with the named opt-in `allow_plaintext`,
    or TLS with a test CA; a dev-stack exception stated in the file).
  - `deploy/posture_test.go`: the artifact table, the parsers, the Compose
    and dev rows of design 13, the image-reference rule, ports equal to the
    listeners of the artifact's config, the instance-agnostic rule of
    design 3 on every example config, every example config (`mode: ha`
    included) carrying `probes.semp` with both credential files and its
    secrets list holding both, the admin port unpublished in
    shipped examples, secret targets, the shutdown sum, each config
    parses, the Dockerfile copies `/licenses` and its last stage is the
    runtime stage.
- Human runs: `./scripts/dev.sh image`; `./scripts/dev.sh scan`;
  `docker compose -f deploy/compose/compose.yaml config`;
  `./scripts/dev.sh up`; `curl -s http://127.0.0.1:9900/readyz`;
  `curl -s http://127.0.0.1:9900/status`; `./scripts/dev.sh down`.
- Gate: standard, plus the commands above.

### WO-17b Quadlet and Kubernetes examples, deployment doc

- Tier: T2. Depends on: WO-17a.
- Design: 13.
- Deliverables:
  - `deploy/quadlet/`: `solace-proxy.container`, `solace-proxy.network`,
    `README.md`.
  - `deploy/kubernetes/`: `deployment.yaml`, `service.yaml`, `config.yaml`,
    `secret.example.yaml`, `pdb.yaml`, `networkpolicy.yaml`,
    `kustomization.yaml` (config generator without the name hash); the
    Deployment runs several replicas that all read that one ConfigMap (H25).
    The ConfigMap config carries `probes.semp`, and `secret.example.yaml`
    holds both SEMP files (username and password) next to the other
    secrets; the quadlet unit lists both as `Secret=` lines (design 13).
  - `deploy/posture_test.go` completed: the quadlet and Kubernetes rows,
    the per-runtime forbidden lists on parsed keys and on comment-stripped
    text, the floor comment in every file, the instance-agnostic rule on
    their configs, `probes.semp` and both secrets in every config.
- Docs: `docs/deployment.md` -- the four deployment shapes (H16) with mode,
  site and node counts and the matching `deploy/examples/` config;
  prerequisites (a read-only SEMP account on every broker, mandatory in
  every mode, `ha` included, with its credentials as the two files of
  `probes.semp`; the lowest sufficient access level is a confirmation, U4
  and U8, and the doc says what is known; the SEMP service on every
  broker, 8080 plain or 1943 TLS, and its certificate trusted through the
  CA file; no broker health-check service or port is used), the network
  reach the proxy needs (the SEMP port of every broker, at `probe_host`
  when that is set, the client service ports its listeners name, and name
  resolution, nothing else; a firewall or a NetworkPolicy egress rule is
  the operator's), certificates that cover
  the proxy names, fd limit, conntrack, one source address per instance, the sizing
  rule, the replica rules of design 14 (one config on every host;
  stateless and all active; clients are spread outside the proxy; a brief
  disagreement in a failover; replicas on one bridge share a port budget),
  secret file ownership for Compose, where secrets rest, the seccomp
  gap), per-runtime steps, version floors, reload, upgrade.
- Human runs: `QUADLET_UNIT_DIRS="$PWD/deploy/quadlet"
  /usr/libexec/podman/quadlet -dryrun` (Quadlet takes absolute paths only); `kubectl kustomize deploy/kubernetes`; the seven audit greps of
  the house container checklist over `deploy/`. Drills on a Podman 5.x host,
  before the first release: with the quadlet unit the container starts, both secrets
  are readable, the health check passes and no tmpfs is mounted on `/run`,
  `/tmp` or `/var/tmp` (`ReadOnlyTmpfs=false`); on a host with more than 2 CPUs
  the startup summary shows `gomaxprocs=2`; as a rootless user, a start with a
  broken config shows the error list with the command that
  `deploy/quadlet/README.md` documents.
- Gate: standard, plus the commands above.

---

## Phase I -- Scale

### WO-18 Load generator and capacity gates

- Tier: T2. Depends on: WO-15, WO-17a.
- Design: 14.
- Deliverables: `tools/loadgen` (several targets, a `-source-addr` list,
  connection count, ramp rate, TLS with SNI, message size and interval,
  churn, storm with close mode reset or FIN, stalled consumers, duration;
  reports connect latency, errors by kind, unexpected closes, echo
  latency; samples the proxy's `/metrics` for peak fds, goroutines and
  memory; writes JSON and a Markdown summary); `docs/capacity.md` (budgets,
  the sizing rule, the replica rules of design 14, host prerequisites, the
  topology and the exact commands
  for L1 to L8, a results table). The L3 command moves activity on the
  fake broker through its control endpoint and states the pass line as
  design 14 words it: new connections reach the new node within
  `rise * interval` of the move (6 s at defaults, TM1) plus the round's
  publication lag (TM8), established connections untouched.
- Tests: loadgen at 100 connections against in-process fakes.
- Gate: standard.

### LAB-02 Load gates run (human)

- Depends on: WO-18.
- Runs L1 to L8 of design 14 on Linux hosts and reports the result files;
  L5 runs its four instances from one config file (H25) and reports their
  equal config hashes (`/status`); the L7 result files also give the
  answer for U21 (idle dead-peer detection time, zero-window cut at
  `user_timeout`). L3 is judged by the pass line of design 14 (6 s at
  defaults plus the publication lag, TM1, TM8); the fake broker moves
  activity, so L3 does not measure the real takeover time K (U26).
  The agent records them in `docs/capacity.md` and replaces the provisional
  figures in design 14 and in the examples.

### WO-19 Tuning from measurements (only if a load gate fails)

- Tier: T1. Depends on: LAB-02.
- One scoped change per failed gate (copy path, keepalive and user-timeout
  defaults, registry sharding, accept handling).
- Done when: the failed gate passes on a re-run and `docs/capacity.md`
  holds the before and after figures. No change is made without a failed
  gate.

---

## Phase J -- Transparent mode (H15)

### WO-22 Transparent dial, capability self-check, status and metrics

- Tier: T1. Depends on: WO-15, WO-05 part A (the answers to U15 to U19;
  a stop condition, H33 does not lift it).
- Design: 6.7, 6.4 (dial error reasons), 3 (`upstream_source` rules), 7
  (reload step 1), 8 (self-checks), 9, 11 (dialer seam), 12, 15, 16 (E16
  to E18).
- Read first: `facts.md` F-L16 to F-L18, F-L21, F-G16 to F-G18;
  `docs/lab-findings.md` (U15 to U19); the `forward -transparent` code of
  `tools/labcapture` (WO-04).
- Human runs first: nothing new; `golang.org/x/sys` is pinned since WO-04.
  If the human wants a newer version: `go get golang.org/x/sys@<version>`
  only; after the agent's code the human runs `go mod tidy`, then the gate.
- Deliverables:
  - `internal/config`: `upstream_source: client` accepted (the WO-06 rule
    lifted), and with it the wildcard `admin.bind` rule that WO-06 owns;
    `run` on a non-Linux build refuses it with a clear error,
    `check-config` parses it on any OS.
  - `internal/proxy`: `transparent_linux.go` and `transparent_other.go` --
    the control hook, local address (unmapped client IP, port 0), the
    family filter on the node addresses (and on the families the
    self-check left usable), loopback and link-local peers reset before
    any dial with `source-not-routable` (rate-limited log line: a standard
    listener serves local clients), the error mapping (`EPERM` from the
    option -> `transparent-denied`; the bind and connect errnos as U16
    settles them, working mapping `EADDRNOTAVAIL` or `EADDRINUSE` ->
    `port-exhausted`; an unmapped errno -> `other` with the errno logged;
    no address of the family -> `no-address-family`), the rate-limited
    return-route hint on a dial timeout, no fallback.
  - `internal/sysinfo`: the capability probe of design 8 (one TCP socket
    each of `AF_INET` and `AF_INET6`, both options, the errno rules, both
    sockets closed); `internal/app`: the probe injected and run at start
    and in reload step 1 while at least one listener is transparent; the
    port-range warning on the standard listeners' caps (design 8).
  - The gauge `solace_proxy_transparent_listeners` wired in
    `internal/metrics`; the source mode field in `internal/admin` and
    `internal/proxy/status.go` (ids and field defined by WO-03); the
    transparent topology next to it in `/status`, and one INFO line at
    start and at a reload that changes it (H37, E47; no new metric); the
    `/status` and metric-name goldens of WO-12 updated.
  - `tools/labcapture forward -transparent` switched to the hook of
    `internal/proxy`, so the lab tool and the product dial the same way.
- Tests (CI, no privileges; no test needs a capability), peers presented
  through the `PeerAddr` hook of WO-08b unless stated: option construction
  through the dialer seam with an injected control hook, per family
  (level, option and value recorded); family filtering, including an IPv4
  client with only IPv6 node addresses (reset, no dial); `192.0.2.10`,
  `2001:db8::10` and the IPv4-mapped `::ffff:192.0.2.10` (unmapped) as
  client addresses; `127.0.0.1`, `::1`, `169.254.1.1` and `fe80::1` with a
  zone reset with `source-not-routable`, no dial, no cap or peek slot
  taken, counted only in `connection_rejects_total`, plus one real
  loopback client (no hook) asserting the same; error mapping from
  injected errnos, an unmapped one included; no fallback on any error
  (the fake dialer sees exactly one
  call); the rate-limited return-route hint and the rate-limited
  `transparent-denied` error log; the self-check through an injected
  capability probe, per family and errno -- `EPERM` on either family stops
  startup with the actionable message (it names the keys of both
  transparent sets, design 8) and rejects a reload (running config
  kept), `EAFNOSUPPORT` on `AF_INET6` warns and IPv6 clients then get
  `no-address-family`, another errno on `AF_INET` stops startup and names
  it, both sockets closed on every path, and the probe is not called while
  no listener is transparent; the non-Linux refusal (stub test) and
  `check-config` parsing `client` on any OS; the WO-06 "refused until
  WO-22" test replaced by one that accepts `client` and rejects every
  other value; the wildcard `admin.bind` refusal; a reload that switches
  `upstream_source` applies to new connections only; the topology shows in
  `/status` and the INFO line is logged at start and at a reload that
  changes it, and not at one that does not; a reload that sets
  `multi-active` while a transparent listener lacks `allow_sources` is
  rejected, counted in `reload_total{result="rejected"}`, and the running
  config stays; the gauge and
  `/status` follow a reload that adds or removes a transparent listener;
  the `/status` golden and the gauge; the port-range warning -- none when
  every listener is transparent, the sum of the standard listeners' caps
  in a mixed config, the global cap when a standard listener has none; an
  integration test with one transparent listener whose dialer seam is
  faked (records local address and options, then dials normally), over
  which the relay, half-close and drain cases still pass.
- Docs: `docs/configuration.md` (`upstream_source`, the admin-bind rule,
  `transparent.topology`),
  `docs/operations.md` -- only extends the entries WO-12 wrote for the
  status field, the gauge, `source-not-routable`, `transparent-denied` and
  `no-address-family` (troubleshooting: a dial timeout on a transparent
  listener means the return route, `transparent-denied` means the
  capability, `source-not-routable` means a local client on a transparent
  listener), `docs/security.md` (the threat rows of design 10).
- Gate: standard.
- Done when: every error path resets and none falls back to the proxy
  address, no test needs a capability, and the lab tool and the product
  share the hook.
- Then: the human runs `/code-review high` in a T1 session.

### WO-23 Transparent quadlet and Compose sets, host set-up files, posture test, docs

- Tier: T2. Depends on: WO-17b, WO-18, WO-22 (and through it WO-05
  part A: the stop condition below reads the transparent-mode lab
  findings). D13 and D14 are answered (H37, H29).
- Design: 6.7 (prerequisites, topology), 10, 13 (both transparent sets), 14.
- Read first: `docs/lab-findings.md` (U15, U17, U19, U22); `facts.md` F-L19,
  F-L22 to F-L27; the house container checklist
  (`~/.claude/skills/critical-review/references/stacks/containers.md`).
- Stop condition, per set. If `docs/lab-findings.md` records U17 as failed
  or not run (no `NET_RAW` in CapEff under `NoNewPrivileges=true`), WO-23 builds no
  quadlet deliverable, and the question returns to the human. If it
  records U22 as failed or not run (under the Compose keys the process
  does not hold `NET_RAW` as its only effective capability, the dial does
  not work, or Docker's own rules interfere with the mark rule), WO-23
  builds no Compose deliverable, and the question returns to the human. A
  failure of one set does not stop the other.
- Deliverables:
  - `deploy/quadlet-transparent/`: `solace-proxy.container` (the keys of
    the design 13 transparent table, with `Requires=` and `After=` on
    `solace-proxy-tproxy.service`; nofile and memory of design 14; the
    floor comment: Linux 4.18 or later, F-L19, and the Podman version
    proven in U17, provisional until LAB-03 confirms it), `config.yaml`
    (transparent listeners, `admin.bind` on a loopback address, the cap of
    design 14, `probes.semp` with both credential files, both listed as
    `Secret=` lines of the unit, with a commented `multi-active` block
    (`transparent.topology`, `allow_sources`)), `solace-proxy-tproxy.nft` (the table of
    design 6.7),
    `solace-proxy-tproxy.service` (one oneshot unit: `ExecStart=` runs
    `/usr/sbin/nft -f` on the installed nft file, then adds the policy rule
    and the local route for IPv4 and IPv6; `ExecStop=` deletes the table,
    the rules and the routes), `README.md`. The low-port redirect is not
    part of this set.
  - `deploy/compose-transparent/` (H29): `compose.yaml` (the keys of the
    design 13 Compose transparent table: `user: "0:0"`, `cap_drop: [ALL]`,
    `cap_add: [NET_RAW]`, `security_opt: [no-new-privileges:true]`,
    `read_only: true`, `network_mode: host`, `privileged: false`, no
    `ports:`; the image by tag and digest from a required variable; file
    secrets; nofile and memory of design 14; the floor comment: Linux 4.18
    or later, F-L19, Docker Compose v2, and the Docker Engine version
    proven in U22, provisional until LAB-03 confirms it), `config.yaml`
    (as the quadlet set's: transparent listeners, `admin.bind` on a
    loopback address, the cap of design 14, `probes.semp` with both
    credential files, both listed as the Compose file's secrets, owned by
    uid 0 with mode 0400, with a commented `multi-active` block
    (`transparent.topology`, `allow_sources`)), `solace-proxy-tproxy.nft` and
    `solace-proxy-tproxy.service` (copies of the quadlet set's two files),
    `README.md` (the three posture exceptions and why user 0 is needed, the
    secret files owned by uid 0 with mode 0400, and the order: enable and
    start `solace-proxy-tproxy.service` first, then `docker compose up`).
    The low-port redirect is not part of this set.
  - `deploy/posture_test.go` extended, per set, each with its own required
    table and forbidden list: the quadlet set as design 13 states; the
    Compose set with the required keys at exact values, `cap_add` present
    exactly once with exactly `NET_RAW`, `user` exactly `"0:0"`, and
    forbidden `ports:`, any other capability, `privileged: true` and every
    token of the standard Compose forbidden list apart from the three named
    exceptions; the standard sets still forbid all three exceptions (each
    token planted in a copy of a standard file fails the test); the admin
    bind of both transparent configs is not a wildcard address; byte-exact
    goldens for the `.nft` file and the oneshot unit, with the Compose
    copies equal to the same goldens; the `Requires=` and `After=` lines of
    the quadlet unit; the floor comments.
  - `docs/capacity.md`: transparent sizing for both forms (design 14): in
    active-passive one active instance carries the whole peak; in
    multi-active each instance carries the peak of its own client
    networks, capacities do not pool, and there is no room for one
    instance down in either form; the exact commands for L9 and for the
    multi-active drill of LAB-03.
- Tests: the posture cases above, each required key missing or changed and
  each forbidden token planted fails the test; both transparent configs
  parse, carry `probes.semp` with both secrets listed, and their admin
  binds are checked; the shutdown sum holds for the
  transparent quadlet unit and the Compose file.
- Docs: `docs/deployment.md` -- a transparent section: prerequisites (the
  host recipe through the oneshot unit, F-L27 for host-native
  alternatives; Linux 4.18 or later; the brokers' return route for every
  node a transparent route can select; on-link clients break; local
  clients need a standard listener; what `rp_filter`, `ip_forward` and
  firewalld need, from U15; the proxy's own reach: the SEMP port of every
  broker (at `probe_host` when set), the client service ports and name
  resolution, over the normal route, nothing else, no health-check
  port), the
  topology (H37, below), the posture exceptions
  (two for the quadlet set, three for the Compose set, and why user 0), the
  two shipped runtimes and why rootless Podman, rootless Docker and
  Kubernetes are not supported (H29), that with Compose nothing orders the
  container after the unit, so the operator enables and starts
  `solace-proxy-tproxy.service` first, the secret file ownership for the
  Compose set, the admin bind rule, the low-port redirect as an
  operator-owned host rule outside the pinned set, and the expected audit
  hits (two per set, plus the root user line of grep 7 for the Compose
  set); `docs/security.md` -- the threat statements of design 10, uid 0
  included; `docs/operations.md` -- gateway takeover. The topology (H37):
  active-passive is the default: what the standby and the gateway address
  need (the standby takes over the gateway address through VRRP or a
  similar tool outside the proxy, no VRRP file is shipped; both read the
  same config file; a takeover drops every connection). A multi-active
  part (`transparent.topology: multi-active`) states the three operator
  prerequisites: (1) every client network, or single address, is assigned
  to exactly one instance and its clients reach only that instance (for
  example one DNS name per network), with `allow_sources` set accordingly
  in that instance's own config file; (2) one return route per client
  network on every broker host a transparent route can select (in `dr`
  mode at both sites), identical on all brokers; (3) no takeover: an
  instance failure takes its client networks down until routes and client
  direction are changed. It also gives the symptom of a client that
  reaches an instance while the brokers' route points at another (the
  connection hangs or is reset), and says that multi-active is marked not
  verified if the drill of LAB-03 did not pass. It states that the load
  rule checks that `allow_sources` is present, not that the instances'
  networks are disjoint: a catch-all prefix passes it and gives no
  protection. The shipped transparent
  example configs stay active-passive and carry a commented block that
  shows the `multi-active` form.
- Human runs: `QUADLET_UNIT_DIRS="$PWD/deploy/quadlet-transparent"
  /usr/libexec/podman/quadlet -dryrun`; `docker compose -f
  deploy/compose-transparent/compose.yaml config` (with the image variable
  set); `nft -c -f deploy/quadlet-transparent/solace-proxy-tproxy.nft` as
  root (`-c` checks only, applies nothing); `systemd-analyze verify
  deploy/quadlet-transparent/solace-proxy-tproxy.service`; the seven
  audit greps of the house container checklist over `deploy/` (in each
  transparent directory exactly the two hits of greps 4 and 5, and in
  `deploy/compose-transparent/` the root user line in grep 7).
- Gate: standard, plus the commands above.
- Done when: the transparent quadlet set differs from the standard quadlet
  in exactly the two posture lines of design 13, the Compose set differs
  from the standard Compose example in exactly the three named lines, the
  standard sets still forbid all three, and `docs/deployment.md` states
  the prerequisites, the exceptions and both topologies (H37). Both
  transparent example configs still parse, with the multi-active block
  commented out.

### LAB-03 Transparent-mode lab run and load gate L9 (human)

- Depends on: WO-22, WO-23, WO-18.
- Image: the human builds it locally with `./scripts/dev.sh image`
  (`solace-proxy:dev`). For the quadlet set the human saves it (`docker
  save solace-proxy:dev -o $OUT/solace-proxy-dev.tar`) and loads it into
  root's Podman store (`sudo podman load -i $OUT/solace-proxy-dev.tar`);
  for the Compose set the same tar is loaded into the lab host's rootful
  Docker (`sudo docker load -i $OUT/solace-proxy-dev.tar`), or nothing is
  moved when that daemon built it. The human edits a copy of
  `deploy/quadlet-transparent/solace-proxy.container` and a copy of
  `deploy/compose-transparent/compose.yaml` outside the repo (the image
  line set to the local name) and installs those copies; the shipped files
  stay unchanged.
- On L-TP (`lab-spike.md` section 1), first with the transparent quadlet
  set installed by the human: the drills of `lab-spike.md` section 8
  again, with the product in place of `labcapture forward`, every client on
  another host or in another network namespace (a local client is reset
  with `source-not-routable`): the start-up self-check passes; CapEff
  shows `NET_RAW` only -- the image has no shell, so the human reads it on
  the host with `sudo grep Cap /proc/<pid>/status`, the pid from `sudo
  podman inspect --format '{{.State.Pid}}' <container>`; the broker shows
  and applies ACLs to the client address; an on-link client fails as
  expected; a loopback client on the proxy host is reset with
  `source-not-routable`. The `tp-privs` drill runs with the stand-in image
  under the same posture keys (the product image cannot run `ip` or
  `nft`). Then a reload that adds a transparent listener; then load gate
  L9 of design 14.
- Then the same with the Compose set installed instead (the quadlet unit
  stopped; `solace-proxy-tproxy.service` enabled and started first, then
  `docker compose up -d`): the start-up self-check, CapEff read with `sudo
  grep Cap /proc/<pid>/status` (the pid from `docker inspect --format
  '{{.State.Pid}}' <container>`), the broker's view and ACLs, the on-link
  and loopback clients, that the secret files owned by uid 0 are read, and
  the drills `tp-ambient-docker` and `tp-docker-dial` with the stand-in
  image under the same keys; a reload that adds a transparent listener;
  then L9 up to the takeover.
- Multi-active drill (H37, U28; `lab-spike.md` section 8), with the
  product and the example config changed by the human outside the repo to
  `transparent.topology: multi-active`, on two proxy hosts (or two
  addresses on separate hosts) that the brokers reach: two transparent
  instances with disjoint client source addresses serve at the same time,
  each upstream local address being its client's IP; a source that is not
  on an instance's `allow_sources` is refused cleanly at that instance
  (`connection_rejects_total{reason="source-denied"}`, nothing dialled); a
  source that reaches an instance while the brokers' route for it points at
  the other instance fails, and the symptom is recorded as the one
  `docs/deployment.md` documents. Outcome rule: the drill passes when all
  three hold. If the lab cannot run it or it fails, the key stays,
  `docs/deployment.md` marks multi-active as not verified, and the question
  returns to the human; it blocks nothing else, and L9 and the sets stand
  on their own answers.
- The agent records the results in `docs/capacity.md` and
  `docs/lab-findings.md`, sets or removes the "not verified" mark for
  multi-active in `docs/deployment.md` and in the `v0.1.0` notes (WO-21)
  from the U28 result, replaces the provisional transparent figures in
  design 14 and the examples, and confirms the provisional Podman and
  Docker floors of WO-23 with the versions of the run. A failed L9 gets one
  scoped change in the manner of WO-19 (T1).

---

## Phase K -- Release

### WO-20 Docs completion and audit

- Tier: T2; the ASCII and link sweeps may run on T3. Depends on: all work
  orders above it.
- Order (2026-12-23): the parts that no lab result touches are written ahead
  of WO-22 and WO-23: the standard-mode runbooks, the troubleshooting by
  refusal reason, the walkthroughs, the changelog. What waits: transparent
  mode, the SNI table and the behaviour of open connections per client API
  (WO-05 part A), and the audit, which runs last over everything.
- Deliverables: `README.md` (what it is, quick start, the licence: solace-proxy
  Non-Production License 1.0, `LicenseRef-solace-proxy-NonProduction-1.0`,
  source-available, not open source); `docs/architecture.md`
  with walkthroughs "add a probe kind", "add a selector", "add a listener
  option", "add a metric"; `docs/operations.md` runbooks -- HA failover, DR
  controlled failover, DR uncontrolled failover and the returning site (D2,
  H22: the step "set
  the returning site to standby before it is reachable"; established
  connections stay), the conflict hold (H34: what the operator sees --
  the ERROR at the opening of an episode and at each return, with the held
  target and the deadline, the WARN once per episode in the first conflict
  round at or after the deadline with a held target, the INFO at the close,
  `/status` with the cause,
  deadline and seconds left, the label value `conflict-held` and the
  gauge `solace_proxy_vpn_conflict_hold_until_timestamp_seconds` -- and
  what the operator does: the runbook step of H22 stays (set one
  site to standby); 15 s gives little time to act, so the ERROR is the
  warning; established connections are never touched; the originally
  active side may be the one being left, SC36; replicas can differ for up
  to `hold`, SC65; one hold per episode, a new hold only after a full
  `hold` without the conflict; if the original node dies during an overlap
  the survivor is served only 21 s after its last "active" answer, SC68),
  SEMP credential rotation (the auth backoff, capped at 60 s, and its two
  ways out besides a success: a changed credential file, noticed at the
  next tick, or any reload; recovery within 60 s plus 3 to 6 s to confirm
  the node), the SEMP path (the ERROR `semp-outage`, the failure classes
  of R5 and what each tells; the cost: new connections are refused 18 to
  21 s after SEMP is lost, 15 to 18 s for VPN routes when the VPN list
  had no answer in its last round before that, until SEMP is readable
  and the node is confirmed again 3 to
  6 s later, established connections untouched), the consistency checks
  (each cross-check WARN and ERROR of design 4.11, "two configured nodes
  answer as one broker", and the ERROR for a configured VPN that is in no
  reply, with the SEMP account's access level as its first suspect),
  reload, rolling restart, capacity alarms,
  troubleshooting by refusal reason (the seven reasons of design 4.6,
  `vpn-not-up` with its detail; `ha-conflict` and `dr-conflict` as the
  end of a conflict hold), transparent mode (gateway takeover,
  dial timeouts and the return route, `transparent-denied`,
  `source-not-routable` for local clients, `source-denied` behind a NAT);
  client guidance (one host name, the
  reconnect rule of F-T8, the SNI table from the lab, what happens to open
  connections on failover); `docs/security.md`; `docs/deployment.md`;
  `CHANGELOG.md` with the first entry. `docs/plan/` is marked as historical
  or removed, as the human decides.
- Audit: every config key, metric, endpoint and refusal reason in the code
  appears in the docs and the reverse (the tests of WO-06 and WO-12 cover
  keys, metrics and reasons; endpoints and runbooks are checked by hand).
  This includes both additions of H15: `allow_sources`, `upstream_source`,
  `source-denied`, `source-not-routable`, `transparent-denied`,
  `no-address-family`, the admin-bind rule, the gauge
  `solace_proxy_transparent_listeners`, and the transparent section of
  `docs/deployment.md` checked against design 6.7 and 13. The docs audit
  also checks that `docs/deployment.md` and `docs/configuration.md` name the
  four deployment shapes (H16) and that `deploy/examples/` holds one config
  per shape, that `docs/deployment.md` states the replica rules (H25), and
  that it names both transparent sets with their posture exceptions (two
  for the quadlet set, three for the Compose set, H29), and that it states
  the network reach (the SEMP port of every broker, at `probe_host` when
  set, the client service ports, and name resolution, nothing else). No
  doc presents a removed key, the health-check
  service, SEMP v2, `vpn-absent` or `vpn-not-replicated` as in use; where
  they are named, it is to say they are not used or refused.
- Gate: standard.

### WO-21 Critical review, fixes, release proposal

- Tier: T1. Depends on: WO-20.
- The human invokes `/critical-review`. The agent triages the findings and
  fixes them in scoped changes, each with its gate. The review covers both
  additions of H15; the containers checklist is applied to
  `deploy/quadlet-transparent/` with its two posture exceptions and
  `deploy/compose-transparent/` with its three, each stated as intended
  (`design.md` 13), and every other widening there is a finding.
- Final gate: `./scripts/dev.sh full` on a clean checkout, and one run of
  the `ci.yml` workflow started by hand (both legs green).
- The agent proposes the tag `v0.1.0`. The human creates and pushes it; the
  tag pipeline publishes the image and generates the release notes.
- Done when: no finding is open above the level the human accepts, the
  final gate is green, and the proposal names the tag, the image reference,
  the note that dependents must redeploy, and that `v0.1.0` contains the
  source allow-list and transparent mode (opt-in; a rootful Podman quadlet
  set with two posture exceptions and a rootful Docker Compose set with
  three; host prerequisites), the licence (solace-proxy Non-Production License 1.0,
  `LicenseRef-solace-proxy-NonProduction-1.0`; source-available, production
  use only by written agreement), whether multi-active passed the LAB-03
  drill (U28) or is marked not verified, that the human sets the GHCR
  package to public after the first push (H26: the first push creates it
  private, by the init-devops notes), and the signal confirmations that
  have not run (H33): each capture C1 to C10 of `scenarios.md` 6.2 (C6 is
  removed) is listed as confirmed, as differing (with its follow-up item)
  or as not run; in particular, if lab L-SA did not run, that the shapes
  with a one-node site (DR only, HA with DR on one site only) ship with U3
  (the reply after `release-activity`) unconfirmed, and if no real HA pair
  with DR was available, with U23 unconfirmed.

---

## Definition of done for v1

- Every work order above is closed; LAB-01, LAB-02 and LAB-03 are
  recorded. Each signal confirmation of LAB-01 is recorded as confirmed,
  differing (with a follow-up item) or not run; none of them blocked a
  work order (H33).
- `ha` and `dr` modes pass the integration suite (WO-15) and every
  scenario test of WO-11.
- The `ci.yml` workflow, started by hand after the last phase, is green on
  both legs (D10, H19).
- Gates L1 to L4, L7 and L8 pass on a default instance; L5 passes (four
  replicas from one config file, D1, H25); L6 has run; L9 passes in the
  active-passive form (H37); the multi-active drill of LAB-03 (U28) has
  passed, or multi-active is marked not verified in `docs/deployment.md`.
- Transparent mode passed the drills of `lab-spike.md` section 8 with the
  product (LAB-03): U17 for the quadlet set, U22 for the Compose set; a set
  whose unknown failed or was not run is not shipped.
- The source allow-list is covered by the tests of WO-08b and WO-14,
  documented in `docs/configuration.md` and `docs/operations.md`, and
  named in the `v0.1.0` proposal.
- Every example under `deploy/` passes the posture test and the seven audit
  greps; in `deploy/quadlet-transparent/` exactly the two named hits of
  greps 4 and 5 remain, and in `deploy/compose-transparent/` the same two
  hits and the root user line of grep 7.
- Docs match the code (WO-20 audit) and the open decisions in `README.md`
  section 7 are answered and recorded.
