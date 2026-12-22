# Operations

Runtime deployment and service operation on the OpenBSD target host.

- [openbsd-service.md](openbsd-service.md) - rc.d script, `www` privilege drop, loopback bind behind a host reverse proxy, `/var/www/logs` ownership

```mermaid
flowchart LR
  installer["scripts/init_obsd.sh"] --> rcd["/etc/rc.d/appd"]
  rcd --> service["appd runs as www via rc_exec, binds 127.0.0.1:8080"]
  service --> logs["/var/www/logs owned by www"]
  proxy["host reverse proxy (TLS, not installed by repo)"] --> service
```

Related: [../ci/summary.md](../ci/summary.md), [../practices.md](../practices.md).
