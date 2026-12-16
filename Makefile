BINARY_NAME=go-findjob

build:
	go build -o ${BINARY_NAME} ./cmd/pipeline/main.go

test:
	go test -v

vet:
	go vet ./...

fmt:
	go fmt

run:
	go run ./cmd/pipeline
