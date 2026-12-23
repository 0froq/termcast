GO ?= go
BIN ?= termcast
VERSION ?= 0.1.0
GOARCH ?= $(shell $(GO) env GOARCH)
LDFLAGS ?= -s -w -X github.com/0froq/termcast/internal/cli.Version=$(VERSION)

PREFIX ?= $(HOME)/.local
INSTALL_FLAGS ?=

.PHONY: build check fmt vet test clean dist install uninstall

build:
	$(GO) build -o $(BIN) ./cmd/termcast

fmt:
	gofmt -w cmd internal

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

check:
	sh -n scripts/install.sh
	gofmt -l cmd internal | (! grep .)
	$(GO) vet ./...
	$(GO) test ./...
	$(GO) build -o /dev/null ./cmd/termcast

dist:
	rm -rf dist/termcast-$(VERSION)
	mkdir -p dist/termcast-$(VERSION)
	GOOS=darwin GOARCH=$(GOARCH) CGO_ENABLED=1 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o dist/termcast-$(VERSION)/termcast ./cmd/termcast
	cp README.md dist/termcast-$(VERSION)/README.md
	tar -czf dist/termcast_$(VERSION)_darwin_$(GOARCH).tar.gz -C dist termcast-$(VERSION)
	shasum -a 256 dist/termcast_$(VERSION)_darwin_$(GOARCH).tar.gz > dist/SHA256SUMS

install:
	./scripts/install.sh --prefix "$(PREFIX)" $(INSTALL_FLAGS)

uninstall:
	./scripts/install.sh --uninstall --prefix "$(PREFIX)" $(INSTALL_FLAGS)

clean:
	rm -f $(BIN)
