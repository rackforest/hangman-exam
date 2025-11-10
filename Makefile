.PHONY: gofmt
gofmt:
	go fmt ./...

.PHONY: vet
vet:
	go vet ./...

.PHONY: test
test:
	go test ./...

.PHHONY: check
check: gofmt vet test