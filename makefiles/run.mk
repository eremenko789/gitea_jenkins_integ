.PHONY: run-server run-check run-check-debug run-build

run-server:
	go run ./cmd/webhook-service run -config ./config.yaml --debug

run-check:
	go run ./cmd/webhook-service check -config ./config.yaml

run-check-debug:
	go run ./cmd/webhook-service check -config ./config.yaml --debug

run-build: build
	./bin/webhook-service -config ./config.yaml
