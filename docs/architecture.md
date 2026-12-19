# Архитектура

## Компоненты

Сервис состоит из точки входа (CLI с командами `run` и `check`), HTTP-сервера, процессора событий с очередью и воркерами, клиентов Jenkins и Gitea.

- **Точка входа**: `cmd/webhook-service` — разбор команд (`run`, `check`), загрузка конфига, запуск сервера или проверки.
- **HTTP-сервер**: приём вебхуков, проверка подписи, декодирование payload, постановка событий в очередь.
- **Процессор**: очередь событий, пул воркеров, проверки PR по правилам `checks`, затем применимые триггеры `triggers` (в т.ч. `jenkins_job_link`), генерация комментария по шаблону, публикация в Gitea.
- **Проверки**: пакет `internal/checks` сопоставляет целевую ветку с регулярными выражениями и выполняет проверку по `type`: `file_blacklist` по изменённым файлам PR, `conventional_commits` по сообщениям коммитов PR и `open_prs` по названиям открытых PR того же репозитория. Валидация формата Conventional Commits 1.0.0 вынесена в пакет `internal/conventional`.
- **Триггеры**: пакет `internal/triggers` выбирает применимые триггеры репозитория по действию pull request (`events`) и целевой ветке (`target_branches`); процессор выполняет их после проверок в порядке объявления. Тип `jenkins_job_link` переносит настройки поиска джобы Jenkins (`job_root`, `job_pattern`, `initial_delay`, `poll_interval`, `timeout`, шаблоны комментариев).
- **Jenkins**: REST API — получение списка джоб по `job_root`, ожидание появления джобы по regex: сначала выдерживается `initial_delay` (по умолчанию `10s`, `0s` отключает), затем опрос до `timeout`, который отсчитывается после задержки.
- **Gitea**: REST API — список файлов, коммитов и открытых PR, статус коммита, публикация комментария в issue/PR.
- **E2E-стенд (`e2e/`)**: отдельный Docker Compose с Gitea, Jenkins, init-контейнером и `webhook-service`; Go-тесты с build tag `e2e` создают PR через API Gitea, проверяют статусы/комментарии/сборки Jenkins, а генератор на Playwright формирует Markdown/PDF отчёт со скриншотами.

## Поток данных

```mermaid
sequenceDiagram
    participant Gitea
    participant Server
    participant Processor
    participant Jenkins
    participant GiteaAPI

    Gitea->>Server: POST /webhook (pull_request)
    Server->>Server: Проверка X-Gitea-Event, подпись, JSON
    Server->>Processor: Enqueue(evt)
    Server-->>Gitea: 202 Accepted

    loop Воркер
        Processor->>Processor: Правило репозитория, checks этого репозитория
        Processor->>GiteaAPI: GET .../pulls/{pr}/files (если есть file_blacklist)
        GiteaAPI-->>Processor: files[]
        Processor->>GiteaAPI: GET .../pulls/{pr}/commits (если есть conventional_commits)
        GiteaAPI-->>Processor: commits[]
        Processor->>GiteaAPI: GET .../pulls?state=open (если есть open_prs)
        GiteaAPI-->>Processor: открытые PR[]
        Processor->>Processor: Оценка по type (file_blacklist / conventional_commits / open_prs)
        Processor->>GiteaAPI: POST .../statuses/{head.sha}
        Processor->>Processor: Триггеры репозитория: events и target_branches
        Processor->>Processor: Шаблон job_pattern → regex
        Processor->>Processor: initial_delay (по умолчанию 10s, 0s отключает)
        loop Опрос до timeout (после initial_delay)
            Processor->>Jenkins: GET .../api/json?tree=jobs[name,url,fullName]
            Jenkins-->>Processor: jobs[]
            Processor->>Processor: Поиск по regex
        end
        Processor->>Processor: Шаблон комментария (success/failure)
        Processor->>GiteaAPI: POST .../issues/{pr}/comments
        GiteaAPI-->>Processor: 201
    end
```

