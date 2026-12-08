all: fmt vet lint test build

build test generate fmt vet:
	go $@ ./...

lint:
	golangci-lint run
