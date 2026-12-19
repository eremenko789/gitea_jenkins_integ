.PHONY: all build fmt tidy lint ci clean

all: build

fmt:
	gofmt -w $(GO_FILES)

tidy:
	go mod tidy

lint:
	go vet ./...
	go vet -tags=e2e ./e2e/...

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY) ./cmd/webhook-service

ci: tidy lint test build

clean:
	rm -rf $(BUILD_DIR) coverage.out coverage.html