**Вход**: HTTP POST на `/webhook` с телом — JSON события Gitea `pull_request`.

**Обработка**: событие в очередь → воркер ищет правило по `repository.full_name` → выполняет проверки из `repositories[].checks`, если целевая ветка `pull_request.base.ref` совпала и действие `opened`, `synchronized` или `reopened`, и публикует статус коммита на `pull_request.head.sha` → затем выполняет применимые триггеры из `repositories[].triggers` в порядке объявления: триггер применяется, если `action` входит в его `events` и `pull_request.base.ref` совпадает хотя бы с одним выражением `target_branches`. Для `jenkins_job_link` выполняется шаблон `job_pattern` → regex, ожидание `initial_delay` (по умолчанию `10s`, явное `0s` отключает) → опрос Jenkins до `timeout` (отсчёт после задержки) → комментарий в Gitea. Для `file_blacklist` запрашиваются файлы PR, для `conventional_commits` — коммиты PR, для `open_prs` — открытые PR репозитория (кроме PR, пропущенных по `skip_title_patterns`); лишние запросы не выполняются. При неуспехе `conventional_commits` дополнительно публикуется комментарий в PR с полным списком невалидных коммитов; `open_prs` публикует только статус коммита с описанием причины (для пропущенного PR — с указанием пропуска) без комментария. Ошибка одного триггера или проверки не останавливает остальные; репозиторий без `checks` и `triggers` не выполняет ни проверок, ни поиска Jenkins.

**Выход**: статус коммита в Gitea (`success`/`failure` по итогу проверки: для `file_blacklist` — изменены ли файлы из чёрного списка, для `conventional_commits` — все ли проверяемые коммиты соответствуют формату, для `open_prs` — нет ли открытых PR с названием по `title_patterns`; `error` при ошибке получения файлов, коммитов или открытых PR), комментарий в PR при неуспехе `conventional_commits` и комментарий каждого применимого триггера `jenkins_job_link` (с найденной джобой или об её отсутствии).

## Пакеты / модули

| Путь | Назначение |
|------|------------|
| `cmd/webhook-service` | Точка входа: команды `run`, `check`; флаги `-config`, `-debug`. |
| `internal/config` | Загрузка YAML, структуры конфига, `Validate()`, `GetRepositoryRule()`, `NewHTTPClient()`. |
| `internal/server` | HTTP-сервер: `GET /health`, `POST /webhook`; проверка подписи HMAC-SHA256; запуск/остановка процессора. |
| `internal/processor` | Очередь, пул воркеров, `Enqueue`, проверки PR, выполнение триггеров (включая `jenkins_job_link`) и публикация комментариев. |
| `internal/triggers` | Выбор применимых триггеров репозитория по событию (`events`) и целевой ветке (`target_branches`) с сохранением порядка объявления. |
| `internal/jobpattern` | Общий разбор и исполнение `job_pattern` как Go template: проверка синтаксиса (`Validate`), рендер данными события (`Render`) и проверочный рендер с заглушками (`RenderCheck`). |
| `internal/checks` | Выбор правил по целевой ветке, glob-сопоставление путей, оценка `file_blacklist`, `conventional_commits` и `open_prs`. |
| `internal/conventional` | Проверка заголовков коммитов на Conventional Commits 1.0.0 (`ValidateSubject`, `TypeSet`), пропуск Merge/Revert. |
| `internal/jenkins` | Клиент: `WaitForJob`, `GetJobs`, `CheckAccessibility`, `CheckJobRootExists`; API `tree=jobs[name,url,fullName]`. |
| `internal/gitea` | Клиент: `PostComment`, `ListPullRequestFiles`, `ListPullRequestCommits`, `ListOpenPullRequests`, `CreateCommitStatus`, `CheckAccessibility`, `GetRepository`. |
| `pkg/webhook` | Типы событий Gitea: `PullRequestEvent`, `PullRequest`, `PRBranch`, `Repository`, `Sender`. |

