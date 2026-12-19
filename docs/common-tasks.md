# Типовые задачи

Пошаговые сценарии для частых изменений в проекте (в т.ч. при работе агента).

## Добавить правило репозитория (новый репозиторий)

1. Открыть [config.example.yaml](../config.example.yaml) и при необходимости [internal/config/config.go](../internal/config/config.go) (структура `RepositoryRule`).
2. В секцию `repositories` добавить новый элемент с обязательным полем:
   - `name` — полное имя репозитория `owner/repo`, уникальное в пределах списка `repositories`.
3. При необходимости добавить списки `checks` (проверки) и/или `triggers` (триггеры). Настройки Jenkins на уровне репозитория (`job_root`, `job_pattern`, `poll_interval`, `timeout`, шаблоны комментариев) больше не задаются — они перенесены в триггер `triggers[].jenkins_job_link`; устаревшие поля на уровне репозитория отклоняются строгим разбором YAML как неизвестные ключи.
4. Индекс репозиториев строится автоматически при `Load()` через `buildIndex()`; отдельно менять код не нужно. Документацию по полям обновить в [docs/configuration.md](configuration.md).

## Добавить триггер `jenkins_job_link`

1. В правиле нужного репозитория в [config.example.yaml](../config.example.yaml) (и в рабочем конфиге) добавить элемент в `triggers`:
   - `name` — уникальное в пределах репозитория имя триггера;
   - `type: jenkins_job_link`;
   - `events` — непустой список действий pull request Gitea из фиксированного набора (например `events: [opened]` или `events: [opened, reopened]`);
   - `target_branches` — регулярные выражения Go для целевой ветки PR (`pull_request.base.ref`), например `[".*"]`.
2. В `jenkins_job_link` задать `job_pattern` (обязателен, Go template с полями `Number`, `Title`, `Repo`, `Sender`, `Timeout`), при необходимости `job_root`, `initial_delay` (по умолчанию `10s`, `0s` отключает ожидание, отрицательное значение — ошибка), `poll_interval`, `timeout`, `success_comment_template`, `failure_comment_template`. Если `poll_interval`/`timeout` не заданы, берутся из `jenkins`; `timeout` отсчитывается после `initial_delay`.
3. Код менять не нужно: `Validate()` проверяет триггеры и компилирует `target_branches`; процессор после проверок запускает применимые триггеры в порядке объявления, а ошибка одного триггера не мешает остальным. Для проверки настроек Jenkins используйте `webhook-service check` — он проверяет каждый триггер `jenkins_job_link`.

## Добавить тип триггера

Структура `repositories[].triggers` общая для всех типов: общие поля (`name`, `type`, `events`, `target_branches`) и настройки во вложенном объекте с ключом, равным `type`.

1. В [internal/config/config.go](../internal/config/config.go) добавить константу `TriggerType*` и структуру настроек.
2. Добавить в `TriggerRule` указатель на эту структуру с тегом `yaml:"<type>"`.
3. В `validateRepositoryTriggers` / `rejectForeignSpecs` принять новый `type`: проверить, что заполнен свой объект и не заполнены чужие, реализовать валидацию и значения по умолчанию.
4. В [internal/processor/processor.go](../internal/processor/processor.go) добавить ветку обработки в `runTriggers` для нового `trigger.Type`.
5. Если триггеру нужны новые поля в шаблонах, расширить карту данных, которая строится заново для каждого триггера.
6. Обновить [config.example.yaml](../config.example.yaml), [docs/configuration.md](configuration.md), [docs/glossary.md](glossary.md) и [docs/test/test-plans.md](test/test-plans.md).

## Добавить опцию конфига

1. **Структура**: в [internal/config/config.go](../internal/config/config.go) добавить поле в нужную структуру (`ServerConfig`, `JenkinsConfig`, `GiteaConfig`, `RepositoryRule`) с тегом `yaml:"snake_case_name"`.
2. **Валидация и умолчания**: в методе `Config.Validate()` обработать новое поле — установить значение по умолчанию при отсутствии или недопустимом значении, при необходимости вернуть ошибку.
3. **Пример**: добавить ключ и комментарий в [config.example.yaml](../config.example.yaml).
4. **Использование**: в коде использовать новое поле из `cfg.Server`, `cfg.Jenkins`, `cfg.Gitea` или из `rule` в процессоре/check. При использовании в шаблонах комментариев или паттерне — описать в [docs/configuration.md](configuration.md) и при необходимости расширить `data` в [internal/processor/processor.go](../internal/processor/processor.go) (для шаблонов).
5. **Тесты**: при необходимости добавить кейс в [internal/config/config_test.go](../internal/config/config_test.go).

## Добавить эндпоинт (обработчик)

1. В [internal/server/server.go](../internal/server/server.go) в функции `New()` зарегистрировать маршрут: `mux.HandleFunc("METHOD /path", s.handleXxx)`.
2. Реализовать метод `handleXxx(w http.ResponseWriter, r *http.Request)`: чтение запроса, при необходимости — конфиг из `s.cfg`, вызов логики (при необходимости — процессор или другие пакеты), запись ответа и статуса.
3. При необходимости добавить настройки в конфиг (например путь или флаг включения) — см. «Добавить опцию конфига».
4. Обновить [docs/api-surface.md](api-surface.md) и при необходимости [docs/README.md](README.md) или [setup.md](setup.md).

## Добавить правило проверки file_blacklist

