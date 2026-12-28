.PHONY: build client test test-backend test-frontend e2e demo deploy deploy-password

build: client
	CGO_ENABLED=0 go build -o build/blanket ./cmd/blanket

client: client/node_modules
	cd client && npm run build
	touch internal/web/dist/.gitkeep

client/node_modules: client/package-lock.json
	cd client && npm ci
	touch $@

test: test-backend test-frontend

test-backend:
	test -z "$$(gofmt -l cmd internal)" || { gofmt -d cmd internal; exit 1; }
	go vet ./...
	go test -race ./...

test-frontend: client/node_modules
	cd client && npx tsc --noEmit && npm test

# The whole app in Chrome and Firefox. One of them: make e2e BROWSER=firefox
BROWSER ?= chrome firefox
e2e: build e2e/node_modules
	cd e2e && npx tsc --noEmit && npx playwright test $(addprefix --project=,$(BROWSER))

e2e/node_modules: e2e/package-lock.json
	cd e2e && npm ci && npx playwright install chromium firefox
	touch $@

# The app with the days of 2026, on http://localhost:8080. Name: demo, password: demo.
demo: build
	BLANKET_YEAR=2026 BLANKET_DATA_DIR=data/demo BLANKET_COOKIE_SECURE=false BLANKET_ADDR=127.0.0.1:8080 \
	BLANKET_USERNAME=demo BLANKET_PASSWORD_HASH="$$(echo demo | build/blanket hash-password)" build/blanket

# To zoot (blanket.bananajuice.net); see README.md.
deploy:
	deploy/deploy-ssh.sh deploy

deploy-password:
	deploy/deploy-ssh.sh password
