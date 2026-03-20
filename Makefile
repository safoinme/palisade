.PHONY: build test test-coverage lint vet policy-test docker clean install

BINARY := palisade
BUILD_DIR := ./cmd/palisade
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

build:
	go build $(LDFLAGS) -o $(BINARY) $(BUILD_DIR)

test:
	go test ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out
	@echo "---"
	@go tool cover -func=coverage.out | grep total

lint:
	golangci-lint run ./...

vet:
	go vet ./...

policy-test:
	opa test policies/ -v

docker:
	docker build -t palisade:$(VERSION) .

clean:
	rm -f $(BINARY) coverage.out
	rm -rf .palisade/

install: build
	cp $(BINARY) $(GOPATH)/bin/$(BINARY) 2>/dev/null || cp $(BINARY) /usr/local/bin/$(BINARY)
