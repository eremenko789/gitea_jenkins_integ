# Требования

## Язык и версия

- **Go**: 1.22 (указано в [go.mod](../go.mod) как 1.22.2; в CI используется 1.22). Окружение сборки и тестов должно соответствовать этой версии.

## ОС и окружение

- Сборка и запуск возможны на Linux, macOS, Windows (стандартный Go toolchain).
- CI выполняется на `ubuntu-latest`.
- Для Docker-образа используется Linux (Dockerfile: `GOOS=linux`).

## Зависимости

- Зависимости Go перечислены в [go.mod](../go.mod) (например `gopkg.in/yaml.v3`). Обновление: `make tidy` или `go mod tidy`.
- Внешние сервисы: Gitea (API и webhook), Jenkins (REST API с Basic Auth). Версии не фиксируются в документации; достаточно совместимости API (webhook Pull Request с `base.ref` и `head.sha`, комментарии к issue/PR, список файлов PR, статусы коммита, Jenkins tree API для списка джоб).

## Переменные окружения

- Приложение не требует обязательных переменных окружения для работы. Конфигурация загружается из файла, путь к которому задаётся флагом `-config`.
- В Dockerfile задаётся `ENV CONFIG_FILE=/etc/webhook/config.yaml`, но исполняемый файл использует путь из аргументов командной строки в ENTRYPOINT, а не из переменной окружения.

## Локальный E2E-стенд

- **Docker и Docker Compose** — запуск Gitea (`gitea/gitea:1.22`), Jenkins (`jenkins/jenkins:lts-jdk17` + `e2e/jenkins/Dockerfile`), `debian:12` для `webhook-service` и одноразового init-контейнера.
- **Go** — сборка Linux-бинарника `bin/webhook-service-linux` (`make e2e-build`) и запуск тестов с build tag `e2e`.
- **Node.js и npm** — генератор отчёта `e2e/report/generate.mjs` и Playwright (`playwright` 1.66.1, Chromium устанавливается `npx playwright install chromium` целью `make e2e-deps`).
- **Порты хоста:** `3000` (Gitea), `8080` (Jenkins), `18081` (webhook-service). Их можно переопределить только правкой `e2e/docker-compose.yml` и переменных окружения тестов/отчёта (см. [docs/test/e2e.md](test/e2e.md)).
- Подробности и переменные окружения E2E — в [docs/test/e2e.md](test/e2e.md).
