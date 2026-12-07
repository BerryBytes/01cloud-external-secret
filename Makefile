BINARY  := bin/external-secret
IMAGE   ?= 01cloud-external-secret
TAG     ?= dev

.PHONY: all build test lint vuln fmt tidy docker clean

all: lint test build

build:
	CGO_ENABLED=0 go build -trimpath -o $(BINARY) .

test:
	go test -race -coverprofile=cover.out ./...

lint:
	golangci-lint run ./...

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

fmt:
	gofmt -w .

tidy:
	go mod tidy

docker:
	docker build -t $(IMAGE):$(TAG) .

clean:
	rm -rf bin cover.out
