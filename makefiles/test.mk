.PHONY: test

# Юнит-тесты с покрытием, интеграционные тесты, отчёт в консоль и coverage.html
test:
	go test -race -tags=integration -covermode=atomic -coverprofile=coverage.out ./cmd/... ./internal/... ./pkg/...
	go tool cover -func=coverage.out
	go tool cover -html=coverage.out -o coverage.html
