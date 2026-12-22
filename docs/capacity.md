# Capacity

How much one instance is sized for, how many instances a load needs, and how
to run the load gates L1 to L8 with `tools/loadgen` against fake brokers.
The design is `docs/plan/design.md` section 14.

**Nothing on this page has been measured.** Every memory figure and every
default-instance size is provisional until the load gates have run; the
results table at the end is empty. The same holds for the shipped examples.

## Budgets

Per proxied connection (estimates, not measured):

| Resource | Cost | at 20,000 | at 50,000 |
| --- | --- | --- | --- |
| File descriptors (splice both ways) | 6 | 120,000 | 300,000 |
| Goroutines | 2 | 40,000 | 100,000 |
| Go memory (stacks, table) | 8 to 20 KiB | 160 to 400 MiB | 0.4 to 1.0 GiB |
| Go memory if splice falls back to buffers | 64 KiB more | 1.25 GiB more | 3 GiB more |
| Kernel sockets and pipes, idle | 7 to 10 KiB | 140 to 200 MiB | 350 to 500 MiB |
| Kernel socket buffers under throughput | grows per busy socket | not measured | not measured |
| Source ports toward one broker `ip:port` | 1 live, plus 60 s in TIME_WAIT after each close the client started | see below | over the range |
| Conntrack entries on a NAT host | about 2 | 40,000 | 100,000 |

**Source ports (standard mode).** When a client closes cleanly, the proxy
sends the first FIN upstream and keeps that port in TIME_WAIT for 60 s. Keep
`live + 60 s * clean-close rate` under the range (28,232 ports by default).
A cap of 20,000 leaves room for about 135 clean closes per second, or one
burst of 8,000. A larger burst followed by reconnects to the same node gives
`port-exhausted` dial errors until entries expire; clients retry. The opt-ins
`net.ipv4.ip_local_port_range` and `net.ipv4.tcp_tw_reuse=1` are the
operator's; no shipped example sets them. Transparent mode has another
budget (design 14) and is not covered here.

**Default instance (standard mode; provisional).** Cap 20,000
(`limits.max_connections`); hard nofile 262,144; memory limit 1.5 GiB with
`GOMEMLIMIT=900MiB`; 2 CPUs. It is sized for working splice. Where the pipe
probe warns of the buffer fallback, lower the cap to about 8,000 or raise
the memory limit to 3 GiB with `GOMEMLIMIT` to match.

## Sizing rule

With N instances and a peak of P connections, one instance down must still
fit:

    P / (N - 1) <= cap

For 50,000 at cap 20,000 that is N = 4: 12,500 each, and 16,667 each with
one down. Each instance needs its own source address toward the brokers
(separate hosts or nodes, or routed pod addresses). Several instances behind
one host's masquerade address share one port range and count as one instance
for this rule. A PodDisruptionBudget allows one instance down.

## Replicas (standard mode)

N replicas are N copies of one container and one config file: every replica
reads the same file unchanged, on every host. Replicas are stateless and all
active: no shared state, no leader, no coordination. Each polls the brokers
itself and decides alone. That implies:

- Two replicas can disagree for a short time during a failover. Each confirms
  the new node 3 to 6 s after it takes over when SEMP answers fast, and the
  two differ by at most one probe interval (3 s at the defaults; derived,
  not measured). A replica whose SEMP is unreadable keeps its held target
  until 18 to 21 s after the fault and then refuses on its own, so it
  disagrees longer. A client in that window reaches the old node or the new
  one and retries. No connection is split, and established connections are
  untouched. During a conflict each replica holds from its own declaration,
  so refusals start up to one interval apart; a replica that starts during a
  conflict refuses at once while the others hold, for up to `hold`.
- Spreading clients over the replicas is outside the proxy: a VIP, a DNS name
  with several addresses, an external load balancer or a Kubernetes Service.
  The proxy does not balance, does not know its peers and cannot move a
  client. Readiness does not depend on the brokers.
- Replicas on different hosts have their own source address and port budget.
  Replicas on one host behind the container bridge share the host's address
  and therefore one budget (derived, not measured): their caps add up against
  one range. The Kubernetes form requires anti-affinity across nodes.
- Transparent mode has no such rule: its instances do not share one config or
  one client network.

L9 belongs to transparent mode and is not part of this page's runs.

## Host prerequisites

Proxy hosts (measure them as shipped; do not widen the port range there):

