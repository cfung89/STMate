.PHONY: all build-server build-cli run-server run-cli clean fmt test

all: fmt build-server build-cli

build-server:
	go build -o bin/server ./cmd/server

build-cli:
	go build -o bin/cli ./cmd/cli

run-server:
	go build ./cmd/server

run-cli:
	go run ./cmd/cli

test: fmt
	go test -v -race ./...

fmt:
	go fmt ./...

clean:
	rm -rf bin/
