# Summary

go-pwa-forge is a Go template for hypermedia web apps. It uses a Chi router composed in `internal/httpapp/app.go`, Templ views under `views/`, vendored Datastar v1.0.5 on the client (`static/datastar.js`), and Tailwind CSS. `main.go` handles process lifecycle, loads configuration from the environment, roots the static and media filesystems, and starts a bounded listener. The module path is `github.com/jrswab/go-htmx-forge`. Hardened deployment defaults and rationale live in the surface records: [http/summary.md](http/summary.md), [frontend/summary.md](frontend/summary.md), [ci/summary.md](ci/summary.md), and [ops/summary.md](ops/summary.md). `README.md`'s "Security defaults" section is the canonical user-facing summary. No state-changing route exists at HEAD; derived projects add CSRF protection with their first one ([http/csrf.md](http/csrf.md)).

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
