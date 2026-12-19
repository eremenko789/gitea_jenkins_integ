# --- Локальный e2e-стенд (Gitea + Jenkins + webhook-service) ---

.PHONY: e2e-deps e2e-build e2e-up e2e-down e2e-clean e2e-test e2e-report e2e

# Зависимости генератора отчёта (Playwright и Chromium).
e2e-deps:
	cd e2e && if [ ! -d node_modules ]; then npm ci --no-audit --no-fund; fi
	cd e2e && npx playwright install chromium

# Linux-бинарник webhook-service для контейнера e2e-стенда.
e2e-build:
	mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=$$(go env GOARCH) CGO_ENABLED=0 go build -o $(BUILD_DIR)/webhook-service-linux ./cmd/webhook-service

# Поднять стенд Gitea + Jenkins + webhook-service в docker compose и дождаться готовности.
e2e-up: e2e-build
	docker compose -f e2e/docker-compose.yml up -d --build --wait --force-recreate

# Остановить контейнеры стенда (данные и тома сохраняются).
e2e-down:
	docker compose -f e2e/docker-compose.yml down

# Остановить стенд и удалить тома с данными Gitea/Jenkins.
e2e-clean:
	docker compose -f e2e/docker-compose.yml down -v

# Только e2e-тесты против уже поднятого стенда (без генерации отчёта).
e2e-test:
	go test -tags=e2e -count=1 -v ./e2e/...

# Сформировать Markdown и PDF отчёт со скриншотами Gitea и Jenkins по reports/results.json.
e2e-report: e2e-deps
	cd e2e && node report/generate.mjs

# Полный цикл: поднять стенд, выполнить все e2e-сценарии и сгенерировать отчёт.
e2e: e2e-up e2e-deps
	@set +e; \
	go test -tags=e2e -count=1 -v ./e2e/...; test_status=$$?; \
	(cd e2e && node report/generate.mjs); report_status=$$?; \
	if [ $$test_status -ne 0 ]; then exit $$test_status; fi; \
	exit $$report_status
