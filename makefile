# generated-from:0f1cfb3f9faa0c83355794c5720cb80c30b77f4fcb2887d31d2887bd169db413 DO NOT REMOVE, DO UPDATE

PLATFORM=$(shell uname -s | tr '[:upper:]' '[:lower:]')
PWD := $(shell pwd)

ifndef VERSION
	VERSION := $(shell git describe --tags --abbrev=0)
endif

COMMIT_HASH :=$(shell git rev-parse --short HEAD)
DEV_VERSION := dev-${COMMIT_HASH}

USERID := $(shell id -u $$USER)
GROUPID:= $(shell id -g $$USER)

export GOPRIVATE=github.com/moov-io

all: install update build

.PHONY: install
install:
	go mod tidy
	go mod vendor

build:
	go build -ldflags "-X github.com/moov-io/iso8583.Version=${VERSION}" -o bin/iso8583 github.com/moov-io/iso8583/cmd/iso8583

GOROOT_PATH=$(shell go env GOROOT)
WASM_124=$(GOROOT_PATH)/lib/wasm/wasm_exec.js
WASM_123=$(GOROOT_PATH)/misc/wasm/wasm_exec.js
TARGET_DIR=./docs/webui/assets

# The web UI shows the version it was built from: the tag for a build at a
# release tag, and the full output of git describe for any other build, so a
# development build never shows the last release as its version.
WEBUI_VERSION ?= $(shell git describe --tags --always)
# The build writes docs/webui/assets, which git tracks. The page decides if
# the build is a release from this check, which leaves that folder out.
# A tree that git cannot read counts as modified.
WEBUI_MODIFIED ?= $(shell if s=$$(git status --porcelain -- . ':(exclude)docs/webui/assets' 2>/dev/null) && [ -z "$$s" ]; then echo false; else echo true; fi)

.PHONY: build-webui
build-webui:
	@if [ -f "$(WASM_124)" ]; then \
		cp "$(WASM_124)" "$(TARGET_DIR)/wasm_exec.js"; \
	else \
		cp "$(WASM_123)" "$(TARGET_DIR)/wasm_exec.js"; \
	fi
	GOOS=js GOARCH=wasm go build -ldflags "-X github.com/moov-io/iso8583.Version=$(WEBUI_VERSION) -X main.sourceModified=$(WEBUI_MODIFIED)" -o $(TARGET_DIR)/iso8583.wasm ./docs/webui/

.PHONY: dist-webui
dist-webui: build-webui
	git config user.name "moov-bot"
	git config user.email "oss@moov.io"
	git add ./docs/webui/assets/wasm_exec.js ./docs/webui/assets/iso8583.wasm
	@if git diff --cached --quiet; then \
		echo "No changes to commit"; \
	else \
		git commit -m "chore: updating wasm webui [skip ci]"; \
	fi
	git push origin HEAD

.PHONY: setup
setup:
	docker-compose up -d --force-recreate --remove-orphans

.PHONY: check
check:
ifeq ($(OS),Windows_NT)
	@echo "Skipping checks on Windows, currently unsupported."
else
	@wget -O lint-project.sh https://raw.githubusercontent.com/moov-io/infra/master/go/lint-project.sh
	@chmod +x ./lint-project.sh
	GOLANGCI_LINTERS=gosec COVER_THRESHOLD=75.0 ./lint-project.sh
endif

.PHONY: teardown
teardown:
	-docker-compose down --remove-orphans

docker: docker-fuzz

docker-fuzz:
	docker build --pull -t moov/iso8583fuzz:$(VERSION) . -f Dockerfile-fuzz
	docker tag moov/iso8583fuzz:$(VERSION) moov/iso8583fuzz:latest

docker-push:
	docker push moov/iso8583fuzz:${VERSION}

# Extra utilities not needed for building

run: update build
	./bin/iso8583

test: update
	go test -cover github.com/moov-io/iso8583/...

.PHONY: bench
bench:
	go test . -count=6 -cpu=2 -run '^$$' -bench '^(BenchmarkMarshaling|BenchmarkUnpacking)$$' -benchmem > output.raw.txt
	python3 scripts/bench-median.py output.raw.txt | tee output.txt

.PHONY: clean
clean:
ifeq ($(OS),Windows_NT)
	@echo "Skipping cleanup on Windows, currently unsupported."
else
	@rm -rf cover.out coverage.txt misspell* staticcheck*
	@rm -rf ./bin/
endif

# For open source projects

# From https://github.com/genuinetools/img
.PHONY: AUTHORS
AUTHORS:
	@$(file >$@,# This file lists all individuals having contributed content to the repository.)
	@$(file >>$@,# For how it is generated, see `make AUTHORS`.)
	@echo "$(shell git log --format='\n%aN <%aE>' | LC_ALL=C.UTF-8 sort -uf)" >> $@

dist: clean build
ifeq ($(OS),Windows_NT)
	CGO_ENABLED=1 GOOS=windows go build -o bin/iso8583.exe ./cmd/iso8583/
else
	CGO_ENABLED=1 GOOS=$(PLATFORM) go build -o bin/iso8583-$(PLATFORM)-amd64 ./cmd/iso8583/
endif
