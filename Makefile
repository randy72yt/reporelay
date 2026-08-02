.PHONY: build test check install

build:
	go build -o bin/reporelay ./cmd/reporelay

test:
	go test ./...

check:
	go vet ./...
	go test ./...

install:
	go install ./cmd/reporelay