- the fd limit the runtime grants (hard nofile 262,144 in the Compose
  example);
- on a NAT host, `net.netfilter.nf_conntrack_max` above twice the connection
  count, with room to spare;
- for rootless Podman, the user's hard nofile and the pasta flow ceiling.

Load-generator host (Linux):

- `ulimit -n` above the number of connections plus 100 in the shell that
  starts `loadgen` (for 50,000: `ulimit -n 100000`);
- source ports: with `-source-addr`, `loadgen` chooses the port at connect
  time, so **each source address has one port range toward each target
  address and port**: about 28,000 (Linux default 32768-60999) to 64,000
  (`sysctl -w net.ipv4.ip_local_port_range="1024 65535"`) connections,
  depending on the host's range. TIME_WAIT counts against it: after a close
  that `loadgen` started with FIN, the port is taken for 60 s. A reset frees
  it at once. Without `-source-addr` the kernel picks the address;
- extra source addresses are added to the interface, for example
  `ip addr add 192.0.2.21/24 dev eth0`;
- memory: `loadgen` holds three goroutines and two buffers of `-msg-size`
  per connection, more with `-tls`.

Broker host: the four addresses below on one interface, and in the shell
that starts `fakebroker` `ulimit -n` above 3 times the number of connections
plus 100 for `mode=echo` (the echo splices and holds one pipe, two
descriptors, per connection: 60,100 for 20,000 and 150,100 for 50,000), and
above the number of connections plus 100 for `mode=announce`.
`ulimit -n 200000` covers every gate.

## The tool

Build on any machine with the Go toolchain of `go.mod` and copy the binaries:

    CGO_ENABLED=0 go build -o loadgen ./tools/loadgen
    CGO_ENABLED=0 go build -o fakebroker ./tools/fakebroker

`loadgen -h` lists every flag. It writes `PREFIX.json` and `PREFIX.md`
(`-out PREFIX`, an absolute path) at the end of `-duration` or on Ctrl-C, and
`PREFIX.csv`, one line per `-metrics` sample, as it goes. A second Ctrl-C
kills it without a report.

Exit codes: 0 the run worked, whatever it measured; 1 it did not (it could
not start or write the report, or no connection was ever established); 2 bad
command line; 3 only with `-fail-on-unexpected-close`, when an established
connection was closed by the far side. **The exit code does not judge a
gate**: read the figures named under each gate.

How it counts:

- A connection is **established** when its first byte arrives (`-expect
  echo`), the node line arrives (`announce`), it has lasted `-settle`
  (`none`), or, with `-tls` and not `announce`, the handshake ends.
- A reset before that is `proxy-refused`: the proxy refuses by accepting and
  then resetting, a failed dial to the node included. A clean end before it
  is `closed-early`. A backend that resets before its first byte looks the
  same as a refusal.
- An established connection that ends without `loadgen` ending it is an
  **unexpected close** (`lost-reset`, `lost-eof`, `lost-timeout`,
  `lost-other`). A stalled connection that is ended counts as `cut` instead.
- A failed or lost connection is opened again after `-retry-delay`, on the
  targets in turn. One closed by churn is opened again at once, and one closed
  by the storm after its share of `-storm-spread`, both on the same target.
- `connections.silent_at_end` (with `-expect echo` and `-msg-interval` above
  0) counts the open connections, stalled ones apart, whose last echo at the
  end of the run is older than two intervals plus 5 s. `messages` holds the
  messages `sent` and `echoed`, and `per_second`, the echoed ones over the
  run's `seconds`.
- `connections.first_error_text` holds the first error text of each kind.
- `latency.connect` is the TCP handshake with the proxy host, which completes
  before the proxy accepts or dials the node. `latency.establish` runs from
  the start of the dial until the connection counts as established, so with
  `-expect none` it includes `-settle`.
- The error kinds `fd-limit`, `unreachable`, `connect-timeout` and
  `lost-timeout` are exact on Linux; on Windows such errors are counted as
  `connect-other` or `lost-other`.
- Latencies are histograms: the bucket rule is in every report.
- The proxy's figures are the peaks of the samples, so a spike between two
  samples is missed. `memory_bytes` is the resident memory of the process; it
  does not include kernel socket memory, which counts against the
  container's limit. Read the container's figure too (The gates, below).
