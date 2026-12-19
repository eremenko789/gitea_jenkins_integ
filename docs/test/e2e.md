# Локальный E2E-стенд Gitea + Jenkins

Стенд поднимает настоящие Gitea и Jenkins в Docker Compose вместе с сервисом `webhook-service` и прогоняет end-to-end сценарии по всем типам проверок. В конце формируется отчёт в Markdown и PDF со скриншотами страниц Gitea и Jenkins.

## Быстрый запуск

Требования: Docker с Docker Compose, Go (для сборки бинарника сервиса), Node.js/npm (Playwright для скриншотов и PDF). Chromium для Playwright устанавливается целью `make e2e-deps`.

```bash
make e2e
```

Команда выполняет полный цикл:

1. `make e2e-build` — собирает Linux-бинарник `bin/webhook-service-linux` для контейнера стенда.
2. `make e2e-up` — поднимает в Docker Compose сервисы `gitea`, `jenkins`, `init` и `webhook-service`, ждёт готовности.
3. `go test -tags=e2e -count=1 -v ./e2e/...` — создаёт ветки, коммиты и pull request в Gitea, проверяет статусы коммитов и комментарии, создаёт джобы и сборки Jenkins, проверяет событие `synchronized`, выбор события триггером (`reopened`) и таймаут ожидания джобы.
4. `node e2e/report/generate.mjs` — делает скриншоты Gitea и Jenkins через Playwright, генерирует Markdown и PDF.

Даже если тесты упали, отчёт формируется: в нём будут отмечены проваленные сценарии и проверки.

### Артефакты отчёта

После запуска создаются файлы (каталог `e2e/reports/` добавлен в `.gitignore`):

- `e2e/reports/e2e-report.md` — отчёт в Markdown со сводкой, проверками, статусами, комментариями и скриншотами;
- `e2e/reports/e2e-report.pdf` — тот же отчёт в PDF (A4) со встроенными скриншотами;
- `e2e/reports/screenshots/` — PNG-скриншоты страниц pull request в Gitea и джоб Jenkins;
- `e2e/reports/results.json` — машиночитаемые результаты сценариев, используется генератором отчёта.

## Доступы и порты стенда

| Сервис | URL на хосте | Учётные данные |
|--------|--------------|----------------|
| Gitea | http://localhost:3000 | пользователь `e2e`, пароль `e2e-password` |
| Jenkins | http://localhost:8080 | пользователь `admin`, пароль `admin` |
| webhook-service | http://localhost:18081 | эндпоинты `/health` и `/webhook` |

Внутри сети Docker:

- `webhook-service` обращается к Gitea как `http://gitea:3000/api/v1` и к Jenkins как `http://jenkins:8080`;
- Gitea отправляет вебхуки на `http://webhook-service:8080/webhook` с секретом `e2e-webhook-secret`;
- Jenkins возвращает URL джоб с `http://localhost:8080/`, чтобы ссылки в комментариях и скриншотах были доступны с хоста.

## Состав каталога `e2e/`

