# Practices

Patterns that recur in the code at HEAD.

- **Process versus request boundary.** `main.go` handles flags, logging, config, filesystem rooting, and the listener. `internal/httpapp` handles routing and middleware. See [http/composition.md](http/composition.md).
- **Fail closed.** Invalid CORS config stops startup (`config.Load` error, then `log.Fatalf` in `main.go`) and panics at `httpapp.New`. See [config/cors-origins.md](config/cors-origins.md).
- **Test the composed handler.** `internal/httpapp/app_test.go` drives `httpapp.New` directly, not its internals.
- **Bound request resources.** The listener sets header/read/write/idle timeouts and `MaxHeaderBytes` in `main.go` `newServer`, and `handlers.DecodePostRequest` caps bodies at 1 MiB with `http.MaxBytesReader`. See [http/composition.md](http/composition.md).
- **Mark intentional limits.** Code marks deliberate limits with `// deliberate:` (see `config/config.go` and `internal/httpapp/app.go`).
- **Runtime state stays out of Git and is mode-tightened.** `logs/` and `media/` are gitignored; `openLogFile` in `main.go` forces the log dir to `0755` and `logs/site.log` to `0640` regardless of umask or pre-existing modes. See [http/composition.md](http/composition.md).
- **Generated code is tracked.** `_templ.go` files are committed. `make gen` regenerates them from `.templ` sources.
- **Checks.** `make gen` and `make lint` run templ v0.3.819 and golangci-lint v2.1.6 through `go run` using versions pinned in `go.mod`/`go.sum` via `tools.go`. `make test` runs `go test -race`. `make check` runs lint only. Both CI workflows (`.github/workflows/pr-workflow.yml` and `prod-workflow.yml`) run `make check` and `go test -race ./...` with default vet checks enabled. See [ci/deploy-pipeline.md](ci/deploy-pipeline.md).
- **CI inputs are pinned.** Workflow actions use full commit SHAs; deploy paths derive from a sanitized env var; Makefile tools resolve through `go.sum`. See [ci/deploy-pipeline.md](ci/deploy-pipeline.md).
- **The OpenBSD service runs unprivileged.** `scripts/appd` sets `daemon_user=www` and relies on rc.subr's default `rc_exec`-based `rc_start`; no custom root `rc_start`. `www` must own `/var/www/logs`. See [ops/openbsd-service.md](ops/openbsd-service.md).
- **Decision rationale lives in `.mem/`.** `AGENTS.md` (Project Memory) names it as the record.

```mermaid
flowchart LR
  change["Code change"] --> lint["make lint"]
  lint --> test["make test"]
  test --> ci["CI: make check, go test -race"]
```
