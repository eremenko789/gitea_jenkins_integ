# Правила для разработчиков

## Структура Makefile

Основной [Makefile](../Makefile) содержит только общие настройки (`SHELL`, цель по умолчанию) и подключает через `include` сгруппированные файлы из каталога `makefiles/`:

- [makefiles/variables.mk](../makefiles/variables.mk) — общие переменные (`BINARY`, `BUILD_DIR`, `IMAGE`, `GO_FILES`).
- [makefiles/build.mk](../makefiles/build.mk) — `all`, `build`, `fmt`, `tidy`, `lint`, `ci`, `clean`.
- [makefiles/test.mk](../makefiles/test.mk) — `test` (юнит- и интеграционные тесты с покрытием).
- [makefiles/run.mk](../makefiles/run.mk) — локальный запуск: `run-server`, `run-check`, `run-check-debug`, `run-build`.
- [makefiles/docker.mk](../makefiles/docker.mk) — `docker-build`, `docker-run`, `docker-compose`.
- [makefiles/e2e.mk](../makefiles/e2e.mk) — цели локального E2E-стенда `e2e-*`.

## Команды Makefile

Основные цели (см. [Makefile](../Makefile)):

| Команда | Описание |
|---------|----------|
| `make build` | Сборка бинарника в `bin/webhook-service`. |
| `make test` | Юнит-тесты с `-race` и покрытием (`./cmd/...`, `./internal/...`, `./pkg/...`), интеграционные тесты, вывод `go tool cover -func`, генерация `coverage.out` и `coverage.html`. |
| `make test-unit` | Только юнит-тесты с `-race` по `./internal/...` и `./pkg/...` (без покрытия). |
| `make test-integration` | Только интеграционные тесты (build tag `integration`); требуются переменные окружения, см. [docs/test/integration-requests.md](test/integration-requests.md). |
| `make lint` | `go vet ./...` и `go vet -tags=e2e ./e2e/...`. |
| `make fmt` | `gofmt -w` по всем Go-файлам. |
| `make tidy` | `go mod tidy`. |
| `make ci` | Последовательно: tidy, lint, test, build. |
| `make clean` | Удаление `bin/`, `coverage.out` и `coverage.html`. |
| `make docker-build` | Сборка Docker-образа. |
| `make docker-run` | Сборка и запуск контейнера (порт 8081, монтирование config.example.yaml). |
| `make docker-compose` | `docker compose up -d --build`. |
| `make e2e` | Полный цикл локальных E2E: собрать Linux-бинарник, поднять стенд `e2e/docker-compose.yml`, прогнать тесты `-tags=e2e`, сгенерировать отчёт `e2e/reports/e2e-report.md` и `e2e/reports/e2e-report.pdf` со скриншотами. |
| `make e2e-up` / `make e2e-down` / `make e2e-clean` | Поднять стенд Gitea + Jenkins / остановить / остановить и удалить тома. |
| `make e2e-test` | Только E2E-тесты против поднятого стенда. |
| `make e2e-report` | Только генерация Markdown/PDF отчёта по `e2e/reports/results.json`. |
| `make e2e-deps` | Установка npm-зависимостей (`playwright`) и Chromium для скриншотов/PDF. |
| `make e2e-build` | Сборка Linux-бинарника `bin/webhook-service-linux` для контейнера стенда. |
| `make run-server` | `go run ./cmd/webhook-service run -config ./config.yaml --debug`. |
| `make run-check` | `go run ./cmd/webhook-service check -config ./config.yaml`. |

Перед коммитом рекомендуется выполнять `make ci`.

## CI pipeline

Workflow: [.github/workflows/ci.yml](../.github/workflows/ci.yml).

- **Триггеры**: pull_request; push в ветку `main`; push тегов `v*.*.*`.
- **Job test**: checkout, Go 1.22, `make tidy`, `make lint`, `make test` (тесты + покрытие + HTML), загрузка артефактов `coverage.out` и `coverage.html`.
- **Job build**: после test, матрица сборки (linux/386, amd64, arm, arm64) → артефакты бинарников.
- **Job release**: только при push тега; скачивание артефактов сборки, создание GitHub Release с приложением всех бинарников (через softprops/action-gh-release).