| Файл/каталог | Назначение |
|--------------|------------|
| `docker-compose.yml` | Стенд: `gitea` (`gitea/gitea:1.22`), `jenkins` (кастомный образ с init-скриптом), `init` (одноразовая инициализация Gitea и конфига сервиса), `webhook-service`. |
| `config/webhook.template.yaml` | Конфиг `webhook-service` для стенда: репозиторий `e2e/demo` с проверками `file_blacklist` и `conventional_commits` и триггерами `jenkins_job_link` для `events: [opened]` (шаблон `^PR-{{ .Number }}-build$`) и `events: [reopened]`, репозиторий `e2e/openprs` с проверкой `open_prs` и триггером для `opened` (шаблон `^openprs-PR-{{ .Number }}-build$`) и репозиторий `e2e/timeout` с триггером для `opened` (`^PR-{{ .Number }}-timeout$`, `timeout: 3s`). Во всех триггерах явно указаны `target_branches: [".*"]` и `initial_delay: 0s` для быстрых предсказуемых сценариев. Плейсхолдер `${GITEA_TOKEN}` заменяется при инициализации. |
| `init/init.sh` | Создаёт администратора Gitea `e2e`, генерирует access token со всеми scope (если токена ещё нет) и рендерит конфиг в общий volume `webhook-config`. |
| `jenkins/Dockerfile`, `jenkins/init.groovy.d/01-security.groovy` | Образ Jenkins: отключает мастер установки, создаёт пользователя `admin/admin` и задаёт `http://localhost:8080/` как URL Jenkins. |
| `webhook/Dockerfile` | Образ `webhook-service` на основе `debian:12` с бинарником `bin/webhook-service-linux`. |
| `e2e_test.go`, `support_test.go` | E2E-тесты с build tag `e2e`: HTTP-клиенты Gitea/Jenkins, подготовка репозиториев/веток/PR, ожидание статусов, комментариев и сборок, запись `results.json`. |
| `report/generate.mjs` | Генератор отчёта: вход в Gitea и Jenkins через Playwright, скриншоты, Markdown, HTML → PDF. |
| `package.json`, `package-lock.json` | Зависимость `playwright` для генератора отчёта. |

## Сценарии тестов

Все сценарии работают с реальными сервисами через их HTTP API; ветки и файлы имеют уникальный суффикс запуска, поэтому тесты можно запускать повторно на том же стенде без очистки томов.

| Сценарий | Что проверяется |
|----------|-----------------|
| `all-checks-pass-jenkins` | PR с безопасным файлом и валидным Conventional Commit: `file_blacklist` и `conventional_commits` публикуют `success`. Джоба `PR-<N>-build` создаётся в Jenkins с задержкой после открытия PR: сервис находит её опросом, публикует success-комментарий со ссылкой, сборка Jenkins запускается и завершается `SUCCESS`. |
| `file-blacklist-failure` | PR изменяет файл `secrets/**`: `file_blacklist` публикует `failure` с путём файла, `conventional_commits` — `success`; комментарий Jenkins публикуется. |
| `conventional-commits-failure` | PR содержит коммит с сообщением вне Conventional Commits: `file_blacklist` — `success`, `conventional_commits` — `failure` с SHA и заголовком в описании; в PR публикуется комментарий со списком некорректных коммитов, комментарий Jenkins также остаётся. |
| `synchronized-updates-statuses` | PR открыт с валидным коммитом (`success`/`success`), затем в ветку PR добавляется коммит с файлом `secrets/**` и невалидным сообщением: по событию `synchronized` на новом `head.sha` обе проверки становятся `failure`, появляется комментарий о нарушении Conventional Commits, комментарий Jenkins не дублируется. |
| `jenkins-job-timeout` | PR в репозитории `e2e/timeout` без соответствующей джобы Jenkins: через `timeout: 3s` публикуется комментарий об отсутствии джобы. |
| `open-prs-check-success` | PR в репозитории `e2e/openprs` без открытых PR с запрещённым названием: проверка `open_prs` публикует статус `success` с описанием успеха, комментарий проверки в PR не создаётся. |
| `open-prs-check-failure` | В репозитории `e2e/openprs` открыт PR `WIP: Automerge failure to dev ...` и обычный PR: оба получают статус `failure`, описание содержит номер и название нарушителя, комментарий проверки `open_prs` в PR не публикуется. |
| `open-prs-check-skipped` | В репозитории `e2e/openprs` открыт PR `WIP: Automerge failure to dev ...`, а проверяемый PR имеет название `[FIX_AUTOMERGE] ...`: проверка пропущена, публикуется статус `success` с описанием о пропуске ПР, комментарий проверки в PR не создаётся. |
| `trigger-event-selection-reopened` | PR в репозитории `e2e/demo`: при создании публикуется комментарий триггера с `events: [opened]`, комментарий триггера с `events: [reopened]` не появляется; после закрытия и повторного открытия PR публикуется отдельный комментарий `on reopened:`, а комментарий `opened`-триггера не дублируется. |