- With `-metrics`, the run does not start unless every endpoint gives a first
  sample. A restart of a proxy during the run is counted in `restarts`. A step
  of the proxy host's clock by more than 2 s is counted as a restart too; the
  `docker inspect` command of L2a decides.
- An endpoint that does not answer stretches the sample round of all
  endpoints to 5 s.

## Topology

| Role | Addresses (examples) | Runs |
| --- | --- | --- |
| load generator | 192.0.2.20 to 192.0.2.23 | `loadgen` |
| proxies | 192.0.2.10 (L1 to L4, L6 to L8); 192.0.2.10 to .13 (L5) | the Compose example, `deploy/compose/` |
| brokers | 198.51.100.11, .12 (site a), .21, .22 (site b) | `fakebroker` |

Load generator, proxies and fake brokers are on separate hosts. SEMP is plain
HTTP here, a load-test exception that is never used with a real broker.

### Fake brokers (broker host)

For L1, L2, L5, L6 and L7 (echo; `MODE=echo`) and L3 (`MODE=announce`):

    MODE=echo
    ./fakebroker -control 127.0.0.1:9100 \
      -node "a1=198.51.100.11:8080,role=Primary" \
      -node "a2=198.51.100.12:8080,role=Backup,activity=Mate Active" \
      -backend "a1=198.51.100.11:55555,mode=$MODE" \
      -backend "a2=198.51.100.12:55555,mode=$MODE"

L4 adds a second port to the same command:

      -backend "a1-alt=198.51.100.11:55556,mode=echo" \
      -backend "a2-alt=198.51.100.12:55556,mode=echo"

### Proxy (each proxy host)

`config.yaml` for L1 to L7 (the same file on all four hosts for L5):

    version: 1
    mode: ha
    group: load
    sites:
      - name: site-a
        nodes:
          - name: a1
            host: 198.51.100.11
          - name: a2
            host: 198.51.100.12
    probes:
      semp:
        scheme: http
        allow_plaintext: true        # load test only
        username_file: /run/secrets/semp-username
        password_file: /run/secrets/semp-password
    listeners:
      - name: smf
        bind: "0.0.0.0:55555"
        protocol: tcp
        backend_port: 55555
    shutdown:
      pre_stop_delay: 0s
      drain_timeout: 20s
      close_spread: 5s
    admin:
      bind: "0.0.0.0:9900"

Set `SOLACE_PROXY_IMAGE` to the build under test, as `deploy/compose/README.md`
says. The fake brokers check no password, but the two secret files must exist
(`deploy/compose/README.md`). The Compose example does not publish the admin
port; for the test, `override.yaml` publishes it on the proxy host's test
address (192.0.2.11 and so on for the others), and 55556 for L4:

    services:
      solace-proxy:
        ports:
          - "192.0.2.10:9900:9900"
          - "55556:55556"

    docker compose -f compose.yaml -f override.yaml up -d

## The gates

Run each on the load-generator host, with the fake brokers and the proxy up.
Keep `PREFIX.*` and the proxy log (`docker compose logs`). On the proxy host,
while the run goes on, record the container's memory (`sleep 5` instead of
`sleep 60` for the runs under an hour; `GATE` is the gate's name):

    while sleep 60; do echo "$(date -u +%FT%TZ) $(docker stats --no-stream --format '{{.MemUsage}}' $(docker compose -f compose.yaml -f override.yaml ps -q solace-proxy))"; done >> /var/tmp/GATE-container.txt

Before the container is stopped, read its peak:

    cat /sys/fs/cgroup/system.slice/docker-$(docker compose -f compose.yaml -f override.yaml ps -q solace-proxy).scope/memory.peak

