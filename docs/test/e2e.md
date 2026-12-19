# Локальный E2E-стенд Gitea + Jenkins

Стенд поднимает в Docker Compose настоящие Gitea и Jenkins, сервис `webhook-service` и init-контейнер, затем прогоняет end-to-end сценарии и формирует отчёт в Markdown и PDF со скриншотами.

## Запуск

Требования: Docker с Docker Compose, Go, Node.js/npm; Chromium для Playwright устанавливается `make e2e-deps`.

```bash
make e2e
```

Полный цикл: сборка Linux-бинарника (`make e2e-build`), подъём стенда (`make e2e-up`), E2E-тесты (`make e2e-test`), генерация отчёта (`make e2e-report`). Отчёт формируется и при падении тестов.

## Доступы и порты

| Сервис | URL на хосте | Учётные данные |
|--------|--------------|----------------|
| Gitea | http://localhost:3000 | `e2e` / `e2e-password` |
| Jenkins | http://localhost:8080 | `admin` / `admin` |
| webhook-service | http://localhost:18081 | `/health`, `/webhook` |

Внутри сети Docker: `webhook-service` обращается к `http://gitea:3000/api/v1` и `http://jenkins:8080`; Gitea отправляет вебхуки на `http://webhook-service:8080/webhook`.

## Артефакты

Каталог `e2e/reports/` добавлен в `.gitignore`:

- `e2e-report.md` — отчёт со сводкой, проверками, статусами, комментариями и скриншотами;
- `e2e-report.pdf` — тот же отчёт в PDF (A4);
- `screenshots/` — скриншоты страниц PR в Gitea и задач Jenkins;
- `results.json` — результаты сценариев для генератора отчёта.

## Команды Makefile

| Команда | Действие |
|---------|----------|
| `make e2e` | Полный цикл: стенд, тесты, отчёт. |
| `make e2e-up` | Собрать бинарник и поднять/пересоздать контейнеры стенда (тома сохраняются). |
| `make e2e-down` | Остановить контейнеры. |
| `make e2e-clean` | Остановить стенд и удалить тома. |
| `make e2e-test` | Только E2E-тесты против поднятого стенда. |
| `make e2e-report` | Только генерация отчёта по `e2e/reports/results.json`. |
| `make e2e-deps` | Установить npm-зависимости и Chromium для Playwright. |
| `make e2e-build` | Собрать Linux-бинарник `bin/webhook-service-linux`. |

## Переменные окружения

Значения по умолчанию соответствуют `e2e/docker-compose.yml`.

| Переменная | По умолчанию | Назначение |
|------------|--------------|------------|
| `WEBHOOK_URL` | `http://localhost:18081` | Адрес webhook-service на хосте. |
| `GITEA_URL` | `http://localhost:3000` | URL Gitea для API, вебхуков и скриншотов. |
| `GITEA_USER` | `e2e` | Пользователь Gitea. |
| `GITEA_PASSWORD` | `e2e-password` | Пароль Gitea. |
| `JENKINS_URL` | `http://localhost:8080` | URL Jenkins. |
| `JENKINS_USER` | `admin` | Пользователь Jenkins. |
| `JENKINS_PASSWORD` | `admin` | Пароль/токен Jenkins. |
| `E2E_WEBHOOK_TARGET_URL` | `http://webhook-service:8080/webhook` | URL вебхука в сети Docker. |
| `E2E_WEBHOOK_SECRET` | `e2e-webhook-secret` | HMAC-секрет вебхука. |
| `E2E_RESULTS` | `reports/results.json` (относительно `e2e/`) | Файл результатов тестов. |
| `E2E_REPORT_DIR` | каталог `results.json` | Каталог отчёта и скриншотов. |

## Примечания

- Сценарии покрывают все типы проверок, событие `synchronized`, выбор события триггерами (`opened`/`reopened`) и таймаут Jenkins; состав и ожидания — в `e2e/e2e_test.go`.
- Ветки и файлы в сценариях имеют уникальный суффикс запуска, поэтому тесты можно повторять на том же стенде без очистки томов.
- Стенд описан в `e2e/docker-compose.yml`; конфигурация сервиса — в `e2e/config/webhook.template.yaml`; токен Gitea создаётся `e2e/init/init.sh` один раз и хранится в томе.
- Для чистого старта: `make e2e-clean`, затем `make e2e-up`.
- `webhook-service` в стенде использует локально собранный бинарник под архитектуру хоста.
