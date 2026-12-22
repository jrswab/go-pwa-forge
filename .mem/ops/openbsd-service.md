# OpenBSD service

The production target is OpenBSD. `scripts/init_obsd.sh` installs the rc.d script `scripts/appd` as `/etc/rc.d/appd`, `chmod 755`, and enables it with `rcctl enable appd`. The script runs `/var/www/server` with working directory `/var/www` (`daemon_execdir`), `daemon_flags="-addr 127.0.0.1:8080"`, and `rc_bg=YES`, `rc_reload=NO`, `rc_restart=YES`.

## Privilege drop and listen address

The service runs unprivileged as `www`. `scripts/appd` sets `daemon_user=www` before sourcing `/etc/rc.d/rc.subr` and before `rc_cmd $1`, with no later reassignment, and defines no custom `rc_start`; rc.subr's default `rc_start` calls `rc_exec`, which launches the daemon under `daemon_user` with `daemon_execdir` as cwd.

OpenBSD refuses non-root binds below port 1024, so the `www`-run daemon cannot bind `:80`. `daemon_flags` passes `-addr 127.0.0.1:8080`, binding an unprivileged loopback port. `main.go` parses flags with `parseListenAddr`: `-addr <host:port>` overrides the default `:80` (kept for compatibility), `-l` selects the local development address `:3000`, and an explicit `-addr` wins over `-l` regardless of order.

```sh
#!/bin/ksh
daemon="/var/www/server"
daemon_execdir="/var/www"
daemon_user=www
daemon_flags="-addr 127.0.0.1:8080"

. /etc/rc.d/rc.subr

rc_bg=YES
rc_reload=NO
rc_restart=YES

rc_cmd $1
```

There is no root direct-exec path: `scripts/appd` defines no custom `rc_start` and never execs `$daemon` directly. `scripts/init_obsd.sh` installs and enables the script unchanged.

## Proxy and TLS posture

The app binds `127.0.0.1:8080` unprivileged. A reverse proxy on the host terminates TLS and forwards public `:80`/`:443` traffic to `127.0.0.1:8080`. Typical choices on OpenBSD are `relayd` or `httpd`, or another proxy the operator prefers. This repository does not install or configure a proxy, and no specific proxy is assumed.

```mermaid
flowchart LR
  client["public :80/:443"] --> proxy["host reverse proxy (TLS termination)"]
  proxy --> srv["127.0.0.1:8080 /var/www/server"]
  rcctl["rcctl start/restart appd"] --> rcsubr["rc.subr rc_start"]
  rcsubr --> exec["rc_exec"]
  exec -->|"su to daemon_user=www, cwd /var/www"| srv
  srv --> log["/var/www/logs/site.log"]
```

## Ownership prerequisite

`main.go` opens `logs/site.log` relative to the process cwd, which is `/var/www` under the service. On a stock host `/var/www` is root-owned, so `www` cannot create `logs/` there, and an existing root-owned `/var/www/logs/site.log` blocks writes. Operators must create and recursively hand over the writable log directory before starting the service:

```sh
mkdir -p /var/www/logs && chown -R www /var/www/logs
rcctl restart appd
```

`/var/www/media` is served through `os.DirFS("media")` in `main.go`: serving files requires read and execute permission on `/var/www/media` for `www`. Write permission is only needed for future uploads into `media/`. `scripts/init_obsd.sh` does not chown `/var/www`; ownership stays an explicit deployment step so the installer keeps its copy/chmod/rcctl-enable behavior.

## Verification

On the target host, install and enable the service first (the same steps as `scripts/init_obsd.sh`; the commands below are run from the repository root, the directory containing `scripts/appd`; `scripts/init_obsd.sh` itself is run from `scripts/`):

```sh
cp scripts/appd /etc/rc.d/appd
chmod 755 /etc/rc.d/appd
rcctl enable appd
```

Ensure `/var/www/logs` ownership (see above), then start or restart the service and check:

```sh
rcctl restart appd
pgrep -f /var/www/server | xargs ps -o user= -p
# expect: www
netstat -an | grep '127.0.0.1.8080'
# expect: listening socket on 127.0.0.1:8080 (not *:80)
rcctl restart appd && echo restart ok
curl -fsS http://127.0.0.1:8080/ >/dev/null && echo app ok
```

Public reachability depends on the host's reverse proxy forwarding `:80`/`:443` to `127.0.0.1:8080`; the proxy is not installed by this repository.

`scripts_test.go` (`TestOpenBSDServiceDropsPrivileges`, `TestAppdDaemonFlagsAreValidForBinary`, `TestInitObsdInstallsAndEnablesServiceUnchanged`) guards the script content: `daemon_user=www` before rc.subr and `rc_cmd` with no reassignment, loopback `daemon_flags` parsed by the binary, negative direct-exec patterns (including quoted `"$daemon" &`, literal `/var/www/server &`, `exec ... $daemon`, and ksh `function rc_start`), `ksh`/`sh -n` syntax, and cp/chmod/rcctl order. The running-service check is manual on an OpenBSD host.

Related: [summary.md](summary.md), [../ci/deploy-pipeline.md](../ci/deploy-pipeline.md), [../http/composition.md](../http/composition.md).
