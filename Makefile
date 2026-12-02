export GOTOOLCHAIN=local

GO ?= go
GOCTL ?= goctl
NPM ?= npm

.PHONY: model test lint check

model:
	$(GO) run ./tools/modelgen

test:
	$(GO) test ./...

lint:
	@sf_goroot=$$($(GO) env GOROOT); \
	sf_unformatted=$$("$$sf_goroot/bin/gofmt" -l .) || exit $$?; \
	if [ -n "$$sf_unformatted" ]; then printf '%s\n' "$$sf_unformatted"; exit 1; fi
	$(GO) vet ./...

check: lint test web-check license-check license-test release-test acceptance-test

LICENSE_ROOT ?= .
.PHONY: license-check license-test
license-check:
	python3 tools/licenses/check.py --go "$(GO)" --root "$(LICENSE_ROOT)"

license-test:
	GO="$(GO)" python3 -m unittest discover -s tools/licenses -p 'test_*.py'

.PHONY: api
api:
	$(GOCTL) api go --api internal/app/restful/api/secfabric.api --dir internal/app/restful --home deploy/goctl/1.9.2 --style gozero
	$(GO) run ./tools/apinormalize internal/app/restful/internal/handler/routes.go

VERSION ?= dev
# Release metadata defaults to the checked-out commit; "-dirty" marks uncommitted changes.
GIT_SHA := $(shell git rev-parse --short HEAD 2>/dev/null)
GIT_DIRTY := $(shell [ -n "$(GIT_SHA)" ] && ! git diff --quiet HEAD -- 2>/dev/null && echo -dirty)
COMMIT ?= $(if $(GIT_SHA),$(GIT_SHA)$(GIT_DIRTY),unknown)
BUILD_TIME ?= unknown
CONFIG ?= internal/app/restful/etc/secfabric.yaml

.PHONY: migrate web build run
migrate:
	$(GO) run . migrate up --config $(CONFIG)

web:
	$(NPM) --prefix web run build
	rm -rf internal/webui/dist
	mkdir -p internal/webui/dist
	cp -R web/dist/. internal/webui/dist/

.PHONY: web-check
web-check:
	$(NPM) --prefix web run lint
	$(NPM) --prefix web test
	$(NPM) --prefix web run build

build: web
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags '-s -w -X github.com/JimWen/secfabric/cmd.Version=$(VERSION) -X github.com/JimWen/secfabric/cmd.Commit=$(COMMIT) -X github.com/JimWen/secfabric/cmd.BuildTime=$(BUILD_TIME)' -o bin/secfabric .

run:
	$(GO) run . serve --config $(CONFIG)

.PHONY: release release-test release-smoke
release: web license-check
	python3 tools/release/build.py --go "$(GO)" --version "$(VERSION)" --commit "$(COMMIT)" --build-time "$(BUILD_TIME)"

release-test:
	python3 -m unittest discover -s tools/release -p 'test_*.py'

.PHONY: acceptance-test
acceptance-test:
	python3 -m unittest discover -s tools/acceptance -p '*test*.py'

release-smoke:
	python3 tools/release/smoke.py --version "$(VERSION)"

.PHONY: perf
# Latency budgets need an otherwise idle machine, so they are not part of check.
perf:
	SF_TEST_PERF=1 $(GO) test -count=1 -run '^TestFederationFiveSourcePerformance$$' -v ./internal/dataquery

.PHONY: oapi oapi-check
oapi:
	python3 tools/oapi/generate.py --go "$(GO)" --goctl "$(GOCTL)"

oapi-check:
	python3 tools/oapi/generate.py --go "$(GO)" --goctl "$(GOCTL)" --check

.PHONY: datakind capability catalog
datakind:
	$(GO) run ./tools/datakind

capability:
	$(GO) run ./tools/capability

catalog: datakind capability
	$(GO) run ./tools/catalogbundle
	$(GO) run ./tools/cataloggen

.PHONY: mock-audit mock-audit-check
mock-audit:
	$(GO) run ./tools/mockaudit

mock-audit-check:
	$(GO) run ./tools/mockaudit --check

.PHONY: datasource-acceptance
# Build the current binary first; --browser inspects this same owned instance.
datasource-acceptance:
	$(GO) run ./tools/datasourceacceptance --binary bin/secfabric --browser
