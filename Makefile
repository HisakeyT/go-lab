.PHONY: run test lint fmt build

run:
	go run ./cmd/go-lab

test:
	go test ./...

lint:
	go vet ./...
	@test -z "$$(gofmt -l cmd internal)" || (gofmt -l cmd internal; exit 1)

fmt:
	gofmt -w cmd internal

build:
	go build -o bin/go-lab ./cmd/go-lab
