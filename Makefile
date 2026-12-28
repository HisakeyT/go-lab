.PHONY: run test lint fmt build

run:
	go run ./cmd/go-lab

test:
	go test ./...

lint:
	go vet ./...
	@test -z "$$(gofmt -l cmd internal security)" || (gofmt -l cmd internal security; exit 1)

fmt:
	gofmt -w cmd internal security

build:
	go build -o bin/go-lab ./cmd/go-lab
