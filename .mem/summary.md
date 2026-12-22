# Summary

go-pwa-forge is a Go template for hypermedia web apps. It uses a Chi router composed in `internal/httpapp/app.go`, Templ views under `views/`, vendored Datastar v1.0.5 on the client (`static/datastar.js`), and Tailwind CSS. `main.go` handles process lifecycle, loads configuration from the environment, roots the static and media filesystems, and starts a bounded listener. The module path is `github.com/jrswab/go-htmx-forge`. Security defaults are app-wide CSP and headers in `internal/httpapp/app.go`, self-hosted scripts, request timeouts and 1 MiB header/body caps, no directory listings, generic render errors, `0640` logs and gitignored runtime state, SHA-pinned CI actions and checksummed tools, and an unprivileged `www` OpenBSD service behind a host reverse proxy. No state-changing route exists at HEAD; derived projects add CSRF protection with their first one.

```mermaid
flowchart LR
  env["Environment"] --> cfg["config.Load"]
  cfg --> main["main.go"]
  main --> app["httpapp.New"]
  app --> router["Chi router"]
  router --> home["GET /"]
  router --> files["/static and /media"]
```

Related: [http/composition.md](http/composition.md), [config/summary.md](config/summary.md), [frontend/summary.md](frontend/summary.md).
