# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added

- `main.go`: new `-addr <host:port>` flag sets the listen address (default `:80` kept for compatibility; `-l` still selects `:3000`; an explicit `-addr` wins over `-l` regardless of order). `parseListenAddr` makes flag resolution testable; covered by `main_test.go`.
- `.mem/` in the repository root: tracked project memory, indexed by `.mem/mem-map.md`, seeded from the HTTP composition, CORS, configuration, frontend, and anchor-tag decisions in the code.

### Changed

- `.github/workflows/pr-workflow.yml` and `prod-workflow.yml`: every action `uses:` is pinned to a full commit SHA with a short version comment (`actions/checkout` v4, `actions/setup-go` v5, `appleboy/scp-action` v0.1.7, `appleboy/ssh-action` v1.0.3).
- `Makefile` `gen` and `lint`, `tools.go`: templ and golangci-lint run via `go run github.com/a-h/templ/cmd/templ generate` and `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint run ./...`. The build-tagged `tools.go` pins both in `go.mod`/`go.sum` (templ v0.3.819, golangci-lint v2.1.6), so no `@version` install bypasses the module checksums.
- `.github/workflows/pr-workflow.yml` and `prod-workflow.yml` deploy job: the server-contact steps (`Copy app binary to server`, `Copy app files to server`, `Launch new binary`) run only when `secrets.SSH_PRIVATE_KEY` is set. A `HAS_DEPLOY_KEY` job `env` entry (`secrets` is available at `jobs.<job_id>.env`, not at `steps.if`) gates them with `success() && env.HAS_DEPLOY_KEY == 'true'`. The build steps still run, so a template repo without SSH secrets passes CI.
- `Makefile` `gen` and the deploy jobs in `.github/workflows/pr-workflow.yml` and `prod-workflow.yml` generate templ code with the version pinned in `go.mod` (v0.3.819), via `go run github.com/a-h/templ/cmd/templ@<version> generate`. The `Install Templ` step (`go install ...@latest`) is removed, so CI and local `make gen` use the same templ version.
- `config/config.go` `Load` is now a package function, `Load(getenv func(string) string) (Config, error)`, replacing `(*Config).Load()`. `main.go` passes `os.Getenv`; tests pass a map lookup. It returns a value and reads only `CORS_ALLOWED_ORIGINS`. CORS rules and fail-closed startup are unchanged.
- `AGENTS.md` restructured: the Datastar and working-docs sections are kept; the anchor-tag and `TAGS.md` rules moved into `TAGS.md`; the `.mem/` rules sit under `## Project Memory`; the records-review step points to `~/.agents/scripts/records-stale-check`; `make check` is the completion bar.
- `TAGS.md` now opens with the anchor-tag format and `TAGS.md` rules; the anchor table is unchanged.
- `AGENTS.md` no longer references `LOG.md`; decision rationale is recorded in `.mem/`.
- `.github/workflows/pr-workflow.yml` and `prod-workflow.yml`: every `actions/setup-go` step in the lint, test, and deploy jobs moves from `@v4` with `go-version: '>=1.20'` to `@v5` with `go-version-file: go.mod`, so CI uses the `go` directive in `go.mod` (1.23, resolved to the latest 1.23.x patch; setup-go v5 ignores the `toolchain` line). `README.md` prerequisites now state Go 1.23 or higher.
- `.github/workflows/pr-workflow.yml` and `prod-workflow.yml` deploy job: the `Get dependencies` step (`go get -t -u ./...`) is now `Download dependencies` (`go mod download`). CI builds with the exact versions in `go.mod`/`go.sum` and no longer upgrades dependencies.
- `.github/workflows/pr-workflow.yml` and `prod-workflow.yml` lint jobs now run `make check`, using golangci-lint v2.1.6 pinned in `Makefile` instead of `golint@latest`. Test steps are named `Run tests` and run `go test -race ./...` with default vet checks enabled.
- `init.sh` accepts only the new module path (`./init.sh <new-module-path>`). The optional domain argument and obsolete `site.com` replacement in `main.go` are removed; the script now reminds users to set `CORS_ALLOWED_ORIGINS` in the runtime environment. `README.md` documents the usage and CI gates.

### Removed

