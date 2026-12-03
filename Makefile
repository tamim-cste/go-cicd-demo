.PHONY: fmt fmt-check lint test test-integration coverage

fmt:
	gofmt -w .

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "Unformatted files:"; gofmt -l .; exit 1)

lint:
	golangci-lint run

test:
	go test ./... -race -cover

test-integration:
	go test -tags=integration -race ./internal/store/... -v

coverage:
	go test ./... -race -coverprofile=coverage.out
	go tool cover -func=coverage.out
