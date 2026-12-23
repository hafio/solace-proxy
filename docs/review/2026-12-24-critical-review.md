# Critical review - solace-proxy

Date: 2026-12-24
Commit: 60b07a1 on main
Previous report: none
Scope: all areas
Stacks: Go (go.md), shell (bash.md), GitHub Actions (github-actions.md), containers (containers.md), each with the core checklist
Graph: reused (built by the gate on the same tree); 5424 nodes, 23004 links, 222 communities
Dynamic checks: login count per failure kind, session slots, two timing tests under CPU load, `docker compose config`, quadlet dry run

## Summary

| Severity | New | Still open | Fixed since last | Total open |
|---|---|---|---|---|
| Blocker | 0 | 0 | 0 | 0 |
| Major | 5 | 0 | 0 | 5 |
| Minor | 38 | 0 | 0 | 38 |
| Nit | 9 | 0 | 0 | 9 |
| Suspected (uncounted) | 4 | 0 | 0 | 4 |

The code base is in good order: no blocker, and the areas that carry the most risk (routing decision, hold and expiry rules, relay, slot and connection accounting, secret handling) were read closely without a major finding. The weak spots are around them. CR-0014 matters most before any use against a shared broker: one failing VPN query makes the proxy log in again and again, and against a scripted broker with 50 session slots the redundancy query itself then fails after less than four minutes. CR-0031 and CR-0032 matter before the first release: the image is public before the scan that may reject it, and nothing starts it. CR-0008 makes the load gates of LAB-02 unable to see corrupted data, so it comes before those runs. CR-0007 and CR-0009 may be of the same weight, but depend on how a real broker answers. This is the first report, so there is no trend.

## Top risks

1. CR-0014 One request kind failing for good logs a node in twice every 2 to 3 rounds, and no log line says so - `internal/probe/session.go:76-96`. A fault of the VPN query alone uses up the broker's SEMP sessions; administrators and the proxy itself are then refused.
2. CR-0031 The image goes live under latest and the version tags before the trivy gate that may reject it - `.github/workflows/tag.yml:189-207`. An image that the scan rejects (or a scan that cannot run) stays public as `latest`, with no release and no sign of it.
3. CR-0032 No step starts the released image or compares its version; the arm64 image is never checked - `.github/workflows/tag.yml:140-226`. An image that does not start, or that reports the wrong version, is released with a green pipeline.
4. CR-0040 Loader accepts two nodes with the same probe address, one broker named twice - `internal/config/loader.go:276-299`. A copied node block that only got a new name passes check-config and a reload, and then every new connection is refused until the file is fixed.
5. CR-0008 loadgen counts any bytes as a good echo, so L1, L5, L6 and L7 pass on corrupted data - `tools/loadgen/conn.go:367-381`. A relay that corrupts data passes the load gates that exist to find it.

## Findings by area

### design

#### CR-0001 [minor] [new] listenerSettings drops any new listener field silently on the connection path

