.PHONY: all build-server build-cli clean fmt test testv

build: build-server build-cli

all: fmt build-server build-cli test

build-server:
	go build -o bin/server ./cmd/server

build-cli:
	go build -o bin/cli ./cmd/cli

test: fmt
	go test -race ./...

testv: fmt
	go test -v -race ./...

testf:
	go test -v -count=1 ./features

testfa:
	go test -v -count=1 ./features -run TestSprintA

testfb:
	go test -v -count=1 ./features -run TestSprintB

testc:
	go test -race -count=1 ./...

fmt:
	go fmt ./...

clean:
	rm -rf bin/
