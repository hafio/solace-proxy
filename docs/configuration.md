# Configuration

solace-proxy reads one YAML file, strictly: an unknown key, a key written
twice and a value of the wrong shape are errors. There is no environment
expansion inside the file. Secrets are referenced by file path only. Every
key, default, range and reload behaviour is below; the design behind them is
`docs/plan/design.md` section 3. One example per deployment shape is in
`deploy/examples/`.

## Loading and checking

Loading is two steps. `config.Parse` does the strict decode, the defaults and
every rule without touching the file system. `config.ResolveFiles` reads the
credential files and the CA file. `run` and reload do both.

`config.Hash` is the SHA-256 of the bytes of the config file only, never of a
credential or CA file: `/status` shows it, and a hash that held a password
could be guessed offline. A reload re-reads every file the config names.

```
solace-proxy check-config --config /etc/solace-proxy/config.yaml
solace-proxy check-config --config /etc/solace-proxy/config.yaml --files
```

- Without `--files`, `check-config` does the first step. It succeeds on a
  file whose credential files do not exist (it may run where the secrets are
  not mounted), but it always requires the `probes.semp` block and both
  credential keys.
- With `--files` it also reads the credential files and the CA file; a
  missing or unreadable file fails.
- On success it prints, for the mode of the file, the requests asked of every
  node per round (`ha`: `show redundancy`; `dr`: `show redundancy` and
  `show message-vpn *`), the figures derived from the values in force, the
  named opt-ins in use and the warnings. At defaults the figures are: round
  close 2 s, a node that turns active confirmed in 3 to 6 s, a target that
  stops answering active leaves `ACTIVE` in 6 s, the hold and the kept VPN
  readings end 21 s after its last active answer, a conflict is refused 15 s
  after its declaration, warm-up 3 to 5 s.
- With `resolution.hold: 0s` it prints a notice: a silent target is refused
  from its verdict on, and a conflict from its declaration.
- It prints one notice for each `target` other than the default, with what a
  client meets on the broker there (see Target selectors). `run` and reload
  log the same notices at INFO at every load.
- It warns when `probes.fall * probes.interval + resolution.hold` exceeds
  120 s: that figure is how long a silent target stays dialled and how long a
  kept `Up` reading still counts toward `dr-conflict` after the other site is
  promoted. `run` and reload log the same warning at every load, and one
  warning for each named opt-in in use.
- Exit code 0: loaded; 1: the file or a rule failed (every problem is
  printed, one per line); 2: a bad command line.

### Error format

```
config: <path> <quoted value>: <rule>; <what to do>
```

for example `config: listeners[1].bind "0.0.0.0:443": port is below 1024;
bind 1024 or higher and publish 443 from the container runtime`. All problems
of a file are reported together. The value is quoted with Go's `%q`, so a
space or a control character prints visible and escaped. A value is echoed
only when it is safe to print (at most 64 bytes of letters, digits and
`. _ - : / * [ ]`, or a VPN name, escaped to ASCII); any other value prints as
`(value not shown)`. The two credential file keys never echo their value.
Secrets are never echoed: a secret file error names the path only.

## Deployment shapes

Four shapes are the complete list of valid topologies (design 2, H16). A
group that names a single broker is refused at load (H24): the proxy needs at
least two brokers to choose between. A `mode: ha` group of one node is
refused with `group "<name>" in mode ha names one broker; the proxy needs at
least two brokers to choose between; add the second node of the HA pair, or
use mode dr with two sites`.

| Shape | Mode | Sites and nodes | Example |
| --- | --- | --- | --- |
| HA only | `ha` | 1 site, 2 nodes | `config-ha.yaml` |
| DR only | `dr` | 2 sites, 1 node each | `config-dr-single.yaml` |
| HA with DR | `dr` | 2 sites, 2 nodes each | `config-dr.yaml` |
| HA with DR on one site only | `dr` | 2 sites, one with 2 nodes and one with 1 | `config-dr-mixed.yaml` |

A node name is unique in the whole group, across both sites, as a Solace
router name is (H42). A site is not named `active` or `standby`, the role
words of `target.site`. In `ha` mode the keys `vpns`, `vpn` and `sni` are
errors. In `dr` mode at least one VPN is declared under `vpns`, and each
listener has exactly one of `vpn`, `sni`, or a `target.site` that names a
site.

## Keys

Reload: "no" means a change is rejected and the restart-required message is
logged; "yes" means a reload applies it, as design 7 states. Defaults are the
value used when the key is absent or null. An empty string means "not set"
for `sites[].nodes[].probe_host`, `probes.tls.ca_file` and
`probes.tls.server_name`.