Location: internal/proxy/handle.go:47-62, docs/architecture.md:645-649, internal/proxy/routes.go:186
Confidence: verified
Evidence:

    handle.go:51-61
      func listenerSettings(l model.ListenerSpec) model.ListenerSpec {
        return model.ListenerSpec{ Name: l.Name, Bind: l.Bind, Protocol: ..., BackendPort: ...,
          PortOverride: maps.Clone(...), MaxConnections: ..., AllowSources: slices.Clone(...),
          SourceMode: l.SourceMode }
    architecture.md:646-648 `A field left out there loads without error and is its zero value on the
      connection path.`
    The function returns the type it takes, so the copy adds nothing but the two clones and the omission
      of SNI and Routes. A new per-listener option (the next likely change) passes the loader,
      check-config, Diff and /status, and is off for every connection unless this list is extended. For
      a restriction such as allow_sources the zero value means that everything is allowed. The guide
      documents the trap instead of removing it. All ten fields of ListenerSpec (settings.go:225-244)
      were compared: nothing is missing today.

Why it matters: The cost of a listener option includes a step that no compiler and no loader check enforces, and forgetting it fails open.

Suggested patch (not applied):

```diff
--- a/internal/proxy/handle.go
+++ b/internal/proxy/handle.go
@@ -47,18 +47,13 @@
 // listenerSettings copies what the accept path reads of a listener per
 // connection: the name, the bind address, the protocol, the backend ports,
 // the cap, the allow-list and the source mode. The SNI block and the routes
-// are in the table itself.
+// are in the table itself, so they are left out; every other field, one added
+// later included, is carried over.
 func listenerSettings(l model.ListenerSpec) model.ListenerSpec {
-	return model.ListenerSpec{
-		Name:           l.Name,
-		Bind:           l.Bind,
-		Protocol:       l.Protocol,
-		BackendPort:    l.BackendPort,
-		PortOverride:   maps.Clone(l.PortOverride),
-		MaxConnections: l.MaxConnections,
-		AllowSources:   slices.Clone(l.AllowSources),
-		SourceMode:     l.SourceMode,
-	}
+	l.PortOverride = maps.Clone(l.PortOverride)
+	l.AllowSources = slices.Clone(l.AllowSources)
+	l.SNI, l.Routes = nil, nil
+	return l
 }
 
 // HandlerOptions are the dependencies of a Handler.
--- a/docs/architecture.md
+++ b/docs/architecture.md
@@ -642,11 +642,11 @@
    `listeners.go` too (`loader.transparent`).
 3. `internal/model/settings.go`: the field of `ListenerSpec`. `app` passes the
    listeners on whole (`mapping.go`).
-4. `internal/proxy/handle.go`: add the field to `listenerSettings`, which
-   copies a `ListenerSpec` field by field into the route table. A field left
-   out there loads without error and is its zero value on the connection
-   path. Then use it in `Handler.Handle` (`allowSource` in `allow.go`); a new
-   way to refuse needs a reject reason in `internal/model/reasons.go`.
+4. `internal/proxy/handle.go`: `listenerSettings` carries every field of a
+   `ListenerSpec` but `SNI` and `Routes` into the route table; clone a new
+   slice or map there. Then use the field in `Handler.Handle` (`allowSource`
+   in `allow.go`); a new way to refuse needs a reject reason in
+   `internal/model/reasons.go`.
 5. An option of the socket or the accept loop, not of the connection path,
    goes through `listenerOptions` (`internal/app/build.go`) and
    `proxy.ListenerOptions` instead. A reload keeps the socket and the accept
```

Change: The patch was checked with `git apply --check` only; it was not compiled. It keeps today's result for every field.

#### CR-0002 [minor] [new] Default branches read any new probe kind as P1 in three places

Location: internal/probe/probe.go:131-137, internal/probe/semp.go:81-86, internal/probe/runner.go:399-423, internal/probe/runner.go:221-226, docs/architecture.md:539-542
Confidence: verified
Evidence:

    probe.go:133-136 if k == model.ProbeMessageVPN { return 1 }; return 0
    semp.go:84-85 default: res.p1, f = nc.p1(ctx, st)
    runner.go:413-419 if kind == model.ProbeMessageVPN { ... } else if ... { nr.P1 = res.p1Outcome() }
    architecture.md:540-542 `The code handles exactly two: several places treat "not P2a" as P1, so a
      third kind that skips one of them is silently read as P1.`
    Steps for a third kind that is added to AllProbeKinds and kinds() while kindIndex is missed: it
      finds P1 in flight in slot 0 and is never sent (runner.go:260-263), and closeRound, which runs
      over P1 first, then finds slot 0 empty and overwrites nr.P1 with `backoff` (410-422). nr.P1 is the
      only input of the HA verdict, so no node is ever confirmed. When only closeRound is missed, the
      answer of the new kind replaces nr.P1 in the same way. The kinds are also fixed fields in
      model.NodeResult, model.NodeView, the store's nodeState and admin's nodeStatus: the guide lists 11
      steps over 6 packages.

Why it matters: The documented way to extend the prober has a failure mode in which a new request erases the HA signal, and only prose guards against it.

Change: Make the unknown kind fail loudly: give kindIndex, nodeClient.run and closeRound an explicit case for each kind and a default that reports an internal error (New can check once that every kind of AllProbeKinds has a slot and a request function). A table in package probe, one entry per kind with its slot, its modes, its request and the function that stores the outcome in NodeResult, would replace kindIndex, kinds, the switch in run and the branch in closeRound.

#### CR-0003 [minor] [new] internal/state/store.go holds seven jobs; each gauge's labels are written twice by hand

Location: internal/state/store.go:15-155, internal/state/store.go:923-993, internal/state/store.go:1010-1057, internal/state/store.go:1059-1109, internal/state/store.go:1111-1411, internal/state/store_test.go:330-357
Confidence: verified
Evidence:

    1417 lines, twice the next largest product file (internal/app/reload.go, 662). In one file: the log
      message contract (17-47), the settings and their validation (52-155), the round application
      (307-820), the consistency checks with their log policy (822-921), the snapshot build (925-993),
      the metrics (1012-1109) and the reload (1115-1411).
    The concrete cost is in the metrics: gauges() sets a series and forget() must delete the same series
      with the same label order, each list written by hand:
      1036 s.rec.Set(model.GaugeVPNSiteValue, flag(val.Value == x), vn, string(val.Site), x.Label())
      1088 s.rec.Forget(model.GaugeVPNSiteValue, vn, string(site), x.Label())
    A gauge that is added to gauges() and missed in forget() leaves a dead series after a reload, frozen
      at its last value until a restart. The test names the series one by one (store_test.go:331-338),
      so it does not notice a new one. A reload also lists by hand the state a changed node keeps
      (1136-1139). The pure rules are already in files of their own (site.go, vpn.go, route.go,
      checks.go), so the split is mechanical.

Why it matters: A change to the reload, the metrics or the settings check is made and reviewed in the file that decides routing, and a stale gauge after a reload is an easy, untested mistake.

Change: Split without a change of behaviour: settings.go (Settings, Validate), messages.go, reload.go (install, Reload), metrics.go (gauges, forget), checks_apply.go. In metrics.go let one function yield the series of the current state (id, labels, value) and let forget delete the difference between the series set before and after a reload. In the test compare all recorded gauge series with the set expected from the new settings.

#### CR-0004 [minor] [new] Rule registry is bypassed for five key types although its contract says it is the only gate

Location: internal/validate/registry.go:35-37, internal/validate/registry.go:84-92, internal/config/loader.go:346-354, internal/config/loader.go:388-394, internal/config/listeners.go:103-110, internal/config/listeners.go:274-288, internal/config/listeners.go:323-331, internal/config/raw_test.go:59-67
Confidence: verified
Evidence:

    registry.go:35-37 `The config package validates a field by looking its rule up here, never with a
      hand-rolled check.`
    loader.go:349 validate.BindAddr("admin.bind", bindText)
    loader.go:391 validate.UserTimeout("keepalive.user_timeout", utText)
    listeners.go:104 validate.BindAddr(p+".bind", bindText)
    listeners.go:284 validate.AllowSources(p, values)
    listeners.go:324 validate.SNIHost(rp+".host", hostText)
    These call the grammar function and never l.reg.Check, so the rules registered for admin.bind,
      listeners[].bind, allow_sources, sni.routes[].host and keepalive.user_timeout are not consulted at
      load. Registry.CheckList (registry.go:86) has no caller outside tests. raw_test.go:59-67 proves
      that each field has a rule and each rule a field, not that the loader applies it. Today both sides
      call the same grammar functions, so there is no wrong result. architecture.md:482-484 describes
      the direct call as intended, which contradicts the comment in registry.go.

Why it matters: Someone who tightens a rule in the registry (a wrapper around bindCheck, for example) sees its registry test pass and the loader still accept the old value, on the keys that decide exposure: binds and allow lists.

Change: Let the loader run l.reg.Check(path, text) before the typed conversion for the four scalar keys, as value() does, and l.reg.CheckList for allow_sources. Or correct the registry comment, remove CheckList, and add a config test that feeds each registry key a bad value through Parse and expects the error to name the key.

#### CR-0005 [nit] [new] The default of admin.bind is written twice

Location: internal/config/config.go:133-134, internal/config/loader.go:346
Confidence: verified
Evidence:

    config.go:134 const defaultAdminBind = "0.0.0.0:9900"   // used by AdminBind, that is by healthcheck
    loader.go:346 bindText, ok := l.scalar("admin.bind", r.Bind, "0.0.0.0:9900")   // used by run
    Both values are equal today. If one is changed alone, healthcheck asks an address that the proxy
      does not bind.

Why it matters: A later change of the default in one place would make every container with an unset admin.bind unhealthy.

Suggested patch (not applied):

```diff
--- a/internal/config/loader.go
+++ b/internal/config/loader.go
@@ -343,7 +343,7 @@
 func (l *loader) admin(r rawAdmin) (AdminSpec, netip.AddrPort, bool) {
 	var a AdminSpec
 	var addr netip.AddrPort
-	bindText, ok := l.scalar("admin.bind", r.Bind, "0.0.0.0:9900")
+	bindText, ok := l.scalar("admin.bind", r.Bind, defaultAdminBind)
 	if ok {
 		var err error
 		if addr, err = validate.BindAddr("admin.bind", bindText); err != nil {
```

#### CR-0006 [nit] [new] Two texts still say node names are unique per site, against H42

Location: internal/model/settings.go:230-231, internal/state/store.go:115-117, internal/config/loader.go:296-298
Confidence: verified
Evidence:

    settings.go:230-231 `Node names are unique per site only, so the keys are node ids; config maps its
      names to them.`
    store.go:116 bad("node %q is configured twice; node names are unique within a site", id.String())
    loader.go:296-297 `A node name is unique in the whole group, across both sites, as a Solace router
      name is (H42).`
    The store's Settings.Validate repeats rules of the loader (its comment: `config validates the same
      and more at load`), and this one kept the old wording when H42 changed the rule.

Why it matters: A reader who trusts the model comment designs for duplicate names that cannot occur.

Suggested patch (not applied):

```diff
--- a/internal/model/settings.go
+++ b/internal/model/settings.go
@@ -227,8 +227,9 @@
 	Bind        string
 	Protocol    Protocol
 	BackendPort int
-	// PortOverride is backend_port_overrides. Node names are unique per site
-	// only, so the keys are node ids; config maps its names to them.
+	// PortOverride is backend_port_overrides. The keys are node ids, the
+	// identity of a node inside the proxy; config maps its names to them (a
+	// node name is unique in the whole group, H42).
 	PortOverride map[NodeID]int
 	// MaxConnections is the listener cap; 0 means no cap.
 	MaxConnections int
--- a/internal/state/store.go
+++ b/internal/state/store.go
@@ -113,7 +113,7 @@
 			bad("node %q has an empty site or name; name both", id.String())
 		}
 		if seen[id] {
-			bad("node %q is configured twice; node names are unique within a site", id.String())
+			bad("node %q is configured twice; node names are unique in the group", id.String())
 		}
 		seen[id] = true
 		if count[n.Site]++; count[n.Site] == 3 {
```

### correctness

#### CR-0008 [major] [new] loadgen counts any bytes as a good echo, so L1, L5, L6 and L7 pass on corrupted data

Location: tools/loadgen/conn.go:367-381, tools/loadgen/conn.go:418-425, tools/loadgen/hist.go:58-59, docs/capacity.md:287-290, docs/capacity.md:423-425, docs/capacity.md:437-442
Confidence: verified
Evidence:

    conn.go
    367  off += n
    368  if off == len(buf) {
    369      off = 0
    370      if e.o.expect == expectEcho {
    371          sent := time.Duration(binary.BigEndian.Uint64(buf))
    376          c.echoed.Store(int64(now))
    378              e.st.echo.observe(now - sent)
    380          e.st.notify(eventEcho, e.st.echoes.Add(1))
    418  msg := make([]byte, e.o.msgSize)
    420  binary.BigEndian.PutUint64(msg, ...)   // the rest of the message stays zero
    hist.go
    59   us := max(d.Microseconds(), 0)

    1. Every msg-size bytes that arrive count as one echo; no byte is compared with what was sent. The
      message carries only a send time and zeros: no connection id, no sequence number.
    2. If the proxy loses, repeats or reorders bytes, or hands one connection the bytes of another, the
      count goes on: 'echoed' is refreshed (so silent_at_end stays 0), echo.count rises, and the send
      time read at a shifted offset gives a wrong latency, clamped to 0 when negative.
    3. The pass criteria use only closes, open_at_end, silent_at_end, restarts, dial errors, fds, memory
      and echo.count / seconds. None compares messages.sent with messages.echoed, none bounds the echo
      latency.
    Refutation tried: internal/proxy/relay_test.go:366-369 compares the bytes of a relayed connection,
      but for single connections in a unit test; nothing checks content under load, with pooled splice
      pipes, churn or the buffer fallback. grep for corrupt, mismatch, integrity and pattern in
      tools/loadgen finds nothing.

Why it matters: Byte-exact relay is the main promise of a pass-through proxy, and the gates that release it cannot see a violation of it. A gate would be recorded as passed on wrong data.

Change: In tools/loadgen: put a per-connection id and a sequence number after the send time and fill the rest with a pattern derived from both (raise minMsgSize to 24). On read, compare the whole message; count a difference as a new fixed error class (for example echo-mismatch) and end the connection as failed. Report the count and add 'echo mismatches 0' to every gate in docs/capacity.md that uses -expect echo. Add a test with a backend that drops, repeats and flips one byte.

#### CR-0010 [minor] [new] L2, L3-hold and L4 pass with hung relays, and L4 does not check that the route changed

Location: docs/capacity.md:298-300, docs/capacity.md:317-322, docs/capacity.md:354-355, docs/capacity.md:381-385, tools/loadgen/engine.go:86-89, tools/loadgen/dial.go:27
Confidence: verified
Evidence:

    capacity.md
    381  Pass: the reload is accepted (`reload.result` in `/status`); no established
    382  connection closes (`unexpected_closes_total` 0 in `l4`); in `l4` every count
    383  in `errors` is 0 and `open_at_end` is at least 4950 ...
    384  ... `l4-new` establishes 100 with no error.
    engine.go
    87   if e.o.expect == expectEcho && e.o.msgInterval > 0 {
    88       e.st.silent.Store(e.silent())
    dial.go
    27   d := net.Dialer{KeepAlive: -1}

    1. silent_at_end is the only figure that sees a connection that is open but carries nothing. L1, L6
      and L7 require 0; L2a, L2b and L4 do not name it.
    2. L3-hold runs with -expect announce, where the figure is never computed. Its 'established
      connections untouched' rests on 'no close' alone: in 3 minutes at the default 256 bytes per 10 s a
      relay that stopped copying only fills socket buffers, and the tool sends no keepalive.
    3. L4 changes backend_port to 55556, but the a1-alt and a2-alt backends echo like a1 and a2
      (capacity.md:200-201), and no criterion says how to tell that new connections reach them. A reload
      that is accepted but leaves the old route in force passes.

Why it matters: The gates for a storm, a failover and a reload can be recorded as passed although connections are dead or the reload had no effect on routing.

Change: docs/capacity.md: add 'silent_at_end 0' to L2a, L2b, L4 and L8 (l8-red). L3-hold: run the hold against an echo listener, or let the tool keep checking after the announce line. L4: add a second run with -expect announce and announce backends (or the accepted counts of the fake backends) and require that connections opened after the reload reach only a1-alt.

#### CR-0011 [minor] [new] fakebroker backend stops accepting for good, silently, on any accept error

Location: internal/fakebroker/backend.go:70-76, tools/fakebroker/stack.go:102-103, docs/capacity.md:111-116
Confidence: verified
Evidence:

    backend.go
    72   for {
    73       c, err := l.Accept()
    74       if err != nil {
    75           return // the listener was closed
    76       }

    1. Every error is taken for 'the listener was closed'. EMFILE is not: in echo mode the backend uses
      3 descriptors per connection (capacity.md:111-114), so a limit set too low is reached in the ramp
      of L1, L2 or L5.
    2. The loop returns, nothing is logged and the listening socket stays open. The kernel goes on
      completing connections into the backlog, so the proxy's dials succeed and nothing is ever echoed.
    3. After descriptors are free again the backend still accepts nothing.
    Refutation tried: capacity.md tells the human to raise ulimit -n, which avoids the usual trigger but
      not the silence.

Why it matters: In a load gate the fault of the tool shows up as a proxy that relays nothing (not-confirmed errors, then dial timeouts). The gate fails and does not pass, but the search starts at the wrong program.

Change: Return only on net.ErrClosed. For every other error wait (5 ms doubling to 1 s) and go on, as internal/proxy/listener.go does, and report the first one through a hook that tools/fakebroker prints to stderr.

#### CR-0012 [minor] [new] labcapture drops the reply to a refused session cookie and times both requests as one

Location: tools/labcapture/capture.go:255-263, tools/labcapture/capture.go:333-340, docs/plan/facts.md:204-205
Confidence: verified
Evidence:

    capture.go
    256  start := c.e.clock.Now()
    262  raw, err := c.send(ctx, nc, body, &ex)
    263  ex.DurationUS = c.e.clock.Now().Sub(start).Microseconds()
    335  if err == nil && carried && (resp.StatusCode == http.StatusUnauthorized || resp.StatusCode ==
      http.StatusForbidden) {
    336      _, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxReplyBytes))
    338      nc.session = secret.Secret{}
    339      resp, err = send()

    1. When the broker refuses the cookie, the status, the headers and the body of that reply are thrown
      away. The stored exchange is the later Basic auth one, with status 200 and no mark that a retry
      took place.
    2. DurationUS covers the refused request and the login together.
    3. facts.md:204-205 records as open what a broker answers for an expired session. The tool that is
      to settle lab facts meets that answer and discards it.
    Refutation tried: the comment at line 318 says that the last reply is stored, so the choice is
      deliberate; the lost fact and the wrong duration are not mentioned there or in lab-spike.md.

Why it matters: A capture over a session's end hides the one reply that is still undocumented, and gives a login time as the time of a poll. The proxy's own cookie handling rests on that answer.

Change: Store the refused reply as an exchange of its own (same kind and page, a field such as auth: cookie or basic), with its own duration, then make the second request as a second exchange. The cookie stays masked as now.

#### CR-0013 [nit] [new] The address of a dial that no request took is not recorded, against design 4.1

Location: internal/probe/client.go:470-479, internal/probe/session.go:158-177
Confidence: verified
Evidence:

    client.go:472-476 GotConn: func(info ...) { ...; nc.saw(l, peer) }      // the only call of saw
    session.go:162    if len(addrs) > 0 && slices.ContainsFunc(nc.link.peers, gone) { ... replace the
      link ... }
    Go net/http transport.go:1715-1721: delivered := w.tryDeliver(pc, ...); if err == nil && (!delivered
      || ...) { t.putOrCloseIdleConn(pc) }

    A request that starts a dial and then gets a connection that became idle leaves its dial running
      until the request ends (reqState.join). When the dial wins that race, its connection goes into the
      idle pool without a GotConn, so `peers` does not hold its address. This matters only when the node
      has several addresses and this dial fell back to one that no request has used. When that address
      later leaves DNS, `current` does not see it, and one request can go there. GotConn then records
      the address and the next request replaces the link.

Why it matters: At most one request, with the cookie or the Basic credentials, goes to an address the node no longer has. The design says that the address of every connection is recorded.

Change: Record the address where the connection is made: let newLink create the link first and give the transport DialContext and DialTLSContext functions that call nc.dial or nc.dialTLS and, on success, nc.saw(l, address of conn.RemoteAddr()). GotConn then only sets `peer`.

### resilience

#### CR-0014 [major] [new] One request kind failing for good logs a node in twice every 2 to 3 rounds, and no log line says so

Location: internal/probe/session.go:76-96, internal/probe/client.go:498-508, internal/probe/semp.go:113-122, internal/probe/runner.go:51-59
Confidence: verified
Evidence:

    session.go:79-82   s.refusals = 0 / if s.id == id { s.proven = true }
    session.go:93-95   if s.id == id && s.proven { s.dropLocked() }
    client.go:499-500  case f == nil: nc.session.proved(carried.id)
    client.go:506-507  case f.class == model.ResultHTTP || ... || f.class == model.ResultExecute:
      nc.session.failed(carried.id)

    The `proven` mark belongs to the cookie, and one session is shared by P1 and P2a. Mode dr, P1
      answers ok, P2a answers `execute` (or `http`, `redirect`) in every round:
    1. Round k: no cookie. Both kinds run at once and log in with Basic: 2 sessions. The last 200
      reply's cookie is stored, proven = false. Neither request carried a cookie, so neither calls
      proved or failed.
    2. Round k+1: both carry the cookie. P1 ends well: proven = true. P2a fails: failed() drops the
      cookie. If P2a ended before P1, the cookie is dropped in round k+2 instead.
    3. The next round has no cookie: step 1 again.
    So 2 logins every 6 to 9 s, or 200 to 300 inside the broker's 15 minute idle limit, per node and
      replica.
    The same loop runs inside P2a alone when page 1 answers and a later page fails, since fetch (one per
      page, semp.go:120) proves the cookie on page 1 and drops it on the later page.
    Refuted as covered: TestE20StandingFailureDoesNotLogInEveryPoll (session_test.go:241-254) runs P1
      alone, where the cookie never becomes proven. The WARN of refused() counts 401 and 403 only, and
      proved() sets that count back to 0.

    Measured (dynamic check 1, fake broker, dr mode, P1 ok, P2a failing, 11 rounds): 10 logins with an
      execute failure and 8 with HTTP 500, against 2 for a healthy node and 2 when both kinds fail. That
      is 180 to 240 logins in 15 minutes. P2a alone with a failing second page: 5 logins in 10 polls.
    Against a fake broker with 50 session slots: the first P1 failure (HTTP 529) in round 75 (3 min 42
      s) for execute and in round 78 (3 min 51 s) for HTTP 500; after that 216 and 213 of the remaining
      rounds failed P1. The healthy node had none in 290 rounds.

Why it matters: design.md:473-475 says a standing failure does not log in at every poll, and operations.md:793-797 says one session per node, at most two. By F-T9 (50 or 150 sessions on a software broker) this loop uses up the broker's SEMP sessions: administrators get 529, and so does the proxy's own next login, so P1 fails too and a fault of the VPN list alone takes the node out of ACTIVE, which SC61 rules out. operations.md:828 names the likely trigger: an account that may not run the command. The fake broker shows both steps; how many slots a real broker has free was not measured.

Change: Keep the proven mark per request kind and set it only when the whole request (every page) ended well; failed() then drops the cookie only when the failing kind itself had worked with it. Move the proved and failed calls from post to the end of p1 and p2a (or run), so a later page cannot undo page 1. As a bound that does not depend on the case, let failed() drop at most once per broker idle limit (15 min) unless a request with the new cookie has ended well for the same kind. Add tests: mode dr, P1 ok and P2a ExecuteCode=fail for 10 rounds, Logins <= 3; the same with HTTPStatus 500; P2a with FromPage=1 failing for 10 rounds. TestSessionBookkeeping needs the new signature.

#### CR-0015 [minor] [new] Three standing states send a Basic login at every poll without the WARN that should say so

Location: internal/probe/client.go:481-497, internal/probe/session.go:64-69, docs/operations.md:805-810, docs/plan/design.md:462-478
Confidence: verified
Evidence:

    client.go:482-483 if err != nil { return nc.classify(ctx, st, err), false }
    client.go:486     if resp.StatusCode == http.StatusOK { ... nc.session.store(c.Value, hash, peer)
    client.go:495-496 if carried.id == 0 { return f, false }
    session.go:67     if s.off || value == "" || len(value) > maxSessionBytes || ... { return }

    The WARN comes only from refused(), which needs a request that carried a cookie. With no cookie
      stored, every poll is a Basic login and nothing is counted:
    (a) The 200 reply has no `Session` cookie, or one over 4 KiB. A gateway that strips Set-Cookie from
      replies does this. operations.md:808-810 names "a gateway that drops or rewrites cookies" as a
      cause of the WARN, but that holds only for the Cookie header of the request.
    (b) A standing `http` or `redirect` failure on every request kind. The proven cookie is dropped at
      the first one, and a cookie on a reply other than 200 is not taken, so each later poll logs in.
      design.md:474-475 says a standing failure does not. The repo's fake broker opens a session in this
      state (fakebroker/node.go:305 logs in before the scripted status at 314), and no test looks at it.
    (c) A broker that needs longer than semp.timeout to answer a login: the request is cancelled before
      the cookie is read, and the next poll logs in again.

Why it matters: The one signal for `every poll opens a session` is missing in the states where nothing else explains it; in (a) the polls even read ok until the broker answers 529. By F-T9 a Basic login without a cookie opens a session, so (a) follows from a measurement. Whether a real broker also keeps a session in (b) and (c) is suspected: a lab check of its session list after a login answered with 500, and after one that was cut at 3 s, would confirm it.

Change: Count the Basic logins of a node, whatever their result, and write one WARN per node (until a reload) when they pass a number inside 15 minutes that normal use cannot reach, for example 10; this covers every cause. Take the `Session` cookie from every reply that is not 401, 403 or 529, for (b). Correct operations.md:805-810: name the case of a reply without a cookie and the new line.

#### CR-0016 [minor] [new] Credential files are read on the round runner, so a stalled mount stops the probes of every node

Location: internal/probe/runner.go:463, internal/probe/runner.go:502-524, internal/probe/runner.go:251, docs/operations.md:480-487
Confidence: verified
Evidence:

    runner.go:251 r.checkCredentialFiles()                  // in tick(), before any request is started
    runner.go:463 h, err := r.cfg.creds.reload()             // at the first rejection
    runner.go:510 _, _, h, err := r.cfg.creds.read()         // at every tick while any node backs off

    1. One node rejects the credentials (SC23), so `any` is true and both files are read at each tick on
      the runner goroutine, with no time limit.
    2. The files are on a mount that stalls (NFS, a hung CSI or FUSE volume): the read does not return.
    3. The runner starts no round for any node, the healthy ones included. The watchdog marks the
      rounds, every node turns unread, and after the hold every route is refused with signal-lost.
    4. The runner's heartbeat (runner.go:135-144) stops too, so /healthz fails after 10 * interval and
      the liveness probe of deploy/kubernetes/deployment.yaml:105-111 restarts the pod, which cuts the
      established connections.
    The resolver has the guard that is missing here: lookup (client.go:347-377) runs in its own
      goroutine, and a stuck one costs its own node a pending round
      (TestDNSBlockedLookupCannotStallARound). operations.md:481-487 and E71 mention the stuck read only
      for the hand-over of a reload, not that all routing is lost.

Why it matters: A fault of one node's account together with a stalled volume takes down routing to every node. Both are needed, and Kubernetes secret volumes are normally held in memory, so it is unusual.

Change: Read the files in one goroutine with a buffered result channel, at most one read in flight, and take the result at a later tick; while a read is out, the baseline hash stays and the backoff goes on. Log one rate-limited WARN when a read takes longer than an interval. Test with a LoadSecret that blocks: the other node's rounds go on. Until then, name the effect on routing in operations.md:481-487.

#### CR-0017 [minor] [new] The state store writes log lines to stderr under its mutex, against its `never waits` contract

Location: internal/app/build.go:286-290, internal/state/store.go:307-347, internal/state/store.go:592-606, internal/app/osprocess.go:40, internal/admin/logging.go:191
Confidence: verified
Evidence:

    build.go:287-289   "serialises Apply under one mutex and never waits on anything else, so the sink
      is safe for concurrent use ... and cannot block past the prober's Close (design 4.2, E57)"
    store.go:308-309   s.mu.Lock() / defer s.mu.Unlock()
    store.go:595       s.log.Info(MsgSiteResult, ...)            // reached from Apply through applySite
    logging.go:191     slog.NewTextHandler(w, ...)                // writes synchronously to w
    osprocess.go:40    p.LogWriter = os.Stderr

    1. stderr is a pipe whose reader has stopped (a log driver in blocking mode, a stuck collector).
      When the pipe is full, a write blocks.
    2. The next state change logs under s.mu, so the round runner stops inside Sink.
    3. The watchdog, which is there for a stuck runner, calls the same Sink and waits for s.mu. Reload
      waits for it too.
    4. The snapshot is not renewed. At valid_until (12 s after the last publish at the defaults) every
      route is refused, although the brokers and the SEMP path are well.
    5. Prober.Close waits for the runner (p.wg.Wait), so the stop runs into its bounds; its own log
      lines block as well.

Why it matters: A stalled log reader stops routing, and the comment and E57 (`the sink must never block past the prober's Close`) say that this cannot happen. It needs a blocked stderr, so it is unusual, but nothing in the docs names it.

Change: Collect the lines of one Apply or Reload in a slice and write them after the unlock and the publish, so that a blocked writer cannot hold s.mu or delay a snapshot. For a full guard, put a bounded queue with one writer goroutine behind LogWriter that drops and counts lines when it is full. If neither is wanted, correct the comment at build.go:286-290 and add the case to operations.md (use a non-blocking log driver).

#### CR-0018 [minor] [new] An accept error on the admin port that net/http does not retry stops the whole proxy

Location: internal/admin/admin.go:136-141, internal/app/build.go:383-386, internal/app/app.go:142-148, internal/proxy/listener.go:242-252, docs/plan/design.md:1227-1230
Confidence: verified
Evidence:

    admin.go
    136  err := s.srv.Serve(ln)
    141  return fmt.Errorf("admin: the listener %s failed: %w; restart the process, ...
    build.go
    386  a.adminErr <- err
    app.go
    142  case failed = <-a.adminErr:
    143      cause = "admin endpoint failed"
    148  go func() { stopped <- a.stop() }()

    1. net/http Server.Serve (Go 1.27.5, server.go:3583) backs off only when the error's Temporary() is
      true; syscall.Errno.Temporary (syscall_unix.go:134) is true for EINTR, EMFILE, ENFILE and the
      timeouts only.
    2. ENOMEM, ENOBUFS or any other errno from one accept(2) on the admin socket therefore ends Serve.
    3. app treats that as the end of the run: it closes the listeners, drains for drain_timeout and
      closes every relayed connection.
    4. The data-plane loop survives exactly these errors on purpose: design 6.2 names ENOMEM and ENOBUFS
      as errors to back off from.
    Refutation tried: E70 and docs/operations.md decide that 'the end of the admin endpoint' stops the
      process, and run_test.go:87 pins it for a socket that is broken for good. Neither says that one
      passing accept error on the monitoring port has that effect.

Why it matters: Under memory pressure in the container one failed accept for a scrape or a health check can drop up to 20,000 healthy connections. The trigger is unusual, hence minor; the effect is the loss of the instance.

Change: In internal/admin wrap the listener given to s.srv.Serve: its Accept returns errors that hold a syscall.Errno as a net.Error whose Temporary() is true, so net/http backs off (5 ms to 1 s) and logs through ErrorLog. Leave net.ErrClosed and errors without an errno as they are, so the stop on a socket that is broken for good, and run_test.go:87, stay. Add a test with ENOMEM then a good connection. If the stop is wanted for every error, say so in E70 and docs/operations.md.

#### CR-0019 [minor] [new] SNI peek memory (264 KiB times max_peeks per listener) is missing from the memory budget

Location: internal/proxy/peek.go:76-82, internal/proxy/handle.go:477-485, internal/config/loader.go:367-369, docs/capacity.md:11-40, docs/configuration.md:380
Confidence: verified
Evidence:

    peek.go
    78   // ... A client that
    79   // sends a hello of the largest size therefore costs about four times
    80   // PeekLimit, 264 KiB, for the time of the peek; ...
    81   // ... The listener's peek slots
    82   // (max_peeks) times that figure bounds what all peeks of a listener hold.
    loader.go
    367  s.MaxPeeks, _ = l.count("limits.max_peeks", r.MaxPeeks, "1024")
    369  s.MaxPerSource, _ = l.count("limits.max_per_source", r.MaxPerSource, "0")

    1. The slots are counted per listener (peekSlots(listener), handle.go:479), so the bound is 1024 *
      264 KiB = 264 MiB for each SNI listener at the defaults, by the code's own estimate.
    2. The clients are not authenticated, and max_per_source is off by default, so one source can hold
      all slots and refill them every peek_timeout (5 s).
    3. The default instance has GOMEMLIMIT=900MiB and a 1.5 GiB limit, sized from the per-connection
      table (160 to 400 MiB of Go memory at 20,000). That table and design 14 have no row for the peek;
      no self-check computes it; the key's row in docs/configuration.md gives a range up to 65536 (about
      16 GiB per listener) and no cost.
    Refutation tried: one SNI listener fits in the budget, and E55 states the 264 KiB. Three or four SNI
      listeners do not fit beside 20,000 connections, and only the design decision log and a code
      comment carry the figure.

Why it matters: With several SNI listeners, or a raised max_peeks, a flood of large hellos can take the process over the container limit, which drops every established connection. The 264 KiB is an estimate from reading crypto/tls; a heap measurement would confirm the size.

Change: Add a row to the budget in docs/capacity.md and design 14 (max_peeks * 264 KiB per SNI listener, in the worst case), and a sentence at limits.max_peeks in docs/configuration.md. Consider a start-up WARN when SNI listeners * max_peeks * 264 KiB is over a share of GOMEMLIMIT, or a bound over all listeners.

#### CR-0020 [minor] [new] A panic in the second relay goroutine ends the process, against the promise of E60

Location: internal/proxy/relay.go:286-290, internal/proxy/relay.go:390-398, internal/proxy/listener.go:290-301, internal/proxy/handle.go:222-223, docs/architecture.md:119-123
Confidence: verified
Evidence:

    relay.go
    287  go s.run(toClient)
    288  s.run(toUpstream)
    390  func (s *session) run(d direction) {
    391      defer close(s.fin[d])
    listener.go
    291  defer l.conns.Done()
    292  defer l.recovered()
    293  l.handle(tc, l.bind)
    handle.go
    222  // Both sockets are closed on every way out, a panic included: the accept
    223  // loop recovers a panic of this path, logs it and goes on (E60).

    1. recovered() runs on the connection goroutine only. Go does not pass a panic from one goroutine to
      another.
    2. The copy to the client runs on its own goroutine with no recover, so a panic there (the copy
      step, the half close, the timer, decide) ends the process with every established connection.
    3. E60 and docs/architecture.md:123 say that a panic 'ends only that connection'. The tests panic in
      the dial and after the dial on the connection goroutine (listener_test.go:518-519), never in the
      second one.

Why it matters: Half of every relay is outside the isolation that the design promises. A panic there is unlikely, since the code is short and mostly io.Copy, but it costs up to 20,000 connections and not one.

Change: In Relay start the second direction through a function that recovers, keeps the panic value and stack in the session, and calls s.decide(CloseError, ..., endAbort) before fin is closed, so the other direction ends. After <-s.fin[toClient] Relay panics again with the kept value on the connection goroutine, so that recovered() logs and counts it like any other. Add a test with a CopyFunc that panics in the toClient direction.

#### CR-0021 [minor] [new] Admin endpoint has no connection cap and its connections are not in the descriptor budget

Location: internal/admin/admin.go:105-113, internal/app/selfcheck.go:16-20, internal/app/selfcheck.go:147-150, internal/config/loader.go:346
Confidence: verified
Evidence:

    admin.go
    105  s.srv = &http.Server{Handler: http.HandlerFunc(s.serve), MaxHeaderBytes: maxHeaderBytes}
    109  s.srv.ReadHeaderTimeout = readHeaderTimeout
    112  s.srv.IdleTimeout = idleTimeout
    selfcheck.go
    16   // fdPerConnection and fdSpare make the fd budget: 6 * max_connections +
    17   // 1024 (F-G2): two sockets and two pipe ends per relayed connection ...
    loader.go
    346  bindText, ok := l.scalar("admin.bind", r.Bind, "0.0.0.0:9900")

    1. The timeouts bound the life of a connection (60 s idle), not their number. A client that opens
      keep-alive connections and sends one request a minute on each holds a descriptor and a goroutine
      for each without limit.
    2. fd_check: enforce accepts a hard limit of exactly 6 * max_connections + 1024. There the spare
      1024 serve the listeners, the probes and the admin port together, so about 1,000 admin connections
      beside a full data plane cause EMFILE for new clients.
    Refutation tried: the examples do not publish the port and set hard nofile 262,144, which leaves
      over 140,000 spare at the default cap, so the default instance is not at risk; docs/security.md
      lists the timeouts and limits of the endpoint and names no limit on connections.

Why it matters: On an instance whose descriptor limit is near the enforced budget, a leaking scraper or a client on the management network can stop the data plane from taking connections. The process's own check has called that limit sufficient.

Change: Wrap the admin socket in a small limiting listener (for example 64 connections; a further one is closed at once and counted in a rate-limited WARN) and state the number in docs/security.md. If that is not wanted, add the admin connections to the text of the budget in docs/capacity.md.

### quality

#### CR-0022 [minor] [new] Handler.Handle does the whole connection path in one function of 228 lines

Location: internal/proxy/handle.go:224-452
Confidence: verified
Evidence:

    One function holds the table lookup, the allow-list, the caps, the socket options, the peek, the
      route decision, the dial, the target entry, the relay, the byte counters and the close line. It is
      the longest function in the product code (the next are Store.Reload with 147 lines and
      Store.install with 139).
    It ends in seven copies of `h.rejects.reject(client, x); return`, most after setting x.reason, and
      four of `if stop.Stopped() { h.closeStopped(listener, client, ...); return }`. The rejection x is
      filled step by step (hasSNI, hasRoute, hasNode), so what a reject line can say depends on how far
      the function has come.
    Each exit must do its own accounting. The per-route `refused` counter is raised in only one of the
      exits that come after the route is known, which is the cause of the finding on failed dials.

Why it matters: The accounting rule of an exit is easy to miss when a step is added, and transparent mode (WO-22) will add steps here.

Change: Split it into admit, choose (peek and decide) and connect (dial and options), each returning either its result or a rejection. Handle then keeps the order, one place that rejects and counts, one that closes a stopped connection, and the relay with its close accounting. No behaviour changes; the existing tests of handle_test.go cover it.

#### CR-0023 [nit] [new] checkCredentialFiles reads the files again per node and drops the error

Location: internal/probe/runner.go:510-522, internal/probe/creds.go:67-76
Confidence: verified
Evidence:

    runner.go:510 reads both files and throws the credentials away: _, _, h, err := r.cfg.creds.read()
    runner.go:518-521 then reads them again for each node that backs off and ignores the result:
      if ns.bo.active && ns.bo.hash != h {
          _, _ = r.cfg.creds.reload()
          r.endBackoff(ns, "a credential file changed")
    If the second read fails, or sees a file that is being replaced, the old credentials stay in force
      while the log says that the backoff ended because a file changed; the next attempt is then
      rejected once more. The next rejection reads the files again, so it heals by itself.

Why it matters: The hash that ended the backoff and the credentials that are used next can come from two different reads.

Suggested patch (not applied):

```diff
diff --git a/internal/probe/creds.go b/internal/probe/creds.go
--- a/internal/probe/creds.go
+++ b/internal/probe/creds.go
@@ -69,10 +69,15 @@ func (c *credStore) reload() (credHash, error) {
 	if err != nil {
 		return h, err
 	}
+	c.set(u, p, h)
+	return h, nil
+}
+
+// set makes credentials that read has returned the ones in force.
+func (c *credStore) set(u, p secret.Secret, h credHash) {
 	c.mu.Lock()
 	c.user, c.pass, c.hash = u, p, h
 	c.mu.Unlock()
-	return h, nil
 }
 
 // current returns the hash of the credentials in force.
diff --git a/internal/probe/runner.go b/internal/probe/runner.go
--- a/internal/probe/runner.go
+++ b/internal/probe/runner.go
@@ -507,7 +507,7 @@ func (r *runner) checkCredentialFiles() {
 	if !any {
 		return
 	}
-	_, _, h, err := r.cfg.creds.read()
+	user, pass, h, err := r.cfg.creds.read()
 	if err != nil {
 		if r.p.d.Limiter.Allow("credfiles") {
 			r.p.log.LogAttrs(context.Background(), slog.LevelWarn, "credential files could not be read during the auth backoff",
@@ -517,7 +517,7 @@ func (r *runner) checkCredentialFiles() {
 	}
 	for _, ns := range r.order {
 		if ns.bo.active && ns.bo.hash != h {
-			_, _ = r.cfg.creds.reload()
+			r.cfg.creds.set(user, pass, h)
 			r.endBackoff(ns, "a credential file changed")
 		}
 	}
```

#### CR-0024 [nit] [new] Two operator texts mislead: the host name warning, and `to=/` for a route without a target

Location: internal/app/selfcheck.go:52, internal/state/store.go:780-788, internal/model/ids.go:32-34
Confidence: verified
Evidence:

    selfcheck.go:52: "the host name cannot be read, so the instance shows as unknown; metrics and the
      startup line do not depend on it". The startup line carries `instance` (admin/logging.go:174), and
      TestHostnameFailureShowsUnknown asserts instance=unknown in it.
    store.go:786-787 logs "from", rt.target.String(), "to", target.String(). For a route that refuses,
      target is the zero NodeID, and ids.go:33 gives string(n.Site) + "/" + string(n.Name), that is "/".
      The line then reads `from=dc1/a1 to=/ state=signal-lost`.

Why it matters: Both lines are read during an incident, when several replicas are compared by instance and targets by node.

Change: Reword the warning: the startup line and /status show the instance as unknown, metrics do not depend on it. Print `none` instead of `/` for a zero NodeID in the target line, and say so in docs/operations.md.

#### CR-0025 [nit] [new] The locked log buffer and the poll helper are written again in most test packages

Location: internal/probe/helpers_test.go:24-57, internal/admin/helpers_test.go:21, internal/proxy/reject_test.go:19, internal/app/helpers_test.go:67, internal/integration/harness_test.go:85-116, tools/fakebroker/sync_test.go:14, tools/labcapture/helpers_test.go:25
Confidence: verified
Evidence:

    Seven test packages define the same mutex-guarded buffer under five names (lockedBuffer, syncBuf,
      logBuffer, syncBuffer, logBuffer), several with the same "lines that contain every part" helper.
      The poll-until helper exists as until (probe/dns_test.go:15), eventually (app/run_test.go:193),
      waitFor (tools/loadgen/helpers_test.go:128, tools/fakebroker/sync_test.go:32) and harness.wait.
    internal/testkit exists for this, and the import table lets the test files of these packages import
      it.

Why it matters: The house rule is shared fixtures. The copies already differ in their polling interval and time limit, which matters for flakes.

Change: Move one LogBuffer (Write, String, Lines) and one Eventually(t, what, cond) into internal/testkit and use them in place of the copies as the files are touched.

### tests

#### CR-0026 [minor] [new] Lab fixture tests keep skipping after fixtures arrive, against the work order

Location: internal/state/store_test.go:932-943, internal/probe/watchdog_test.go:550-558, docs/plan/work-orders.md:365-366, docs/plan/work-orders.md:1063-1067, scripts/dev.sh:157-168
Confidence: verified
Evidence:

    store_test.go:938-942:
      if err != nil || len(entries) == 0 { t.Skipf("no lab fixtures under %s yet (WO-05 part B)", dir) }
      t.Skipf("%d lab fixtures are present, but internal/state may not import the WO-10 parser (design
        11); "+ ...
    watchdog_test.go:554-557:
      if err != nil || len(entries) == 0 { t.Skip("no lab fixture in ...") }
      t.Skip("lab fixtures are present but their expected outcomes are not defined yet; add them with
        the fixtures")
    Both branches of both tests skip, so neither test can ever fail. work-orders.md:365: "The
      fixture-driven tests of WO-08a, WO-10 and WO-11 stop skipping, each as soon as its fixtures
      exist." work-orders.md:1063 asks for a test in which "each fixture goes through the WO-10 parser
      and the store, and the node samples, site results and VPN values equal those of the fake broker's
      replies". No such replay exists, also not in internal/integration (no use of testdata there),
      which is the package that may import both.
    dev.sh:161 runs `go test` without -v, which prints nothing for a skipped test in a passing package.
      So the day the captures are committed, the gate stays green and silent.
    The sibling for ClientHello fixtures (internal/proxy/peek_test.go:767-795) does it right: it skips
      only while the directory is empty. The open lab run itself is a recorded gap and is not reported
      here; the unconditional second skip is.

Why it matters: The fake broker's reply shapes are partly invented (E54) and these two tests are the planned check of parser and resolver against a real broker. As written, a real reply that the parser misreads would pass the gate. The reviewer rated this major. Set to minor: no fixture exists yet and the skip text says that the replay is missing, so nothing is missed today.

Suggested patch (not applied):

```diff
diff --git a/internal/probe/watchdog_test.go b/internal/probe/watchdog_test.go
--- a/internal/probe/watchdog_test.go
+++ b/internal/probe/watchdog_test.go
@@ -554,5 +554,5 @@ func TestLabFixtures(t *testing.T) {
 	if err != nil || len(entries) == 0 {
 		t.Skip("no lab fixture in internal/probe/testdata/lab yet (WO-05 part B)")
 	}
-	t.Skip("lab fixtures are present but their expected outcomes are not defined yet; add them with the fixtures")
+	t.Fatal("lab fixtures are present but their expected outcomes are not defined yet; add them with the fixtures")
 }
diff --git a/internal/state/store_test.go b/internal/state/store_test.go
--- a/internal/state/store_test.go
+++ b/internal/state/store_test.go
@@ -938,7 +938,7 @@ func TestStoreFixtures(t *testing.T) {
 	if err != nil || len(entries) == 0 {
 		t.Skipf("no lab fixtures under %s yet (WO-05 part B)", dir)
 	}
-	t.Skipf("%d lab fixtures are present, but internal/state may not import the WO-10 parser (design 11); "+
+	t.Fatalf("%d lab fixtures are present, but internal/state may not import the WO-10 parser (design 11); "+
 		"the replay belongs to a package that may import both", len(entries))
 }
 
```

Change: The patch makes the gate red when fixtures land without a replay. The replay itself belongs in internal/integration.

#### CR-0027 [minor] [new] A reply cut or stalled inside its body is untested, and its class contradicts the runbook

Location: internal/probe/client.go:531-538, internal/fakebroker/node.go:513-526, docs/operations.md:823-829, tools/labcapture/capture_test.go:356-359
Confidence: verified
Evidence:

    client.go:531-538:
      data, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes+1))
      if err != nil {
          // uncovered: a body read error needs a connection cut inside a reply body, which the fake
            broker cannot script
          if timedOut(ctx) { return nc.classify(ctx, st, err) }
          return parseFailure("the reply could not be read: " + err.Error())
    fakebroker respond (node.go:513-526) always sends the whole body with its exact Content-Length. Its
      failures hang or drop before the header, so a broker that stops or dies in the middle of a reply
      cannot be played, and both branches never run in a test.
    The missing test hides a mismatch. operations.md:823 says that class `connect` covers "or the
      connection broke", and 829 says that `parse` means "not the expected XML or fields, or over the
      size limit". The code gives `parse` to a connection that broke in the body, and operations.md:642
      tells the operator that `parse` comes "from something that answers" when judging whether a site is
      lost.
    The stated reason does not hold either: tools/labcapture/capture_test.go:357 scripts the cut with
      two lines (Content-Length 1000 and a short body).

Why it matters: A node that dies while it answers is a normal failure for a proxy that polls every 3 s. The timeout branch is what keeps a stalled body from being misclassified, and nothing would fail if it were removed.

Change: Give fakebroker.Failure a cut and a stall after n bytes of the body, and test both in internal/probe: the stall must be `timeout` ended at the limit, the cut must have the class that the runbook gives. Return class connect for a broken connection (or correct operations.md:823 and design 4.1), and remove the uncovered comment.

#### CR-0028 [minor] [new] Log texts the runbook tells operators to search for are pinned by no test

Location: internal/state/store.go:20-47, internal/admin/docs_test.go:21-50, internal/state/scenarios_ha_test.go:521, docs/operations.md:857-871
Confidence: verified
Evidence:

    Design 9 promises "fixed message texts", and docs/operations.md quotes them as what to look for. The
      state tests compare with the same constant that the code logs, for example
      scenarios_ha_test.go:521: logs: []string{"INFO " + MsgOutageEnd}. Changing the text changes both
      sides.
    A search of every _test.go under internal/ for the literal texts of store.go:20-42 finds none for:
      `site result changed`, `hold ended`, `conflict hold is over: new connections are refused`, `vpn
      value changed`, `vpn result changed`, `semp-outage ended`, `two configured nodes answer as one
      broker`, `cross-check contradiction lasts`, `cross-check ended`, `VPN is not in the reply of any
      node; ...` and `VPN is in a reply again`. All of them are quoted in operations.md.
    TestOperationsDocNamesEveryMetricAndReason (docs_test.go:21-50) checks metrics and reasons against
      the document, not messages.

Why it matters: A reworded ERROR breaks the log alarm that the guide recommends and leaves the runbook stale while every gate stays green.

Change: Add a test in internal/state that reads docs/operations.md and requires the text of each Msg constant in backticks (with a short list of the ones that are left out on purpose: MsgMate, MsgKeptStart, MsgKeptEnd), as docs_test.go does for metrics. Do the same in probe and app for the lines that the guide quotes.

#### CR-0030 [nit] [new] The uncovered comment on stateOf is wrong: a named test runs that line

Location: internal/probe/client.go:124-130, internal/probe/client.go:61-63, internal/probe/review_test.go:505-515
Confidence: verified
Evidence:

    client.go:128-129:
      // uncovered: every dial in this package is made inside a request, so the context always carries a
        state
      return &reqState{} // a dial outside a request: nothing to report to
    review_test.go:510 calls e.client(spec).dial(context.Background(), "tcp", ""), and dial starts with
      stateOf(ctx) (client.go:279), so the line runs. client.go:61 even says "a dial made outside a
      request, as the tests do".

Why it matters: The uncovered comments are the list of accepted gaps under the 99.7 percent floor; a wrong one makes the list unreliable.

Suggested patch (not applied):

```diff
diff --git a/internal/probe/client.go b/internal/probe/client.go
--- a/internal/probe/client.go
+++ b/internal/probe/client.go
@@ -125,8 +125,7 @@ func stateOf(ctx context.Context) *reqState {
 	if st, ok := ctx.Value(stateKey{}).(*reqState); ok {
 		return st
 	}
-	// uncovered: every dial in this package is made inside a request, so the context always carries a state
-	return &reqState{} // a dial outside a request: nothing to report to
+	return &reqState{} // a dial outside a request, as TestDialOutsideARequest makes one: nothing to report to
 }
 
 // Typed errors of the dial functions, so that a failure is classed by type
```

### cicd

#### CR-0031 [major] [new] The image goes live under latest and the version tags before the trivy gate that may reject it

Location: .github/workflows/tag.yml:189-207, .github/workflows/tag.yml:209-226, .github/workflows/tag.yml:13-14
Confidence: verified
Evidence:

    13: # A failure anywhere leaves no release. Nothing is public, so there is nothing
    14: # to clean up: ...
    180-183: type=semver,pattern={{version}} / {{major}}.{{minor}} / {{major}} / type=raw,value=latest
    195: push: true
    196: tags: ${{ steps.meta.outputs.tags }}
    211: # The image is live at this point, though no release will reference it,
    212: # so a failure here leaves it unreferenced rather than published.
    216: - name: Trivy gate on the pushed image
    224: exit-code: "1"

    1. The build step pushes the image under every tag of the meta step, latest included. 2. Only then
      does trivy scan the pushed digest. 3. When trivy fails (a CVE published since the gates job, or
      trivy cannot be installed or cannot load its database), the image job fails and the release job is
      skipped, but X.Y.Z, X.Y, X and latest already point at the rejected image, and nothing moves them
      back. The comments at 13 and 212 say the opposite. The gates job scans an equal amd64 image
      minutes earlier, so a real CVE hit is rare; a failed trivy run has the same effect.

Why it matters: Anyone who pulls latest, X or X.Y gets an image that the pipeline refused, with no release and no sign of it. Once the human has made the package public (H26), this is a publication.

Change: Push by digest only (build-push-action: outputs: type=image,name=<image>,push-by-digest=true,name-canonical=true,push=true, without tags:), run the trivy gate on that digest, and set the tags as the last step of the job with `docker buildx imagetools create -t <tag> ... <image>@<digest>` over steps.meta.outputs.tags. Correct the comments at 13-14 and 209-212. tag.yml is a verbatim copy of the init-devops template (WO-02), so the change goes into the template first and is copied from there.

#### CR-0032 [major] [new] No step starts the released image or compares its version; the arm64 image is never checked

Location: .github/workflows/tag.yml:140-226, .github/workflows/tag.yml:264-333, scripts/dev.sh:231-256, docs/plan/work-orders.md:148-149
Confidence: verified
Evidence:

    151: PLATFORMS: linux/amd64,linux/arm64
    201-203: build-args: | VERSION=${{ github.ref_name }} COMMIT=${{ github.sha }}
    216-226: trivy (image-ref: the index digest, no platform given)
    328: gh release create "$TAG" ...
    work-orders.md:148: - Carried to the skill, not solved here: `tag.yml` does not compare the
    149:   binary version with the tag (D6).

    The image job builds, pushes and scans; the release job writes notes. Neither runs the image, and
      the gates job only builds and scans one too (dev.sh:246-254). The release image is a separate
      build from the scanned one (buildx, two platforms). A binary that does not start from scratch, or
      that reports `dev`, is released with every check green. trivy given an index digest without a
      platform scans linux/amd64, so arm64 is neither scanned nor started, although the comment at 210
      says this pass sees the multi-arch digest. Refutation tried: deploy/posture_test.go pins the
      Dockerfile lines (ARG, ldflags, COPY, ENTRYPOINT), which makes a break unlikely but does not run
      anything. The version part is recorded (D6, H18: raised with the skill); the init-devops SKILL.md
      now says the release leg must compare the version before publishing, and the template still does
      not. The start check and the arm64 gap are recorded nowhere.

Why it matters: A release can pass while the image is broken or carries the wrong version; the first to notice is the operator who deploys it.

Change: After the trivy step (QEMU is already set up at 162), for each of linux/amd64 and linux/arm64 run `docker run --rm --platform <p> <image>@<digest> --version` and fail unless the output equals $GITHUB_REF_NAME; run trivy once per platform (TRIVY_PLATFORM). With tags set last (see the finding on tags before the gate), a failure publishes nothing. tag.yml is a verbatim copy of the init-devops template (WO-02), so the change goes into the template first and is copied from there.

#### CR-0033 [minor] [new] Re-running tag.yml for a released version replaces its image but keeps the old release notes

Location: .github/workflows/tag.yml:302-306, .github/workflows/tag.yml:189-197, .github/workflows/tag.yml:13-14
Confidence: verified
Evidence:

    302: # Idempotent: re-running the workflow must not hard-fail.
    303: if gh release view "$TAG" >/dev/null 2>&1; then
    304:   echo "::notice::release $TAG already exists, leaving it alone"
    305:   exit 0
    195: push: true

    Only the last step knows that the release exists. 'Re-run all jobs' on v0.1.0, or a tag that was
      moved and pushed again, runs the image job first: it builds and pushes 0.1.0 (and latest) again.
      The labels and the provenance of a new build carry new times, so the digest is new. The release
      job then exits 0 and the notes keep the first digest. The run is green.

Why it matters: The tag 0.1.0 and the digest in its release notes name different images, and a published version is not immutable. Operators who pin tag@digest keep the old image; those who look the digest up by tag get another one.

Change: In the plan job run `gh release view "$GITHUB_REF_NAME"` and, when the release exists, fail with a message that asks for a new patch tag (or set an output that skips image and binaries). tag.yml is a verbatim copy of the init-devops template (WO-02), so the change goes into the template first and is copied from there.

#### CR-0034 [minor] [new] A hotfix on an older line moves the major image tag back to the older release

Location: .github/workflows/tag.yml:179-183, .github/workflows/tag.yml:66-69
Confidence: verified
Evidence:

    67: # current release. `latest` -- the image tag and the Latest Release --
    68: # moves only for the highest release, so a hotfix on an older line
    69: # leaves it where it is.
    182:   type=semver,pattern={{major}}
    183:   type=raw,value=latest,enable=${{ needs.plan.outputs.latest == 'true' }}

    metadata-action derives {{major}} from the pushed tag alone. With v1.2.0 released, pushing v1.1.5
      gives latest=false, so latest stays, but line 182 still emits tag 1, which moves from 1.2.0 to
      1.1.5. For the planned v0.1.0 the same line emits the tag 0, which spans incompatible 0.x
      releases.

Why it matters: Whoever follows the major tag is silently downgraded by a hotfix, the case the plan job was written for. The project docs ask for tag and digest, so only users outside that advice are hit.

Change: Drop the {{major}} pattern, or give it the same guard as latest plus one for major 0: type=semver,pattern={{major}},enable=${{ needs.plan.outputs.latest == 'true' && !startsWith(github.ref_name, 'v0.') }}. (A highest-in-its-major check would be exact.) tag.yml is a verbatim copy of the init-devops template (WO-02), so the change goes into the template first and is copied from there.

#### CR-0035 [minor] [new] The gate on Dependabot PRs runs none of the seven actions that only tag.yml uses

Location: .github/workflows/ci.yml:15-25, .github/dependabot.yml:15-17, .github/workflows/tag.yml:162-226, .github/workflows/tag.yml:286
Confidence: verified
Evidence:

    ci.yml:15: # Deliberately narrow. Nothing runs on a normal push or PR, but a PR that
    16: # touches CI config gets the full gate -- which is what validates Dependabot's
    17: # action bumps. Without this they would merge with zero verification
    dependabot.yml:15: # With the narrow pull_request trigger in ci.yml, these PRs run the full
    16: # gate. Enabling repo auto-merge on the minor/patch group is then safe:

    The PR trigger is in ci.yml, which uses actions/checkout and actions/upload-artifact only.
      setup-qemu, setup-buildx, login, metadata, build-push, trivy-action and download-artifact occur in
      tag.yml only, and tag.yml runs on tags only. A bump of any of these gets a green gate that never
      executed it.

Why it matters: The comment recommends auto-merge on the strength of a check that does not cover the actions holding packages: write. A broken or hostile bump first runs on a release tag.

Change: Correct both comments: the gate covers checkout and upload-artifact only, and the bumps of the other seven need a review by the human and no auto-merge. Better: a pull_request job that builds the two-platform image with the same docker/* actions and push: false. ci.yml and dependabot.yml come from the init-devops templates; change those first.

#### CR-0036 [minor] [new] scan skips the image half and passes when docker info prints anything but 'linux' first

Location: scripts/dev.sh:214-224, scripts/dev.sh:239-242, scripts/dev.ps1:323-332, scripts/dev.ps1:348-351
Confidence: verified
Evidence:

    dev.sh:218: if ! out="$(docker info --format '{{.OSType}}' 2>&1)"; then
    222: DOCKER_OS="$(printf '%s\n' "$out" | head -n 1)"
    239: if [ "$DOCKER_OS" != linux ]; then
    240:   logline scan "warn: docker daemon OS type is '$DOCKER_OS', not linux; skipping the image half
      of scan"
    241:   return $code

    stderr is merged into the value and only the first line is kept. When the docker CLI succeeds but
      writes a warning to stderr first (an unreadable ~/.docker/config.json does that), DOCKER_OS is the
      warning text. It is not 'linux', so the image is neither built nor scanned, and scan returns the
      code of govulncheck, normally 0, on a Linux daemon. dev.ps1 has the same logic. H18 allows the
      skip for a daemon of another OS type; an unreadable answer is not that.

Why it matters: The scan gate fails open: green locally and in the ubuntu leg with no image scan, visible only as a warn line in scan.log. On a tag the later trivy pass still runs, but after the push.

Suggested patch (not applied):

```diff
--- a/scripts/dev.ps1
+++ b/scripts/dev.ps1
@@ -345,10 +345,14 @@
     Write-LogLine 'scan' "error: no docker daemon reachable ($DockerWhy); start Docker (or the docker service) and re-run scan"
     return 1
   }
-  if ($DockerOs -cne 'linux') {
-    Write-LogLine 'scan' "warn: docker daemon OS type is '$DockerOs', not linux; skipping the image half of scan"
+  if ($DockerOs -ceq 'windows') {
+    Write-LogLine 'scan' "warn: docker daemon OS type is 'windows', not linux; skipping the image half of scan"
     return $code
   }
+  if ($DockerOs -cne 'linux') {
+    Write-LogLine 'scan' "error: docker info printed '$DockerOs' where the OS type (linux or windows) was expected; run it by hand, fix what it warns about and re-run scan"
+    return 1
+  }
 
   # Image half: never against a stale image -- build first, because `image`
   # is not in `all`.
--- a/scripts/dev.sh
+++ b/scripts/dev.sh
@@ -236,10 +236,15 @@
     logline scan "error: no docker daemon reachable (${DOCKER_WHY}); start Docker (or the docker service) and re-run scan"
     return 1
   fi
-  if [ "$DOCKER_OS" != linux ]; then
-    logline scan "warn: docker daemon OS type is '$DOCKER_OS', not linux; skipping the image half of scan"
-    return $code
-  fi
+  case "$DOCKER_OS" in
+    linux) ;;
+    windows)
+      logline scan "warn: docker daemon OS type is 'windows', not linux; skipping the image half of scan"
+      return $code ;;
+    *)
+      logline scan "error: docker info printed '$DOCKER_OS' where the OS type (linux or windows) was expected; run it by hand, fix what it warns about and re-run scan"
+      return 1 ;;
+  esac
 
   # Image half: never against a stale image -- build first, because `image`
   # is not in `all`.
```

#### CR-0037 [minor] [new] scan fails on a vulnerability without a fix, which the dev-script contract says must pass

Location: scripts/dev.sh:226-233, scripts/dev.ps1:335-342
Confidence: verified
Evidence:

    dev.sh:226: # One task, every applicable check. FATAL on fixable CVEs.
    233:   run scan go tool govulncheck ./... || code=$?

    dev-script-contract.md:57-60: "Fatal on fixable CVEs ... An unfixable CVE warns and passes: there is
      nothing to act on, and blocking on it would freeze releases on someone else's patch schedule."

    The trivy half honours that with --ignore-unfixed. govulncheck does not: in the pinned version
      (golang.org/x/vuln v1.9.0, internal/scan/text.go:78-84) Flush returns errVulnerabilitiesFound,
      exit code 3, whenever a finding is called; FixedVersion is only printed (text.go:288-307), never
      tested. So a called advisory in the standard library or a module that has no fixed version makes
      scan, and with it the gates job, red.

Why it matters: One advisory without a fix blocks every commit gate and every release, with no documented way out; the pressure is then to bypass the gate.

Change: Either read `go tool govulncheck -format json ./...` and fail only on called findings that carry a fixed_version, warning on the rest, in both scripts; or, if failing on every called advisory is wanted, say so in the contract and in the comments at dev.sh:226 and dev.ps1:335.

### build

#### CR-0039 [minor] [new] The image's Go version is not tied to go.mod, and Dependabot image bumps fail on a test literal

Location: Dockerfile:19-20, go.mod:3-5, .github/dependabot.yml:30-41, deploy/posture_test.go:1026-1030, deploy/posture_test.go:661-667
Confidence: verified
Evidence:

    Dockerfile:19: FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:... AS builder
    20: ENV GOTOOLCHAIN=local
    go.mod:5: toolchain go1.27.5
    dependabot.yml:30: # A toolchain image bump moves with the in-repo toolchain pin.
    posture_test.go:1030: "unpinned image": {"golang:1.27.5-alpine@sha256:", ...},
    posture_test.go:664: if n := strings.Count(raw, old); n != 1 { t.Fatalf(...)

    1. With GOTOOLCHAIN=local the image build ignores the toolchain line, and no test compares the two
      versions (dockerfileProblems checks the digest and the ENV line only). Raising the toolchain in
      go.mod for a standard-library fix and forgetting the Dockerfile keeps every gate green while the
      image is still compiled with 1.27.5. 2. The other way round, Dependabot may move the image to
      1.27.6 or 1.28 (only majors are ignored) without go.mod. That PR is stopped only by accident:
      plant() no longer finds the literal 1.27.5, with a message that does not name go.mod; once the
      literal is edited, the drift passes.

Why it matters: The shipped binary can come from another compiler and standard library than the one the race tests and govulncheck used, and the routine image update always arrives red for an unrelated-looking reason.

Suggested patch (not applied):

```diff
--- a/deploy/posture_test.go
+++ b/deploy/posture_test.go
@@ -1023,11 +1023,12 @@
 	if notice := read(t, "licenses/ca-certificates/NOTICE"); !strings.Contains(notice, "Mozilla Public License, version 2.0") {
 		t.Error("the notice of the CA bundle does not name its licence, the Mozilla Public License 2.0")
 	}
+	golang := regexp.MustCompile(`golang:\S+@sha256:`).FindString(raw)
 	for name, c := range map[string][2]string{
 		"no licences":     {"COPY --from=builder /staging/licenses/ /licenses/\n", ""},
 		"root":            {"COPY --from=builder /staging/licenses/ /licenses/\nUSER 65532:65532\n", "COPY --from=builder /staging/licenses/ /licenses/\n"},
 		"stage appended":  {`CMD ["run", "--config", "/etc/solace-proxy/config.yaml"]`, `CMD ["run", "--config", "/etc/solace-proxy/config.yaml"]` + "\nFROM scratch AS extra"},
-		"unpinned image":  {"golang:1.27.5-alpine@sha256:", "golang:1.27.5-alpine AS x\nFROM builder@"},
+		"unpinned image":  {golang, strings.TrimSuffix(golang, "@sha256:") + " AS x\nFROM builder@"},
 		"host toolchain":  {"ENV GOTOOLCHAIN=local\n", ""},
 		"no licence text": {`cp LICENSE "$out/LICENSE"; `, ""},
 		"no CA notice":    {`cp deploy/licenses/ca-certificates/NOTICE "$out/ca-certificates/NOTICE"; `, ""},
@@ -1045,6 +1046,15 @@
 	}
 }
 
+// The image is compiled by the toolchain that the gate tests and scans with.
+func TestBuilderMatchesTheToolchain(t *testing.T) {
+	module := regexp.MustCompile(`(?m)^toolchain go(\S+)$`).FindStringSubmatch(read(t, "../go.mod"))
+	image := regexp.MustCompile(`(?m)^FROM \S+ golang:([0-9.]+)-alpine@sha256:`).FindStringSubmatch(read(t, "../Dockerfile"))
+	if module == nil || image == nil || module[1] != image[1] {
+		t.Errorf("the toolchain line of go.mod gives %q, the builder image of the Dockerfile %q: move both in one change", module, image)
+	}
+}
+
 // Secret files and the .env file created beside a Compose file reach neither
 // git nor the image build context.
 func TestSecretFilesAreIgnored(t *testing.T) {
```

### interfaces

#### CR-0040 [major] [new] Loader accepts two nodes with the same probe address, one broker named twice

Location: internal/config/loader.go:276-299, internal/model/settings.go:42-49, internal/state/checks.go:52-64, docs/operations.md:735-742
Confidence: verified
Evidence:

    loader.go:279-291 reads host and probe_host and gives every node the same `SempScheme: semp.Scheme,
      SempPort: semp.Port`; loader.go:295-298 then checks only names:
      295 l.unique(siteNames)
      298 l.unique(nodeNames)
    checks.go:53-55 (the run-time check):
      53 func JudgeSameRole(nodes []CheckNode) Judgement {
      54   if len(nodes) != 2 {
      55     return Clear
    Steps: (1) a node block is copied and only `name` is edited, so a2.host equals a1.host. Scheme and
      port are group-wide, so both nodes are certainly the same SEMP endpoint. (2) `check-config` prints
      `config ok` and `run` or a reload accepts it. (3) Both nodes sample active: by SC27
      (docs/plan/scenarios.md:1580-1590) every new connection is reset with `ha-conflict` at once from a
      start, and by a reload 3 to 6 s after the commit with no hold. (4) Across the two sites of mode dr
      (b1.host = a1.host) the only check that names the cause, JudgeSameRole, is called per site
      (store.go:843-848) and stays Clear. The operator sees `dr-conflict`, and operations.md:739-740
      says `When both sites answer, set the VPN to standby at one of them` -- which demotes the one
      broker there is.
    H24 (docs/plan/README.md:129): `a config that names only one broker in total is refused at load`. A
      mode ha config with equal hosts, and a dr config of 1 + 1 nodes with equal hosts, name one broker
      and load. Refutation tried: SC27 covers DNS names that lead to one broker, which the loader cannot
      know, and no document says that equal text is accepted on purpose. The configs of the app and
      integration tests and of deploy/ use distinct hosts.

Why it matters: A copy-paste mistake that the loader can see passes check-config and a reload, and then refuses every new connection until it is fixed. In dr mode the runbook sends the operator to the brokers instead of to the config.

Suggested patch (not applied):

```diff
--- a/internal/config/loader.go
+++ b/internal/config/loader.go
@@ -261,7 +261,7 @@
 	}
 
 	var out []Site
-	var siteNames, nodeNames []named
+	var siteNames, nodeNames, probed []named
 	for i, rsite := range rs {
 		sp := fmt.Sprintf("sites[%d]", i)
 		name, ok := l.value(sp+".name", rsite.Name, "")
@@ -277,7 +277,7 @@
 			np := fmt.Sprintf("%s.nodes[%d]", sp, j)
 			nname, nok := l.value(np+".name", rn.Name, "")
 			host, _ := l.value(np+".host", rn.Host, "")
-			probeHost, _ := l.value(np+".probe_host", rn.ProbeHost, "")
+			probeHost, pok := l.value(np+".probe_host", rn.ProbeHost, "")
 			if nok {
 				nodeNames = append(nodeNames, named{np + ".name", nname})
 			}
@@ -289,6 +289,11 @@
 				SempScheme: semp.Scheme,
 				SempPort:   semp.Port,
 			})
+			if probeHost != "" {
+				probed = append(probed, named{np + ".probe_host", probeHost})
+			} else if pok && host != "" {
+				probed = append(probed, named{np + ".host", host})
+			}
 		}
 		out = append(out, site)
 	}
@@ -296,7 +301,25 @@
 	// A node name is unique in the whole group, across both sites, as a
 	// Solace router name is (H42).
 	l.unique(nodeNames)
+	l.uniqueProbe(probed)
 	return out
+}
+
+// uniqueProbe refuses two nodes with one probe address. The SEMP scheme and
+// port are the same for every node, so one probe address is one broker named
+// twice, and a group needs at least two brokers (H24; SC27 says what it does
+// at run time).
+func (l *loader) uniqueProbe(items []named) {
+	first := make(map[string]string, len(items))
+	for _, it := range items {
+		key := strings.ToLower(it.name)
+		if other, dup := first[key]; dup {
+			l.fail(validate.NewError(it.path, it.name, "is also the probe address of "+other+", so two nodes name one broker",
+				"give each node its own host, or its own probe_host"))
+			continue
+		}
+		first[key] = it.path
+	}
 }
 
 func (l *loader) vpns(rs []rawVPN, cx *refs) []model.VPNSpec {
--- a/internal/config/parse_test.go
+++ b/internal/config/parse_test.go
@@ -523,6 +523,18 @@
 	refuse(t, baseHA+"shutdown:\n  drain_timeout: 2h\n", `shutdown.drain_timeout "2h": above 1h`)
 }
 
+// One SEMP endpoint is one broker: a group that names it twice is refused
+// (H24), at one site and across the two sites.
+func TestTwoNodesWithOneProbeAddressAreRefused(t *testing.T) {
+	refuse(t, mut(t, baseHA, "host: broker-a2.dc1.example.internal", "host: Broker-a1.dc1.example.internal"),
+		"sites[0].nodes[1].host", "is also the probe address of sites[0].nodes[0].host")
+	refuse(t, mut(t, baseDR, "host: broker-b1.dc2.example.internal", "host: broker-a1.dc1.example.internal"),
+		"sites[1].nodes[0].host", "is also the probe address of sites[0].nodes[0].host")
+	refuse(t, mut(t, baseHA, "host: broker-a2.dc1.example.internal",
+		"host: broker-a2.dc1.example.internal\n        probe_host: broker-a1.dc1.example.internal"),
+		"sites[0].nodes[1].probe_host", "is also the probe address of sites[0].nodes[0].host")
+}
+
 func TestAdminRules(t *testing.T) {
 	mustParse(t, baseHA+"admin:\n  bind: \"127.0.0.1:9900\"\n  pprof: true\n")
 	mustParse(t, baseHA+"admin:\n  bind: \"[::1]:9900\"\n  pprof: true\n")
--- a/docs/configuration.md
+++ b/docs/configuration.md
@@ -136,6 +136,10 @@
 | `sites[].nodes[].host` | required | RFC 1123 host name or IP literal; the data-plane address | yes |
 | `sites[].nodes[].probe_host` | empty (the `host` is used) | host name or IP literal | yes |
 
+The probe address of a node is its `probe_host`, or its `host` when that is
+empty. It must differ between all nodes of the group (compared without case):
+two nodes with one probe address name one broker twice.
+
 ### Probes
 
 | Key | Default | Range | Reload |
```

Change: The patch was checked with `git apply --check` only; it was not compiled and its tests were not run. The rule also belongs in docs/plan/design.md section 3.

#### CR-0041 [minor] [new] sni.default loads although no policy uses it, so the default route is never taken

Location: internal/config/listeners.go:299-313, internal/proxy/routes.go:104-121, internal/proxy/routes.go:253-267, internal/config/listeners_test.go:54-56, docs/configuration.md:352-369
Confidence: verified
Evidence:

    listeners.go:
      300 no, _ := l.value(p+".no_sni", r.NoSNI, "reject")
      301 unknown, _ := l.value(p+".unknown_sni", r.UnknownSNI, "reject")
      303 if r.Default.set {
      305 } else if no == string(model.SNIDefault) || unknown == string(model.SNIDefault) {   // policy
        without a default: refused
      310 if len(r.Routes) == 0 && !r.Default.set {
      312   "add a route under sni.routes or set sni.default, or remove the sni block"
    Only one direction is checked. routes.go:259-260 answers `case model.SNIReject: return
      RouteDecision{Reject: reject, ...}`, so the default route is reached only through a policy of
      `default`.
    Steps: `sni: { default: { vpn: orders } }` loads (listeners_test.go:56 calls it one of `the smallest
      accepted forms`). Both policies are `reject` by default, so every hello is reset as `unknown-sni`
      or `no-sni`. The hint at line 312 leads the operator straight to this form. With routes present,
      the same omission rejects the clients that the default was written for. `/status` and
      `solace_proxy_route_state` still list the route `sni-default`, normally as `dial`.

Why it matters: A route that can never be taken loads without a word, though E72 treats a route that can never be served as a mistake at load, and configuration.md says that an sni block that routes nothing is refused.

Change: In loader.sni, when r.Default.set and neither policy is `default`: fail with path sni.default, rule `no_sni and unknown_sni are both reject, so the default is never used`, hint `set no_sni or unknown_sni to default, or remove sni.default`. Correct the hint at line 312 to name the policy, change the case at listeners_test.go:56 (and any other fixture with an unused default), and add the converse to configuration.md:369.

#### CR-0042 [minor] [new] Values that cannot take effect load without a warning, and one gives a misleading reject reason

Location: internal/config/listeners.go:299, internal/config/loader.go:376-380, internal/config/config.go:367-369, internal/proxy/handle.go:307-312, internal/proxy/handle.go:337-342, docs/operations.md:210, internal/validate/registry.go:250, internal/probe/prober.go:125-128
Confidence: verified
Evidence:

    config.go:367-368 sets the precedent: multi-active without a client listener warns `the setting has
      no effect`. loader.go:376 checks `dial_timeout` against `handshake_timeout` (`the dial runs inside
      the handshake`). The peek runs inside it too, but has no rule:
      handle.go:309 peekDeadline := start.Add(table.PeekTimeout())
      handle.go:310 if deadline.Before(peekDeadline) {
      handle.go:311   peekDeadline, byHandshake = deadline, true
      handle.go:341   x.reason = model.RejectHandshakeTimeout
    (1) `limits: { handshake_timeout: 4s, dial_timeout: 4s }` with the default peek_timeout of 5s: the
      peek limit never applies, and a client that sends no ClientHello is counted as
      `handshake-timeout`. operations.md:210 explains that reason only as `The node is slow or
      blackholed; check the dial errors and the node`, although no node was dialled. With both at 5s, a
      hello that arrives late leaves no time to dial.
    (2) `listeners[].max_connections` above `limits.max_connections` can never be reached
      (registry.go:250 has no upper bound and there is no cross rule).
    (3) `probes.tls.*` with `scheme: http` is dropped (prober.go:126-128 `tlsCfg = nil`).

Why it matters: The operator believes in a limit that is not in force; in case (1) the runbook points at a healthy broker while the client side is at fault.

Change: Add entries to Config.Warnings in Config.finish for the three cases, naming both keys and values. Extend the operations.md row of `handshake-timeout`: on an SNI listener with peek_timeout at or above handshake_timeout it also means a client that sent no complete ClientHello.

#### CR-0043 [minor] [new] solace_proxy_semp_plaintext reports the opt-in flag, not plain HTTP as its help and docs say

Location: internal/app/selfcheck.go:69, internal/model/metrics_ids.go:285-289, docs/operations.md:150, docs/operations.md:366-370
Confidence: verified
Evidence:

    selfcheck.go:69 a.rec.Set(model.GaugeSempPlaintext, boolGauge(cfg.Probes.Semp.AllowPlaintext))
    metrics_ids.go:287 Help: "1 while SEMP probes use plain HTTP by configuration."
    operations.md:150 `1 while SEMP probes run over plain HTTP (`scheme: http`).`
    `allow_plaintext: true` with `scheme: https` loads: loader.go:223 only refuses http without the
      flag. The gauge is then 1 and a WARN says that the probe path can be spoofed, while every probe
      runs over verified TLS. operations.md:366-370 and design E69 describe the gauge as following the
      opt-in, so the documents disagree with each other. The test (internal/app/start_test.go, case
      `plain-text semp`) sets both keys and cannot tell the two apart.

Why it matters: An alarm on the gauge fires for a deployment that does not send credentials in clear, for example after a move to https that leaves the flag behind.

Change: Set the gauge from `cfg.Probes.Semp.Scheme == model.SchemeHTTP`. The loader requires the opt-in for http, so 1 then means exactly plain HTTP. Add a test case with https plus allow_plaintext, and align operations.md:366-370 and E69. If the opt-in meaning is wanted, correct the Help text and operations.md:150 instead.

#### CR-0044 [minor] [new] SNI routes are identified only by list position in metrics, logs and /status

Location: internal/config/listeners.go:319-322, internal/admin/status.go:214-218, internal/admin/status.go:404-408, internal/state/store.go:1241-1245, internal/state/store.go:784-789, docs/operations.md:472-478
Confidence: verified
Evidence:

    listeners.go:322 spec.Name = model.RouteName("sni-" + strconv.Itoa(j))
    status.go:214-218 type routeDoc struct { Route string; Outcome outcomeDoc; Counters countersDoc }
      -- no host, VPN or target
    store.go:1241-1244 for _, o := range oldRoutes { if o.id == rt.id { rt.target = o.target } }
    store.go:784-785 if target != rt.target { s.rec.Inc(model.CounterRouteTargetChanges, ...)
    Steps: a route is inserted at the top of `sni.routes` and the file is reloaded. (1) Every following
      route takes the next name, so `solace_proxy_route_state{route="sni-3"}`, its counter and any alarm
      on it now describe another host, with no break in the series. (2) The store carries the old target
      over by id, so each shifted route whose node differs from its predecessor's writes `route target
      changed` and raises `route_target_changes_total`, although no route moved. operations.md:561-563
      lists that line as a sign of an HA failover. (3) Nothing the proxy exports says which host `sni-3`
      is; the reader needs the config file in force and has to count.
    E52 and operations.md:472-478 state the positional names and what they do to connections waiting in
      the peek. They do not state the effect on series, alarms, the counter or the log line.

Why it matters: With up to 256 routes per listener, dashboards and alarms silently change their subject at an ordinary edit. Changing the label scheme after a release breaks every consumer.

Change: Before the first release: add an optional `name` key to an SNI route (validated name, unique on the listener) used as the route name, with `sni-<i>` as the fallback. Add the route's host, VPN and target to routeDoc (additive). Until then, state the effect on series and on `route target changed` beside operations.md:472.

#### CR-0045 [minor] [new] No compatibility promise for config version, /status schema, metric names or alarmed log lines

Location: internal/admin/status.go:10-11, internal/validate/numbers.go:199-204, docs/operations.md:34, docs/operations.md:730, internal/admin/docs_test.go:24-50, internal/state/store.go:15-40
Confidence: verified
Evidence:

    status.go:11 const statusSchema = 1
    numbers.go:200-201 if value != "1" { return NewError(..., "unsupported config version", "set version
      to 1") }
    operations.md:34 `/status` ... `schema: 1`
    A search of README.md, docs/*.md, design.md, the plan README and work-orders.md for schema,
      compatib, additive, deprecat, downgrade and rollback finds no text that says when `schema` or
      `version` is raised, whether a new /status field or enumeration word is additive, or whether a
      metric or log message may be renamed in a minor release. Strict keys (config.go:197
      KnownFields(true)) add a case nobody states: a config that uses a new key makes an older binary
      refuse to start, so a rollback of the image needs a rollback of the file too; the upgrade notes
      (deployment.md:180-194, 210) do not say so.
    Log messages are an interface as well: operations.md:730 says `alarm on the ERROR`, and the runbooks
      name over 30 messages. docs_test.go:28-44 pins metric names and reasons to the document but no
      message. internal/state keeps its messages as constants, while probe, app and proxy write literals
      at the call site. All messages named after a level word in operations.md were compared with the
      sources in this run and exist today.

Why it matters: The first release turns these into contracts by accident. A reworded message breaks an operator's alarm with every test green.

Change: Add a short section `What is stable` to docs/operations.md: the meaning of `schema` and `version`, additive changes, metric and message renames only with a CHANGELOG entry, and the rollback rule for new config keys. Extend docs_test.go with the list of alarmed messages, checked against both the document and exported constants of probe, app and proxy.

#### CR-0046 [minor] [new] healthcheck turns a healthy container unhealthy when a reload rejects a changed admin.bind

Location: internal/app/health.go:28-48, internal/config/config.go:136-142, docs/operations.md:38-48, docs/operations.md:876-886
Confidence: verified
Evidence:

    health.go:40 bind, err := config.AdminBind(raw)   // the file on disk
    health.go:44-45 url := readyURL(bind); status, err := h.Get(ctx, url)
    config.go:139-141 `It is for healthcheck, which must reach the running instance's /readyz even when
      the file on disk has a mistake in another key (an edit waiting for the next start, design 9)`
    Steps: `admin.bind` is changed from port 9900 to 9901 in the mounted file and SIGHUP is sent. The
      reload is rejected because the key needs a restart, and the running process keeps 9900. The next
      health check reads 9901, gets connection refused and exits 1; after three failures Compose or
      Podman marks the container unhealthy, although it serves normally. An `admin.bind` edit is itself
      an edit that waits for the next start, the case the command was built for.
    Only the error text hints at it (health.go:47 `or admin.bind in the config differs from the running
      one`). The runbook `A rejected reload` (operations.md:876-886) does not mention it. The shipped
      quadlet sets no HealthOnFailure, so nothing is killed by default.

Why it matters: A front or an auto-heal tool that acts on container health takes a serving proxy out because of an edit that was correctly refused.

Change: State the consequence in operations.md under `A rejected reload` and beside the healthcheck text, and in the rejection error for admin.bind (`until the restart, healthcheck asks the new address and fails`). If it should not happen at all, give healthcheck an optional `--admin <ip:port>` flag that wins over the file.

#### CR-0047 [minor] [new] --help is an unknown command and -h of a subcommand exits 2; no text describes the commands

Location: cmd/solace-proxy/main.go:22-23, cmd/solace-proxy/main.go:55-69, cmd/solace-proxy/main.go:97-99, cmd/solace-proxy/main.go:131-133, tools/labcapture/main.go:145-151
Confidence: verified
Evidence:

    main.go:22 const usage = "usage: solace-proxy <run|check-config|healthcheck|version> [flags]\n" +
      ...
    main.go:66-68 default: complain(stderr, "solace-proxy: unknown command %q; ...", args[0], usage);
      return 2
    main.go:97-98 if err := fs.Parse(args); err != nil { return 2 }   // flag.ErrHelp included
    `solace-proxy --help` answers `unknown command "--help"` and exits 2. `solace-proxy run -h` prints
      the flag list on stderr and exits 2, the code of a bad command line. Nothing printed says what a
      command does or what the exit codes 0, 1 and 2 mean. The three tools of the same repository treat
      help as success (labcapture main.go:145-150, fakebroker main.go:48-50, loadgen main.go:96-98).
      main_test.go:113-120 pins exit 2 only for no command and for `bogus`.

Why it matters: The image has no shell and no manual, so the binary's help is the first thing an operator tries; it reads as an error, and a script that checks the exit code sees a failure.

Change: In execute, handle `-h`, `-help`, `--help` and `help`: print a usage text to stdout with one line per command, its flags and the exit codes, and return 0. In checkConfig and configFlag return 0 on errors.Is(err, flag.ErrHelp) (configFlag needs an exit code instead of a bool). Add tests beside TestNoCommandAndUnknownCommandExitTwo.

#### CR-0048 [minor] [new] One wrong site name in a target gives a second, false error

Location: internal/config/listeners.go:134-161, internal/config/listeners.go:190-193, internal/config/listeners.go:340-350
Confidence: verified
Evidence:

    listeners.go:190-192 if ... t.NamesSite() && !declared { l.fail(... "names no declared site" ...);
      return t, false }
    listeners.go:138 namesSite := tgtOK && tgt.NamesSite()
    listeners.go:158-159 if len(present) != 1 { l.fail(structErr(p, strings.Join(present, " and "),
      "mode dr needs exactly one of vpn, sni or a target.site that names a site", ...
    A dr listener with `target: { site: site-z }` (a typo for site-a) and no vpn gets two lines:
      config: listeners[0].target.site "site-z": names no declared site; ...
      config: listeners[0] "": mode dr needs exactly one of vpn, sni or a target.site that names a site;
        ...
    The second is false, since the file does name a site, and its value prints as an empty string.
      route() does the same at 343-349 for an SNI route and for sni.default, with the word `neither`.
      E72 (3) decided: `One mistake is one error line`. The tests look only for substrings (refuse in
      helpers_test.go), so the extra line is not seen.

Why it matters: The operator who reads the last line first adds a vpn, which with a corrected site name is again an error (`a vpn together with a named site is always an error`).

Change: Judge the exactly-one rule on what the file says: when target() returns ok false, skip the count check unless vpn and sni already break it on their own (both set). Do the same in route(). Show `neither` instead of an empty string at line 159. Add a test that asserts exactly one error line for each of the three places.

### observability

#### CR-0049 [minor] [new] Failed dials leave /status looking healthy and cannot be tied to a route or node in metrics

Location: internal/proxy/handle.go:366-377, internal/proxy/handle.go:395-419, internal/proxy/status.go:11-17, internal/proxy/status.go:59-69, internal/proxy/reject.go:62-80, internal/proxy/reject.go:103-114, internal/model/status.go:33-43
Confidence: verified
Evidence:

    handle.go:367-376 is the only place that raises the per-route refusal counter, and only for a Refuse
      outcome:
      if !out.IsDial() { ... counts.refused.Add(1) ... h.rejects.reject(client, x); return }
    handle.go:408-418, the failed dial, touches no route counter:
      x.reason, x.cause = model.RejectDialFailed, err ... h.rejects.reject(client, x); return
    The same holds for dial-slots (395-399).
    status.go:65-68 exports only Connections and Refused. reject.go:66 counts by (listener, reason);
      dial_errors_total has the labels listener and reason (docs/operations.md:566-567 says "by listener
      and reason, not by node").
    reject.go:77: if !r.limiter.Allow("reject|" + listener + "|" + x.reason.String()) { return }
    reject.go:103-114: dial-failed is INFO, DEBUG with log.connections off.
    Step by step: SEMP on the active node answers "Local Active", but its data port refuses or is
      filtered (service disabled, firewall). The site stays resolved, so the route stays `dial`. Every
      new client is reset with dial-failed. /status then shows the route as state dial with refused 0,
      and `connections` simply does not grow. Metrics give a listener, not a route or node. The one line
      that names route and node is INFO and limited to one a minute per listener and reason, so on an
      SNI listener that serves several VPNs the first failing route in each minute hides the failures of
      all other routes and nodes. With log.connections: off no line exists at the default level.
    Refutation tried: design 6.5 fixes the limiter key and says that the counters carry the totals, but
      no counter carries the route or the node, so nothing replaces the suppressed lines. No test
      asserts a route-level sign of a failed dial.

Why it matters: This is the case in which the SEMP signal and the data path disagree, so the proxy's own view is wrong and only its telemetry can show it. An operator reading /status is told that the route is fine while all of its clients are reset. The reviewer rated this major. Set to minor: the failure is not silent, since connection_rejects_total{reason="dial-failed"} and dial_errors_total rise for the listener; what is missing is the route and the node.

Change: Add a per-route counter to model.RouteCounters (for example DialFailed), raise it in Handle for dial-failed, dial-slots and a handshake-timeout that ran out in the dial, and show it in /status next to `refused` (admin/status.go countersDoc, docs/operations.md, the golden of status). Add the bounded labels site and node to solace_proxy_dial_errors_total (a dial always has a node), or add a counter by route. Put the node into the limiter key when x.hasNode (config names, so the key stays bounded). Update design 6.5 and 9 in the same change.

#### CR-0050 [minor] [new] Reject, dial error and connections_open series are absent until their first event

Location: internal/metrics/metrics.go:77-84, internal/proxy/registry.go:267-288, internal/app/build.go:239-245, docs/operations.md:927-941
Confidence: verified
Evidence:

    metrics.go:77-83 creates zero series only for counters with exactly one, fixed label:
      if len(d.Labels) == 1 && d.Labels[0].Values != nil { ... so that its first increment is an
        increase a query can see (reload_total)
    connection_rejects_total, dial_errors_total, connections_total and sni_peek_total have the label
      listener plus a fixed list, so they get none. registry.go:281-287 creates the listenerCount, and
      with it the connections_open gauge, on the first Admit; SetListeners (267-278) only ranges over
      counts that exist, and app calls it only at a reload (reload.go:533), not at the start
      (build.go:239-245).
    docs/operations.md:931-932 recommends alarms on "any increase" of the reject and dial error
      counters, and 938-941 admits "increase() alone misses the first burst", with a second query as the
      workaround. Every restart removes the series again, so the case returns after each rollout.

Why it matters: The project gives reload_total a zero start for exactly this reason. The alarms on caps, slot pools and port exhaustion stay silent on the first burst unless the operator writes the second query for each of them.

Change: At the start and at each reload commit, let app call Recorder.Add(id, 0, listener, value) for every listener in force and every fixed value of these counters (at most 64 listeners, all label values fixed; Add with 0 creates the series, metrics.go:130-150). Let Registry.SetListeners create and publish the count of every name it is given, and call it at the start too. Add a test on /metrics after a start without traffic, and drop the workaround from docs/operations.md.

#### CR-0051 [minor] [new] Effective limits and timings are not visible after start, and a reload can log an empty change list

Location: internal/admin/logging.go:170-185, internal/app/reload.go:641-661, internal/config/diff.go:14-32, docs/operations.md:528-537, internal/app/reload.go:637-662
Confidence: verified
Evidence:

    logging.go:170-184: the startup line holds version, commit, instance, mode, group, config_hash,
      admin_bind, pprof, listener names, log settings, opt-ins and the self-checks. It holds no node, no
      VPN, no probes.* value, no resolution.hold, no limits.* and no shutdown.*. /status has none of the
      timings or limits either, and no gauge carries limits.max_connections or a listener cap, against
      which docs/operations.md:929-930 asks the operator to alarm.
    reload.go:646-651 compares only nodes that exist on both sides:
      if prev, ok := oldNodes[n.ID()]; ok && prev != n { changed = append(...) }
    and 653-660 prints listeners_added, listeners_removed, listeners_changed, topology_changed,
      nodes_identity_changed and two hashes.
    So a reload that adds or removes a node or a VPN, changes a pinned_site, or changes hold, interval,
      rise, fall, timeout or limits.* logs `reload accepted` with every change field empty or false;
      only the hash differs.
    E71 (8) lists these fields as an agent decision; it does not say that the other changes go unnamed.
      `check-config` prints the figures of a file, but not those of the running process.

Why it matters: All runbook times (18 to 21 s, 15 s) depend on these values. After a reload the log says that nothing changed although the failover behaviour or the caps did.

Change: Add the effective interval, timeout, rise, fall, hold, max_connections and the shutdown settings to the startup line, and a small `settings` block to /status. In summary(), add nodes_added, nodes_removed, vpns_added, vpns_removed, vpns_changed and a settings_changed list of key names (names only, no values of credential paths). Update design 9, E71 and docs/operations.md with it.

#### CR-0052 [minor] [new] Accept failures, panics and failed prefaces have no metric, and a failing accept loop stays healthy

Location: internal/proxy/listener.go:214-252, internal/proxy/listener.go:308-327, internal/proxy/handle.go:431-451
Confidence: verified
Evidence:

    listener.go:224-226 beats before it looks at the error:
      conn, err := l.accept()
      // The beat comes from the loop, not from traffic (design 8).
      l.hb.Beat()
    listener.go:242-249: any other accept error is one WARN a minute under the key "accept|"+bind, and
      no counter. With EMFILE the loop fails for ever, clients wait in the backlog, and /healthz,
      /readyz and every connection metric stay unchanged.
    listener.go:308-327: a panic of the connection path is one ERROR a minute and no counter. Such a
      connection is in neither connections_total nor connection_rejects_total when the panic comes
      before the relay.
    handle.go:434-436 counts `relayed` before Relay runs, so a connection whose preface write failed
      (ClosePrefaceFailed: the node accepted and then reset it, the client is reset by the proxy) counts
      as relayed. Its reason is only in the rate-limited `connection closed` line.
    The fd alarm of docs/operations.md:933 covers the EMFILE case indirectly; nothing covers the other
      two.

Why it matters: Three failures that the code recognises can be counted or alarmed on only by parsing a rate-limited log line.

Change: Add solace_proxy_accept_errors_total{listener} and solace_proxy_connection_panics_total{listener} (zero from the start), and a counter of closed connections by listener and close reason (the CloseReason list is fixed). Name them in the design 9 table and in docs/operations.md; TestMetricTablesMatchDesign and TestOperationsDocNamesEveryMetricAndReason enforce both.

#### CR-0053 [minor] [new] The operations guide recommends no alarm for clients being refused

Location: docs/operations.md:922-941, docs/operations.md:730
Confidence: verified
Evidence:

    The only alarm table of the guide is "Capacity alarms" (922-934): open connections, cap and slot
      rejects, port-exhausted, descriptors, memory. The only other advice is line 730, "15 s leaves
      little time, so alarm on the ERROR", for a conflict. A search for "alarm" and "alert" in docs/ and
      deploy/ finds nothing else.
    Not covered: a route that does not dial (solace_proxy_route_state), solace_proxy_semp_outage, a site
      or VPN that is signal-lost, none-active or vpn-not-up, solace_proxy_vpn_absent, dial errors other
      than port-exhausted, reload_total{result="rejected"}, /healthz and /readyz.
    The log does not fill the gap: a route that starts to refuse every client is INFO (`route target
      changed`, store.go:786; `site result changed`), and semp-outage is an ERROR only when every node
      of the group fails, so the loss of SEMP to one site, or none-active, gives no ERROR.

Why it matters: An operator who sets up exactly the documented alarms is not told when every new connection of a listener is reset. The metrics needed for it exist.

Change: Add a table of service alarms: route_state of a default route not `dial` for longer than a failover (for example 30 s), semp_outage 1, site_ha_state signal-lost or none-active, vpn_absent 1, an increase of dial_errors_total of any reason, reload_total rejected, and /healthz not 200; each with the runbook section to open.

### conventions

#### CR-0054 [minor] [new] The dev scripts set GOTOOLCHAIN, which the dev-script contract forbids

Location: scripts/dev.sh:19-25, scripts/dev.ps1:20-27
Confidence: verified
Evidence:

    dev.sh:19: # Toolchain parity with CI: when go.mod carries a `toolchain` directive it is
    20: # the single pin, and GOTOOLCHAIN makes any go binary honour it exactly. Set
    22: if [ -z "${GOTOOLCHAIN:-}" ] && [ -f "$REPO_ROOT/go.mod" ]; then
    23:   t="$(sed -n 's/^toolchain //p' "$REPO_ROOT/go.mod")"
    24:   [ -n "$t" ] && export GOTOOLCHAIN="$t"

    dev-script-contract.md:101-103: "The scripts stay dumb wrappers: they contain **no**
      version-detection or `GOTOOLCHAIN`-style compensation logic. Bumping the pin is a deliberate,
      gated change."

    The block is in neither skeleton of the skill, and docs/plan does not record it as an exception. It
      does have an effect: a toolchain line is a minimum, so without the block a newer local Go is used
      as it is, while the runners, with an older Go, fetch 1.27.5.

Why it matters: The script and its written specification contradict each other, so the next reconciliation against the contract removes the block, and with it the exact pin on machines with a newer Go.

Change: Pick one: remove dev.sh:19-25 and dev.ps1:20-27 (a newer local Go is then accepted), or keep them and correct the contract's Toolchain parity section, which wrongly treats the toolchain line as an exact pin, and record it in WO-02. The second keeps local and CI on one compiler.

#### CR-0055 [nit] [new] up and down still treat the dev stack as future work and pass when its file is missing

Location: scripts/dev.sh:258-267, scripts/dev.ps1:369-378
Confidence: verified
Evidence:

    dev.sh:258: # compose_task <task> <compose args...> -- the dev stack arrives in a later
    259: # work order; until its file exists the task warns and skips.
    262: if [ ! -f "$REPO_ROOT/$COMPOSE_FILE" ]; then
    263:   logline "$task" "warn: $COMPOSE_FILE not found; skipping $task"
    264:   return 0

    The file arrived with WO-17a (4673383) and README.md's quick start depends on it. WO-02 asked for
      the skip only 'while that file is absent (it arrives in WO-17a)'. A missing or renamed file now
      gives a green `up` that started nothing.

Why it matters: A stale comment in both scripts and a silent skip whose reason is gone (house rule: no drift; fail loud).

Suggested patch (not applied):

```diff
--- a/scripts/dev.ps1
+++ b/scripts/dev.ps1
@@ -366,13 +366,13 @@
   return $code
 }
 
-# Invoke-Compose <task> <compose args...> -- the dev stack arrives in a later
-# work order; until its file exists the task warns and skips.
+# Invoke-Compose <task> <compose args...> -- the dev stack of deploy/dev. A
+# missing file is a broken checkout, so it fails.
 function Invoke-Compose {
   param([string]$Task, [string[]]$ComposeArgs)
   if (-not (Test-Path (Join-Path $RepoRoot $ComposeFile))) {
-    Write-LogLine $Task "warn: $ComposeFile not found; skipping $Task"
-    return 0
+    Write-LogLine $Task "error: $ComposeFile not found; restore it from git and re-run $Task"
+    return 1
   }
   return (Invoke-Logged $Task 'docker' (@('compose', '-f', $ComposeFile) + $ComposeArgs))
 }
--- a/scripts/dev.sh
+++ b/scripts/dev.sh
@@ -255,13 +255,13 @@
   return $code
 }
 
-# compose_task <task> <compose args...> -- the dev stack arrives in a later
-# work order; until its file exists the task warns and skips.
+# compose_task <task> <compose args...> -- the dev stack of deploy/dev. A
+# missing file is a broken checkout, so it fails.
 compose_task() {
   local task=$1; shift
   if [ ! -f "$REPO_ROOT/$COMPOSE_FILE" ]; then
-    logline "$task" "warn: $COMPOSE_FILE not found; skipping $task"
-    return 0
+    logline "$task" "error: $COMPOSE_FILE not found; restore it from git and re-run $task"
+    return 1
   fi
   run "$task" docker compose -f "$COMPOSE_FILE" "$@"
 }
```

#### CR-0056 [nit] [new] design.md says go.mod comments give the reason for each dependency; go.mod has no comments

Location: docs/plan/design.md:1908-1913, go.mod:13-17
Confidence: verified
Evidence:

    design.md:1908: Direct dependencies (exact pins, reason stated in `go.mod` comments):
    go.mod:13: require (
    14:   github.com/prometheus/client_golang v1.25.0
    15:   golang.org/x/sys v0.51.0
    16:   gopkg.in/yaml.v3 v3.0.1
    17: )

    The file holds no comment except the // indirect markers.

Why it matters: The specification describes something that does not exist; whoever reviews a dependency change finds no reason beside the pin.

Suggested patch (not applied):

```diff
--- a/go.mod
+++ b/go.mod
@@ -11,8 +11,11 @@
 )
 
 require (
+	// The metrics exposition (H27, docs/plan/design.md 10).
 	github.com/prometheus/client_golang v1.25.0
+	// The socket option constants of transparent mode (docs/plan/design.md 6.7).
 	golang.org/x/sys v0.51.0
+	// The strict decode of the config file (docs/plan/design.md 10).
 	gopkg.in/yaml.v3 v3.0.1
 )
 
```

## Suspected (needs confirmation)

#### CR-0007 [major] [new] A `parse` failure never drops the session cookie, so one form of expired session never heals

Location: internal/probe/client.go:498-508, internal/probe/client.go:549-552, internal/probe/runner.go:547-549, internal/probe/session.go:132-137, docs/plan/design.md:471-475
Confidence: suspected
Evidence:

    client.go:506     case f.class == model.ResultHTTP || f.class == model.ResultRedirect || f.class ==
      model.ResultExecute:
    client.go:549-551 er := doc.execResult() / if er == nil { return
      parseFailure("rpc-reply/execute-result is missing") }
    runner.go:548-549 ns.client.retire() / ns.session.enable()
    session.go:136    s.refusals, s.off = 0, false
    design.md:472-475 "(what a broker answers for an expired session is not documented, and this heals
      every form of it) ... `timeout`, `connect`, `tls` and `parse` keep the cookie"

    1. A session ends on the broker (30 days in all, or a broker restart).
    2. If the broker answers the unknown cookie with status 200 and a body that is not a normal
      rpc-reply (an rpc-reply with a parse-error or permission element and no execute-result, or an HTML
      login page), the class is `parse`.
    3. The cookie is kept, so every later poll sends it again and gets the same reply.
    4. A reload does not help: it keeps the session of an unchanged node, and enable() resets the
      refusal count only. What ends it is a restart of the proxy (which cuts every connection), changed
      credentials, or a changed address.
    The two sentences of the design contradict each other: `parse` is a form that is not healed.
      TestE20FailureOnASession pins this ("malformed": no login).

Why it matters: All sessions that were opened at one proxy start reach the 30 day limit together, so in this case every node turns unread at about the same time and new connections are refused after 18 to 21 s, until a human restarts the proxy. To confirm: on a lab broker, end a session (delete it, or restart the broker) and record the SEMP v1 reply to its `Session` cookie. If it is 401, 403, another status or an execute-result, only the wrong claim in the design is left.

Change: Treat `parse` like `execute` in the switch of post, after the fix of the shared proven mark (without that, a standing P2a parse failure would log in every 2 to 3 rounds). Change the "malformed" case of TestE20FailureOnASession to login: true and the last sentence of design 4.1. Also let a reload drop a cookie whose last request failed, so that the documented repair (reload) works for every form.

To confirm: on a lab broker, end a SEMP session (delete it, or restart the broker), send a request with its `Session` cookie and record status and body. An HTTP error status or an execute-result clears the finding; only the wrong sentence in the design is then left.

#### CR-0009 [major] [new] A 401 or 403 on one request kind only never backs off, logs an ERROR about every round and uses up the SEMP sessions

Location: internal/probe/runner.go:434-486, internal/probe/session.go:76-83, internal/probe/backoff_test.go:185-211
Confidence: suspected
Evidence:

    runner.go:436-438 case res.result == model.ResultOK: if ns.bo.active { r.endBackoff(ns, "a request
      succeeded") }
    runner.go:455-456 if !ns.bo.active { r.p.log.LogAttrs(..., slog.LevelError, "semp credentials
      rejected", ...
    runner.go:471     ns.bo = backoff{active: true, hash: h}
    runner.go:264     case ns.bo.active && tick.Before(ns.bo.until):

    Mode dr, P1 answers ok, P2a gets 403 in every round:
    1. If P1 is booked first, P2a then starts a new backoff (n = 0), whose end is the next tick, so both
      kinds are sent again. P1's success ends it (INFO), P2a's 403 starts it again (ERROR).
    2. If P2a is booked first, P1's success in the same round ends the backoff at once.
    Either way the wait never grows past one interval. The ERROR and the INFO have no rate limit: up to
      1200 of each per hour and node. The credential files are read again each time.
    Every 403 to the cookie also drops the session that P1 uses, and proved() of P1 sets the refusal
      count back to 0, so P1 logs in again about every second round and the session WARN never comes.
    TestR6EitherKindBacksOffBoth has both kinds rejected; the mixed case has no test. R6 says "the
      backoff ends on the first success" and also "one failed login a minute does not lock an account or
      flood a log"; no document states that the first undoes the second here.

    Measured (dynamic check 1, fake broker, 11 rounds): 17 logins and 27 requests for both statuses, 7
      ERROR lines with 403 and 8 with 401, no session WARN. With 50 session slots the first P1 failure
      came in round 35 (1 min 42 s). The fake broker opens a session for a login whose request it then
      answers 403; whether a real broker does is not known.

Why it matters: An account that may run one command and not the other gives about 20 rejected logins a minute per node and an ERROR that points at the credential files, which are correct. To confirm: does a broker answer 403, and not an execute-result, to a command above the account's access level (U4 is open)? The reviewer rated this minor. Set to major after the measurement: it is the loop of the shared session again, about twice as fast.

Change: End the backoff only when no kind of the node was rejected in the same tick: judge both kinds at closeRound, or keep the backoff per kind and let a success end its own. Do not let a 403 that also comes back to the Basic login drop a cookie that the other kind has proven. Say in the ERROR, when the other kind answers, that the account may lack the right to this command. Add the mixed case to backoff_test.go, and one sentence to R6.

To confirm: on a lab broker, send `show message-vpn *` with an account below the access level the command needs (U4 in docs/plan/facts.md). Status 403 or 401 confirms it; an execute-result moves the case to the finding on the shared session. The proxy side is proven.

#### CR-0029 [minor] [new] Two tests give real sockets 200 ms of wall time and can fail on a loaded runner

Location: internal/proxy/handle_test.go:508-524, internal/proxy/handle_helpers_test.go:199-207, internal/probe/runner_test.go:923-972
Confidence: suspected
Evidence:

    handle_test.go:509-515: peekTimeout is 200 ms; the test connects, then builds the hello, then writes
      it. The handler's clock is a FakeClock set once to time.Now() when the rig is made
      (handle_helpers_test.go:203) and never advanced here, and the peek deadline is that time +
      peek_timeout, used as a real socket deadline (handle.go:294, 309; peek.go:90). So the 200 ms run
      from the creation of the rig and must cover the route tables, the registry, a TCP connect, the key
      generation of the hello and the write, under -race and next to the other packages of `go test
      ./...`. When they run out, the connection is reset with peek-timeout and g.upstream() fails.
    runner_test.go:958-970: ten rounds of 200 ms on the system clock with at least 7 requests expected;
      the comment itself says that a tighter bound flaked on a loaded machine.
    Other real-time waits that were read (quiet(), sinkBuf.none, noSynthetic, the 50 ms peek timeouts)
      can only pass too easily, not fail.

Why it matters: The suite runs in the tag pipeline on ubuntu and windows, so one stall of 200 ms stops a release. A run of the two packages under CPU load with -race and a high -count would confirm how often it happens.

Change: In TestIdleLongerThanPeekTimeoutStillRelays, build the hello before the rig and use a peek timeout of 1 s. In TestR3HangingNodeIsAskedAtEveryTickOnTheRealClock, raise interval and timeout to 500 ms, or prove the rule on the fake clock with a tick that is handled late.

To confirm: the runs of ci.yml on the two GitHub runners, Windows first, since only Linux was tried here. 100 runs of each test under CPU load did not fail (dynamic check 2), but the slowest run of the proxy test spent about 0.21 s outside its deliberate 0.25 s wait, which is as long as its 0.2 s limit, so the margin is thin.

#### CR-0038 [minor] [new] The generated release notes carry neither the licence id nor the changes of the release

Location: .github/workflows/tag.yml:315-321, docs/plan/licence.md:49-51, CHANGELOG.md:3-39
Confidence: suspected
Evidence:

    315: # Compose notes up front so the release is correct at creation.
    316: gh api "repos/${GITHUB_REPOSITORY}/releases/generate-notes" \
    317:   -f tag_name="$TAG" -q .body > notes.md
    319:   printf '\n\n---\n\nImage: `%s`\n' "$REF" >> notes.md
    licence.md:49: SPDX expression, used wherever a licence id is written (the `LICENSE`
    50: header, the release notes; ...): `LicenseRef-solace-proxy-NonProduction-1.0`.

    1. No file under .github or scripts holds the licence id, so the notes cannot carry it (verified by
      grep). 2. generate-notes lists merged pull requests; this repository has no merge commit and is
      committed to directly, so the body is only a link to the commit list. 3. CHANGELOG.md is read by
      no workflow, and its one section is still headed Unreleased. The image label
      org.opencontainers.image.licenses, which metadata-action fills from GitHub's licence detection,
      probably reads NOASSERTION for this custom text.

Why it matters: The first release of a product that forbids production use does not say so where people download it, against licence.md. To confirm points 2 and the label: call generate-notes for a test tag, and inspect the labels of a pushed image.

Change: Append to notes.md the CHANGELOG.md section of the tag (fail when it is missing) and one line with the licence id and a link to LICENSE, and pass labels: org.opencontainers.image.licenses=LicenseRef-solace-proxy-NonProduction-1.0 to metadata-action. The template must stay verbatim, so give it an optional file (for example .github/release-notes.md) that it appends when present. Until then WO-21 should list editing the notes by hand as a step of the human.

To confirm: after the first pre-release tag, read the generated notes and the labels of the pushed image. That no workflow writes the licence id is already certain (grep); open are only the generated text and the image label.

## Dynamic checks

All checks ran in a throwaway clone of 60b07a1 outside the repository; the work tree was clean before and after. The added tests are not in the repository.

1. `go test -race -count=1 -run TestReviewLoginsWhenOneKindFails -v ./internal/probe` and the same with `-run 'TestReviewSlotsRunOut|TestReviewLaterPageFails'` (tests written for this review, fake broker, fake clock, mode dr, one node), exit code 0. They confirm CR-0014 and the proxy side of CR-0009:

   | P2a answers | Logins in 11 rounds | First P1 failure with 50 session slots |
   |---|---|---|
   | normally | 2 | none in 290 rounds |
   | malformed XML | 2 | not run |
   | execute failure, both kinds | 2 | not run |
   | execute failure | 10 | round 75, 3 min 42 s |
   | HTTP 500 | 8 | round 78, 3 min 51 s |
   | HTTP 403 | 17 | round 35, 1 min 42 s |
   | HTTP 401 | 17 | not run |

   With a failing second page, P2a alone logged in 5 times in 10 polls. The fake broker ends no idle session, so the slot runs stop at 290 rounds, inside the 15 minute idle limit of a real one.
2. `proxy.test -test.count=100 -test.run '^TestIdleLongerThanPeekTimeoutStillRelays$'` and `probe.test -test.count=100 -test.run '^TestR3HangingNodeIsAskedAtEveryTickOnTheRealClock$'`, both built with `go test -race -c`, side by side with 8 busy loops on 4 CPUs, exit code 0: 100 passes and 0 failures for each, no data race. CR-0029 (`internal/proxy/handle_test.go:508`, `internal/probe/runner_test.go:923`) was not reproduced and stays suspected because of the thin margin.
3. `docker compose -f deploy/compose/compose.yaml config` (with a made-up image reference) and `docker compose -f deploy/dev/compose.yaml config`, Compose v5.8.1, exit code 0 each, no warning. Without SOLACE_PROXY_IMAGE the first stops with the intended message.
4. `/usr/libexec/podman/quadlet -dryrun` and the same with `-user` on a copy of `deploy/quadlet`, Podman 6.1.4, exit code 0 each, no warning. The generated command keeps the posture: every capability dropped, no new privileges, read-only root, user 65532, secrets as files. The stated floor, Podman 5.0, was not tried.

## Fixed since last report

First run.

## Accepted (not re-litigated)

None.

## Coverage

- Areas reviewed: all ten; skipped: none
- Read closely: `internal/probe`, `internal/state` (store.go 351-749 by one reviewer only), `internal/proxy`, `internal/config`, `internal/admin`, `internal/metrics`, `internal/app`, `internal/validate`, `internal/secret`, `internal/sysinfo`, `cmd/solace-proxy`, `tools/loadgen`, `tools/labcapture`, `.github/`, `scripts/`, `Dockerfile`, all of `deploy/`, `docs/operations.md`, `docs/configuration.md`, `docs/architecture.md` (extension guides), `docs/capacity.md`, `docs/plan/design.md`; sampled: `internal/fakebroker`, `internal/integration`, `internal/testkit`, `internal/archtest`, most test files (by name, assertions read for selected rules), `docs/plan/work-orders.md`, `docs/plan/facts.md`; not read: most of `internal/state/rules_test.go` and the scenario tables in the tests, the DR, role and SNI integration files, bodies of the config tests, `docs/behaviour.md`, `docs/plan/scenarios.md` as text, `docs/plan/lab-spike.md`
- Checked without a finding: request replay and connection reuse of net/http, the hold code after H41 (settled mark, held node and picture, re-evaluation at a reload, the `valid_until` rule), slot, cap and registry accounting, relay end and half close, SNI replay, secret masking, parity of dev.sh and dev.ps1, container posture of the examples
- Stacks with core checklist only: none
- Dynamic checks not run: shellcheck, actionlint, hadolint, kubectl and kustomize, pwsh (not installed). The standard gate (build, vet, race tests, coverage 99.7%, image, trivy, govulncheck) was not repeated: it passed on this commit's tree on 2026-12-23
- Limits: no real broker was used, so session counts, the reply to an ended session and the reply to a command above the account's access level are open; transparent mode is not built; the action SHAs were not compared with their version comments and no pipeline run was observed (no network); nothing was run on Windows; patches were checked with `git apply --check` only, not compiled or tested; severity of two findings was lowered and of one raised by the main session, each with the reason in the finding
