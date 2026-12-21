GO ?= go
BIN ?= termcast

.PHONY: build check fmt vet test clean

build:
	$(GO) build -o $(BIN) ./cmd/termcast

fmt:
	gofmt -w cmd internal

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

check:
	gofmt -l cmd internal | (! grep .)
	$(GO) vet ./...
	$(GO) test ./...
	$(GO) build -o /dev/null ./cmd/termcast

clean:
	rm -f $(BIN)
