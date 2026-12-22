# CI and deploy pipeline

GitHub Actions workflows live in `.github/workflows/`. `pr-workflow.yml` runs lint, test, and deploy on pushes to non-master branches; `prod-workflow.yml` runs lint, test, and deploy on pushes to master and restarts the OpenBSD service. Every action reference is pinned to a full commit SHA, and tool versions resolve through the module's `go.mod`/`go.sum`.

- [deploy-pipeline.md](deploy-pipeline.md) - action pins, branch sanitization, and the tools pattern

```mermaid
flowchart LR
  push["push"] --> lint["lint: make check"]
  lint --> test["test: go test -race ./..."]
  test --> deploy["deploy: scp/ssh (gated by HAS_DEPLOY_KEY)"]
```

Related: [../practices.md](../practices.md).
