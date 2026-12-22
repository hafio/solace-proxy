# Podman quadlet example

`solace-proxy.container` and `solace-proxy.network` run one solace-proxy with
`config.yaml` (mode `ha`; other shapes: `../examples/`). The same three files
run unchanged on several hosts. Floor: Podman 5.0 or later. Prerequisites and
network reach: `../../docs/deployment.md`.

The commands below are run from this directory.

## Rootful

1. Install the three files into one directory. The config file must be
   readable by uid 65532 (mode 0644).

       sudo install -d -o root -g root -m 0755 /etc/containers/systemd/solace-proxy
       sudo install -o root -g root -m 0644 solace-proxy.container solace-proxy.network config.yaml /etc/containers/systemd/solace-proxy/

2. Set `Image=` to the release image, pinned by tag and digest, and edit the
   config. The `PublishPort=` lines must equal the listener ports.

       sudoedit /etc/containers/systemd/solace-proxy/solace-proxy.container
       sudoedit /etc/containers/systemd/solace-proxy/config.yaml

3. Create the two secrets: the user name and the password of a read-only SEMP
   account. The values are typed at the prompt of `read`, so they are on no
   command line and in no shell history (bash or zsh). Run the lines one at a
   time. The first `read` waits for the user name, the second (no echo) for
   the password; end each with Enter.

       sudo -v
       IFS= read -r SEMP_VALUE
       printf '%s' "$SEMP_VALUE" | sudo podman secret create solace-proxy-semp-username -
       IFS= read -rs SEMP_VALUE
       printf '%s' "$SEMP_VALUE" | sudo podman secret create solace-proxy-semp-password -
       unset SEMP_VALUE

4. Generate the units and start.

       sudo systemctl daemon-reload
       sudo systemctl start solace-proxy.service
       sudo systemctl status solace-proxy.service

   A generated unit cannot be enabled with `systemctl enable`; the
   `[Install]` section of the file starts it at boot.

## Rootless

Rootless Podman serves host ports of 1024 and above only, and is a
smaller-scale tier until it is measured. Run as the user that owns the
containers, without `sudo` except where shown.

1. Before the first start:
   - `sudo loginctl enable-linger "$USER"`, so the service runs without a
     login session;
   - the hard descriptor limit of the user's systemd manager must be at least
     262144. Check it there, not in the login shell, which can show another
     value: `systemd-run --user --pipe --wait sh -c 'ulimit -Hn'`. Where it is
     lower, raise it as root: the user's hard `nofile` in
     `/etc/security/limits.d/` when a limit is set there or in
     `limits.conf` (it wins over systemd), else a drop-in
     (`sudo systemctl edit user@.service`, `[Service]`, `LimitNOFILE=524288`)
     followed by `sudo systemctl daemon-reload`. Then restart the user manager
     with `sudo systemctl restart "user@$(id -u).service"` (this stops every
     service of that user) or reboot; with lingering on, a new login is not
     enough. Run the check again.
   - `journalctl --user` works only with a persistent journal. Where
     `/var/log/journal` does not exist: `sudo mkdir -p /var/log/journal`,
     `sudo systemd-tmpfiles --create --prefix /var/log/journal`,
     `sudo journalctl --flush`. Without it a rootless proxy that fails at
     start can leave no log that its user can read.
2. Install into the user's unit directory, then edit both files there.

       install -d -m 0755 ~/.config/containers/systemd/solace-proxy
       install -m 0644 solace-proxy.container solace-proxy.network config.yaml ~/.config/containers/systemd/solace-proxy/

3. Create the secrets as in step 3 above, with `podman secret create` in place
   of `sudo podman secret create` (and without `sudo -v`).
4. Start:

       systemctl --user daemon-reload
       systemctl --user start solace-proxy.service

With a rootless bridge network the proxy may see the address of the network's
port forwarder instead of the client's. Check the client address in the logs
before relying on `allow_sources` or `limits.max_per_source`.

## Operating

For rootless, use `systemctl --user`, `journalctl --user` and `podman` without
`sudo`.

- Logs: `sudo journalctl -u solace-proxy.service`. Rootless:
  `journalctl --user -u solace-proxy.service`. `podman logs solace-proxy` shows
  the log of a running container in both cases.
- Health: `sudo podman healthcheck run solace-proxy`. It asks `/readyz`; the
  admin port is not published; `/status` and `/metrics` are read as in
  "Reaching the admin endpoint" of `../../docs/deployment.md`.
- Reload after editing `config.yaml`:
  `sudo systemctl reload solace-proxy.service`. The file is mounted by itself,
  so edit it in place (`sudoedit` does). An editor or a tool that replaces the
  file leaves the container on the old one: restart the service instead.
  `sudoedit` refuses a file in a directory the calling user can write, so for
  rootless edit a copy and write it back into the same file:
  `cp config.new.yaml ~/.config/containers/systemd/solace-proxy/config.yaml`
  (no `--remove-destination`, no `mv`). `systemctl reload` succeeds even when
  the proxy refuses the new file, so then check the log for `reload accepted`
  or `reload rejected`; after a rejection the old config stays in force.
- A change of the unit file needs `sudo systemctl daemon-reload` and
  `sudo systemctl restart solace-proxy.service`.
- Longer `shutdown` values: raise `StopTimeout=` above the sum of the three
  and `TimeoutStopSec=` above `StopTimeout=`, then `daemon-reload` and
  `restart`. A reload alone keeps the old stop timeout of the running
  container.
- A new password: run `podman secret create --replace` in the same way, then
  restart the service. A running container keeps the old value. When it is the
  password of the account in use, new connections are refused from about 18 s
  after the brokers reject the old one until the restarted proxy has confirmed
  the active node (a rejected login backs off for up to 60 s), so change the
  brokers and restart close together, or move to a second account.
- Upgrade: pull the new image first, while the old proxy still serves:
  `sudo podman pull ghcr.io/hafio/solace-proxy:<tag>@sha256:<digest>`
  (rootless: without `sudo`, as the user that owns the containers). Only when
  that succeeds, set the same tag and digest in `Image=`, then `daemon-reload`
  and `restart`. A restart stops the proxy first: its connections are drained for
  up to `shutdown.drain_timeout` and then closed. With several hosts, upgrade
  one at a time.