(cgroup v2, systemd driver, kernel 5.19 or later; it counts from the
container's start, so each gate starts a fresh one). `Peak memory` in the
results table is this figure.

For every run with `-metrics`, first check each entry of `proxies`: `samples`
is above 0, `failed_samples` is 0 and `config_hash` is not empty. Otherwise
the proxy's figures were not measured (`last_error` says why) and the run is
repeated. In L5 the stopped instance has failed samples after the stop: its
last line in `l5.csv` must not be earlier than one `-sample-interval` before
the stop.

Start each gate from a fresh proxy and wait 60 s after
the previous one, so that TIME_WAIT has emptied. The ramp, the durations
that design 14 does not give, the message rates and the connection counts of
L3, L4, L7 and L8 are provisional choices.

    R=/var/tmp/gates        # mkdir -p $R
    P=192.0.2.10

### L1: one instance, 20,000 connections for 30 minutes

    ./loadgen -target $P:55555 -source-addr 192.0.2.20 -connections 20000 \
      -ramp 500 -msg-size 256 -msg-interval 10s -duration 31m \
      -metrics $P:9900 -out $R/l1

Pass: `unexpected_closes_total` 0, `open_at_end` 20000 and `silent_at_end` 0;
`proxies[0].restarts` 0, its `dial_errors` all 0 and no "too many open files"
in its log; the container's memory under the limit; `open_fds` peak at most
`6 * 20000 + 1024` = 121,024.

### L2a: reconnect storm, reset

    ./loadgen -target $P:55555 -source-addr 192.0.2.20 -connections 20000 \
      -ramp 500 -storm-at 5m -storm-close reset -storm-spread 60s \
      -duration 10m -metrics $P:9900 -out $R/l2a

Pass: `storm.recovered_seconds` is not null and at most 120; `open_at_end` is
20000; `unexpected_closes_total` is 0; `open_fds` peak under the limit; the
proxy did not restart: `proxies[0].restarts` is 0, and

    docker inspect -f '{{.RestartCount}} {{.State.StartedAt}}' $(docker compose -f compose.yaml -f override.yaml ps -q solace-proxy)

shows 0 restarts and a start before the run. After a restart the proxy's
counter figures of the report are not valid.

### L2b: reconnect storm, clean close

Two source addresses, because the clean close leaves 20,000 ports of the
load host in TIME_WAIT.

    ./loadgen -target $P:55555 -source-addr 192.0.2.20 -source-addr 192.0.2.21 \
      -connections 20000 -ramp 500 -storm-at 5m -storm-close fin \
      -storm-spread 60s -duration 10m -metrics $P:9900 \
      -sample-interval 1s -out $R/l2b

Pass: `storm.recovered_seconds` at most 180; `unexpected_closes_total` is 0;
no crash: `proxies[0].restarts` is 0, and the `docker inspect` command of L2a
shows 0 restarts and a start before the run (after a restart the proxy's
counter figures of the report are not valid). `port-exhausted` in the proxy's
`dial_errors` is expected: record the count. The tool sees those as
`proxy-refused`.

### L3: failover under load

Fake brokers with `MODE=announce`. Churn opens 100 new connections a second,
each of which names the node it reached; they are opened every 100 ms, so the
two node times are exact to about 0.1 s. A second run beside it holds its
connections and churns none. Start both before the move:

    ./loadgen -target $P:55555 -source-addr 192.0.2.21 -connections 1000 \
      -expect announce -duration 3m -out $R/l3-hold &
    ./loadgen -target $P:55555 -source-addr 192.0.2.20 -connections 1000 \
      -expect announce -churn 600 -duration 3m -metrics $P:9900 \
      -sample-interval 1s -out $R/l3

After about a minute, on the broker host, move activity from a1 to a2 and
note the time:

    ctl() { curl -sS -H 'Content-Type: application/json' -d "$1" http://127.0.0.1:9100/control; }
    ctl '{"node":"a1","activity":"Mate Active"}'
    date -u +%Y-%m-%dT%H:%M:%S.%3NZ
    ctl '{"node":"a2","activity":"Local Active"}'

Pass (design 14): new connections reach the new node within `rise *
interval` of the move (6 s at defaults, TM1) plus the round's publication
lag (TM8, up to 2 s), and established connections are untouched. Read in
`l3`: `nodes.a2.first_established_at` minus the noted time is at most 8 s;
`nodes.a1.last_established_at` is at most 8 s after it too;
`nodes.a2.last_established_at` is within 2 s of `ended_at`; `open_at_end` is
at least 900 (one churn share may be reopening); `unexpected_closes_total` is
0; `proxies[0].restarts` is 0; every count in `errors` is 0 (a
`proxy-refused` above 0 means that a probe round fell between the two control
calls: repeat the run). In `l3-hold`: `open_at_end` 1000,
`unexpected_closes_total` 0, and `nodes` holds only a1. The hosts' clocks
must agree (NTP). The fake broker moves activity, so this does not measure
how long a real takeover takes.

### L4: reload under load

Fake brokers with the two extra backends.

    ./loadgen -target $P:55555 -source-addr 192.0.2.20 -connections 5000 \
      -churn 60 -duration 5m -metrics $P:9900 -out $R/l4

After about a minute, on the proxy host, edit `config.yaml` in place: change
the route (`backend_port: 55556` on `smf`) and add a listener:

      - name: smf-new
        bind: "0.0.0.0:55556"
        protocol: tcp
        backend_port: 55555

    docker compose -f compose.yaml -f override.yaml kill -s HUP solace-proxy

Then check the new listener from the load host:

    ./loadgen -target $P:55556 -source-addr 192.0.2.21 -connections 100 \
      -duration 30s -out $R/l4-new

Pass: the reload is accepted (`reload.result` in `/status`); no established
connection closes (`unexpected_closes_total` 0 in `l4`); in `l4` every count
in `errors` is 0 and `open_at_end` is at least 4950 (one churn share may be
reopening); `proxies[0].restarts` is 0; `l4-new` establishes 100 with no
error.

### L5: 50,000 across four instances, then one stopped

The four proxy hosts run the same `compose.yaml` and the same `config.yaml`
(check with `sha256sum config.yaml`); `override.yaml` names each host's own
address. On each of 192.0.2.10 to .13:

    docker compose -f compose.yaml -f override.yaml up -d

On the load host:

    ulimit -n 100000
    ./loadgen -target 192.0.2.10:55555 -target 192.0.2.11:55555 \
      -target 192.0.2.12:55555 -target 192.0.2.13:55555 \
      -source-addr 192.0.2.20 -source-addr 192.0.2.21 \
      -connections 50000 -ramp 1000 -msg-size 256 -msg-interval 10s \
      -duration 40m \
      -metrics 192.0.2.10:9900 -metrics 192.0.2.11:9900 \
      -metrics 192.0.2.12:9900 -metrics 192.0.2.13:9900 -out $R/l5

After 30 minutes, note the time and, on 192.0.2.13:

    docker compose -f compose.yaml -f override.yaml stop solace-proxy

Pass: as L1 for each instance until the stop (`first_unexpected_close_at` is
not before it); `restarts` 0 and `config_hash` equal for all four
`proxies`; after the stop `open_at_end` is 50000, each remaining instance's `connections_open` peak
stays under 20,000 and its rejects hold no `cap-global`. Unexpected closes
after the stop are the drained connections of the stopped instance (about
12,500).

### L6: soak with churn

    ./loadgen -target $P:55555 -source-addr 192.0.2.20 -connections 20000 \
      -ramp 500 -churn 1 -duration 24h -metrics $P:9900 \
      -sample-interval 60s -out $R/l6

Pass: no growth trend in `open_fds` or `memory_bytes` over `l6.csv`, or in
the container's figure over `/var/tmp/l6-container.txt`; no unexpected close;
`silent_at_end` 0; `proxies[0].restarts` 0.

### L7: throughput, stalled consumers, a vanished peer

Sustained rate with 20 consumers that stop reading. This is 200,000 messages
a second, about 1.7 Gbit/s each way at the load and broker hosts and twice
that at a proxy with one interface: use 10 Gbit/s links.

    ./loadgen -target $P:55555 -source-addr 192.0.2.20 -connections 2000 \
      -msg-size 1024 -msg-interval 10ms -stall 20 -stall-after 60s \
      -duration 10m -metrics $P:9900 -sample-interval 1s -out $R/l7

Pass: memory under the limit; `stall.cut` 20 and nothing else closes
(`unexpected_closes_total` 0); `silent_at_end` 0; `proxies[0].restarts` 0;
`latency.echo.count` divided by `seconds` is at least 190,000 (record
`messages.per_second`, the same figure, against 200,000). Below that the rate
was not reached: find the bottleneck, or lower `-connections` or raise
`-msg-interval`, and record the rate that was reached with the result. A
stalled consumer is cut at `user_timeout` (10 s), not earlier.
`stall.stall_to_cut` runs from the moment the tool stops reading, which is
before the window closes, so it is above the time the proxy saw: `min_ms` under 10000 fails the
gate. `max_ms` is expected under 20000: the time to fill the buffers, the
10 s, and the wait for the tool's next segment. Above that, the time of the
cut taken on the proxy host (below) decides: more than 12 s after the first
zero window fails the gate.

For the exact time, capture on the proxy host (one clock):

    tcpdump -ni eth0 -w /var/tmp/l7.pcap 'tcp port 55555 and (tcp[14:2] == 0 or tcp[tcpflags] & tcp-rst != 0)'

Take the time from the first zero window that a stalled client sends to the
reset that the proxy sends to the broker on the same connection's upstream
leg. The kernel sends nothing to the client when the timeout fires, so the
reset the client gets answers its next segment and can be seconds later: do
not use it. Set `log.connections: all` for this run; the close line (reason
`error`) names the client address and the upstream local address and pairs the
two legs. The logged upstream address is the container's; in the capture on
eth0 it is the host's address, normally with the same port, so match the port.

An idle peer that vanishes (U21): a run of its own from another source
address, whose packets the load host then drops.

    ./loadgen -target $P:55555 -source-addr 192.0.2.23 -connections 10 \
      -msg-interval 0 -duration 5m -metrics $P:9900 -sample-interval 1s \
      -out $R/l7-idle

After the 10 are open, as root on the load host:

    date -u +%Y-%m-%dT%H:%M:%S.%3NZ
    nft add table inet loadtest
    nft 'add chain inet loadtest lt_out { type filter hook output priority 0; }'
    nft add rule inet loadtest lt_out ip saddr 192.0.2.23 drop
    # when done
    nft delete table inet loadtest

The sampler's requests leave from the host's own address, not from .23, so
`l7-idle.csv` shows when `connections_open` falls. Pass: within 30 s; record
the time.

### L8: blackholed node

The fake brokers in DR form, two VPNs active at different sites:

    ./fakebroker -control 127.0.0.1:9100 \
      -node "a1=198.51.100.11:8080,role=Primary,vpn=red:Up,vpn=blue:Standby" \
      -node "a2=198.51.100.12:8080,role=Backup,activity=Mate Active,vpn=red:Up,vpn=blue:Standby" \
      -node "b1=198.51.100.21:8080,role=Primary,vpn=red:Standby,vpn=blue:Up" \
      -node "b2=198.51.100.22:8080,role=Backup,activity=Mate Active,vpn=red:Standby,vpn=blue:Up" \
      -backend "a1=198.51.100.11:55555" -backend "a2=198.51.100.12:55555" \
      -backend "b1=198.51.100.21:55555" -backend "b2=198.51.100.22:55555"

In the proxy's `config.yaml` set `mode: dr`, add the second site and the VPNs,
and replace the listeners (then restart it):

    mode: dr
    sites:
      - name: site-a
        nodes:
          - {name: a1, host: 198.51.100.11}
          - {name: a2, host: 198.51.100.12}
      - name: site-b
        nodes:
          - {name: b1, host: 198.51.100.21}
          - {name: b2, host: 198.51.100.22}
    vpns:
      - name: red
      - name: blue
    listeners:
      - {name: red, bind: "0.0.0.0:55555", protocol: tcp, backend_port: 55555, vpn: red}
      - {name: blue, bind: "0.0.0.0:55556", protocol: tcp, backend_port: 55555, vpn: blue}

On the broker host, as root, drop the data packets to VPN blue's target (SEMP
still answers, so the node stays selected):

    nft add table inet loadtest
    nft 'add chain inet loadtest lt_in { type filter hook input priority 0; }'
    nft add rule inet loadtest lt_in ip daddr 198.51.100.21 tcp dport 55555 drop

On the load host, both at once:

    ./loadgen -target $P:55556 -source-addr 192.0.2.21 -connections 2000 \
      -duration 5m -out $R/l8-blue &
    ./loadgen -target $P:55555 -source-addr 192.0.2.20 -connections 2000 \
      -duration 5m -metrics $P:9900 -out $R/l8-red

Then `nft delete table inet loadtest`. Pass: `l8-red` has no error and no
unexpected close. `l8-blue` is expected to show `proxy-refused` only and to
exit 1, having established nothing.

## Results

**Not measured.** The table is filled from the result files of the load gate
run.

| Gate | Date | Result | Peak fds | Peak goroutines | Peak memory | Notes |
| --- | --- | --- | --- | --- | --- | --- |
| L1 | | not measured | | | | |
| L2a | | not measured | | | | |
| L2b | | not measured | | | | |
| L3 | | not measured | | | | |
| L4 | | not measured | | | | |
| L5 | | not measured | | | | |
| L6 | | not measured | | | | |
| L7 | | not measured | | | | |
| L8 | | not measured | | | | |
