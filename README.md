# Gitea ↔ Jenkins Webhook Bridge

Микросервис на Go, который принимает вебхуки из Gitea о Pull Request. При создании, обновлении и повторном открытии PR выполняет проверки из `repositories[].checks` и публикует статус коммита. Затем выполняет применимые триггеры из `repositories[].triggers` в порядке объявления: триггер типа `jenkins_job_link` по выбранным событиям и целевым веткам ожидает появления соответствующей Jenkins-джобы по регулярному выражению и оставляет комментарий в PR.

## Возможности
- Отсеивание репозиториев, не указанных в конфигурации.
- Настройка нескольких регулярных выражений для одного репозитория (поддерживается шаблонизация значениями PR).
- Асинхронная обработка событий с пулом воркеров и очередью.
- Периодическое опрашивание Jenkins до истечения таймаута с настраиваемым `initial_delay` (по умолчанию `10s`, `0s` отключает ожидание; `timeout` отсчитывается после задержки).
- Автоматический комментарий в Gitea: ссылка на найденную джобу или уведомление об отсутствии.
- Проверки pull request в `repositories[].checks` с публикацией статуса коммита. Тип `file_blacklist` запрещает изменение заданных файлов, `conventional_commits` проверяет все коммиты PR на соответствие Conventional Commits 1.0.0 (при неуспехе в PR дополнительно публикуется комментарий со списком невалидных коммитов), а `open_prs` проверяет наличие в том же репозитории открытых PR с названием, подходящим под `title_patterns` (для PR с названием из `skip_title_patterns` проверка пропускается со статусом `success` и соответствующим описанием; отдельный комментарий в PR не публикуется). Правила привязываются к репозиторию и к целевой ветке регулярным выражением. Поле `checks` может отсутствовать.
- Makefile с командами сборки, тестирования, линтинга, расчёта покрытия и упаковки в Docker (цели сгруппированы в `makefiles/*.mk` и подключаются через `include`).
- Готовые Dockerfile и docker-compose.yml.
- Локальный E2E-стенд с Gitea и Jenkins в Docker Compose (`make e2e`): сценарии для всех типов проверок, скриншоты Gitea/Jenkins и отчёт в Markdown и PDF.
- Github Actions workflow для ветки `main`, Pull Request и тегов формата `v*.*.*`.

## Быстрый старт
1. Скопируйте `config.example.yaml` и заполните реальные значения.
   ```bash
   cp config.example.yaml config.yaml
   ```
2. Запустите сервис локально:
   ```bash
   go run ./cmd/webhook-service -config config.yaml
   ```
   или через docker-compose:
   ```bash
   docker compose up --build
   ```

## Конфигурация
Файл `config.yaml` описывается в YAML (пример — `config.example.yaml`):

- `server`: адрес прослушивания, секрет для подписей вебхуков, размер очереди и количество воркеров.
- `jenkins`: адрес Jenkins, credentials (basic auth), интервалы опроса и таймаут ожидания, а также `job_tree` (какие поля забирать из API).
- `gitea`: базовый URL API и токен (используется в заголовке `Authorization`).
- `repositories`: список репозиториев `org/name`. Для каждого можно указать списки `checks` и `triggers`; настройки Jenkins задаются только в триггере `triggers[].jenkins_job_link`. Конфигурация разбирается строго: неизвестные ключи (включая устаревшие поля Jenkins на уровне репозитория) отклоняются ошибкой.
- `repositories[].checks`: необязательные правила проверок этого репозитория. Общие поля (`type`, `target_branches` и контекст статуса) одинаковы для всех типов; настройки типа лежат во вложенном объекте. Доступны типы `file_blacklist` (чёрный список файлов), `conventional_commits` (формат сообщений коммитов, настройки `allowed_types` и `skip_merge_commits`) и `open_prs` (наличие открытых PR с названием, подходящим под `title_patterns`; пропуск для PR с названием из `skip_title_patterns` и описание пропуска `skip_description`).
- `repositories[].triggers`: необязательные триггеры репозитория. Общие поля: `name`, `type`, `events` (непустой список действий PR из фиксированного набора Gitea) и `target_branches` (регулярные выражения Go для `pull_request.base.ref`). Настройки типа лежат во вложенном объекте с ключом, равным `type`; поддерживается тип `jenkins_job_link` с `job_root`, `job_pattern`, `initial_delay` (по умолчанию `10s`, `0s` отключает, отрицательное значение — ошибка; `timeout` отсчитывается после задержки), `poll_interval`, `timeout`, `success_comment_template`, `failure_comment_template`. Применимые триггеры выполняются после проверок в порядке объявления; ошибка одного триггера не блокирует остальные. Триггеры не публикуют статус коммита.