## Линт и форматирование

- Линт: `go vet ./...` и `go vet -tags=e2e ./e2e/...` (цель `make lint`).
- Форматирование: `gofmt -w` по списку Go-файлов (цель `make fmt`). Стиль кода — стандартный gofmt.

## Тесты и покрытие

Правила TDD, запуска тестов и синхронизации документации для агентов закреплены в [AGENTS.md](../AGENTS.md).

- **TDD:** разработка начинается с тестов — сначала тест на новое или изменённое поведение, затем реализация и рефакторинг; тесты пишутся до внесения изменений в код.
- **После любых изменений:** прогоняй тесты (`go test ./...`; полный набор с покрытием — `make test` или `make ci`) и добивайся высокого уровня покрытия добавленного или изменённого кода, включая граничные и негативные сценарии.
- **Локальные E2E:** при добавлении значительной функциональности или функциональности, изменяющей пользовательский опыт, обязательно запускай локальные E2E-тесты (`make e2e`; также доступны `make e2e-up`, `make e2e-test`, `make e2e-down`). Требуется Docker.
- **Тесты:** `make test` — юнит-тесты с покрытием, интеграционные тесты, генерация `coverage.out` и `coverage.html`. В CI артефактами публикуются оба файла. Только юнит без покрытия: `make test-unit`.
- **Интеграционные тесты:** тесты с build tag `integration` в `internal/jenkins/integration_test.go` и `internal/gitea/integration_test.go`. Запуск: `make test-integration`. Без переменных окружения (JENKINS_BASE_URL, GITEA_BASE_URL, GITEA_TOKEN) тесты пропускаются (skip). Примеры запросов и условия запуска: [docs/test/integration-requests.md](test/integration-requests.md).
- **Документация по тестам:** вся в поддиректории [docs/test/](test/): оглавление — [test/README.md](test/README.md); тест-планы по функциям — [test/test-plans.md](test/test-plans.md); локальный E2E-стенд Gitea + Jenkins, сценарии и отчёт — [test/e2e.md](test/e2e.md).
- **E2E-стенд:** `e2e/docker-compose.yml` (Gitea, Jenkins, init, webhook-service), `e2e/e2e_test.go` и `e2e/support_test.go` (build tag `e2e`), `e2e/report/generate.mjs` (Playwright: скриншоты Gitea/Jenkins, Markdown и PDF). Отчёты пишутся в `e2e/reports/` (в `.gitignore`). CI по-прежнему запускает `make lint` (включая vet e2e-пакета) и `make test`; сам стенд запускается локально через `make e2e`.

Файлы тестов: `cmd/webhook-service/check_test.go`, `internal/config/config_test.go`, `internal/server/server_test.go`, `internal/processor/processor_test.go`, `internal/processor/checks_test.go`, `internal/processor/conventional_checks_test.go`, `internal/processor/open_prs_checks_test.go`, `internal/checks/checks_test.go`, `internal/checks/conventional_test.go`, `internal/checks/open_prs_test.go`, `internal/checks/glob_test.go`, `internal/conventional/validate_test.go`, `internal/jobpattern/jobpattern_test.go`, `internal/jenkins/client_test.go`, `internal/gitea/client_test.go`, `internal/gitea/commits_test.go`, `internal/gitea/open_prs_test.go`, `pkg/webhook/types_test.go`.

## Релизы и артефакты

- Релиз создаётся при пуше тега вида `v*.*.*` (например `v1.0.0`).
- В Release попадают бинарники из job build: `webhook-service-linux-386`, `webhook-service-linux-amd64`, `webhook-service-linux-arm`, `webhook-service-linux-arm64`.
- Имя и описание релиза по умолчанию совпадают с именем тега; при необходимости их можно настроить в workflow или в интерфейсе GitHub.
