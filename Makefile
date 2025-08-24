.DEFAULT_GOAL := build

export GOPRIVATE := gitlab.cmdcentral.xyz

VERSION 	?= $(shell git describe --tags --always --dirty)
COMMIT   	?= $(shell git rev-parse --short HEAD)
DATE     	?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS  	?= -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)
BUILD_FLAGS ?= -v
ARCH        ?= $(shell go env GOARCH)
GOARCH      ?= $(ARCH)
OS          ?= $(shell go env GOOS)
GOOS        ?= $(OS)
PACKAGE_DIR ?= packages
SOURCES := $(wildcard *.go)

.PHONY: check
check: test lint

.PHONY: lint
lint:
	golangci-lint run ./...

.PHONY: test
test:
	go test -race -cover ./...

.PHONY: build
build: 
	GOARCH=$(GOARCH) GOOS=$(GOOS) go build -o bin/reprepro-api $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" $(SOURCES)

.PHONY: clean
clean:
	rm -rf ./bin
	rm -rf $(PACKAGE_DIR)

.PHONY: package
package:
	$(MAKE) build GOOS=linux
	mkdir -p $(PACKAGE_DIR)
	VERSION=$(VERSION) nfpm package \
		--config nfpm.yaml \
		--target $(PACKAGE_DIR)/reprepro-api_$(VERSION)_$(ARCH).deb

.PHONY: package-all
package-all: package-amd64 package-arm64

.PHONY: package-amd64
package-amd64:
	$(MAKE) package ARCH=amd64 GOARCH=amd64

.PHONY: package-arm64
package-arm64:
	$(MAKE) package ARCH=arm64 GOARCH=arm64