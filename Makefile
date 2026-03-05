VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build lint test vet ci clean install

build:
	go build -ldflags "$(LDFLAGS)" -o kubectl-configctl .

lint:
	golangci-lint run ./...

test:
	go test -race ./...

vet:
	go vet ./...

ci: vet test lint

clean:
	rm -f kubectl-configctl

install: build
	cp kubectl-configctl ~/bin/kubectl-configctl