Регулярные выражения и шаблоны комментариев поддерживают Go templates. Доступные поля:
`{{ .Number }}`, `{{ .Title }}`, `{{ .Repo }}`, `{{ .Sender }}`, `{{ .Timeout }}`, `{{ .JobName }}`, `{{ .JobURL }}`.

Синтаксис `job_pattern` как Go template проверяется при загрузке конфигурации (`Config.Validate()`): синтаксически некорректный шаблон отклоняется с ошибкой. Компиляция `job_pattern` как регулярного выражения после подстановки данных события и синтаксис шаблонов комментариев остаются отложенными и проверяются при обработке соответствующего pull request.

## Основные команды Makefile
- `make build` — сборка бинарника в `bin/webhook-service`.
- `make test` — тесты с `-race`.
- `make cover` — покрытие кода (`coverage.out` + сводка).
- `make lint` — `go vet`.
- `make tidy` — обновление зависимостей.
- `make docker-build` / `make docker-run` — сборка и запуск контейнера.
- `make e2e` — полный цикл локальных E2E-тестов: поднять стенд Gitea + Jenkins в Docker Compose, выполнить сценарии всех проверок, сформировать отчёт `e2e/reports/e2e-report.md` и `e2e/reports/e2e-report.pdf` со скриншотами.
- `make e2e-up` / `make e2e-down` / `make e2e-clean` — поднять, остановить стенд или удалить его тома.
- `make e2e-test` / `make e2e-report` — только тесты против поднятого стенда / только генерация отчёта.
- `make ci` — последовательное выполнение `tidy`, `lint`, `test`, `build`, `cover`.

## GitHub Actions
Workflow `.github/workflows/ci.yml` запускается на:
- Pull Request,
- пуш в ветку `main`,
- пуш тегов `v*.*.*`.

Шаги пайплайна: checkout, установка Go 1.22, `make tidy`, `make lint`, `make test`, `make cover`, `make build`, загрузка артефакта покрытия.

## Архитектура
- `cmd/webhook-service`: точка входа, загрузка конфигурации и запуск HTTP-сервера.
- `internal/server`: HTTP-обработчики (`/webhook`, `/healthz`), проверка подписи, декодирование событий.
- `internal/processor`: очередь, worker pool, обработка PR-событий, проверки, выполнение триггеров, генерация комментариев.
- `internal/checks`: выбор правил по целевой ветке, проверки `file_blacklist`, `conventional_commits` и `open_prs`.
- `internal/triggers`: выбор применимых триггеров по событию и целевой ветке.
- `internal/conventional`: валидация заголовков коммитов по Conventional Commits 1.0.0.
- `internal/jenkins`: клиент Jenkins REST API, ожидание появления джоб по regex.
- `internal/gitea`: клиент Gitea API (файлы, коммиты и открытые PR, статусы коммитов, комментарии).
- `pkg/webhook`: модели входящих webhook-событий.
- `e2e/`: локальный стенд Gitea + Jenkins (`docker-compose.yml`, инициализация, e2e-тесты, генератор отчёта).
- `config.example.yaml`: пример конфигурации.
- `Dockerfile`, `docker-compose.yml`: контейнеризация.

## Тестирование
Основные модули покрыты unit-тестами, для запуска с проверкой покрытия:
```bash
make cover
```
Файл `coverage.out` пригоден для загрузки в CI и отдельного анализа (`go tool cover -html=coverage.out`).

Локальные end-to-end тесты с настоящими Gitea и Jenkins запускаются через Docker Compose:
```bash
make e2e
```
Стенд поднимается из `e2e/docker-compose.yml` (Gitea `http://localhost:3000`, Jenkins `http://localhost:8080`, webhook-service `http://localhost:18081`), проверяет `file_blacklist`, `conventional_commits`, `open_prs`, Jenkins-комментарий/сборку, `synchronized` и таймаут, после чего формирует `e2e/reports/e2e-report.md` и `e2e/reports/e2e-report.pdf` со скриншотами Gitea и Jenkins. Подробности — в [docs/test/e2e.md](docs/test/e2e.md).

## Настройка Gitea и Jenkins
1. **Gitea**: создайте webhook для события Pull Request, укажите URL сервиса и HMAC secret (`server.webhook_secret`).
2. **Jenkins**: убедитесь, что имя джобы соответствует ожидаемому regex. Сервис обращается к `GET <jenkins>/api/json?tree=<job_tree>`.
3. **Gitea токен**: выдайте персональный access token с правом `write` к PR (комментарии).

## Здоровье и управление
- `GET /healthz` возвращает `200 OK` и строку `ok`.
- Завершение процесса ловит SIGINT/SIGTERM и корректно выключает сервер и worker pool.
