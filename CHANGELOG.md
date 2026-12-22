# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added

- `.mem/http/csrf.md`: records that no state-changing route exists at HEAD and that derived projects must add CSRF protection with their first state-changing route (CORS is not CSRF protection); linked from `.mem/http/` and `.mem/mem-map.md`.
- `main.go`: added `-addr <host:port>` (default `:80`; `-l` selects `:3000`; explicit `-addr` wins over `-l`) via testable `parseListenAddr`; covered by `main_test.go`.
- `.mem/` in the repository root: tracked project memory, indexed by `.mem/mem-map.md`, seeded from the HTTP composition, CORS, configuration, frontend, and anchor-tag decisions in the code.

### Changed

- `.github/workflows/pr-workflow.yml`, `prod-workflow.yml`: pinned every action `uses:` to a full commit SHA with a short version comment; asserted by `TestWorkflowActionsPinnedToFullSHA` in `deploy_pipeline_test.go`.
- `Makefile` `gen`/`lint`, `tools.go`: templ v0.3.819 and golangci-lint v2.1.6 run via `go run` and are pinned through this module's `go.mod`/`go.sum` via `tools.go`; asserted by `TestMakefileToolsUseModuleGoSum` in `deploy_pipeline_test.go`.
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

- `static/offline.html`: removed the CSP-blocked Bootstrap CDN stylesheet and made manifest/favicon/logo paths absolute under `/static` and `/media`; covered by `TestHomeServesLocalScriptsOnly` in `internal/httpapp/app_test.go`.
- `views/home/home_content.templ`, `static/pwa-install.js`: restored device-specific install instructions by removing the missing `/static/get_useragent.js` reference and detecting iOS/Android in `static/pwa-install.js`; script reference/serving covered by `TestHomeServesLocalScriptsOnly` in `internal/httpapp/app_test.go`.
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

- `README.md`: added the canonical "Security defaults" section covering proxy/TLS posture, headers/CSP, vendored Datastar, CSRF, request limits, directory listings, render errors, log permissions, and the pinned supply chain; rationale lives in `.mem/`.
- `scripts/appd`, `main.go`, `main_test.go`, `scripts_test.go`: OpenBSD service runs as `www` via rc.subr's default `rc_exec`-based `rc_start` with `daemon_flags="-addr 127.0.0.1:8080"`; covered by `scripts_test.go` and `main_test.go`.
- `.github/workflows/pr-workflow.yml`: sanitizes `BRANCH_NAME` from an env var (never shell-interpolated), truncates the sanitized portion to 200 characters under `LC_ALL=C` (non-ASCII bytes each become `-`; directory component at most 209 bytes, under OpenBSD's 255-byte limit), and appends an 8-char SHA-256 hash of the original branch to avoid collisions (e.g. `feature/login` vs `feature-login`) using a portable `sha256sum` -> `shasum -a 256` -> `openssl dgst -sha256` fallback chain; covered by `TestPRWorkflowSanitizesBranchName`, `TestPRWorkflowSanitizerAvoidsCollisions`, `TestPRWorkflowSanitizerHashFallback`, and `TestPRWorkflowSanitizerTruncatesLongBranchNames` in `deploy_pipeline_test.go`.
- `main.go` `openLogFile`: forces `logs/` to `0755` and `logs/site.log` to `0640` regardless of umask or pre-existing modes; covered by `TestOpenLogFile_*` in `main_test.go`.
- `.gitignore`: ignores `logs/` and `media/` runtime content so starting the server leaves `git status` clean; no files under those paths are tracked.
- `internal/httpapp/app.go`: added outermost `securityHeaders` middleware setting CSP, `X-Content-Type-Options`, `X-Frame-Options`, and `Referrer-Policy` on every response; covered by `TestSecurityHeaders` in `internal/httpapp/app_test.go`.
- `views/layout/base.templ`, `views/home/home_content.templ`, `static/datastar.js`, `static/sw-register.js`, `static/pwa-install.js`: vendored Datastar v1.0.5 and moved inline scripts to self-hosted files with no CDN scripts; covered by `TestHomeServesLocalScriptsOnly` in `internal/httpapp/app_test.go`.
- `internal/httpapp/app.go`: `/static/*` and `/media/*` serve through `noDirListing`, returning 404 instead of directory listings while preserving files and `index.html`; covered by `TestDirectoryListingDisabled` in `internal/httpapp/app_test.go`.
- `handlers/render.go` `Render`: logs render failures server-side and sends only a generic `internal server error` body while preserving the intended status; covered by `TestRender_FailurePreservesIntendedStatus` in `handlers/render_test.go`.
- `main.go` `newServer`: sets `ReadHeaderTimeout` 5s, `ReadTimeout` 15s, `WriteTimeout` 15s, `IdleTimeout` 60s, and 1 MiB `MaxHeaderBytes`; covered by `TestNewServer_SetsTimeoutsAndLimits` in `main_test.go`.
- `internal/httpapp/app.go`: `/static/*` and `/media/*` extend the per-request write deadline to 5 minutes via `http.NewResponseController` so large files are not cut off by the 15s server `WriteTimeout`; covered by `TestFileRoutesExtendWriteDeadline` in `internal/httpapp/app_test.go`.
- `handlers/decoder.go` `DecodePostRequest`: caps request bodies at 1 MiB with `http.MaxBytesReader` (nil `ResponseWriter` deliberate) so over-cap bodies return `*http.MaxBytesError` without buffering the whole payload; covered by `handlers/decoder_test.go`.
