# go-pwa-forge

A Go template combining Chi and templ for building modern hypermedia-driven web applications with minimal JavaScript and maximum efficiency.

## Features

- **Chi** - High performance, minimalist web framework
- **Templ** - Type-safe HTML templates for Go
- **TailwindCSS** - Utility-first CSS framework
- **OpenBSD Ready** - Configured for OpenBSD deployment
- **GitHub Actions** - Automated PR and Production workflows

## Quick Start

```bash
# Clone the template
git clone https://github.com/jrswab/go-htmx-forge your-project-name

# Navigate to project
cd your-project-name

# Install dependencies
go mod tidy

# Start development server
make run
```

For a new project, run `./init.sh github.com/your-name/your-project` once from the repo root. It accepts only the new module path, renames internal imports, creates runtime directories, tidies dependencies, regenerates templates if `templ` is installed, and removes itself. Set `CORS_ALLOWED_ORIGINS` in the runtime environment for cross-origin access; there is no domain argument.

To run Tailwind use Tailwind's [Standalone CLI](https://tailwindcss.com/blog/standalone-cli). This forge does not use the npm/npx version when running locally.

Visit `http://localhost:3000` to see your application running.

## Project Structure

```
.
├── .github/workflows/            # GitHub Actions: pr-workflow.yml, prod-workflow.yml
├── .agents/ and .mem/            # Agent skills and project memory
├── config/
│   ├── config.go                 # Load, CORS origin parsing and validation
│   └── config_test.go
├── handlers/
│   ├── decoder.go                # POST body decoding
│   ├── home.go                   # GET / handler
│   ├── render.go                 # Templ render helper
│   └── render_test.go
├── internal/httpapp/             # Chi router, middleware, and routes (app.go)
├── media/                        # Untracked; init.sh creates it, served at /media/
├── scripts/
│   ├── appd                      # OpenBSD rc.d service script
│   └── init_obsd.sh              # Installs appd on OpenBSD
├── static/                       # Embedded and served at /static/
│   ├── datastar.js               # Datastar v1.0.5
│   ├── htmx.min.js               # htmx v2.0.4
│   ├── input.css                 # Tailwind input
│   ├── manifest.json             # PWA metadata
│   ├── offline.html              # Served when the client is offline
│   ├── output.css                # Committed Tailwind output
│   ├── pwa-install.js            # Device-specific PWA install instructions
│   ├── sw.js                     # PWA service worker
│   └── sw-register.js            # Service worker registration
├── views/
│   ├── home/                     # home_content.templ + generated _templ.go
│   └── layout/                   # base.templ + generated _templ.go
├── main.go                       # Process lifecycle: flags, logging, config, listener
├── main_test.go
├── init.sh                       # One-shot bootstrap for a new project
├── Makefile
├── tailwind.config.js
├── tools.go                      # Build-tagged pins for templ and golangci-lint
├── go.mod
└── go.sum
```

`main.go` creates `logs/` (with `site.log`) at runtime, so it is not in the tree. `init.sh` also creates `logs/` and `media/`.

## Development

### Prerequisites

- Go 1.23 or higher (the `go` directive in `go.mod`)
- Make

### Available Commands

- `make gen` - Regenerates `_templ.go` files from `.templ` sources. Runs templ at the version pinned in `go.mod` (`go run github.com/a-h/templ/cmd/templ generate`), checksummed through `go.sum` via `tools.go`; no local templ install is needed
- `make lint` - Runs golangci-lint v2.1.6 over `./...` (`go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint run ./...`), checksummed through `go.sum` via `tools.go`; no local install is needed
- `make test` - Runs `go test -race -v` with a coverage profile (`coverage.out`)
- `make coverage` - Prints per-function coverage from `coverage.out` (`go tool cover -func`). Run `make test` first; it writes the profile
- `make run` - Runs `make gen`, then `go run main.go -l` (serves on `:3000`)
- `make prep` - Runs `gen`, `lint`, `test` (writes `coverage.out`), and `coverage`
- `make check` - Runs `lint`

## Deployment

The template includes two GitHub Actions workflows. Every action is pinned to a full commit SHA. Both lint jobs run `make check`, using the golangci-lint version pinned in `go.mod`/`go.sum` via `tools.go`. Both test jobs run `go test -race ./...` with default vet checks enabled:

### PR Workflow
- Triggers on pushes to non-master branches
- Runs linting and tests
- Deploys to `/var/www/builds/<sanitized-branch-name>/` (characters outside `[A-Za-z0-9._-]` become `-`)

### Production Workflow
- Triggers on pushes to master
- Runs linting and tests
- Deploys to `/var/www/`
- Restarts the OpenBSD service

### OpenBSD Service

`scripts/init_obsd.sh` installs `scripts/appd` as `/etc/rc.d/appd` (`chmod 755`) and enables it with `rcctl enable appd`. The service runs the server binary `/var/www/server` unprivileged as the `www` user via rc.subr (`daemon_user=www`, default `rc_exec`-based `rc_start`), with working directory `/var/www` and `daemon_flags="-addr 127.0.0.1:8080"`.

The app binds `127.0.0.1:8080` (unprivileged) because OpenBSD refuses non-root binds below port 1024, so a `www`-run service cannot bind `:80`. A reverse proxy on the host — e.g. OpenBSD `relayd` or `httpd`, or another proxy — terminates TLS and forwards public `:80`/`:443` traffic to `127.0.0.1:8080`. This repository does not install or configure a reverse proxy; set one up on the target host.

`main.go` accepts `-addr <host:port>` (default `:80`, kept for compatibility) and `-l` (local development, `:3000`). An explicit `-addr` wins over `-l` regardless of order.

Operational prerequisite: the server creates `logs/site.log` relative to `/var/www`, so `www` must be able to write the log directory. On a stock host `/var/www` is root-owned, and a host that previously ran the service as root may have a root-owned `/var/www/logs/site.log`; use `chown -R` so existing files are handed over too:

```sh
mkdir -p /var/www/logs && chown -R www /var/www/logs
rcctl restart appd
```

`/var/www/media` is served through `os.DirFS("media")` in `main.go`, so `www` needs read and execute permission on `/var/www/media` to serve files; write permission is only needed if media uploads are added later.

### Required Secrets

- `SSH_HOST` - Deployment server hostname
- `SSH_USER` - SSH username
- `SSH_PRIVATE_KEY` - SSH private key

These secrets are optional for the template. Without them the build still runs and the deploy copy/restart steps are skipped.

### Environment Variables

- `CORS_ALLOWED_ORIGINS` - Optional. Unset or blank means no CORS. Comma-separated exact origins (`scheme://host[:port]`, `http` or `https`); a malformed list stops startup.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the BSD 3-Clause License.

## Support

If you find this template useful, consider:
- ⭐ Starring the repository
- 🐛 Opening issues for feature requests or bugs
- 🔀 Submitting pull requests
- ☕ Supporting the project on [Liberapay](https://liberapay.com/jrswab)

Created by [jrswab](https://github.com/jrswab) - Building tools to enhance developer workflows.
