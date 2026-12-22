# HTTP surface

The request-serving surface is `internal/httpapp`. It exposes one constructor, `New`, that returns the composed `http.Handler`. Routes, middleware order, and CORS policy are owned there. Only `GET /` and read-only file routes exist at HEAD; there are no state-changing routes. Process lifecycle stays in `main.go`.

- [composition.md](composition.md) - the seam, middleware order, routes, and invariants
- [cors.md](cors.md) - which routes CORS covers and how it is mounted
- [csrf.md](csrf.md) - no state-changing routes at HEAD and the CSRF constraint for derived projects

Origin parsing and validation are owned by [../config/cors-origins.md](../config/cors-origins.md).

```mermaid
flowchart LR
  main["main.go"] --> New["httpapp.New"]
  New --> composed["composed http.Handler"]
```