## Переменные окружения тестов и отчёта

Значения по умолчанию соответствуют `e2e/docker-compose.yml`. Переопределять их нужно только при запуске стенда на других портах/хостах.

| Переменная | По умолчанию | Назначение |
|------------|--------------|------------|
| `WEBHOOK_URL` | `http://localhost:18081` | Адрес webhook-service на хосте (проверка `/health`). |
| `GITEA_URL` | `http://localhost:3000` | Базовый URL Gitea на хосте для API, вебхуков и скриншотов. |
| `GITEA_USER` | `e2e` | Пользователь Gitea (Basic Auth в тестах и вход Playwright). |
| `GITEA_PASSWORD` | `e2e-password` | Пароль пользователя Gitea. |
| `JENKINS_URL` | `http://localhost:8080` | Базовый URL Jenkins на хосте. |
| `JENKINS_USER` | `admin` | Пользователь Jenkins (Basic Auth и вход Playwright). |
| `JENKINS_PASSWORD` | `admin` | Пароль/API-токен Jenkins. |
| `E2E_WEBHOOK_TARGET_URL` | `http://webhook-service:8080/webhook` | URL вебхука, который настраивается в Gitea (доступен из контейнера Gitea). |
| `E2E_WEBHOOK_SECRET` | `e2e-webhook-secret` | HMAC-секрет вебхука (должен совпадать с `server.webhook_secret` в конфиге стенда). |
| `E2E_RESULTS` | `reports/results.json` (относительно `e2e/`) | Куда тесты пишут результаты для генератора отчёта. |
| `E2E_REPORT_DIR` | каталог `results.json` | Куда генератор пишет `e2e-report.md`, `e2e-report.pdf` и `screenshots/`. |

## Команды Makefile

| Команда | Описание |
|---------|----------|
| `make e2e` | Полный цикл: сборка бинарника, подъём стенда, все e2e-тесты, генерация Markdown/PDF. |
| `make e2e-up` | Собрать `bin/webhook-service-linux` и поднять стенд `docker compose -f e2e/docker-compose.yml up -d --build --wait --force-recreate` (пересоздаёт контейнеры, чтобы применить изменения шаблона конфига; тома с данными сохраняются). |
| `make e2e-down` | Остановить контейнеры стенда, сохранив тома. |
| `make e2e-clean` | Остановить стенд и удалить тома Gitea/Jenkins (полный сброс состояния). |
| `make e2e-test` | Запустить только e2e-тесты против уже поднятого стенда. |
| `make e2e-report` | Сгенерировать отчёт по `e2e/reports/results.json` (установит Playwright/Chromium при необходимости). |
| `make e2e-deps` | Установить npm-зависимости (`playwright`) и Chromium для скриншотов/PDF. |
| `make e2e-build` | Собрать Linux-бинарник `webhook-service` под архитектуру хоста (`GOARCH` текущего Go). |

## Примечания

- Стенд использует именованные тома `gitea-jenkins-e2e_gitea-data`, `gitea-jenkins-e2e_jenkins-data`, `gitea-jenkins-e2e_webhook-config`. Для чистого старта выполните `make e2e-clean`, затем `make e2e-up`.
- `init` создаёт токен Gitea один раз и переиспользует его из тома; при смене пользователя/пароля/конфигурации проще пересоздать стенд с томами.
- `webhook-service` в стенде собирается из локально собранного бинарника (архитектура контейнера должна совпадать с архитектурой хоста; обычно так и есть в Docker Desktop/Linux). Это позволяет не скачивать образ с Go-компилятором при каждом запуске.
- Порт `18081` выбран для webhook-service, чтобы не конфликтовать с часто занятым `8081`.
- Скриншоты и PDF требуют Chromium Playwright: `make e2e-deps` выполняет `npx playwright install chromium`.
