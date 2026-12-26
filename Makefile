.PHONY: dev-server dev-web build build-web build-server test docker-up docker-down apk

build: build-web build-server

build-web:
	cd web && npm install && npm run build

build-server:
	mkdir -p dist
	go mod tidy
	CGO_ENABLED=0 go build -ldflags="-s -w" -o dist/sonora ./cmd/sonora

test:
	go test -v ./...

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

apk:
	chmod +x scripts/build-apk.sh && ./scripts/build-apk.sh
