TEMP_DIR := ./.tmp
GO ?= go
JOBS ?= 8

# Go modules in this repository.
MODULES := .

.DEFAULT_GOAL := help

# Tool versions #################################
BENCHSTAT_VERSION := v0.0.0-20261117185222-4febdb082b2c
GOLICENSES_VERSION := v5.0.1
GOLANGCI_VERSION := v2.14.0
GOFUMPT_VERSION := v0.12.0
GOVULNCHECK_VERSION := v1.10.0
GCI_VERSION := v0.13.7
MOCKGEN_VERSION := v0.6.0
GOTESTSUM_VERSION := v1.13.0
PROTOC_GEN_GO_VERSION := v1.33.0
PROTOC_GEN_GO_GRPC_VERSION := v1.3.0
GITLEAKS_VERSION := v8.18.4

GO_TOOLS := \
	golang.org/x/perf/cmd/benchstat@$(BENCHSTAT_VERSION) \
	github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION) \
	mvdan.cc/gofumpt@$(GOFUMPT_VERSION) \
	golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) \
	github.com/daixiang0/gci@$(GCI_VERSION) \
	go.uber.org/mock/mockgen@$(MOCKGEN_VERSION) \
	gotest.tools/gotestsum@$(GOTESTSUM_VERSION) \
	google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION) \
	google.golang.org/grpc/cmd/protoc-gen-go-grpc@$(PROTOC_GEN_GO_GRPC_VERSION) \
	github.com/zricethezav/gitleaks/v8@$(GITLEAKS_VERSION)

# Formatting variables #################################
BOLD := $(shell tput -T linux bold)
PURPLE := $(shell tput -T linux setaf 5)
GREEN := $(shell tput -T linux setaf 2)
CYAN := $(shell tput -T linux setaf 6)
RED := $(shell tput -T linux setaf 1)
RESET := $(shell tput -T linux sgr0)
TITLE := $(BOLD)$(PURPLE)
SUCCESS := $(BOLD)$(GREEN)
FAIL := $(BOLD)$(RED)

TOOL_DIR := $(CURDIR)/$(TEMP_DIR)
TOOL_STAMP := $(TEMP_DIR)/.tools-installed

# Tools installed into .tmp (e.g. mockgen for go generate) must be on PATH.
export PATH := $(TOOL_DIR):$(PATH)

define title
	@printf "$(TITLE)%s$(RESET)\n" "$(1)"
endef

# Test variables #################################
COVERAGE_THRESHOLD := 28  # the quality gate lower threshold for unit test total % coverage (by function statements)

## Bootstrapping targets #################################

.PHONY: bootstrap
bootstrap: $(TEMP_DIR) bootstrap-go bootstrap-tools ## Download and install all tooling dependencies (+ prep tooling in the ./.tmp dir)
	$(call title,Bootstrapping dependencies)
	@echo "$(SUCCESS)Done$(RESET)"

.PHONY: bootstrap-go
bootstrap-go:
	$(GO) mod download

$(TEMP_DIR):
	mkdir -p $@

.PHONY: bootstrap-tools
bootstrap-tools: $(TOOL_STAMP) ## Install all project tools into ./.tmp
	@:

$(TOOL_STAMP): $(TEMP_DIR) ## Install all project tools into ./.tmp
	curl -sSfL https://raw.githubusercontent.com/khulnasoft/go-licenses/master/golicenses.sh | sh -s -- -b $(TOOL_DIR)/ $(GOLICENSES_VERSION)
	printf '%s\n' $(GO_TOOLS) | xargs -P $(JOBS) -I{} env GOBIN=$(TOOL_DIR) $(GO) install {}
	@touch $@

.PHONY: generate
generate: bootstrap-tools ## Generate code
	$(call title,Generating code)
	$(TOOL_DIR)/gofumpt -l -w .
	$(GO) generate ./...

.PHONY: static-analysis
static-analysis: check-go-mod-tidy check-licenses ## Run all static analysis checks

.PHONY: check-licenses
check-licenses: bootstrap-tools ## Ensure transitive dependencies are compliant with the current license policy
	$(call title,Checking for license compliance)
	$(TOOL_DIR)/golicenses check ./...

## Testing targets #################################

