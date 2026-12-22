# HTTP composition

`internal/httpapp` owns the full request-serving handler. `main.go` owns process lifecycle and passes in filesystems that are already rooted.

## Boundary

- `main.go` (lifecycle): `parseListenAddr` resolves `-addr <host:port>` (default `:80`), `-l` (`:3000`), with explicit `-addr` winning over `-l` regardless of order; `openLogFile` opens `logs/site.log`, `config.Load(os.Getenv)` loads config, `fs.Sub(static, "static")` and `os.DirFS("media")` root the filesystems, then `newServer(addr, handler)` builds the listener and calls `ListenAndServe`. `newServer` returns an `*http.Server` with `ReadHeaderTimeout` 5s, `ReadTimeout` 15s, `WriteTimeout` 15s, `IdleTimeout` 60s, and `MaxHeaderBytes` 1 MiB.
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
- No state-changing route exists at HEAD (`GET /` only). Derived projects must add CSRF protection with their first state-changing route; see [csrf.md](csrf.md).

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
- The server-wide `WriteTimeout` stays 15s. The `/static/*` and `/media/*` handlers call `http.NewResponseController(w).SetWriteDeadline(time.Now().Add(5*time.Minute))` before serving so large file downloads are not cut off; `http.ErrNotSupported` is ignored so `httptest` and custom writers keep working. `TestFileRoutesExtendWriteDeadline` in `internal/httpapp/app_test.go` asserts file routes set a deadline around now+5m while `/` does not.
- `handlers.DecodePostRequest` (exported helper for future POST routes; no state-changing route exists at HEAD, see [csrf.md](csrf.md)) caps request bodies at 1 MiB (`maxPostBodyBytes`) with `http.MaxBytesReader`; over-cap bodies fail with `*http.MaxBytesError` before the full payload is buffered. `deliberate:` `MaxBytesReader` receives a nil `ResponseWriter` because `DecodePostRequest` has no `ResponseWriter` parameter; the cap still works, and callers needing the server request-too-large signal can supply their own `ResponseWriter`. Tests are in `handlers/decoder_test.go`.

## Runtime state and permissions

- `openLogFile` creates the parent directory (when the path has one other than `.`) and forces effective modes: directory `0755` (no group/world write) and log file `0640`, independent of umask and pre-existing permissions. It opens with `0o640` then calls `f.Chmod(0o640)`, and `os.Chmod(dir, 0o755)` after `os.MkdirAll`. Tests `TestOpenLogFile_PermissionsRegardlessOfUmask` and `TestOpenLogFile_TightensPreexistingPermissions` in `main_test.go` cover umask `000`/`077` and permissive pre-existing state.
- `.gitignore` ignores `logs/` and `media/` runtime content; no files under those paths are tracked, so starting the server leaves `git status` clean.

## Invariants

- `newApp` calls `config.ValidateCORSOrigins` and panics on error. A wildcard or malformed origin never becomes a permissive policy.
- The caller roots the filesystems. `httpapp` does not know the embed or host layout.
- Handlers are stateless. `handlers/home.go` renders from request context only.

## Rationale

- Serving policy is one module's contract. Tests reach the real composed handler: `TestHomeOK`, `TestStaticAndMedia`, `TestDirectoryListingDisabled`, `TestCORS`, `TestRecoverer`, `TestCompressionGzip`, `TestSecurityHeaders`, `TestHomeServesLocalScriptsOnly` in `internal/httpapp/app_test.go`.
- Rejected: assembling router and middleware in `main`. That is only testable with a process harness, and policy drifts with bootstrap.
- Rejected: choosing filesystem roots inside `httpapp`. That couples composition to the embed and host layout.
- `newApp` returns `*chi.Mux` so tests can register probe routes. `New` returns `http.Handler`.

Related: [cors.md](cors.md), [csrf.md](csrf.md), [../config/cors-origins.md](../config/cors-origins.md), [../frontend/csp.md](../frontend/csp.md).
