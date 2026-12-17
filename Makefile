.PHONY: build run test vet

build:
	go build -o bin/seikogw ./cmd/seikogw

run:
	go run ./cmd/seikogw

test:
	go test ./...

vet:
	go vet ./...