How values are written. The file is one YAML document of at most 1 MiB. A
duration is a number with a unit (`500ms`, `3s`, `2m`, `1h`); `0` is accepted
where the range starts at 0. A whole number is plain decimal: no `+`, no
leading zero. A switch is exactly `true` or `false`. A file path is absolute
and clean (no `..`, no doubled or trailing separator), at most 4096 bytes, of
letters, digits, `. _ - + @ , = :`, space and the separators only. Quote a
value that YAML would read as something else: a bind address, an SNI host that
starts with `*`, a VPN name such as `"null"` or `"~"`.

What the file may not hold. A null entry of a list (`allow_sources: [~]`, a
lone dash) and a null key (`~: x`) are refused with a line number: the YAML
decoder would drop them without a word, and `allow_sources: [~]` would then
read as the empty list, which allows every source. A null value is not set, so
the default applies. YAML anchors (`&name`), aliases (`*name`) and merge keys
(`<<`) are not accepted anywhere: write the value out. The config file is read
with a bound: it must be a regular file (not a directory, a pipe or a device)
of at most 1 MiB, and the read stops at that size, so `check-config`, `run`
and reload all refuse a larger file before it is in memory. When the decoder
drops part of the file (a key written twice, a value of the wrong shape), the
run reports that problem alone and checks the rest once it is fixed.

### Top level

| Key | Default | Range | Reload |
| --- | --- | --- | --- |
| `version` | required | `1` | no |
| `mode` | required | `ha` or `dr` | no |
| `group` | required | name, at most 48 characters; the label for logs and metrics | no |

A name is `[a-z0-9]([a-z0-9-]*[a-z0-9])?`, at most 48 characters, unique in
its scope.

### Sites and nodes

| Key | Default | Range | Reload |
| --- | --- | --- | --- |
| `sites[].name` | required | name, unique; not `active` or `standby` | yes (a changed node starts `UNKNOWN`) |
| `sites[].nodes[].name` | required | name, unique in the whole group | yes |
| `sites[].nodes[].host` | required | RFC 1123 host name or IP literal; the data-plane address | yes |
| `sites[].nodes[].probe_host` | empty (the `host` is used) | host name or IP literal | yes |

### Probes

| Key | Default | Range | Reload |
| --- | --- | --- | --- |
| `probes.interval` | `3s` | `2s` to `60s`; a round closes at its tick + interval - 1 s | yes (the ticker restarts) |
| `probes.rise` | `2` | `2` to `10` | yes |
| `probes.fall` | `2` | `1` to `10` | yes |
| `probes.dns_refresh` | `30s` | `5s` to `1h` | yes |
| `probes.semp.scheme` | `https` | `https` or `http`; `http` needs `allow_plaintext` | yes |
| `probes.semp.port` | `1943` with `https`, `8080` with `http` | `1` to `65535` | yes |
| `probes.semp.allow_plaintext` | `false` | `true` or `false`; a named opt-in, warned at every load | yes |
| `probes.semp.timeout` | `3s` | `1s` to `30s` and at most `2 * probes.interval - 1s` | yes (next request) |
| `probes.semp.username_file` | required | absolute path of the SEMP user name file | yes (re-read) |
| `probes.semp.password_file` | required | absolute path of the SEMP password file | yes (re-read) |
| `probes.tls.ca_file` | empty (system roots) | absolute path of a PEM bundle | yes (re-read) |
| `probes.tls.server_name` | empty (the probe host is verified) | host name only, no wildcard | yes |
| `probes.tls.insecure_skip_verify` | `false` | `true` or `false`; a named opt-in, warned at every load | yes |

SEMP v1 is the only signal the proxy has, so the `probes.semp` block with
`username_file` and `password_file` is required in every mode, `ha` included.
A config without it, or without either file key, is refused by load and by
`check-config`:

```
config: probes.semp.password_file (value not shown): required in every mode, SEMP v1 is the only signal; mount the password of the read-only SEMP user as a file and name its path here
```

Bounds, and why:

- `probes.interval` below `2s` is refused (a round closes at its tick +
  interval - 1 s, so a shorter interval leaves no round).
- `probes.rise` is at least 2: a node that turns active is confirmed only in
  a round after its first active answer, so a reply that reflects a state
  later than its request cannot put a dead node's last active answer and a
  new node's confirmation in one round. A `rise` of `1` is refused with
  `config: probes.rise "1": below 2 (a node must be confirmed in a round after
  its first active answer, scenarios.md 3.9); set 2 or more`.