## Диаграмма компонентов

```mermaid
flowchart LR
    subgraph cmd
        main[main.go]
        run[run.go]
        check[check.go]
    end
    subgraph internal
        config[config]
        server[server]
        processor[processor]
        checks[checks]
        triggers[triggers]
        conventional[conventional]
        jobpattern[jobpattern]
        jenkins[jenkins]
        gitea[gitea]
    end
    subgraph pkg
        webhook[webhook]
    end
    main --> run
    main --> check
    run --> config
    run --> server
    run --> processor
    run --> jenkins
    run --> gitea
    check --> config
    check --> jenkins
    check --> gitea
    server --> config
    server --> processor
    server --> webhook
    processor --> config
    processor --> checks
    processor --> triggers
    processor --> jenkins
    processor --> gitea
    processor --> webhook
    checks --> config
    checks --> conventional
    triggers --> config
    config --> conventional
    config --> jobpattern
    processor --> jobpattern
    check --> jobpattern
```

Команда `run`: загрузка конфига → создание HTTP-клиентов (Jenkins, Gitea) → создание процессора и сервера → обработка SIGINT/SIGTERM → `srv.Run(ctx)`. Команда `check`: загрузка конфига → проверки (файл, валидация, сервер, Jenkins, Gitea, репозитории и джобы).

## Карта файлов и каталогов

Назначение основных каталогов и файлов для навигации по проекту.

**Корень:** [go.mod](../go.mod), [go.sum](../go.sum) — модуль и зависимости; [Makefile](../Makefile) — точка входа Make, подключающая через `include` файлы из `makefiles/` ([variables.mk](../makefiles/variables.mk), [build.mk](../makefiles/build.mk), [test.mk](../makefiles/test.mk), [run.mk](../makefiles/run.mk), [docker.mk](../makefiles/docker.mk), [e2e.mk](../makefiles/e2e.mk)) — сборка, тесты, линт, запуск, Docker, E2E; [config.example.yaml](../config.example.yaml) — пример конфига; [Dockerfile](../Dockerfile), [docker-compose.yml](../docker-compose.yml); [README.md](../README.md); [doc/](../doc/) — доп. документация (напр. [TZ_CHECK_COMMAND.md](../doc/TZ_CHECK_COMMAND.md)).

**cmd/webhook-service:** [main.go](../cmd/webhook-service/main.go) — разбор команд `run`/`check`, `setupLogger`; [run.go](../cmd/webhook-service/run.go) — команда `run`; [check.go](../cmd/webhook-service/check.go) — команда `check`.

**internal/config:** [config.go](../internal/config/config.go) — структуры конфига, `Load`, `Validate`, `GetRepositoryRule`, `NewHTTPClient`; [config_test.go](../internal/config/config_test.go) — тесты.

**internal/server:** [server.go](../internal/server/server.go) — HTTP `GET /health`, `POST /webhook`, проверка подписи, запуск/остановка процессора; [server_test.go](../internal/server/server_test.go) — тесты.

**internal/processor:** [processor.go](../internal/processor/processor.go) — очередь, воркеры, проверки и выполнение триггеров (включая `jenkins_job_link`); [processor_test.go](../internal/processor/processor_test.go), [triggers_test.go](../internal/processor/triggers_test.go), [checks_test.go](../internal/processor/checks_test.go), [conventional_checks_test.go](../internal/processor/conventional_checks_test.go), [open_prs_checks_test.go](../internal/processor/open_prs_checks_test.go) — тесты.

**internal/triggers:** [triggers.go](../internal/triggers/triggers.go) — `Applicable` (выбор применимых триггеров по событию и целевой ветке); [triggers_test.go](../internal/triggers/triggers_test.go) — тесты.

