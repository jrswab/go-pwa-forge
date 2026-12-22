# CSRF

No state-changing route exists in the request-serving surface at HEAD: `newApp` registers only `GET /` (`handlers.Home`) and the read-only `/static/*` and `/media/*` file routes. CSRF protection is therefore out of scope for code until a state-changing route is added.

## Constraint for derived projects

Derived projects must add CSRF protection when they add their first state-changing route (`POST`, `PUT`, `PATCH`, `DELETE`, or any other route that changes server state). Use a token strategy (synchronizer token or double-submit cookie) or an appropriate `SameSite` cookie policy for browser sessions; choose deliberately based on the auth model.

CORS is not CSRF protection. CORS controls whether a browser lets cross-origin JavaScript read responses; a cross-origin HTML form or simple request can still send state-changing requests without a CORS preflight. The existing CORS policy allows only `GET` and `OPTIONS` with exact origins and does not protect a future `POST` route.

```go
// internal/httpapp/app.go (current routes)
r.Get("/", handlers.Home)
```

```mermaid
flowchart LR
  get["GET / and file routes"] --> safe["No state change"]
  future["first POST/PUT/PATCH/DELETE"] --> csrf["Add CSRF protection"]
  cors["CORS policy"] -.->|"not CSRF protection"| future
```

## Invariants

- `newApp` registers only `GET /`; no state-changing handler exists at HEAD.
- The template's CORS middleware allows only `GET` and `OPTIONS` and is not a CSRF defense.
- Derived projects add CSRF protection before or with their first state-changing route; CORS is not a substitute.

## Rationale

- The template exposes no state-changing route, so CSRF protection belongs with the first state-changing route rather than as unused middleware.
- Rejected: shipping an unexercised CSRF middleware with no route to test it against.

Related: [composition.md](composition.md), [cors.md](cors.md), [../config/cors-origins.md](../config/cors-origins.md), [../frontend/csp.md](../frontend/csp.md).
