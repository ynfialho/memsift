VERSAO  ?= dev
LDFLAGS := -X github.com/ynfialho/memsift/internal/cli.Versao=$(VERSAO)

.PHONY: build test vet fmt-check check install

build:
	go build -ldflags "$(LDFLAGS)" -o bin/curador ./cmd/curador

test:
	go test ./...

vet:
	go vet ./...

fmt-check:
	@test -z "$$(gofmt -l .)" || { echo "gofmt pendente em:"; gofmt -l .; exit 1; }

check: fmt-check vet test

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/curador
