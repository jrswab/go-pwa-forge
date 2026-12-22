# HTTP composition

`internal/httpapp` owns the full request-serving handler. `main.go` owns process lifecycle and passes in filesystems that are already rooted.

## Boundary

- `main.go` (lifecycle): `-l` selects `:3000` (otherwise `:80`), opens `logs/site.log`, calls `config.Load(os.Getenv)`, roots `fs.Sub(static, "static")` and `os.DirFS("media")`, then builds the listener with `newServer(addr, handler)` and calls `ListenAndServe`. `newServer` returns an `*http.Server` with `ReadHeaderTimeout` 5s, `ReadTimeout` 15s, `WriteTimeout` 15s, `IdleTimeout` 60s, and `MaxHeaderBytes` 1 MiB.
- `httpapp.New(staticFS, mediaFS, corsOrigins)` (`internal/httpapp/app.go`) takes rooted filesystems and returns `http.Handler`.

```go
// main.go
handler := httpapp.New(staticFS, mediaFS, cfg.CORSAllowedOrigins)
```

## Middleware and routes

`newApp` in `internal/httpapp/app.go` sets the order:

1. `securityHeaders` (outermost): sets `Content-Security-Policy`, `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, and `Referrer-Policy: strict-origin-when-cross-origin` on every response, including 404s and recovered panics. See [../frontend/csp.md](../frontend/csp.md).
2. `middleware.Compress(5, ...)` for text/html, text/css, application/javascript, application/json, and text/javascript. Standard Chi gzip only; Brotli is not configured.
3. `middleware.Logger`
4. `middleware.Recoverer`
5. CORS, only when at least one origin is configured. See [cors.md](cors.md).

Routes:

- `GET /` calls `handlers.Home`.
- `/static/*` and `/media/*` serve their rooted filesystems through `noDirListing` (`internal/httpapp/app.go`): normal `http.FileServer` semantics for files (range requests, Content-Type detection), and directories are never listed — a directory with a non-directory `index.html` serves that index, a directory without one returns 404, with or without a trailing slash. Only `/static` forces `.js` files to `application/javascript`; `/media` keeps standard Content-Type detection. Request paths are `path.Clean`-ed against the fsys root, so traversal stays clamped inside the mounted filesystem.
- `handlers.Render` (`handlers/render.go`) commits Content-Type and the intended status before rendering; on a render failure the error (with method and path) is logged server-side and the client body gets only a generic `internal server error` message — `err.Error()` never reaches the response.

```mermaid
flowchart LR
  main["main.go: lifecycle"] --> New["httpapp.New"]
  New --> mw["securityHeaders, Compress, Logger, Recoverer, CORS"]
  mw --> home["GET /"]
  mw --> static["/static/* noDirListing"]
  mw --> media["/media/* noDirListing"]
```

## Response leakage invariants

- No route returns a filename listing. Directory responses are either `index.html` content or 404, asserted by `TestDirectoryListingDisabled` in `internal/httpapp/app_test.go`.
- Render failures leak no internals. `TestRender_FailurePreservesIntendedStatus` in `handlers/render_test.go` asserts the body carries only the generic message while the internal detail (templ file paths) is logged server-side and the intended status stays committed.
- Every response carries the security headers from `securityHeaders`, including static/media, 404s, and recovered panics, asserted by `TestSecurityHeaders` in `internal/httpapp/app_test.go`. The CSP keeps `'unsafe-eval'` for Datastar and `'unsafe-inline'` for the one inline style; rationale is in [../frontend/csp.md](../frontend/csp.md).

## Request limits

- The listener enforces per-connection header/read/write/idle deadlines and a 1 MiB header limit through `newServer` in `main.go`. Tests in `main_test.go` assert the fields are nonzero and explicit.
- `handlers.DecodePostRequest` caps request bodies at 1 MiB (`maxPostBodyBytes`) with `http.MaxBytesReader`; over-cap bodies fail with `*http.MaxBytesError` before the full payload is buffered. Tests are in `handlers/decoder_test.go`.

## Invariants

- `newApp` calls `config.ValidateCORSOrigins` and panics on error. A wildcard or malformed origin never becomes a permissive policy.
- The caller roots the filesystems. `httpapp` does not know the embed or host layout.
- Handlers are stateless. `handlers/home.go` renders from request context only.

## Rationale

- Serving policy is one module's contract. Tests reach the real composed handler: `TestHomeOK`, `TestStaticAndMedia`, `TestDirectoryListingDisabled`, `TestCORS`, `TestRecoverer`, `TestCompressionGzip`, `TestSecurityHeaders`, `TestHomeServesLocalScriptsOnly` in `internal/httpapp/app_test.go`.
- Rejected: assembling router and middleware in `main`. That is only testable with a process harness, and policy drifts with bootstrap.
- Rejected: choosing filesystem roots inside `httpapp`. That couples composition to the embed and host layout.
- `newApp` returns `*chi.Mux` so tests can register probe routes. `New` returns `http.Handler`.

Related: [cors.md](cors.md), [../config/cors-origins.md](../config/cors-origins.md), [../frontend/csp.md](../frontend/csp.md).
