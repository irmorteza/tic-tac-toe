.SILENT:

run-server:
	go run ./cmd/server/

run-client:
	go run ./cmd/client/

test:
	go test ./...

all:
	go build ./... && go vet ./... && gofmt -l . && go test ./... -race
tidy:
	go mod tidy
