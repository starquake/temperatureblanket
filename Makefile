.PHONY: build client test test-backend test-frontend lint fmt golangci-version e2e demo deploy deploy-place deploy-password

build: client
	CGO_ENABLED=0 go build -o build/blanket ./cmd/blanket

client: client/node_modules
	cd client && npm run build
	touch internal/web/dist/.gitkeep

client/node_modules: client/package-lock.json
	cd client && npm ci
	touch $@

test: test-backend test-frontend

# Both write their coverage to build/coverage: backend.html, frontend/index.html.
test-backend:
	mkdir -p build/coverage
	go test -race -coverprofile=build/coverage/backend.out ./...
	go tool cover -html=build/coverage/backend.out -o build/coverage/backend.html
	@go tool cover -func=build/coverage/backend.out | tail -1

test-frontend: client/node_modules
	cd client && npx tsc --noEmit && npm test

# The version GitHub uses too; `brew upgrade golangci-lint` for a newer one.
GOLANGCI_VERSION := v2.16.0

lint:
	@golangci-lint version | grep -qF "version $(GOLANGCI_VERSION:v%=%) " || \
		{ echo "golangci-lint $(GOLANGCI_VERSION) is needed (see GOLANGCI_VERSION in the Makefile)"; exit 1; }
	golangci-lint run
	shellcheck deploy/*.sh .github/scripts/*.sh

fmt:
	golangci-lint fmt

golangci-version:
	@echo $(GOLANGCI_VERSION)

# The whole app, built with the race detector, in Chrome and Firefox. One of them: make e2e BROWSER=firefox
BROWSER ?= chrome firefox
e2e: client e2e/node_modules
	go build -race -o build/blanket-race ./cmd/blanket
	cd e2e && npx tsc --noEmit && npx playwright test $(addprefix --project=,$(BROWSER))

e2e/node_modules: e2e/package-lock.json
	cd e2e && npm ci && npx playwright install chromium firefox
	touch $@

# The app with the days of 2026 in De Bilt, on http://localhost:8080. Name: demo, password: demo.
demo: build
	BLANKET_LATITUDE=52.10 BLANKET_LONGITUDE=5.18 \
	BLANKET_YEAR=2026 BLANKET_DATA_DIR=data/demo BLANKET_COOKIE_SECURE=false BLANKET_ADDR=127.0.0.1:8080 \
	BLANKET_USERNAME=demo BLANKET_PASSWORD_HASH="$$(echo demo | build/blanket hash-password)" build/blanket

# To zoot (blanket.bananajuice.net); see README.md.
deploy:
	deploy/deploy-ssh.sh deploy

deploy-place:
	deploy/deploy-ssh.sh place

deploy-password:
	deploy/deploy-ssh.sh password