**internal/checks:** [checks.go](../internal/checks/checks.go) — `Applicable`, `Evaluate`, `EvaluateCommits`, `EvaluateOpenPRs`; [glob.go](../internal/checks/glob.go) — `MatchFile`; тесты в том же каталоге ([checks_test.go](../internal/checks/checks_test.go), [conventional_test.go](../internal/checks/conventional_test.go), [open_prs_test.go](../internal/checks/open_prs_test.go), [glob_test.go](../internal/checks/glob_test.go)).

**internal/conventional:** [validate.go](../internal/conventional/validate.go) — `ValidateSubject`, `FirstLine`, `TypeSet`, `DefaultAllowedTypes`; [validate_test.go](../internal/conventional/validate_test.go) — тесты.

**internal/jobpattern:** [jobpattern.go](../internal/jobpattern/jobpattern.go) — `Validate`, `Render`, `RenderCheck` для Go template `job_pattern`; [jobpattern_test.go](../internal/jobpattern/jobpattern_test.go) — тесты.

**internal/jenkins:** [client.go](../internal/jenkins/client.go) — клиент Jenkins API; [client_test.go](../internal/jenkins/client_test.go) — тесты; [integration_test.go](../internal/jenkins/integration_test.go) — интеграционные тесты (build tag `integration`).

**internal/gitea:** [client.go](../internal/gitea/client.go) — клиент Gitea API (`PostComment`, `ListPullRequestFiles`, `ListPullRequestCommits`, `ListOpenPullRequests`, `CreateCommitStatus`); [client_test.go](../internal/gitea/client_test.go), [commits_test.go](../internal/gitea/commits_test.go), [open_prs_test.go](../internal/gitea/open_prs_test.go) — тесты; [integration_test.go](../internal/gitea/integration_test.go) — интеграционные тесты (build tag `integration`).

**pkg/webhook:** [types.go](../pkg/webhook/types.go) — типы событий Gitea; [types_test.go](../pkg/webhook/types_test.go) — тесты.

**Тестирование:** вся документация по тестам — в [docs/test/](test/README.md): тест-планы по функциям ([test-plans.md](test/test-plans.md)), примеры запросов к Jenkins/Gitea ([integration-requests.md](test/integration-requests.md)), локальный E2E-стенд и отчёт ([e2e.md](test/e2e.md)). Интеграционные тесты в `internal/jenkins` и `internal/gitea` компилируются с тегом `integration` и пропускаются без переменных окружения. E2E-стенд: `e2e/docker-compose.yml`, `e2e/e2e_test.go` (build tag `e2e`), `e2e/report/generate.mjs`; запуск — `make e2e`, артефакты — `e2e/reports/`.

**Конфиг и CI:** конфиг приложения — YAML по пути из `-config`. CI: [.github/workflows/ci.yml](../.github/workflows/ci.yml).

## Контекст для агентов

- **Стек:** Go 1.22. Точка входа: [cmd/webhook-service](../cmd/webhook-service) (команды `run`, `check`; флаги `-config`, `-debug`). Конфиг: один YAML со строгим разбором, загрузка в [internal/config](../internal/config/config.go) — `Load(path)`, `Validate()`. Проверки PR: поле `repositories[].checks` (`file_blacklist`, `conventional_commits`, `open_prs`), исполнение в [internal/checks](../internal/checks/checks.go), [internal/conventional](../internal/conventional/validate.go) и [internal/processor](../internal/processor/processor.go). Триггеры репозитория: поле `repositories[].triggers` (`jenkins_job_link`), выбор в [internal/triggers](../internal/triggers/triggers.go), исполнение в [internal/processor](../internal/processor/processor.go).
- **Где что искать:** компоненты и поток — разделы выше; пакеты — таблица «Пакеты / модули»; файлы — «Карта файлов и каталогов». Термины — [glossary.md](glossary.md). Контракт API — [api-surface.md](api-surface.md). Типовые изменения — [common-tasks.md](common-tasks.md). Стиль кода — [conventions.md](conventions.md).