- `probes.semp.timeout` is at most `2 * probes.interval - 1s`; a larger value
  is refused with an error that names both keys and both values, for example
  `config: probes.semp.timeout "5s": above 2 x probes.interval - 1s = 3s
  (probes.interval "2s"); set probes.semp.timeout to 3s or less, or
  probes.interval to 3s or more`. The `30s` maximum therefore needs an
  `interval` of `16s` or more.

The removed keys `probes.timeout`, `probes.ha_signal`,
`probes.health_check` (the whole block with the health-check port and its
paths), `probes.semp.enabled`, `resolution.dr_role_hold` and
`resolution.require_vpn_up` have no field. The strict parse refuses each as an
unknown key; delete it from the file.

### Resolution and transparent topology

| Key | Default | Range | Reload |
| --- | --- | --- | --- |
| `resolution.hold` | `15s` | `0s` to `10m` | yes |
| `transparent.topology` | `active-passive` | `active-passive` or `multi-active` | yes (validation only) |

`resolution.hold` is one key for two holds: the grace of a silent target (R14)
and the conflict hold (R30). `0s` turns both off. The figure
`probes.fall * probes.interval + resolution.hold` (21 s at defaults) is the
time a silent target stays dialled; above 120 s the config warns.

`transparent.topology` is instance-wide and used only with
`upstream_source: client` (design 6.7, E47). With `multi-active` every
listener with `upstream_source: client` needs a non-empty `allow_sources`:
the client networks of this instance, one address allowed. Otherwise the load
fails, for example `config: listeners[1].allow_sources []: required on a
transparent listener when transparent.topology is multi-active; list the
client networks of this instance, or set transparent.topology to
active-passive`. With `active-passive` nothing is required. With
`multi-active` and no listener on `upstream_source: client`, each successful
load (start or reload) logs one warning; an explicit `active-passive`, or the
key absent, never warns. A `multi-active` instance has its own client
networks, so its `allow_sources` differ from those of another instance: this
is the one exception to the rule that every replica of a group reads the same
file unchanged (H25). A change of the topology on reload only validates; no
socket or connection changes.

### VPNs (dr mode only)

| Key | Default | Range | Reload |
| --- | --- | --- | --- |
| `vpns[].name` | required | 1 to 32 printable ASCII characters (0x20 to 0x7E), not `*`, not `?`, no leading or trailing space; unique | yes |
| `vpns[].pinned_site` | empty (replicated) | a declared site | yes |

At most 64 VPNs are declared (the bound keeps the metric label sets small).

An inner space is allowed in a VPN name; a control character, a non-ASCII
letter (a zero-width character included), `*`, `?`, a leading or trailing space
and a name over 32 characters are each refused with an error that names the
key and the quoted value, for example `config: vpns[1].name "a*b": ...`. A VPN
name is never put into a request. A pinned VPN is not replicated: its
active site is always `pinned_site`.

### Listeners

| Key | Default | Range | Reload |
| --- | --- | --- | --- |
| `listeners[].name` | required | name, unique | yes |
| `listeners[].bind` | required | IP literal and port; port `1024` to `65535`; unique across listeners and `admin.bind` | yes (the bind address is the socket identity) |
| `listeners[].protocol` | required | `tcp`, `tcps`, `ws`, `wss`, `http` or `https` | yes |
| `listeners[].backend_port` | required | `1` to `65535` | yes |
| `listeners[].backend_port_overrides[]` | none | a port per node name; the key names a declared node | yes |
| `listeners[].vpn` | none | a declared VPN | yes |
| `listeners[].target.site` | `active` | `active`, `standby` or a declared site | yes |
| `listeners[].target.node` | `active` | `active` or `standby` | yes |
| `listeners[].max_connections` | `0` (no cap) | `0` or more | yes |
| `listeners[].allow_sources` | `[]` (all sources) | at most 256 CIDR prefixes or addresses | yes (new connections only) |
| `listeners[].upstream_source` | `proxy` | `proxy` or `client` | yes (new connections only) |

A config needs at least one listener, and at most 64 are allowed (a proxy
with no listener serves nothing, so it is refused at load). In `dr` mode a
listener has exactly one of `vpn`, `sni` or a `target.site` that names a site;
in `ha` mode it has neither `vpn` nor `sni`. Until transparent mode ships,
`upstream_source` accepts only `proxy`.

