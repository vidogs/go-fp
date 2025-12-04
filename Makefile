.PHONY: all
all: dep gen lint test

.PHONY: dep
dep:
	go mod tidy
	go mod download
	go mod vendor

.PHONY: gen
gen:
	go generate ./...

.PHONY: lint
lint:
	golangci-lint run --tests

.PHONY: go_test
go_test:
	GOMAXPROCS=4 go test ./... -p 4 -parallel 4 -count=1

.PHONY: test
test: go_test