- `config/config.go` `Config`: `RedisHost`, `RedisPass`, `PostgresUser`, `PostgresPass`, `PostgresHost`, `PostgresPort`, `PostgresDB`, and their env reads (`REDIS_HOST`, `REDIS_PASS`, `DB_USER`, `DB_PASS`, `DB_HOST`, `DB_PORT`, `DB_NAME`). Redis and Postgres config comes back when an integration needs it.
- `Makefile`: `SERVER_ENV` (`POSTGRES_*` entries). `make run` is now `go run main.go -l`.
- `scripts/appd`: blank `REDIS_*` and `DB_*` exports in `rc_start`.
- `.agents/skills/provenance-log/SKILL.md`, and the `AGENTS.md` provenance-log section that pointed to it.
- `LOG.md`. Its decisions are recorded in `.mem/http/composition.md` and `.mem/config/cors-origins.md`; `.mem/` replaces it (see `.mem/conventions/decision-records.md`).

### Fixed

- `static/offline.html`: removed the Bootstrap CDN stylesheet `<link>` that the app-wide CSP (`style-src 'self' 'unsafe-inline'`) blocked, so the offline page now uses only the local `/static/output.css`. Manifest, favicon, and logo paths are absolute (`/static/manifest.json`, `/media/images/...`) so they resolve from `/static/offline.html`. Covered by `TestHomeServesLocalScriptsOnly` in `internal/httpapp/app_test.go`.
- `views/home/home_content.templ` and `static/pwa-install.js`: device-specific PWA install instructions work again. The missing `/static/get_useragent.js` reference is gone; `getDeviceType()` in `static/pwa-install.js` detects iOS/Android from `navigator.userAgent`, adds the device class to `body`, and swaps the install copy on `DOMContentLoaded`.
- `config/config.go` `Load`: the blank-variable warnings logged the whole `*Config`, including `RedisPass` and `PostgresPass`, to `logs/site.log`. `Load` no longer logs. `TestLoad_NeverLogsOrReportsSecrets` in `config/config_test.go` covers this.
- `main.go`, `main_test.go`, `handlers/decoder.go`, and `internal/httpapp/app_test.go`: ignored `Close` errors are now handled (`_ =` in production code, `t.Fatal` in tests), clearing golangci-lint errcheck.
- `handlers/untils.go`: removed the unused `setPersistentCookie` helper, clearing golangci-lint unused. It had no callers.
- `.github/workflows/pr-workflow.yml` and `prod-workflow.yml`: the deploy job built with `make pipeline` and `go build cmd/main.go`, both gone. It now runs `make gen` and `go build -o server .`. The npm Tailwind install step is removed; `static/output.css` is committed.
- `main.go`: a config error is now printed to stderr as well as logged to `logs/site.log`, before the process exits 1.
- `Makefile` `coverage` target: it called `.scripts/check_coverage.sh`, which is not tracked, so `make coverage` and `make prep` failed. It now runs `go tool cover -func=coverage.out` over the profile that `make test` writes.
- `README.md` Project Structure matches the tracked tree. Development lists the Makefile targets that exist; `make pipeline` is removed.
- `scripts/appd`: the `daemon` comment describes the deployed server binary path, not `cmd/main.go`.
- `views/layout/base_templ.go` is regenerated from `base.templ` with the pinned templ v0.3.819, so the committed page loads Datastar, not htmx. The htmx→Datastar replacement changed the source but left the generated file stale.
- `.github/workflows/pr-workflow.yml` and `prod-workflow.yml`: the deploy copy step no longer lists `media/*`, which matches no tracked file; media on the server is not touched by CI.

### Security

