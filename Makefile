GO ?= go
PREFIX ?= /usr/local
DESTDIR ?=

.PHONY: all build test vet check install clean

all: build

build:
	CGO_ENABLED=0 $(GO) build -buildvcs=false -trimpath -o areon .

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

check: test vet

install: build
	install -d "$(DESTDIR)$(PREFIX)/bin"
	install -m 0755 areon "$(DESTDIR)$(PREFIX)/bin/areon"

clean:
	rm -f areon
