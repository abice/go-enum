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
	GOBIN=$(shell pwd)/bin $(GO) install $(1)
endef

GOVERALLS=bin/goveralls
MOCKGEN=bin/mockgen
deps: $(MOCKGEN)

PACKAGES='./example' './example/globs'

.PHONY: all build deps fmt vet test cover tc clean assert-no-changes generate example install update-snapshots verify ci pullimages snapshots build_docker coveralls

all: build fmt test example cover install

build: deps
	if [ ! -d bin ]; then mkdir bin; fi
	$(GO) build -v -o bin/go-enum -ldflags='-X "main.version=example" -X "main.commit=example" -X "main.date=example" -X "main.builtBy=example"' .

fmt:
	-$(GO) fmt ./...

vet:
	$(GO) vet ./... && $(GO) vet --tags=example ./example/...

test: generate
	$(GO) test -v -race -shuffle on -coverprofile=coverage.out ./...
	$(GO) test -v -race -shuffle on --tags=example ./example/...

cover: test
	$(GO) tool cover -html=coverage.out -o coverage.html

tc: test cover

coveralls: $(GOVERALLS)
	$(GOVERALLS) -coverprofile=coverage.out -service=$(SERVICE) -repotoken=$(COVERALLS_TOKEN)

clean:
	rm -f bin/go-enum
	rm -f coverage.out coverage.html
	rm -rf coverage/
	rm -rf bin/
	rm -rf dist/
	$(GO) clean

assert-no-changes:
	@status="$$(git status --porcelain)" || exit $$?; \
	if [ -n "$$status" ]; then \
		echo "git changes found: $$status"; \
		exit 1; \
	fi

generate: build
	$(GO) generate --tags=example $(PACKAGES)

install:
	$(GO) install

example: build
	$(GO) generate --tags=example ./example/...

update-snapshots:
	UPDATE_SNAPSHOTS=true $(GO) test ./generator

verify:
	$(MAKE) test
	$(MAKE) vet
	$(MAKE) assert-no-changes

bin/mockgen: go.sum
	$(call goinstall,github.com/golang/mock/mockgen)

bin/goveralls: go.sum
	$(call goinstall,github.com/mattn/goveralls)

# snapshots: snapshots_1.17
snapshots: snapshots_1.27

snapshots_%: clean
	echo "##### updating snapshots for golang $* #####"
	docker run --rm -i -w /app -v $(shell pwd):/app --entrypoint /bin/sh golang:$* -c './update-snapshots.sh || true'

ci: docker_1.26
ci: docker_1.27

docker_%:
	echo "##### testing golang $* #####"
	docker run --rm -i -w /app -v $(shell pwd):/app --entrypoint /bin/sh golang:$* -c 'make clean && make'

pullimages: pullimage_1.26
pullimages: pullimage_1.27

pullimage_%:
	docker pull golang:$*

build_docker:
	KO_DOCKER_REPO=abice/go-enum VERSION=$(GITHUB_REF) COMMIT=$(GITHUB_SHA) DATE=$(DATE) BUILT_BY=$(USER) ko build --bare --local
