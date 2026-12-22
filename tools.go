//go:build tools

package main

// This file pins code-generation and lint tools in go.mod/go.sum so `go run`
// executes checksummed versions instead of resolving unpinned modules.
import (
	_ "github.com/a-h/templ/cmd/templ"
	_ "github.com/golangci/golangci-lint/v2/cmd/golangci-lint"
)
