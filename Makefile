.PHONY: build run-server run-web test clean

build:
	go build -o bin/server ./cmd/server
	go build -o bin/web ./cmd/web
	@mkdir -p bin/web-assets
	@cp cmd/web/index.html bin/web-assets/
	@cp cmd/web/app.js bin/web-assets/
	@cp cmd/web/style.css bin/web-assets/

run-server:
	go run ./cmd/server/main.go

run-web:
	go run ./cmd/web/main.go

test:
	go test ./...

clean:
	rm -rf bin/

install-deps:
	go mod download

.DEFAULT_GOAL := build

