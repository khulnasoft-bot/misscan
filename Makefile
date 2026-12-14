TEMP_DIR := ./.tmp

# Command templates #################################
LINT_CMD := $(TEMP_DIR)/golangci-lint run --tests=false
GOIMPORTS_CMD := $(TEMP_DIR)/gosimports -local github.com/khulnasoft

# Tool versions #################################
GOLANGCILINT_VERSION := v2.14.0
GOSIMPORTS_VERSION := v0.3.8
GOLICENSES_VERSION := v5.0.1
BENCHSTAT_VERSION := v0.0.0-20261209194708-331cfee220ce

# Formatting variables #################################
BOLD := $(shell tput -T linux bold)
PURPLE := $(shell tput -T linux setaf 5)
GREEN := $(shell tput -T linux setaf 2)
CYAN := $(shell tput -T linux setaf 6)
RESET := $(shell tput -T linux sgr0)
TITLE := $(BOLD)$(PURPLE)
SUCCESS := $(BOLD)$(GREEN)

# Test variables #################################
# NOTE: baseline threshold - pkg/providers is mostly schema declarations with few tests.
# Ratchet this toward 80 as test coverage is backfilled.
COVERAGE_THRESHOLD := 75  # the quality gate lower threshold for unit test total % coverage (by function statements)

define title
    @printf '$(TITLE)$(1)$(RESET)\n'
endef

.DEFAULT_GOAL := help

.PHONY: all
all: static-analysis test ## Run all checks (static analysis + tests)
	@printf '$(SUCCESS)All checks pass!$(RESET)\n'

.PHONY: static-analysis
static-analysis: check-go-mod-tidy lint check-licenses ## Run all static analysis checks

## Bootstrapping targets #################################

.PHONY: bootstrap
bootstrap: bootstrap-go bootstrap-tools $(TEMP_DIR) ## Download and install all tooling dependencies (+ prep tooling in the ./.tmp dir)
	$(call title,Bootstrapping dependencies)

# Note: golangci-lint is built from source instead of being downloaded as a release binary so
# that its internal go/types always matches the local toolchain; a release binary built with an
# older Go cannot read this module's export data and reports bogus typecheck errors.
.PHONY: bootstrap-tools
bootstrap-tools: $(TEMP_DIR)
	GOBIN=$(realpath $(TEMP_DIR)) go install golang.org/x/perf/cmd/benchstat@$(BENCHSTAT_VERSION)
	GOBIN=$(realpath $(TEMP_DIR)) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCILINT_VERSION)
	curl -sSfL https://raw.githubusercontent.com/khulnasoft/go-licenses/$(GOLICENSES_VERSION)/golicenses.sh | sh -s -- -b $(TEMP_DIR)/ $(GOLICENSES_VERSION)
	GOBIN="$(realpath $(TEMP_DIR))" go install github.com/rinchsan/gosimports/cmd/gosimports@$(GOSIMPORTS_VERSION)

.PHONY: bootstrap-go
bootstrap-go: ## Download Go module dependencies
	go mod download

$(TEMP_DIR):
	mkdir -p $(TEMP_DIR)

## Static analysis targets #################################

.PHONY: lint
lint: $(TEMP_DIR) ## Run gofmt + golangci lint checks
	$(call title,Running linters)
	# ensure there are no go fmt differences
	@printf "files with gofmt issues: [$(shell gofmt -l -s .)]\n"
	@test -z "$(shell gofmt -l -s .)"

	# run all golangci-lint rules
	$(LINT_CMD)
	@[ -z "$(shell $(GOIMPORTS_CMD) -d .)" ] || (echo "goimports needs to be fixed" && false)

	# go tooling does not play well with certain filename characters, ensure the common cases don't result in future "go get" failures
	$(eval MALFORMED_FILENAMES := $(shell find . | grep -e ':'))
	@bash -c "[[ '$(MALFORMED_FILENAMES)' == '' ]] || (printf '\nfound unsupported filename characters:\n$(MALFORMED_FILENAMES)\n\n' && false)"

.PHONY: format
format: $(TEMP_DIR) ## Auto-format all source code
	$(call title,Running formatting)
	gofmt -w -s .
	$(GOIMPORTS_CMD) -w .
	go mod tidy

.PHONY: lint-fix
lint-fix: format ## Auto-format all source code + run golangci lint fixers
	$(call title,Running lint fixers)
	$(LINT_CMD) --fix

.PHONY: check-licenses
check-licenses: $(TEMP_DIR) ## Ensure transitive dependencies are compliant with the current license policy
	$(call title,Checking for license compliance)
	$(TEMP_DIR)/golicenses check ./...

.PHONY: check-go-mod-tidy
check-go-mod-tidy: ## Ensure go.mod and go.sum are tidy
	@ .github/scripts/go-mod-tidy-check.sh && echo "go.mod and go.sum are tidy!"

## Testing targets #################################

.PHONY: test
test: ## Run all tests with the race detector
	$(call title,Running tests)
	go test -race ./...

.PHONY: unit
unit: $(TEMP_DIR) ## Run unit tests with coverage threshold enforcement
	$(call title,Running unit tests)
	go test -coverprofile $(TEMP_DIR)/unit-coverage-details.txt ./...
	@.github/scripts/coverage.py $(COVERAGE_THRESHOLD) $(TEMP_DIR)/unit-coverage-details.txt

.PHONY: typos
typos: ## Check for typos in the codebase
	which codespell || pip3 install codespell
	codespell -S funcs,.terraform,.git --ignore-words .codespellignore -f

.PHONY: fix-typos
fix-typos: ## Fix typos in the codebase
	which codespell || pip3 install codespell
	codespell -S funcs,.terraform --ignore-words .codespellignore -f -w -i1

.PHONY: schema
schema: ## Regenerate schemas
	go run ./cmd/schema generate

.PHONY: update-allowed-actions
update-allowed-actions: ## Update the list of allowed GitHub Actions
	go run ./cmd/allowed_actions

## Halp! #################################

.PHONY: help
help: ## Display this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "$(BOLD)$(CYAN)%-25s$(RESET)%s\n", $$1, $$2}'
