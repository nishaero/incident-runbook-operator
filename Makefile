.PHONY: fmt vet lint test test-integration generate manifests docker-build help

BINARY_NAME=incident-runbook-operator
DOCKER_REGISTRY?=ghcr.io
DOCKER_IMAGE?=$(DOCKER_REGISTRY)/nishaero/$(BINARY_NAME)
VERSION?=latest

help:
	@echo "Available targets:"
	@echo "  fmt             - Format Go code"
	@echo "  vet             - Vet Go code"
	@echo "  lint            - Run golangci-lint"
	@echo "  test            - Run unit tests"
	@echo "  test-integration - Run integration tests with envtest"
	@echo "  generate        - Generate code (CRDs, RBAC, etc.)"
	@echo "  manifests       - Generate Kubernetes manifests"
	@echo "  docker-build    - Build Docker image"

fmt:
	go fmt ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

test:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

test-integration:
	go test -v -race ./internal/controller -coverprofile=coverage-integration.out

generate:
	go generate ./...
	controller-gen object:headerFile="hack/boilerplate.go.txt" paths="./..."

manifests:
	controller-gen crd rbac:roleName=incident-runbook-operator webhook paths="./..." output:crd:artifacts:config=config/crd/bases

docker-build:
	docker build -t $(DOCKER_IMAGE):$(VERSION) .
	docker build -t $(DOCKER_IMAGE):latest .