.PHONY: unit
unit: bootstrap-tools ## Run unit tests (with coverage)
	$(call title,Running unit tests)
	@status=0; rm -f $(TEMP_DIR)/unit-coverage-*.txt; \
	for m in $(MODULES); do \
		name=$$(basename "$$m"); [ "$$m" = "." ] && name=root; \
		( cd "$$m" && "$(TOOL_DIR)/gotestsum" --format standard-verbose -- -coverprofile "$(CURDIR)/$(TEMP_DIR)/unit-coverage-$$name.txt" ./... ) || status=$$?; \
	done; \
	[ $$status -eq 0 ] || exit $$status; \
	first=1; : > $(TEMP_DIR)/unit-coverage-details.txt; \
	for f in $(TEMP_DIR)/unit-coverage-*.txt; do \
		if [ $$first -eq 1 ]; then head -1 "$$f" >> $(TEMP_DIR)/unit-coverage-details.txt; first=0; fi; \
		grep -v '^mode:' "$$f" >> $(TEMP_DIR)/unit-coverage-details.txt; \
	done; \
	.github/scripts/coverage.py $(COVERAGE_THRESHOLD) $(TEMP_DIR)/unit-coverage-details.txt

.PHONY: check-go-mod-tidy
check-go-mod-tidy:
	@ .github/scripts/go-mod-tidy-check.sh && echo "go.mod and go.sum are tidy!"

.PHONY: test
test:  ## Run tests; package=<dir> scopes to one package tree, exclude=<regex> skips matching packages
	@status=0; matched=0; \
	for m in $(MODULES); do \
		pkgs="$$($(GO) -C "$$m" list ./... 2>/dev/null)"; \
		if [ -n "$(package)" ]; then pkgs="$$($(GO) -C "$$m" list ./$(package)/... 2>/dev/null)"; fi; \
		if [ -n "$(exclude)" ]; then pkgs="$$(printf '%s\n' "$$pkgs" | grep -v '$(exclude)')"; fi; \
		if [ -z "$$pkgs" ]; then echo "Skipping module $$m (no packages matched)"; continue; fi; \
		matched=1; echo "Testing module $$m"; \
		$(GO) -C "$$m" test -v $$pkgs || status=$$?; \
	done; \
	[ $$matched -eq 1 ] || { echo "$(FAIL)No packages matched$(RESET)"; exit 1; }; \
	exit $$status

## Application targets #################################

.PHONY: fmt
fmt: bootstrap-tools ## Formats all go files
	$(call title,Formatting code)
	$(TOOL_DIR)/gofumpt -l -w -extra .
	$(TOOL_DIR)/gci write -s standard -s default -s "prefix(github.com/khulnasoft)" -s "prefix($$($(GO) list -m ))" --skip-generated .

.PHONY: sec
sec: bootstrap-tools ## Run security checks
	$(TOOL_DIR)/gitleaks detect .
	@status=0; \
	for m in $(MODULES); do \
		pkgs="$$($(GO) -C "$$m" list ./... 2>/dev/null | grep -v '/testhelper')"; \
		[ -n "$$pkgs" ] || continue; \
		( cd "$$m" && "$(TOOL_DIR)/govulncheck" $$pkgs ) || status=$$?; \
	done; \
	exit $$status

.PHONY: lint
lint: fmt bootstrap-tools ## Run linters on all go files
	@status=0; \
	for m in $(MODULES); do \
		echo "Linting module $$m"; \
		( cd "$$m" && "$(TOOL_DIR)/golangci-lint" run -v ) || status=$$?; \
	done; \
	[ $$status -eq 0 ] || exit $$status; \
	@$(MAKE) sec

.PHONY: lint-fix
lint-fix: fmt bootstrap-tools ## Run linters on all go files and fix them
	@status=0; \
	for m in $(MODULES); do \
		( cd "$$m" && "$(TOOL_DIR)/golangci-lint" run --fix -v ) || status=$$?; \
	done; \
	[ $$status -eq 0 ] || exit $$status; \
	@$(MAKE) sec

.PHONY: clean
clean: ## Remove bootstrapped tools and generated artifacts
	rm -rf $(TEMP_DIR)

## Halp! #################################

.PHONY: help
help:  ## Display this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "$(BOLD)$(CYAN)%-25s$(RESET)%s\n", $$1, $$2}'