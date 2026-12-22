# Content Security Policy

`internal/httpapp/app.go` sets one app-wide `Content-Security-Policy` from the outermost `securityHeaders` middleware, alongside `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, and `Referrer-Policy: strict-origin-when-cross-origin`.

```go
const contentSecurityPolicy = "default-src 'self'; script-src 'self' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'"
```

## Datastar eval trade-off

`static/datastar.js` is Datastar v1.0.5, vendored byte-for-byte from `https://cdn.jsdelivr.net/gh/starfederation/datastar@v1.0.5/bundles/datastar.js` (SHA-256 `7380e0344b7f937d80ad70ededa1c28578173157ee4748be1850991491d911fd`). The trailing `//# sourceMappingURL=datastar.js.map` comment is kept from upstream; no source map is vendored, so devtools may request a missing map, which is a devtools-only request and not a page-load error. Its expression evaluator (`De` in the bundle) calls `Function(...e, t)` unless a CSP nonce is present, so a policy without `'unsafe-eval'` blocks every `data-*` expression. The template's current pages use no `data-*` attributes, but derived projects use Datastar and the shipped policy must work with it.

- Decision: keep `'unsafe-eval'` in `script-src` for Datastar compatibility.
- Rejected: removing `'unsafe-eval'` (breaks all Datastar expressions); per-request script nonces (needs dynamic rendering and complicates static caching).
- Revisit if Datastar ships a default evaluator that does not use `Function`.

## Inline styles

`views/home/home_content.templ` has one inline `style="font-size: 1.2rem"` on the PWA alert heading, and `static/output.css` is empty. `style-src` keeps `'unsafe-inline'` so rendering stays unchanged. All scripts are external self-hosted files: `/static/datastar.js`, `/static/sw-register.js`, and `/static/pwa-install.js`. `static/offline.html` uses the local `/static/output.css` stylesheet only (its Bootstrap CDN link is removed), with absolute `/static/manifest.json` and `/media/images/...` paths so it renders and resolves assets from `/static/offline.html`.

## Invariants

- `securityHeaders` is registered before `Compress`, `Logger`, and `Recoverer`, so headers are present on every response: home, static, media, 404, and recovered panics.
- No template or static page loads a CDN script or stylesheet or an inline script. `TestSecurityHeaders` asserts the exact CSP and security header values; `TestHomeServesLocalScriptsOnly` in `internal/httpapp/app_test.go` builds the composed handler from the repo `static/` directory, checks every script tag has a self-hosted `src` served 200 as `application/javascript`, and checks `/static/offline.html` has no CDN reference or relative asset paths.

```mermaid
flowchart LR
  req["Request"] --> sec["securityHeaders: CSP + nosniff + DENY + Referrer-Policy"]
  sec --> comp["Compress, Logger, Recoverer, CORS"]
  comp --> routes["/, /static/*, /media/*, 404"]
```

Related: [summary.md](summary.md), [../http/composition.md](../http/composition.md).
