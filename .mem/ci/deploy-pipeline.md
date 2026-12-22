# Deploy pipeline

The workflows in `.github/workflows/` run third-party code and construct remote deploy paths. Both surfaces are pinned: every action `uses:` is a full commit SHA, and every deploy path is built from a sanitized value or a fixed literal.

## Workflow shape

`pr-workflow.yml` triggers on pushes to non-master branches; `prod-workflow.yml` triggers on pushes to master. Both have `lint` (`make check`) -> `test` (`go test -race ./...`) -> `deploy` jobs. The deploy job builds `GOOS=openbsd GOARCH=amd64`, gates server-contact steps on `env.HAS_DEPLOY_KEY == 'true'` (set from `secrets.SSH_PRIVATE_KEY != ''` at job `env`), and skips them in forks without secrets. `prod-workflow.yml` copies to the fixed `/var/www/` and restarts `appd` via `rcctl`; `pr-workflow.yml` copies to a per-branch directory under `/var/www/builds/`.

## Action pins

Every `uses:` in both workflows uses a full 40-character commit SHA with a short version comment:

| Action | Version | Commit SHA |
|--------|---------|------------|
| `actions/checkout` | v4 | `11d5960a326750d5838078e36cf38b85af677262` |
| `actions/setup-go` | v5 | `40f1582b2485089dde7abd97c1529aa768e1baff` |
| `appleboy/scp-action` | v0.1.7 | `917f8b81dfc1ccd331fef9e2d61bdc6c8be94634` |
| `appleboy/ssh-action` | v1.0.3 | `029f5b4aeeeb58fdfe1410a5d17f967dacf36262` |

`TestWorkflowActionsPinnedToFullSHA` in `deploy_pipeline_test.go` asserts every `uses:` entry matches `<owner>/<repo>@<40 hex>`.

## Branch-name sanitization

`pr-workflow.yml` deploy job passes `github.ref_name` only through an env var, sanitizes it in a dedicated step, and consumes the step output in the scp `target`. Raw `${{ github.ref_name }}` never reaches the target or the shell script.

```yaml
- name: Sanitize branch name
  id: branch
  env:
    BRANCH_NAME: ${{ github.ref_name }}
  run: |
    SAFE_BRANCH="$(printf '%s' "$BRANCH_NAME" | LC_ALL=C sed 's/[^A-Za-z0-9._-]/-/g' | LC_ALL=C cut -c1-200)"
    if command -v sha256sum >/dev/null 2>&1; then
      BRANCH_HASH="$(printf '%s' "$BRANCH_NAME" | sha256sum | cut -c1-8)"
    elif command -v shasum >/dev/null 2>&1; then
      BRANCH_HASH="$(printf '%s' "$BRANCH_NAME" | shasum -a 256 | cut -c1-8)"
    elif command -v openssl >/dev/null 2>&1; then
      BRANCH_HASH="$(printf '%s' "$BRANCH_NAME" | openssl dgst -sha256)"
      BRANCH_HASH="${BRANCH_HASH##* }"
      BRANCH_HASH="$(printf '%s' "$BRANCH_HASH" | cut -c1-8)"
    else
      echo "No SHA-256 tool available (tried sha256sum, shasum, openssl)" >&2
      exit 1
    fi
    printf 'name=%s-%s\n' "$SAFE_BRANCH" "$BRANCH_HASH" >> "$GITHUB_OUTPUT"

- name: Copy app binary to server
  uses: appleboy/scp-action@917f8b81dfc1ccd331fef9e2d61bdc6c8be94634 # v0.1.7
  with:
    target: /var/www/builds/${{ steps.branch.outputs.name }}/
```

The allowed set is `[A-Za-z0-9._-]`; `sed` runs under `LC_ALL=C`, so every other byte (including each byte of a non-ASCII character) becomes `-`. Since `/` and `\` are replaced, the result is a single path segment under `/var/www/builds/`. The sanitized portion is truncated to 200 characters before appending the hash, so the directory component is at most 209 bytes and stays under OpenBSD's 255-byte filename limit. A short SHA-256 hash of the original `BRANCH_NAME` is appended so distinct branches that sanitize identically (for example `feature/login` and `feature-login`) do not collide in the deploy directory. The hash prefers `sha256sum`, falls back to `shasum -a 256`, then `openssl dgst -sha256` (taking the token after the last space), so local tests also work on macOS where `sha256sum` is absent; the first 8 hex characters are kept. `TestPRWorkflowSanitizesBranchName` extracts the workflow's run block, executes it with hostile `BRANCH_NAME` values (`feat/x;rm -rf /`, `../../etc`, spaces, `$()`, backticks, quotes, shell separators), and asserts the output contains only allowed characters, fits in 255 bytes, and `path.Clean` stays inside `/var/www/builds/`. `TestPRWorkflowSanitizerAvoidsCollisions` asserts `feature/login` and `feature-login` produce different outputs. `TestPRWorkflowSanitizerHashFallback` runs the script with a PATH containing no `sha256sum` and only `shasum` or `openssl` (skipping a subtest only if that tool is absent) and asserts the same hash. `TestPRWorkflowSanitizerTruncatesLongBranchNames` asserts 247- and 300-character branches and non-ASCII bytes truncate to the first 200 sanitized characters plus `-<hash>` and stay within 255 bytes.

```mermaid
flowchart LR
  ref["github.ref_name"] --> env["env: BRANCH_NAME"]
  env --> sed["printf + LC_ALL=C sed [^A-Za-z0-9._-] -> - + cut -c1-200"]
  env --> hash["printf + sha256sum | shasum -a 256 | openssl dgst -sha256 + cut -c1-8"]
  sed --> out["$GITHUB_OUTPUT name=<safe>-<hash>"]
  hash --> out
  out --> target["scp target: /var/www/builds/<name>/"]
```

Rejected: quoting inside the action's own shell invocation. The action's quoting is outside this repo's control, so the value is constrained before it reaches the action.

## Tools pattern

Code-generation and lint tools are pinned in `go.mod`/`go.sum` through a build-tagged `tools.go` at the repo root, so `go run` executes checksummed versions instead of resolving unpinned modules from the module proxy/sumdb.

```go
//go:build tools

package main

import (
	_ "github.com/a-h/templ/cmd/templ"
	_ "github.com/golangci/golangci-lint/v2/cmd/golangci-lint"
)
```

`Makefile` targets:

```makefile
gen:
	@go run github.com/a-h/templ/cmd/templ generate

lint:
	@go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint run ./...
```

Effective versions (`go list -m github.com/a-h/templ github.com/golangci/golangci-lint/v2`): templ `v0.3.819`, golangci-lint `v2.1.6`. `go.mod` stays on the Go 1.23 line (`go 1.23.0`, `toolchain go1.23.5`). `TestMakefileToolsUseModuleGoSum` checks Makefile command lines use `go run` without `@version`, then verifies effective resolution: `go list -m -json` reports the expected versions with no `Replace`, `go list` resolves both tool packages, and `go.sum` has checksum entries for both module versions.

Related: [summary.md](summary.md), [../practices.md](../practices.md).
