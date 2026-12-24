GO ?= go
BIN ?= termcast
VERSION ?= 0.1.1
LDFLAGS ?= -s -w -X github.com/0froq/termcast/internal/cli.Version=$(VERSION)

PREFIX ?= $(HOME)/.local
INSTALL_FLAGS ?=

.PHONY: build check fmt vet test clean dist install uninstall release-notes

build:
	$(GO) build -o $(BIN) ./cmd/termcast

fmt:
	gofmt -w cmd internal scripts/release-notes scripts/release-thanks

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

check:
	sh -n scripts/install.sh
	gofmt -l cmd internal scripts/release-notes scripts/release-thanks | (! grep .)
	$(GO) vet ./...
	$(GO) test ./...
	$(GO) build -o /dev/null ./cmd/termcast

dist:
	rm -rf dist/termcast-$(VERSION) dist/termcast_$(VERSION)_darwin_*.tar.gz dist/SHA256SUMS
	mkdir -p dist/termcast-$(VERSION)
	cp README.md LICENSE THIRD_PARTY_NOTICES.md dist/termcast-$(VERSION)/
	CC="clang -arch x86_64" GOOS=darwin GOARCH=amd64 CGO_ENABLED=1 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o dist/termcast-$(VERSION)/termcast ./cmd/termcast
	tar -czf dist/termcast_$(VERSION)_darwin_amd64.tar.gz -C dist termcast-$(VERSION)
	CC="clang -arch arm64" GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o dist/termcast-$(VERSION)/termcast ./cmd/termcast
	tar -czf dist/termcast_$(VERSION)_darwin_arm64.tar.gz -C dist termcast-$(VERSION)
	cd dist && shasum -a 256 termcast_$(VERSION)_darwin_*.tar.gz > SHA256SUMS

install:
	./scripts/install.sh --prefix "$(PREFIX)" $(INSTALL_FLAGS)

uninstall:
	./scripts/install.sh --uninstall --prefix "$(PREFIX)" $(INSTALL_FLAGS)

release-notes:
	@$(GO) run ./scripts/release-notes $(VERSION) $(ARGS)

clean:
	rm -f $(BIN)
