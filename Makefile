.PHONY: all build serve mcp ctl clean deps

GO := go
BIN_DIR := ./bin
CMD_DIR := ./cmd

all: build

deps:
	$(GO) mod tidy
	$(GO) mod download

build: deps
	@mkdir -p $(BIN_DIR)
	$(GO) build -o $(BIN_DIR)/docxer-mcp $(CMD_DIR)/mcp/
	$(GO) build -o $(BIN_DIR)/docxer-serve $(CMD_DIR)/serve/
	$(GO) build -o $(BIN_DIR)/docxer-ctl $(CMD_DIR)/ctl/
	$(GO) build -o $(BIN_DIR)/docxer-crawl $(CMD_DIR)/crawl/
	$(GO) build -o $(BIN_DIR)/docxer-index $(CMD_DIR)/index-docs/
	$(GO) build -o $(BIN_DIR)/docxer-idx $(CMD_DIR)/index/
	@echo "Build complete:"
	@ls -lh $(BIN_DIR)/

serve: build
	$(BIN_DIR)/docxer-serve

mcp: build
	$(BIN_DIR)/docxer-mcp

ctl: build
	$(BIN_DIR)/docxer-ctl

clean:
	rm -rf $(BIN_DIR)

reset: clean
	rm -rf data

test: test-unit
	@echo "All tests passed"

test-unit:
	$(GO) test -tags=unit -count=1 ./tests/suites/unit/...

test-integration:
	$(GO) test -tags=integration -count=1 ./tests/suites/integration/...

test-smoke:
	$(GO) test -tags=smoke -count=1 ./tests/suites/smoke/...

test-reality:
	$(GO) test -tags=reality -count=1 ./tests/suites/reality/...

test-all: test-unit test-integration test-smoke test-reality
	@echo "All test suites passed"

tester:
	$(GO) build -o $(BIN_DIR)/tester $(CMD_DIR)/tester/

vet:
	$(GO) vet ./...

lint: vet
	@echo "Lint passed"

cross-build:
	@echo "Testing cross-compilation..."
	GOOS=linux GOARCH=amd64 $(GO) build -o /dev/null ./cmd/mcp
	GOOS=linux GOARCH=arm64 $(GO) build -o /dev/null ./cmd/mcp
	GOOS=darwin GOARCH=amd64 $(GO) build -o /dev/null ./cmd/mcp
	GOOS=darwin GOARCH=arm64 $(GO) build -o /dev/null ./cmd/mcp
	GOOS=windows GOARCH=amd64 $(GO) build -o /dev/null ./cmd/mcp
	GOOS=windows GOARCH=arm64 $(GO) build -o /dev/null ./cmd/mcp
	@echo "Cross-compilation passed"
