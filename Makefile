.PHONY: build client test demo deploy deploy-password

build: client
	CGO_ENABLED=0 go build -o build/blanket ./cmd/blanket

client: client/node_modules
	cd client && npm run build
	touch internal/web/dist/.gitkeep

client/node_modules: client/package-lock.json
	cd client && npm ci
	touch $@

test: client/node_modules
	go vet ./... && go test ./...
	cd client && npx tsc --noEmit && npm test

# The app with the days of 2026, on http://localhost:8080. Name: demo, password: demo.
demo: build
	BLANKET_YEAR=2026 BLANKET_DATA_DIR=data/demo BLANKET_COOKIE_SECURE=false BLANKET_ADDR=127.0.0.1:8080 \
	BLANKET_USERNAME=demo BLANKET_PASSWORD_HASH="$$(echo demo | build/blanket hash-password)" build/blanket

# To zoot (blanket.bananajuice.net); see README.md.
deploy:
	deploy/deploy-ssh.sh deploy

deploy-password:
	deploy/deploy-ssh.sh password
