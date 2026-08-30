.PHONY: run build test check fmt vet key

run:
	go run ./cmd/server

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -o bin/otk-site ./cmd/server

test:
	go test -race ./...

vet:
	go vet ./...

fmt:
	gofmt -w cmd internal

check:
	test -z "$$(gofmt -l cmd internal)"
	go vet ./...
	go test ./...

key:
	openssl rand -base64 32
