# Mem map

Index of `.mem/`. Read this first, then `terminology.md` and `summary.md`, then the files for the surface you change.

- [summary.md](summary.md) - project snapshot
- [terminology.md](terminology.md) - domain terms
- [practices.md](practices.md) - patterns that recur in the code
- [ci/](ci/summary.md) - GitHub Actions CI and deploy pipeline
  - [deploy-pipeline.md](ci/deploy-pipeline.md) - SHA-pinned actions, branch sanitization, tools pattern
- [ops/](ops/summary.md) - OpenBSD service operation
  - [openbsd-service.md](ops/openbsd-service.md) - rc.d script, `www` privilege drop, `/var/www/logs` ownership
- [http/](http/summary.md) - HTTP request-serving surface
  - [composition.md](http/composition.md) - `httpapp` seam and the `main.go` boundary
  - [cors.md](http/cors.md) - CORS scope on app routes
  - [csrf.md](http/csrf.md) - no state-changing routes at HEAD; CSRF constraint for derived projects
- [config/](config/summary.md) - environment configuration
  - [cors-origins.md](config/cors-origins.md) - `CORS_ALLOWED_ORIGINS` parsing and validation
- [frontend/](frontend/summary.md) - Datastar-first UI
  - [csp.md](frontend/csp.md) - app-wide CSP and the Datastar eval trade-off
- [conventions/](conventions/summary.md) - repo rules for records and working docs
  - [anchor-tags.md](conventions/anchor-tags.md) - `@anchor:` tags and the `TAGS.md` index
  - [working-docs.md](conventions/working-docs.md) - gitignored `docs/plans/` and `docs/notes/`
  - [decision-records.md](conventions/decision-records.md) - `.mem/` replaces `LOG.md` as the decision record
  - [records-review.md](conventions/records-review.md) - records review and the stale-reference check
