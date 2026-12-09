# Modified in the NumbBoi12/jsonui continuation: module build targets.
.PHONY: default build test vet cover fmt

default: build

build: test vet
	go build .

test:
	go test ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out
