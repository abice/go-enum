.DEFAULT_GOAL:=all
ifdef VERBOSE
V = -v
else
.SILENT:
endif

GO ?= go
COVERAGEDIR= coverage
SERVICE=local

ifdef GITHUB_ACTIONS
SERVICE=github
endif

DATE := $(shell date -u '+%FT%T%z')
GITHUB_SHA ?= $(shell git rev-parse HEAD)
GITHUB_REF ?= local

LDFLAGS += -X "main.version=$(GITHUB_REF)"
LDFLAGS += -X "main.commit=$(GITHUB_SHA)"
LDFLAGS += -X "main.date=$(DATE)"
LDFLAGS += -X "main.builtBy=$(USER)"
LDFLAGS += -extldflags '-static'

define goinstall
	mkdir -p $(shell pwd)/bin
	echo "Installing $(1)"
	GOBIN=$(shell pwd)/bin go install $(1)
endef

GOIMPORTS=bin/goimports
GOVERALLS=bin/goveralls
MOCKGEN=bin/mockgen
deps: $(MOCKGEN)
deps: $(GOIMPORTS)

# Keep in sync with the golangci-lint version in .github/workflows/build_and_test.yml
GOLANGCI_LINT_VERSION ?= v2.16.0
GOLANGCI_LINT=bin/golangci-lint-$(GOLANGCI_LINT_VERSION)
BENCHSTAT_VERSION ?= v0.0.0-20261209194708-331cfee220ce
BENCHSTAT=bin/benchstat

# Benchmark settings; override on the command line, e.g. `make bench BENCH_COUNT=10 BENCH_TIME=1s`.
# Defaults are tuned for a quick local run; CI uses longer settings (see .github/workflows/benchmark.yml).
BENCH ?= .
BENCH_SKIP ?=
BENCH_PKGS ?= generator example
BENCH_COUNT ?= 6
BENCH_TIME ?= 100ms

PACKAGES='./generator' './example'

.PHONY: all
all: build fmt test example cover install

build: deps
	$(GO) generate ./generator
	if [ ! -d bin ]; then mkdir bin; fi
	$(GO) build -v -o bin/go-enum -ldflags='-X "main.version=example" -X "main.commit=example" -X "main.date=example" -X "main.builtBy=example"'  .

fmt:
	-$(GO) fmt ./...

test: gen-test generate
	$(GO) test -v -race -shuffle on -coverprofile=coverage.out ./...
	$(GO) test -v -race -shuffle on --tags=example ./example

cover: gen-test test
	$(GO) tool cover -html=coverage.out -o coverage.html

tc: test cover
coveralls: $(GOVERALLS)
	$(GOVERALLS) -coverprofile=coverage.out -service=$(SERVICE) -repotoken=$(COVERALLS_TOKEN)

clean:
	rm -f bin/go-enum
	rm -rf coverage/
	rm -rf bin/
	rm -rf dist/
	$(GO) clean

.PHONY: assert-no-changes
assert-no-changes:
	@if [ -n "$(shell git status --porcelain)" ]; then \
		echo "git changes found: $(shell git status --porcelain)"; \
		exit 1; \
	fi

.PHONY: generate
generate:
	$(GO) generate --tags=example $(PACKAGES)

gen-test: build
	$(GO) generate --tags=example $(PACKAGES)

install:
	$(GO) install

phony: clean tc build

.PHONY: example
example:
	$(GO) generate ./example/...

bin/goimports: go.sum
	$(call goinstall,golang.org/x/tools/cmd/goimports)

bin/mockgen: go.sum
	$(call goinstall,github.com/golang/mock/mockgen)

bin/goveralls: go.sum
	$(call goinstall,github.com/mattn/goveralls)

$(GOLANGCI_LINT):
	mkdir -p bin/.golangci-lint-tmp
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/$(GOLANGCI_LINT_VERSION)/install.sh | sh -s -- -b bin/.golangci-lint-tmp $(GOLANGCI_LINT_VERSION)
	mv bin/.golangci-lint-tmp/golangci-lint $@
	rm -rf bin/.golangci-lint-tmp
	ln -sf $(notdir $@) bin/golangci-lint

$(BENCHSTAT):
	$(call goinstall,golang.org/x/perf/cmd/benchstat@$(BENCHSTAT_VERSION))

.PHONY: tools
tools: deps $(GOLANGCI_LINT) $(BENCHSTAT)

# Like CI (only-new-issues), report only issues introduced since master.
# Run `make lint LINT_FLAGS=` to lint the whole repository.
LINT_FLAGS ?= --new-from-merge-base=origin/master

.PHONY: lint
lint: $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) run $(LINT_FLAGS) ./...

# Runs benchmarks in $(BENCH_PKGS) (generator and/or example). Output is benchstat compatible.
.PHONY: bench
bench:
ifneq (,$(filter generator,$(BENCH_PKGS)))
	$(GO) test -run='^$$' -bench='$(BENCH)' -skip='$(BENCH_SKIP)' -benchmem -count=$(BENCH_COUNT) -benchtime=$(BENCH_TIME) ./generator
endif
ifneq (,$(filter example,$(BENCH_PKGS)))
	$(GO) test --tags=example -run='^$$' -bench='$(BENCH)' -skip='$(BENCH_SKIP)' -benchmem -count=$(BENCH_COUNT) -benchtime=$(BENCH_TIME) ./example
endif

# snapshots: snapshots_1.17
snapshots: snapshots_1.27

snapshots_%: clean
	echo "##### updating snapshots for golang $* #####"
	docker run -i -t -w /app -v $(shell pwd):/app --entrypoint /bin/sh golang:$* -c './update-snapshots.sh || true'

.PHONY: ci
ci: docker_1.26
ci: docker_1.27

docker_%:
	echo "##### testing golang $* #####"
	docker run -i -t -w /app -v $(shell pwd):/app --entrypoint /bin/sh golang:$* -c 'make clean && make'

.PHONY: pullimages
pullimages: pullimage_1.26
pullimages: pullimage_1.27

pullimage_%:
	docker pull golang:$*

build_docker:
	KO_DOCKER_REPO=abice/go-enum VERSION=$(GITHUB_REF) COMMIT=$(GITHUB_SHA) DATE=$(DATE) BUILT_BY=$(USER) ko build --bare --local