Binds. Every listener and the admin endpoint own one socket, and the sockets
are opened on the network `tcp` of Linux, so two binds that would open the same
socket are refused at load, in either order:

- the same address and port, or `0.0.0.0:P` next to `[::]:P` or
  `[::ffff:0.0.0.0]:P` (the wildcard of either family is one dual-stack
  socket), or an IPv4-mapped address next to its IPv4 address;
- a wildcard address (`0.0.0.0` or `::`) next to any other address on the same
  port, of either family (`0.0.0.0:P` next to `127.0.0.1:P` or `[::1]:P`): the
  operating system refuses the second socket. This includes `admin.bind`, which
  defaults to `0.0.0.0:9900`.

Two specific addresses on one port (`127.0.0.1:P` and `10.0.0.5:P`) are two
sockets and are accepted. The identity of a socket in a reload is the bind as
written: respelling a bind (`0.0.0.0:P` to `[::]:P`) is a removal plus an
addition of one socket, which a reload cannot do while the old socket is open,
so it needs a restart.

`allow_sources` entries are IPv4 or IPv6 CIDR prefixes, or single addresses
(taken as `/32` or `/128`), parsed into canonical prefixes. A prefix with host
bits set is a load error that prints the canonical form
(`config: listeners[0].allow_sources[2] "10.20.1.0/16": host bits set; write
10.20.0.0/16`); an IPv4-mapped IPv6 entry is refused with its IPv4 form as the
hint; an entry that repeats another after canonicalization (an address next to
its `/32` or `/128` form included) and more than 256 entries are refused. The
list is checked on the TCP peer address of each accepted connection, per
listener and not per SNI route; there is no deny list. Behind a NAT or a
load balancer the list sees the forwarder's address (design 6.2): it is the
last hop that is matched.

A listener with `upstream_source: client` refuses a wildcard `admin.bind`
(`0.0.0.0`, `::` or `::ffff:0.0.0.0`), because the transparent sets run on
host networking; the error names the fix, a loopback or a specific address.

### Target selectors

`target` says which broker of the group a route reaches. It stands on a
listener without an `sni` block, on an SNI route and on `sni.default`. This
text writes a selector as `site/node`; the default is `active/active`.

```
listeners:
  - name: orders-dr-monitor
    bind: "0.0.0.0:55556"
    protocol: tcp
    backend_port: 55555
    vpn: orders
    target: { site: standby, node: active }
  - name: site-b-semp
    bind: "0.0.0.0:8443"
    protocol: https
    backend_port: 1943
    target: { site: site-b }
```

- `site: active` and `site: standby` are the active and the standby site of
  the route's VPN, so they move with a DR switchover. In `ha` mode the one
  site is the active site. Both need a VPN that is up at one site: when the
  active site fails, a `site: standby` route is refused too; name the site to
  avoid that.
- `site: <name>` is one declared site for good. The route carries no `vpn`, and
  the state of the VPNs there is not checked: it follows the HA pair of that
  site and nothing else.
- `node: active` is the HA-active node of the site, `node: standby` the other
  node of the pair. Both move with an HA failover.

A route whose selector finds no broker at the moment resets new connections
with a reason, `standby-unavailable` for example. What a client meets on a
standby node or a standby site, and what to use the selectors for, is in
`docs/operations.md`, Role-targeted routes. Every selector other than the
default gives one notice at load that says it in short.

A selector that no broker of the group can ever serve is refused at load:

| Selector | Refused when |
| --- | --- |
| `site: standby` | the mode is `ha` (there is one site), or the VPN has a `pinned_site` (E30) |
| `site: active` or `site: standby` with `node: standby` | each site of the group has one node |
| `site: active` with `node: standby` | the VPN is pinned to a site with one node (E30) |
| `site: <name>` with `node: standby` | that site has one node |
| `site: <name>` | the listener, the SNI route or `sni.default` has a `vpn` as well |
| any `target` of a listener | the listener has an `sni` block |

The last row: a listener with `sni` has no target of its own, and its routes do
not inherit one. The key is refused also with the default written out: `config:
listeners[1].target "target": a listener with an sni block has no target of its
own, each of its routes has one; remove it and write target on each route and
on sni.default`.

In a group with two nodes at one site and one node at the other, a role
selector with `node: standby` loads. It is refused with `standby-unavailable`
while the site it selects is the one with one node; the notice names that site.

### SNI (listeners with `sni`)

`sni` is allowed on `tcps`, `wss` and `https` only, and in `dr` mode.

