# Gates of the working agreement. `make check` is what CI runs, minus the PR-only commit check.
# Needs: go, golangci-lint v2, staticcheck, gitleaks, JDK 21, Maven 3.9.
SHELL := /bin/bash
.DEFAULT_GOAL := help

GO_DIR   := go
JAVA_DIR := java
FUZZTIME ?= 10s
# package:target pairs for `make fuzz`
FUZZ := ./internal/domain:FuzzParseTicketID ./internal/adapters/filestore:FuzzDecode ./sim:FuzzParseTrace ./sim:FuzzParseFaultPlan

.PHONY: help hooks guards test-guards go-lint go-test go-cover fuzz java-test java-verify test mutation check

help: ## list the targets
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | sed 's/:.*## /\t/'

hooks: ## enable the versioned git hooks in this clone
	scripts/install-hooks.sh

guards: ## gitleaks over history + PII grep over tracked files
	gitleaks git . --no-banner --redact -c .gitleaks.toml
	scripts/guard-pii.sh

test-guards: ## self-test of commit-msg, guard-pii and gitleaks config
	scripts/test-guards.sh

go-lint: ## gofmt, vet, golangci-lint (strict + depguard), staticcheck
	cd $(GO_DIR) && test -z "$$(gofmt -l .)" || (cd $(GO_DIR) && gofmt -l . && exit 1)
	cd $(GO_DIR) && go vet ./...
	cd $(GO_DIR) && golangci-lint run ./...
	cd $(GO_DIR) && staticcheck ./...

go-test: ## Go tests with the race detector
	cd $(GO_DIR) && go test -race -count=1 ./...

go-cover: ## Go statement coverage per package and total
	cd $(GO_DIR) && go test -count=1 -coverprofile=coverage.out ./... && go tool cover -func=coverage.out | tail -1

fuzz: ## short run of every fuzz target (FUZZTIME=10s)
	cd $(GO_DIR) && for p in $(FUZZ); do \
	  go test -run='^$$' -fuzz="^$${p#*:}$$" -fuzztime=$(FUZZTIME) "$${p%%:*}" || exit 1; done

java-test: ## Maven tests only (Error Prone + NullAway run in compile)
	cd $(JAVA_DIR) && mvn -B -ntp test

java-verify: ## Maven verify
	cd $(JAVA_DIR) && mvn -B -ntp verify

test: go-test java-test ## all tests

mutation: ## PIT on the Java domain, fails below the declared threshold (pit.threshold in java/pom.xml)
	cd $(JAVA_DIR) && mvn -B -ntp org.pitest:pitest-maven:mutationCoverage

check: guards test-guards go-lint go-test java-verify mutation ## everything CI gates on
