BIN := tree-todo

.PHONY: build test run install fmt vet
build:
	go build -buildvcs=false -o $(BIN) ./cmd/tree-todo
test:
	go test ./...
run:
	go run ./cmd/tree-todo
install:
	go install ./cmd/tree-todo
fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')
vet:
	go vet ./...
