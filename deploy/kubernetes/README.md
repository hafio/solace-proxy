# Kubernetes example

A Deployment of three replicas that all read one ConfigMap, a ClusterIP
Service with the listener ports, a PodDisruptionBudget and a NetworkPolicy.
Mode `ha`; other shapes: `../examples/`. Floor: Kubernetes 1.25 or later.
Prerequisites and network reach: `../../docs/deployment.md`.

At least three schedulable nodes are needed: each replica takes its own node.

The commands below are run from this directory; the namespace name is an
example.

## Before the first apply

1. Edit `config.yaml`. Its listener ports and the admin port must equal those
   of `deployment.yaml`, `service.yaml` and `networkpolicy.yaml`. Check it with
   the release image before every apply:
   `docker run --rm -v "$PWD/config.yaml:/etc/solace-proxy/config.yaml:ro" <image> check-config --config /etc/solace-proxy/config.yaml`
   (or `podman run`; on an SELinux host mount with `:ro,Z`; the file must be
   readable by uid 65532).
2. Set `image:` in `deployment.yaml` to the release image, pinned by tag and
   digest.
3. In `networkpolicy.yaml`, name the monitoring namespace.
4. Create the namespace and the Secret. The values are typed at the prompt of
   `read`, so they are on no command line and in no shell history (bash or
   zsh). Run the lines one at a time. The first `read` waits for the user name,
   the second (no echo) for the password; end each with Enter.

       kubectl create namespace solace-proxy
       d=$(mktemp -d)
       IFS= read -r SEMP_VALUE
       printf '%s' "$SEMP_VALUE" > "$d/semp-username"
       IFS= read -rs SEMP_VALUE
       printf '%s' "$SEMP_VALUE" > "$d/semp-password"
       unset SEMP_VALUE
       kubectl -n solace-proxy create secret generic solace-proxy-semp --from-file="$d/semp-username" --from-file="$d/semp-password"
       rm -r "$d"

   With a private CA, add its bundle to the same Secret: append
   `--from-file=semp-ca.pem=<path of the PEM bundle>` to the command and set
   `probes.tls.ca_file: /run/secrets/semp-ca.pem` in `config.yaml`.

   `secret.example.yaml` shows the shape of the Secret; it is not applied.

## Apply

    kubectl -n solace-proxy apply -k .
    kubectl -n solace-proxy rollout status deployment/solace-proxy

Clients connect to `solace-proxy.solace-proxy.svc`. Access from outside the
cluster (a LoadBalancer Service, for example) is the operator's to add. With
the default `externalTrafficPolicy` (`Cluster`) of a LoadBalancer or NodePort
Service the proxy sees a node's address instead of the client's;
`externalTrafficPolicy: Local` keeps the client's. Check the client address in
the logs before relying on `allow_sources` or `limits.max_per_source`. With
`Local`, `shutdown.pre_stop_delay` must cover the time the external load
balancer's health check needs to drop a node, and
`terminationGracePeriodSeconds` must stay above the sum of the three
`shutdown` values.

## Operating

- Reload: edit `config.yaml` and apply again. The kubelet updates the mounted
  file after a delay (typically up to a minute or two), then the proxy reloads
  within about two polls of `reload.watch_interval` (10 s). The pods change at
  different moments. Check the `reload` field of `/status`, or the log line
  `reload accepted` or `reload rejected`. After `reload rejected` the pods keep
  the old configuration, but the ConfigMap holds the rejected file and a pod
  that starts reads it and exits: correct or restore `config.yaml` and apply
  again at once. `kubectl rollout undo` does not bring an older config back.
- The log of every pod:
  `kubectl -n solace-proxy logs -l app.kubernetes.io/name=solace-proxy --prefix --tail=50`.
  `/status` of one pod:
  `kubectl -n solace-proxy port-forward pod/<name> 9900:9900`, then
  `http://127.0.0.1:9900/status` on the same machine. More:
  "Reaching the admin endpoint" of `../../docs/deployment.md`.
- `mode` and `group` are not reloadable: after such a change run
  `kubectl -n solace-proxy rollout restart deployment/solace-proxy`. Keep
  `admin.bind` on the wildcard address: the probes ask the pod's address.
  Another admin port needs the same number in `config.yaml`, in the
  containerPort `admin` of `deployment.yaml` and in `networkpolicy.yaml`;
  apply, then run the same restart. `admin.pprof` cannot be used in this set,
  because it needs a loopback `admin.bind`.
- A new password. Without a gap: create a second read-only SEMP account on
  every broker, put its user name and password into the Secret with the command
  below (both files change together), wait until every pod logs
  `reload accepted` with trigger `watch` and none logs
  `semp credentials rejected`, then remove the old account. Changing the
  password of the account in use refuses new connections (`signal-lost`) from
  about 18 s after the brokers reject it until the pods have the new file and
  have confirmed the active node; if the Secret is changed before the brokers,
  for up to 60 s plus 3 to 6 s after the broker change. Established connections
  stay. Write the two files as in step 4 (a new `mktemp -d`) and remove the
  directory afterwards. The command replaces the whole Secret: name every key
  it holds. A key that is left out is deleted, and a pod that starts without
  the file of `probes.tls.ca_file` exits. With a CA bundle append
  `--from-file=semp-ca.pem=<path of the PEM bundle>` here as well.

      kubectl -n solace-proxy create secret generic solace-proxy-semp --from-file="$d/semp-username" --from-file="$d/semp-password" --dry-run=client -o yaml | kubectl -n solace-proxy replace -f -

- Upgrade: set the new tag and digest and apply. One pod at a time is
  replaced; its connections are drained, then closed, and the clients
  reconnect.
