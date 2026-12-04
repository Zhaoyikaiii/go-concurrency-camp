.DEFAULT_GOAL := help
.PHONY: help run grade grade-race mcp-add test check check-catalog generate

help:
	@echo make run                    - Open the lesson catalog
	@echo make run ID=L1-01           - Open a lesson
	@echo make grade ID=L1-01         - Grade and record an answer
	@echo make grade-race ID=L1-01    - Grade with the Go race detector
	@echo make mcp-add                - Register this checkout as the camp MCP server in Codex
	@echo make test                   - Test the training tool
	@echo make check                  - Run tests and go vet
	@echo make check-catalog          - Verify lesson index and grading manifest
	@echo make generate               - Regenerate Ent code from its schema

run:
	go run . $(if $(strip $(ID)),tui "$(strip $(ID))")

grade-race: race_flag := --race
grade grade-race:
	$(if $(strip $(ID)),,$(error Usage: make $@ ID=L1-01))
	go run . test "$(strip $(ID))" $(race_flag)

mcp-add:
	codex mcp add camp -- go -C "$(CURDIR)" run . mcp

test:
	go test ./...

check: test
	go vet ./...

check-catalog:
	go test ./internal/camp -count=1 -run "^(TestCatalogMatchesAllIndexedExercises|TestShippedGradingManifest)$$"

# Ent v0.14.5 uses the toolchain that produced the checked-in code.
generate: export GOTOOLCHAIN := go1.25.11
generate:
	go generate ./internal/ent
