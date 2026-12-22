# Compose example

`compose.yaml` runs one solace-proxy with `config.yaml` (mode `ha`; other
shapes: `../examples/`). The same two files run unchanged on several hosts.

## Network reach

The proxy connects to:

- the SEMP port of every broker (`probes.semp.port`: 1943 with `https`, 8080
  with `http`), at `probe_host` when it is set, else at `host`;
- the client service ports its listeners name (`backend_port` and the
  overrides);
- the name servers, for name resolution.

Nothing else.

## Before the first start

1. Edit `config.yaml`. The published ports in `compose.yaml` must equal the
   listener ports. The file must be readable by uid 65532 (mode 0644).
2. Create the two secret files, one line each, holding the user name and the
   password of a read-only SEMP account. Compose reads the host files as they
   are and ignores `uid`, `gid` and `mode`, so they must be owned by 65532
   with mode 0400:

       sudo install -d -o root -g root -m 0755 secrets
       sudo install -o 65532 -g 65532 -m 0400 /dev/null secrets/semp-username
       sudo install -o 65532 -g 65532 -m 0400 /dev/null secrets/semp-password
       sudoedit secrets/semp-username
       sudoedit secrets/semp-password

   The directory belongs to root on purpose: `sudoedit` refuses a file in a
   directory the calling user can write. With rootless Docker, uid 65532 in
   the container is a subordinate uid on the host; own the files with that
   uid instead. The directory `secrets/` is ignored by git and by the image
   build.
3. Set the image, pinned by tag and digest, never `latest`, in a file `.env`
   beside `compose.yaml`:

       echo 'SOLACE_PROXY_IMAGE=ghcr.io/hafio/solace-proxy:<tag>@sha256:<digest>' > .env
       docker compose -f compose.yaml up -d

   Every compose command on this file (`up`, `kill`, `ps`, `down`) needs the
   value; Compose reads `.env` from this directory. An exported
   SOLACE_PROXY_IMAGE wins over the file. Where the Docker daemon needs root,
   run the compose commands with `sudo`; `.env` is read there too.

On a host where Docker runs with SELinux support, the bind-mounted config and
secret files need a label the container can read.

## Operating

- Reload after editing `config.yaml`:
  `docker compose -f compose.yaml kill -s HUP solace-proxy`. The file is
  mounted by itself, so edit it in place: an editor that replaces the file
  leaves the container on the old one until it is recreated. Then check the
  log for `reload accepted` or `reload rejected`.
- A new password of the SEMP account in use: new connections are refused while
  the proxy and the brokers disagree for more than about 18 s, so change the
  brokers and the secret file close together and reload at once (a rejected
  login backs off for up to 60 s; a reload ends that).
- Health: the container runs `solace-proxy healthcheck`, which asks `/readyz`.
  The admin port is not published; `/status` and `/metrics` are read as in
  "Reaching the admin endpoint" of `../../docs/deployment.md`.
- The memory limit, `GOMEMLIMIT`, CPU and descriptor figures are provisional
  until the capacity gates replace them.
