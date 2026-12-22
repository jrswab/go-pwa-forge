### Settings & utilities ###

.PHONY: gen lint test coverage run prep check

GREEN  := \033[1;32m
RESET  := \033[0m

define banner
	@echo ""; echo "$(GREEN)$(1)$(RESET)"
endef

### targets ###

# templ and golangci-lint versions are pinned in go.mod/go.sum via tools.go.

gen:
	$(call banner,Generating templ.go files…)
	@go run github.com/a-h/templ/cmd/templ generate

lint:
	$(call banner,Running GolangCI-Lint…)
	@go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint run ./...

test:
	$(call banner,Running tests…)
	@go test -race -v -coverprofile=coverage.out ./...

coverage:
	$(call banner,Checking code coverage…)
	@go tool cover -func=coverage.out

### Composed targets ###

# Local dev run: build templates, then start server
run: gen
	$(call banner,Setting up environment and starting webserver…)
	@go run main.go -l

# “prep” for commit: everything should pass before you push
prep: gen lint test coverage

# CI lint only
check: lint
