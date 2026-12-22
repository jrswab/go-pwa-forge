# Frontend

Server-rendered HTML from Templ, with Datastar for client behavior. `views/layout/base.templ` loads the vendored `static/datastar.js` (Datastar v1.0.5) as an ES module. All scripts are self-hosted static files; no template loads a CDN script or inline script. The app-wide CSP and its Datastar eval trade-off live in [csp.md](csp.md).

## Rules

- Build behavior from `data-*` attributes and backend patches first. Write a `<script>` only where neither can (see `AGENTS.md`, Frontend: Datastar).
- Handlers render through `handlers.Render` (`handlers/render.go`), which takes a Templ component and an explicit status. On a render failure it logs the error server-side and sends the client only a generic `internal server error` message; `err.Error()` is never written to the response, and the pre-render status stays committed.

```go
// handlers/home.go
func Home(w http.ResponseWriter, r *http.Request) {
	Render(w, r, home.Show(), http.StatusOK)
}
```

## Current state

- The layout loads the vendored Datastar v1.0.5 bundle at `/static/datastar.js`, not HTMX. No template references `static/htmx.min.js`, which is still in `static/`.
- `views/layout/base.templ` loads `/static/sw-register.js`, which registers `/static/sw.js` when service workers are available.
- `views/home/home_content.templ` loads `/static/pwa-install.js`. On `DOMContentLoaded`, `getDeviceType()` reads `navigator.userAgent` and returns `ios`, `android`, or `desktop`; it adds that class to `body` and swaps the install instructions for iOS/Android.

```mermaid
flowchart LR
  home["handlers.Home"] --> render["handlers.Render"]
  render --> show["home.Show"]
  show --> base["layout.Base"]
  base -->|"static/datastar.js"| browser["Browser"]
  base -->|"static/sw-register.js"| sw["Service Worker"]
  show -->|"static/pwa-install.js"| install["Install hints"]
```

Related: [../http/composition.md](../http/composition.md), [csp.md](csp.md).
