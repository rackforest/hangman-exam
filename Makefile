LINTER_MODULE := github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8
STATICTEST_MODULE := honnef.co/go/tools/cmd/staticcheck@v0.6.1
GOSEC_MODULE := github.com/securego/gosec/v2/cmd/gosec@v2.22.10

.PHONY: run
run:
	go run ./cmd/hangman/...

.PHONY: gofmt
gofmt:
	go fmt ./...

.PHONY: vet
vet:
	go vet ./...

.PHONY: test
test:
	go test -v -covermode=count -coverprofile=coverage.out ./...

.PHONY: lint
lint:
	go run $(LINTER_MODULE) run ./...

.PHONY: statictest
statictest:
	go run $(STATICTEST_MODULE) ./...

.PHONY: gosec
gosec:
	go run $(GOSEC_MODULE) ./...

.PHONY: check
check: gofmt vet lint statictest gosec test