1. В правиле нужного репозитория в [config.example.yaml](../config.example.yaml) (и в рабочем конфиге) добавить элемент в `checks`. Если поля `checks` нет, его можно добавить: без него проверки для репозитория не выполняются.
2. Заполнить общие поля: `name`, `type: file_blacklist`, `target_branches` (регулярные выражения целевой ветки). При необходимости — `context`, `success_description`, `failure_description`.
3. В `file_blacklist.patterns` перечислить glob-шаблоны файлов. Точный путь, `*`/`?` внутри одного сегмента и `**` через каталоги описаны в [configuration.md](configuration.md).
4. Отдельно менять код не нужно: `Validate()` компилирует выражения веток, процессор публикует статус при создании (`opened`), обновлении (`synchronized`) и повторном открытии (`reopened`). Поиск джобы Jenkins выполняется только применимыми триггерами репозитория (см. раздел «Добавить триггер `jenkins_job_link`»), а не проверками.

## Добавить правило проверки conventional_commits

1. В правиле нужного репозитория в [config.example.yaml](../config.example.yaml) (и в рабочем конфиге) добавить элемент в `checks` с `type: conventional_commits` и `target_branches`.
2. При необходимости указать `context`, `success_description`, `failure_description`; по умолчанию `context` — `checks/<name>`.
3. В `conventional_commits.allowed_types` перечислить разрешённые типы (пустой список — стандартные `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`). В `conventional_commits.skip_merge_commits` задать пропуск Git-коммитов `Merge ...`/`Revert ...` (по умолчанию `true`).
4. Код менять не нужно: `Validate()` нормализует типы, процессор запросит коммиты PR, опубликует статус при `opened`, `synchronized`, `reopened` и при `failure` добавит комментарий в PR со списком невалидных коммитов. Проверка самого заголовка живёт в [internal/conventional/validate.go](../internal/conventional/validate.go).

## Добавить правило проверки open_prs

1. В правиле нужного репозитория в [config.example.yaml](../config.example.yaml) (и в рабочем конфиге) добавить элемент в `checks` с `type: open_prs` и `target_branches`.
2. При необходимости указать `context`, `success_description`, `failure_description`; по умолчанию `context` — `checks/<name>`.
3. В `open_prs.title_patterns` перечислить регулярные выражения Go для названия открытого PR в том же репозитории; совпадение хотя бы одного названия приводит к статусу `failure` с номерами и названиями нарушителей в описании. В `open_prs.skip_title_patterns` при необходимости перечислить выражения для названия текущего PR, для которых проверка пропускается со статусом `success` и описанием `skip_description` (по умолчанию указывает, что ПР пропущен). Отдельный комментарий в PR не публикуется.
4. Код менять не нужно: `Validate()` компилирует выражения, процессор запросит открытые PR репозитория через Gitea при `opened`, `synchronized`, `reopened` (кроме пропущенных PR) и опубликует только статус коммита.

## Добавить тип проверки

Структура `repositories[].checks` общая для всех типов. Новый тип не меняет привязку к репозиторию и ветке и публикацию статуса.

1. В [internal/config/config.go](../internal/config/config.go) добавить константу `CheckType*` и структуру настроек.
2. Добавить в `CheckRule` указатель на эту структуру с тегом `yaml:"<type>"`.
3. В `validateChecks` принять новый `type`: проверить, что заполнен свой объект и не заполнены чужие (`rejectForeignSpecs`), проставить описания статуса по умолчанию.
4. В [internal/checks/checks.go](../internal/checks/checks.go) добавить ветку `Evaluate` или отдельную функцию оценки типа (например, `EvaluateOpenPRs` для `open_prs`). Результат — `Outcome` со `State` `success`, `failure` или `error` и описанием. Процессор сам публикует статус коммита.
5. Если типу нужны данные из Gitea помимо файлов PR (как `conventional_commits` — коммиты, `open_prs` — открытые PR репозитория), расширить `GiteaClient` в [internal/processor/processor.go](../internal/processor/processor.go), получить данные в `runChecks` только при наличии подходящего правила и передать в `checks.Evaluate` (или отдельную функцию оценки этого типа). Ошибка получения данных публикует `error` только для правил этого типа.
6. Добавить пример в [config.example.yaml](../config.example.yaml), описать ключи в [configuration.md](configuration.md) и обновить тест-план в [docs/test/test-plans.md](test/test-plans.md).

## Добавить поле в шаблон комментария или job_pattern

1. В [internal/processor/processor.go](../internal/processor/processor.go) в `processEvent()` расширить карту `data`, передаваемую в `executeTemplate()`: добавить новые ключи (например из `evt`, `rule` или из результата Jenkins/Gitea).
2. Обновить [docs/configuration.md](configuration.md) и [docs/glossary.md](glossary.md): перечислить новые поля в описании шаблонов и/или `job_pattern`.

## Изменить поведение команды check

1. Логика проверки: [cmd/webhook-service/check.go](../cmd/webhook-service/check.go) — добавить или изменить этап проверки (например новый вызов клиента Jenkins/Gitea).
2. Клиенты: при необходимости добавить метод в [internal/jenkins/client.go](../internal/jenkins/client.go) или [internal/gitea/client.go](../internal/gitea/client.go) и вызывать его из `checkCommand` или вспомогательных функций в check.go.
3. Формат вывода и коды выхода — по ТЗ в [doc/TZ_CHECK_COMMAND.md](../doc/TZ_CHECK_COMMAND.md). Документацию в [docs/setup.md](setup.md) обновить при изменении формата вывода или флагов.
