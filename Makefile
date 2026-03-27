BINARY_NAME=budgie
VERSION?=0.0.0-dev
GIT_COMMIT?=$(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE?=$(shell date -u '+%Y-%m-%dT%H:%M:%SZ')
LDFLAGS=-ldflags "-X github.com/feverdream-dev/budgie/pkg/version.Version=$(VERSION) -X github.com/feverdream-dev/budgie/pkg/version.GitCommit=$(GIT_COMMIT) -X github.com/feverdream-dev/budgie/pkg/version.BuildDate=$(BUILD_DATE)"

.PHONY: all setup dev build test lint e2e bench clean demo

all: build

setup:
	go mod tidy
	cd web && npm install

dev:
	@echo "Starting Budgie in development mode..."
	@echo "Not yet implemented - Phase 2"

build: build-go build-web

build-go:
	go build $(LDFLAGS) -o bin/$(BINARY_NAME) ./cmd/budgie

build-web:
	cd web && npm run build

test:
	go test ./... -race -count=1 -timeout 120s
	cd web && npm run test -- --run

test-integration:
	go test ./test/integration/... -race -count=1 -timeout 300s

test-e2e:
	go test ./test/e2e/... -race -count=1 -timeout 600s

lint: lint-go lint-web

lint-go:
	golangci-lint run ./...

lint-web:
	cd web && npm run lint

fmt:
	gofmt -w .
	cd web && npm run format

e2e: test-e2e

bench:
	go test ./... -bench=. -benchmem -timeout 300s -run=^$$

clean:
	rm -rf bin/
	rm -rf web/dist/
	rm -rf web/node_modules/

demo:
	@echo "Starting Budgie demo scenario..."
	@echo "Not yet implemented - Phase 2"

docker-build:
	docker build -t budgie:$(VERSION) .

release:
	@echo "Building release artifacts..."
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-amd64 ./cmd/budgie
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o bin/$(BINARY_NAME)-linux-arm64 ./cmd/budgie