- `scripts/appd`, `main.go`, `main_test.go`, `scripts_test.go`: the OpenBSD service now runs unprivileged as `www`. It sets `daemon_user=www` before sourcing rc.subr and before `rc_cmd $1` (single assignment, no later reassignment) and drops the custom `rc_start` that exec'd `$daemon` as root, using rc.subr's default `rc_start`/`rc_exec` instead. `daemon_flags="-addr 127.0.0.1:8080"` binds an unprivileged loopback port via the new `-addr` flag, because OpenBSD refuses non-root binds below port 1024. A host-side reverse proxy (e.g. OpenBSD relayd/httpd or another proxy; not installed by this repo) terminates TLS and forwards public 80/443 to `127.0.0.1:8080`. `rc_bg=YES`, `rc_reload=NO`, and `rc_restart=YES` are unchanged, and `scripts/init_obsd.sh` still copies `appd` to `/etc/rc.d/`, chmods it `755`, and runs `rcctl enable appd` (cp before chmod before rcctl enable). Because the server creates `logs/site.log` relative to `daemon_execdir` (`/var/www`), `www` must own `/var/www/logs`; `mkdir -p /var/www/logs && chown -R www /var/www/logs` also hands over a pre-existing root-owned `site.log`. Serving `/var/www/media` via `os.DirFS("media")` needs read/execute permission for `www`; write is only needed for future uploads. Covered by `scripts_test.go` and `main_test.go`.
- `.github/workflows/pr-workflow.yml` deploy job: the branch name is passed to a shell step through the `BRANCH_NAME` env var (never interpolated into the script), sanitized with `printf '%s' "$BRANCH_NAME" | sed 's/[^A-Za-z0-9._-]/-/g'` into `$GITHUB_OUTPUT`, and the scp `target` uses `/var/www/builds/${{ steps.branch.outputs.name }}/` instead of raw `github.ref_name`. `deploy_pipeline_test.go` runs the sanitizer against hostile branch names and checks that actions are SHA-pinned and Makefile tools resolve through `go.sum`.
- `main.go` `openLogFile`: the log directory is forced to `0755` and `logs/site.log` to `0640` as effective modes, regardless of umask or pre-existing permissions (the file was opened with `0o666` and the directory was only created when missing). Tests in `main_test.go` cover umask `000`/`077` and pre-existing permissive modes.
- `.gitignore`: ignores `logs/` and `media/` runtime content, so starting the server leaves `git status` clean. No files under those paths are tracked.
- `internal/httpapp/app.go`: `securityHeaders` middleware, registered outermost in `newApp`, sets `Content-Security-Policy` (`default-src 'self'; script-src 'self' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'`), `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, and `Referrer-Policy: strict-origin-when-cross-origin` on every response, including static/media, 404s, and recovered panics. Covered by `TestSecurityHeaders` in `internal/httpapp/app_test.go`.
- `views/layout/base.templ`, `views/home/home_content.templ`, `static/datastar.js`, `static/sw-register.js`, `static/pwa-install.js`: Datastar v1.0.5 is vendored locally and loaded from `/static/datastar.js`; the inline service-worker and PWA-install scripts moved to `static/sw-register.js` and `static/pwa-install.js`. No template loads a CDN script or inline script. Datastar v1.0.5 evaluates expressions with `Function(...)`, so `script-src` keeps `'unsafe-eval'` (trade-off recorded in `.mem/frontend/csp.md`).
- `internal/httpapp/app.go`: `/static/*` and `/media/*` now serve through `noDirListing`, which disables `http.FileServer` directory listings. A directory with `index.html` serves that index; a directory without one returns 404 (with or without a trailing slash). Normal file serving, `.js` `application/javascript` Content-Type, prefix isolation, and CORS exclusion are unchanged. Covered by `TestDirectoryListingDisabled` in `internal/httpapp/app_test.go`.
- `handlers/render.go` `Render`: a Templ render failure now logs the error (method, path, cause) server-side and writes only a generic `internal server error` body; `err.Error()` and templ file paths no longer reach the client. The intended status is still committed before render. Covered by `TestRender_FailurePreservesIntendedStatus` in `handlers/render_test.go`.
- `main.go` `newServer`: the listener is built as an `*http.Server` with nonzero `ReadHeaderTimeout` (5s), `ReadTimeout` (15s), `WriteTimeout` (15s), and `IdleTimeout` (60s), plus an explicit 1 MiB `MaxHeaderBytes`, so slow clients and oversized headers cannot pin connections indefinitely. `main.go` still logs startup and calls `ListenAndServe` on that server.
- `handlers/decoder.go` `DecodePostRequest`: request bodies are capped at 1 MiB with `http.MaxBytesReader`; an over-cap body returns `*http.MaxBytesError` without buffering the whole payload. Tests in `handlers/decoder_test.go` cover over-cap rejection, bounded reads, and an at-cap valid JSON body.
