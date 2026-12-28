.PHONY: all setup build check lint check-exceptions check-dependencies check-small-test-coverage check-side-effects check-comments check-test-helpers check-test-names check-fixed-values check-functions check-side-effect-statements check-white-box check-scenarios check-merge-commits test-check-merge-commits check-fixup-commits test-check-fixup-commits test-check-commit test-deny-git-flags check-no-edits-on-default-branch check-no-docs-staged fmt test-small test-medium test-acceptance test-tools help

all: check build

setup: ## Enable the git hooks in .githooks
	git config core.hooksPath .githooks

build: ## Build the binary
	go build -o aoni .

check: lint check-exceptions check-dependencies test-small check-small-test-coverage check-side-effects check-comments check-test-helpers check-test-names check-fixed-values check-functions check-side-effect-statements check-white-box check-scenarios check-merge-commits test-check-merge-commits test-check-fixup-commits test-check-commit test-deny-git-flags test-tools ## Run all checks guarding a commit

lint: ## Run linters and format checks
	scripts/lint.sh

check-exceptions: ## Check that no exception other than nolint is used
	scripts/check-exceptions.sh

check-dependencies: ## Check that every module is in the allowlist
	scripts/check-dependencies.sh

check-small-test-coverage: ## Judge small-test coverage outside side-effect packages
	scripts/judge-small-test-coverage.sh out/small.cover

check-side-effects: ## Judge the system calls of small tests
	scripts/judge-side-effects.sh out/traces

check-comments: ## Check that code has no comments other than directives
	scripts/check-comments.sh

check-test-helpers: ## Check that test files declare only Test, Fuzz and Example functions
	scripts/check-test-helpers.sh

check-test-names: ## Check that every test is named when <target> with <given conditions> then returns <expected>
	scripts/check-test-names.sh

check-fixed-values: ## Check that literals in tests appear only in parameterized test tables
	scripts/check-fixed-values.sh

check-functions: ## Check that production code has none of the prohibited functions
	scripts/check-functions.sh

check-side-effect-statements: ## Check that side-effect packages are statements only
	scripts/check-side-effect-statements.sh

check-white-box: ## Check that white-box tests depend on their target and types only
	scripts/check-white-box.sh

check-scenarios: ## Check that every scenario without a matching @sha carries @skip
	scripts/check-scenarios.sh

check-merge-commits: ## Check that the branch holds no merge commit
	scripts/check-merge-commits.sh

test-check-merge-commits: ## Run the cases of the merge-commit check
	scripts/test-check-merge-commits.sh

check-fixup-commits: ## Check that the branch holds no fixup or squash commit
	scripts/check-fixup-commits.sh

test-check-fixup-commits: ## Run the cases of the fixup-commit check
	scripts/test-check-fixup-commits.sh

test-check-commit: ## Run the cases of the commit-message check
	scripts/test-check-commit.sh

test-deny-git-flags: ## Run the cases of the git flag hook fallback
	scripts/test-deny-git-flags.sh

check-no-edits-on-default-branch: ## Check that the working tree does not change on master
	scripts/check-no-edits-on-default-branch.sh

check-no-docs-staged: ## Check that no staged change touches docs/
	scripts/check-no-docs-staged.sh

fmt: ## Apply formatters
	scripts/golangci-lint.sh fmt
	cd tools && ../scripts/golangci-lint.sh fmt

test-small: ## Run small tests once, recording coverage and system calls
	scripts/test-small.sh

test-medium: ## Run medium tests, recording coverage
	mkdir -p out
	go test -tags=medium -timeout 300s -coverpkg=./... -coverprofile=out/medium.cover ./...

test-acceptance: ## Run acceptance tests against a binary built from the working tree
	scripts/test-acceptance.sh

test-tools: ## Run small tests of the checks in tools
	go -C tools test -tags=small ./...

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "%-12s %s\n", $$1, $$2}'
