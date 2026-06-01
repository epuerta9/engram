.PHONY: help build test bench serve fmt vet

help: ## show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-8s\033[0m %s\n", $$1, $$2}'

build: ## build daemon + bench + core
	go build ./...

test: ## contract + baseline tests
	go test ./...

bench: ## long-horizon recall score (baseline forgets — beat it)
	go run ./cmd/bench

serve: ## run the memory daemon on 127.0.0.1:8744
	go run ./cmd/engramd

fmt: ## format
	gofmt -w .

vet: ## vet
	go vet ./...