An `sni` block needs at least one route or an `sni.default`; with neither it
routes nothing and is refused at load.

| Key | Default | Range | Reload |
| --- | --- | --- | --- |
| `listeners[].sni.peek_timeout` | `5s` | `1s` to `30s` | yes |
| `listeners[].sni.no_sni` | `reject` | `reject` or `default` | yes |
| `listeners[].sni.unknown_sni` | `reject` | `reject` or `default` | yes |
| `listeners[].sni.default` | none | a declared site (the scalar form), or a block with `vpn` and `target` | yes |
| `listeners[].sni.default.vpn` | none | a declared VPN | yes |
| `listeners[].sni.default.target.site` | `active` | `active`, `standby` or a declared site | yes |
| `listeners[].sni.default.target.node` | `active` | `active` or `standby` | yes |
| `listeners[].sni.routes[].host` | required | DNS name, lower-cased at load, optional single leading `*.`; unique on the listener | yes |
| `listeners[].sni.routes[].vpn` | none | a declared VPN | yes |
| `listeners[].sni.routes[].target.site` | `active` | `active`, `standby` or a declared site | yes |
| `listeners[].sni.routes[].target.node` | `active` | `active` or `standby` | yes |

At most 256 routes per listener. A policy of `default` needs `sni.default`.
An SNI route and the SNI default each have exactly one of `vpn` or a
`target.site` that names a site; a `vpn` together with a named site is always
an error. `target` belongs on each route and on `sni.default`, never on the
listener beside `sni` (see Target selectors).

### Limits, keepalive, admin, log, reload, shutdown

| Key | Default | Range | Reload |
| --- | --- | --- | --- |
| `limits.max_connections` | `20000` | `1` to `1000000` | yes |
| `limits.max_peeks` | `1024` | `1` to `65536` | yes |
| `limits.max_dials_per_node` | `512` | `1` to `65536` | yes |
| `limits.max_per_source` | `0` (off) | `0` or more | yes |
| `limits.handshake_timeout` | `10s` | `1s` to `60s` | yes |
| `limits.dial_timeout` | `5s` | `1s` to `30s` and at most `limits.handshake_timeout` | yes |
| `limits.half_close_timeout` | `60s` | `1s` to `10m` | yes |
| `limits.fd_check` | `enforce` | `enforce` or `warn` | yes |
| `keepalive.client.idle` | `15s` | `1s` to `2h` | yes |
| `keepalive.client.interval` | `5s` | `1s` to `5m` | yes |
| `keepalive.client.count` | `3` | `1` to `20` | yes |
| `keepalive.upstream.idle` | `15s` | `1s` to `2h` | yes |
| `keepalive.upstream.interval` | `5s` | `1s` to `5m` | yes |
| `keepalive.upstream.count` | `3` | `1` to `20` | yes |
| `keepalive.user_timeout` | `10s` | a duration `1s` to `1h`, `auto` (idle + interval * count), or `0` (off) | yes |
| `admin.bind` | `0.0.0.0:9900` | IP literal and port `1024` to `65535`; unique | no |
| `admin.pprof` | `false` | `true` or `false`; only on a loopback `admin.bind` | no |
| `log.level` | `info` | `debug`, `info`, `warn` or `error` | yes |
| `log.connections` | `errors` | `off`, `errors` or `all` | yes |
| `reload.watch_interval` | `0s` (SIGHUP only) | `0s` or `1s` to `10m`; the watcher hashes the config file and the files it names and reloads on a change seen in two polls in a row | yes (the watcher turns on, off or to the new period) |
| `shutdown.pre_stop_delay` | `0s` | `0s` to `5m` | yes |
| `shutdown.drain_timeout` | `20s` | `0s` to `1h` | yes |
| `shutdown.close_spread` | `5s` | `0s` to `5m` | yes |

`limits.fd_check` compares the hard `RLIMIT_NOFILE` with `6 *
limits.max_connections + 1024` at start. Below it, `enforce` stops the start
with the figures and the places to raise the limit; `warn` logs it and goes
on. A limit that cannot be read is a warning in both modes. The same start
checks the ephemeral port range and the pipe limits and warns
(`docs/operations.md`, "Start, self-checks and stop").

## The same file on every host

The config is instance-agnostic (H25): every replica of a standard-mode group
reads the same file unchanged, on any host. Nothing in it names the instance
or the host it runs on, and no key may be added whose value must differ
between replicas. The one exception is a `multi-active` transparent instance,
whose `allow_sources` list the client networks of that instance.
