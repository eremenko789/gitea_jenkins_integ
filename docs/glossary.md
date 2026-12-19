# Глоссарий

Единые термины для согласованной терминологии в документации и при изменениях кода.

- **PR (Pull Request)** — запрос на слияние в Gitea. В контексте сервиса это событие вебхука с полями `action`, `pull_request`, `repository`, `sender`.

- **Webhook (вебхук)** — HTTP POST от Gitea на эндпоинт `/webhook` с телом в виде JSON события (тип в заголовке `X-Gitea-Event`). Подпись в заголовке `X-Gitea-Signature` (HMAC-SHA256, секрет из `server.webhook_secret`).

- **Job (джоба)** — задача в Jenkins. В API описывается полями `name`, `url`, `fullName`. Сервис ищет джобу по регулярному выражению в пределах `job_root`.

- **Правило репозитория (repository rule)** — элемент списка `repositories` в конфиге: привязка к репозиторию по полному имени (`name`), списки проверок `checks` и триггеров `triggers`. Настройки Jenkins задаются только в триггере типа `jenkins_job_link`.

- **Проверка (check)** — элемент списка `checks` внутри правила репозитория. Поле может отсутствовать. Общие поля (`name`, `type`, `context`, `target_branches`, описания статуса) одинаковы для всех типов. Настройки типа лежат во вложенном объекте с ключом, равным `type`. Сейчас есть типы `file_blacklist`, `conventional_commits` и `open_prs`.

- **Триггер (trigger)** — элемент списка `triggers` внутри правила репозитория; активность репозитория наряду с проверкой, но без публикации статуса коммита. Общие поля: `name` (уникальное в репозитории), `type`, непустой `events` (фиксированный набор действий pull request Gitea: `opened`, `reopened`, `synchronized`, `closed`, `edited`, `labeled`, `unlabeled`, `assigned`, `unassigned`, `review_requested`, `review_request_removed`, `milestoned`, `demilestoned`, `approved`, `rejected`, `updated`), непустой `target_branches` (регулярные выражения Go для `pull_request.base.ref`). Триггер применяется, если `action` входит в `events` и целевая ветка совпала с `target_branches`; применимые триггеры выполняются после проверок в порядке объявления. Настройки типа лежат во вложенном объекте с ключом, равным `type`.

- **jenkins_job_link** — тип триггера: рендерит `job_pattern`, выдерживает `initial_delay` перед первым опросом Jenkins, опрашивает Jenkins до `timeout` и публикует в PR комментарий по `success_comment_template` или `failure_comment_template`. Настройки лежат в объекте `jenkins_job_link`: `job_root`, `job_pattern`, `initial_delay`, `poll_interval`, `timeout`, шаблоны комментариев. Не публикует статус коммита.

- **Целевая ветка** — ветка, в которую предлагается слияние (`pull_request.base.ref`). Правило проверки применяется, если эта ветка совпадает хотя бы с одним регулярным выражением из `target_branches`.

- **Чёрный список файлов (file blacklist)** — набор glob-шаблонов `file_blacklist.patterns`. Если pull request меняет хотя бы один подходящий путь, статус коммита — `failure`. Если таких путей нет — `success`. Учитываются `filename` и `previous_filename`.

- **Conventional Commits (conventional_commits)** — проверка заголовков всех коммитов pull request на формат `<type>[scope][!]: <description>` по Conventional Commits 1.0.0. Настройки: `allowed_types` (пусто — стандартные `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`) и `skip_merge_commits` (по умолчанию `true` — пропускать сгенерированные Git `Merge ...`/`Revert ...`). При нарушении статус `failure`, в описание добавляются `shortSHA: subject` невалидных коммитов, а в PR публикуется отдельный комментарий с полным списком нарушений; при ошибке получения коммитов — `error` без комментария о нарушениях.

- **Open PRs (open_prs)** — проверка наличия в том же репозитории открытого pull request, название которого подходит под хотя бы одно регулярное выражение из `open_prs.title_patterns` (например, `^WIP: Automerge failure to dev$`). Если название текущего PR подходит под `open_prs.skip_title_patterns` (например, `^\[FIX_AUTOMERGE\] .*$`), проверка для него пропускается: статус коммита — `success`, описание — `skip_description` (по умолчанию указывает, что ПР пропущен), открытые PR не запрашиваются. Иначе при наличии подходящего открытого PR статус — `failure` с номерами и названиями нарушителей в описании; если такого PR нет — `success` с `success_description`. Учитываются все открытые PR репозитория, включая текущий, если он не пропущен. Для проверки публикуется только статус коммита с описанием причины, комментарий в PR не создаётся; при ошибке получения списка открытых PR — статус `error` с описанием «Не удалось получить список открытых pull request» без комментария.

- **Статус коммита (commit status)** — состояние проверки на SHA `pull_request.head.sha`, которое Gitea показывает на pull request. Публикуется вызовом `POST /repos/{owner}/{repo}/statuses/{sha}`. Разные проверки различаются полем `context`.

- **job_root** — «корневая» папка джоб в Jenkins (путь вида `folder/subfolder`). Пустая строка означает корень Jenkins. Используется в URL вида `/job/.../api/json?tree=jobs[name,url,fullName]`.

- **job_pattern** — строка, задающая регулярное выражение для имени джобы; может содержать Go-шаблон (например `{{ .Number }}`). Подставляются данные PR, затем строка компилируется в `regexp.Regexp`. Совпадение проверяется по полям `name` и `fullName` джобы.

- **Шаблон комментария (comment template)** — строка в формате Go `text/template` в настройках `jenkins_job_link`. Используются два шаблона: при найденной джобе (`success_comment_template`) и при отсутствии джобы (`failure_comment_template`). Доступные поля: `Number`, `Title`, `Repo`, `Sender`, `Timeout`; в успешном случае также `JobName`, `JobURL`. Данные строятся заново для каждого триггера, поэтому `JobName`/`JobURL` не протекают между триггерами и в шаблон отказа.

- **poll_interval** — интервал между опросами Jenkins при ожидании появления джобы. Задаётся глобально в `jenkins.poll_interval` и при необходимости переопределяется в `jenkins_job_link.poll_interval`.

- **timeout** — максимальное время ожидания появления джобы после истечения `initial_delay`. Задаётся в `jenkins.timeout` и может переопределяться в `jenkins_job_link.timeout`.

- **initial_delay** — ожидание перед первым опросом Jenkins в триггере `jenkins_job_link`. По умолчанию `10s`; явное `0s` отключает ожидание, отрицательное значение — ошибка валидации. `timeout` отсчитывается после истечения `initial_delay`.

- **Очередь (queue)** — канал событий между HTTP-обработчиком и воркерами процессора. Размер задаётся `server.queue_size`. При переполнении вебхук получает 503.

- **Воркер (worker)** — горутина в процессоре, читающая события из очереди. Для каждого события выполняет подходящие проверки и публикует статусы коммита, затем выполняет применимые триггеры в порядке объявления (для `jenkins_job_link` — опрос Jenkins и комментарий).

- **Processor (процессор)** — компонент в `internal/processor`: очередь, пул воркеров, логика обработки одного события (фильтр репозитория, проверки, триггеры, шаблоны, вызовы Jenkins и Gitea).
