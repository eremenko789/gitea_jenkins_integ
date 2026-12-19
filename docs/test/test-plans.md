# Тест-планы по функциям

Для каждой функции или группы указаны назначение, основные тест-кейсы и граничные/негативные. Связь с кодом — имена тестов или файлов (`*_test.go`).

---

## cmd/webhook-service

### validateServerConfig

**Назначение:** проверить обязательные настройки сервера (`listen_addr`, `worker_pool_size`, `queue_size`) и не отклонять пустой `webhook_secret`.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Корректные настройки с секретом и с пустым `webhook_secret` — без ошибок | `TestValidateServerConfig` |
| Негативный | Пустой `listen_addr`, `worker_pool_size ≤ 0`, `queue_size ≤ 0` — ошибка | `TestValidateServerConfig` |

### runCheck

**Назначение:** выполнить проверки команды `check`, вернуть код выхода и вывести предупреждение о пустом `webhook_secret` без остановки проверок.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Пустой `webhook_secret` — предупреждение, проверки Jenkins/Gitea/репозиториев продолжаются, `Summary` содержит `1 warnings`, код 0 | `TestRunCheck_EmptyWebhookSecretWarnsAndContinues` |
| Основной | Заданный `webhook_secret` — предупреждения нет, `Summary` содержит `0 warnings`, код 0 | `TestRunCheck_SetWebhookSecretDoesNotWarn` |
| Негативный | Jenkins недоступен — ошибка в stderr, код 1, `Summary` не выводится | `TestRunCheck_JenkinsUnavailableReturnsError` |
| Негативный | Gitea недоступен — ошибка в stderr, код 1, `Summary` не выводится | `TestRunCheck_GiteaUnavailableReturnsError` |
| Негативный | Ошибка репозитория (нет в Gitea) — проверка остальных репозиториев продолжается, `Summary` содержит `1 errors` и `1 warnings`, код 1 | `TestRunCheck_RepositoryErrorReturnsErrorAfterSummary` |
| Основной | `job_pattern` исполняется Go template с заглушками: `{{.Number}}`, `{{ .Title }}` дают совпадение с джобой | `TestRunCheck_JobPatternRendering` |
| Негативный | Ошибка компиляции regex после подстановки заглушек, отсутствие совпадений и ошибка исполнения шаблона — `✗ Invalid job pattern` или `✗ No jobs match pattern`, код 1 | `TestRunCheck_JobPatternRendering`, `TestRunCheck_JobPatternExecutionError` |
| Граничный | У репозитория нет триггеров `jenkins_job_link` — Jenkins-проверки (job root, список задач, паттерн) пропускаются, запросов к папкам Jenkins нет | `TestRunCheck_NoJenkinsTriggersSkipsChecks` |
| Основной | Несколько триггеров `jenkins_job_link` проверяются в порядке объявления, для каждого выводится результат и увеличиваются счётчики | `TestRunCheck_MultipleTriggersCheckedInOrder` |
| Негативный | Ошибка `job_root`, списка задач или паттерна у одного триггера не останавливает проверку остальных, итог содержит ошибку и код 1 | `TestRunCheck_TriggerJobRootErrorDoesNotStopOthers`, `TestRunCheck_TriggerJobsListErrorDoesNotStopOthers`, `TestRunCheck_TriggerPatternErrorDoesNotStopOthers` |

---

## internal/config

### Load

**Назначение:** загрузить YAML с диска, распарсить, провалидировать и построить индекс репозиториев.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Валидный файл — конфиг загружен, RepoIndex заполнен, дефолты применены | `TestLoad` |
| Граничный | Файл не существует — ошибка | `TestLoad_FileNotExist` |
| Граничный | Невалидный YAML — ошибка unmarshal | `TestLoad_InvalidYAML` |
| Граничный | Пустой/минимальный YAML — ошибка валидации (обязательные поля) | `TestLoad_EmptyFile` |

### Validate

**Назначение:** проверить конфиг и выставить дефолты для необязательных полей.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Валидный конфиг — без ошибок, дефолты проставлены | `TestValidate_Valid` |
| Основной | Пустой listen_addr → :8080; worker_pool_size/queue_size ≤ 0 → 4 и 100 | `TestValidate_Defaults` |
| Негативный | jenkins.base_url пустой — ошибка | `TestValidate_MissingJenkinsURL` |
| Негативный | gitea.base_url пустой — ошибка | `TestValidate_MissingGiteaURL` |
| Негативный | gitea.token пустой — ошибка | `TestValidate_MissingGiteaToken` |
| Негативный | Репо без name (индекс 0) — ошибка | `TestValidate_RepoMissingName` |
| Негативный | Триггер без `job_pattern` — ошибка | `TestValidate_TriggerMissingJobPattern` |
| Граничный | У триггера пустые poll_interval/timeout — наследуются из jenkins | `TestValidate_TriggerInheritsIntervals` |
| Граничный | Пустые шаблоны комментариев — дефолтные строки | `TestValidate_DefaultTemplates` |
| Негативный | Синтаксическая ошибка Go template в `job_pattern` — ошибка валидации/загрузки с именем репозитория и триггера | `TestValidate_InvalidJobPatternTemplate`, `TestLoad_InvalidJobPatternTemplate` |
| Граничный | Валидный шаблон `job_pattern` с некомпилируемым после подстановки regex — загрузка без ошибки | `TestValidate_ValidJobPatternTemplateWithDeferredRegexError` |
| Граничный | Синтаксическая ошибка шаблона комментария — загрузка без ошибки (проверка отложена) | `TestLoad_InvalidCommentTemplateIsAllowed` |
| Граничный | Строгий разбор YAML: неизвестные поля и устаревшие поля Jenkins на уровне репозитория отклоняются | `TestLoad_UnknownFieldsRejected`, `TestLoad_LegacyJenkinsFieldsRejected` |

### triggers

**Назначение:** разбор и валидация `repositories[].triggers`: события, целевые ветки, уникальность имени, тип `jenkins_job_link`, его настройки и `initial_delay`.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | YAML с триггером `jenkins_job_link`: поля, события, ветки, `initial_delay`, интервалы и шаблоны | `TestLoad_Triggers` |
| Основной | Все допустимые события из фиксированного набора принимаются | `TestValidate_TriggerAllowedEvents` |
| Негативный | Пустое/неизвестное имя, дубликат, пустой/неизвестный/дублирующийся `events`, пустой или некомпилируемый `target_branches`, неизвестный `type`, чужой вложенный объект, отсутствие `jenkins_job_link` | `TestValidate_TriggerFields` |
| Граничный | Одинаковые имена триггеров в разных репозиториях допустимы | `TestValidate_TriggerFields` |
| Граничный | `initial_delay`: отсутствует → `10s`, положительное значение, `0s` отключает, отрицательное — ошибка | `TestValidate_TriggerInitialDelay` |
| Граничный | `job_root` необязателен | `TestValidate_TriggerOptionalJobRoot` |
| Негативный | Все устаревшие поля Jenkins на уровне репозитория отклоняются строгим разбором YAML | `TestLoad_LegacyJenkinsFieldsRejected` |

### checks

**Назначение:** провалидировать правила проверок, скомпилировать `target_branches` и подставить описания статуса.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Пример конфига загружается, проверки `file_blacklist` и `conventional_commits` матчат ветки; типы и пропуск merge по умолчанию | `TestLoad_ExampleConfig` |
| Основной | YAML с checks — дефолтные context и описания, ветки совпадают | `TestLoad_Checks` |
| Негативный | Нет name / дубликат name / неизвестный type / нет target_branches / битый regex / дубликат context | `TestValidate_ChecksMissingName`, `TestValidate_ChecksDuplicateName`, `TestValidate_ChecksUnknownType`, `TestValidate_ChecksMissingTargetBranches`, `TestValidate_ChecksInvalidTargetBranch`, `TestValidate_ChecksDuplicateContext` |
| Негативный | Нет блока `file_blacklist`, пустые patterns, абсолютный путь, чужой блок настроек | `TestValidate_ChecksFileBlacklistMissing`, `TestValidate_ChecksFileBlacklistEmptyPatterns`, `TestValidate_ChecksFileBlacklistInvalidPattern`, `TestValidate_ChecksForeignSpec` |
| Граничный | `MatchesTargetBranch` до `Validate` — false | `TestCheckRule_MatchesTargetBranchWithoutValidate` |
| Граничный | У репозитория нет поля `checks` | `TestValidate_RepositoryWithoutChecks` |
| Граничный | Одинаковые name и context в разных репозиториях допустимы | `TestValidate_ChecksSameNameDifferentRepos` |
| Основной | YAML `conventional_commits`: нормализация `allowed_types`, `skip_merge_commits: false`, свои описания | `TestLoad_ConventionalCommitsCheck` |
| Основной | `conventional_commits: {}` — стандартные типы, пропуск merge true, дефолтные описания | `TestLoad_ConventionalCommitsDefaults` |
| Негативный | Нет блока `conventional_commits`, пустой элемент `allowed_types`, чужой блок настроек | `TestValidate_ConventionalCommitsMissingSpec`, `TestValidate_ConventionalCommitsEmptyAllowedType`, `TestValidate_ConventionalCommitsForeignSpecs` |
| Граничный | `SkipMerge` и `AllowedTypeSet` без `Validate`, nil-настройки и явные значения | `TestConventionalCommitsCheck_Helpers` |
| Основной | YAML `open_prs`: type, context по умолчанию, описания по умолчанию, компиляция и совпадение `title_patterns` | `TestLoad_OpenPRsCheck` |
| Негативный | Нет блока `open_prs`, пустой `title_patterns`, пустой элемент, некомпилируемый regex, чужой блок настроек | `TestValidate_OpenPRsMissingSpec`, `TestValidate_OpenPRsEmptyPatterns`, `TestValidate_OpenPRsEmptyPatternElement`, `TestValidate_OpenPRsInvalidRegex`, `TestValidate_OpenPRsForeignSpecs` |
| Граничный | `MatchesTitle`: nil-настройка, ленивая компиляция без `Validate`, скомпилированные выражения | `TestOpenPRsCheck_MatchesTitleHelpers` |
| Основной | `skip_title_patterns` и свой `skip_description` в YAML, совпадение `MatchesSkipTitle` | `TestLoad_OpenPRsSkipPatterns` |
| Негативный | Пустой элемент и некомпилируемый regex в `skip_title_patterns` | `TestValidate_OpenPRsSkipEmptyPatternElement`, `TestValidate_OpenPRsSkipInvalidRegex` |
| Основной | Пример конфига содержит проверку `open_prs`, ветки и шаблон названия | `TestLoad_ExampleConfig` |

### GetRepositoryRule

**Назначение:** по full_name вернуть правило репозитория и флаг наличия.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Репо есть в индексе — правило и true | `TestGetRepositoryRule_Found` |
| Основной | Репо нет — пустое правило и false | `TestGetRepositoryRule_NotFound` |
| Граничный | RepoIndex == nil — вызывается buildIndex, затем поиск | `TestGetRepositoryRule_NilIndex` |

### NewHTTPClient

**Назначение:** создать HTTP-клиент с TLS и таймаутом.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | insecureSkipVerify true — клиент создан | `TestNewHTTPClient_InsecureSkipVerify` |
| Основной | timeout > 0 — клиент с заданным таймаутом | `TestNewHTTPClient_Timeout` |
| Граничный | timeout ≤ 0 — таймаут 10s | `TestNewHTTPClient_ZeroTimeout` |

---

## internal/server

### handleHealth

**Назначение:** ответить 200 OK с телом "ok" на GET /health.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | GET /health → 200, тело "ok" | `TestHandleHealth_OK` |

### handleWebhook

**Назначение:** проверить event, подпись (если секрет задан), распарсить JSON и поставить событие в очередь.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | X-Gitea-Event: pull_request, валидный JSON, без секрета → 202 | `TestHandleWebhook_AcceptedNoSecret` |
| Основной | С секретом и верной подписью → 202 | `TestHandleWebhook_AcceptedWithValidSignature` |
| Негативный | Секрет задан, подпись неверная → 401 | `TestHandleWebhook_InvalidSignature` |
| Негативный | Секрет задан, подпись отсутствует → 401 | `TestHandleWebhook_MissingSignature` |
| Негативный | Event не pull_request → 400 | `TestHandleWebhook_UnsupportedEvent` |
| Негативный | Невалидный JSON → 400 | `TestHandleWebhook_InvalidJSON` |
| Негативный | Ошибка чтения тела запроса → 400 | `TestHandleWebhook_ReadBodyError` |
| Негативный | Enqueue возвращает ошибку → 503 | `TestHandleWebhook_EnqueueFails` |
| Граничный | Пустое тело при event pull_request → 400 (или 202 с пустым payload — по реализации) | `TestHandleWebhook_EmptyBody` |

### Run

**Назначение:** запустить процессор и HTTP-сервер; при ошибке ListenAndServe вернуть ошибку.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Негативный | Порт занят (ListenAndServe ошибка) → Run возвращает ошибку | `TestRun_ListenAndServeError` |

### verifySignature, computeSignature, normalizeSignature

**Назначение:** проверка и вычисление HMAC-SHA256 подписи; нормализация заголовка (sha256=, пробелы).

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | computeSignature: одинаковые payload и secret → один и тот же hex | `TestComputeSignature_Deterministic` |
| Основной | verifySignature: верная подпись (hex) → nil | `TestVerifySignature_Valid` |
| Основной | verifySignature: подпись с префиксом sha256= → nil | `TestVerifySignature_WithPrefix` |
| Негативный | verifySignature: неверная подпись → ошибка | `TestVerifySignature_Mismatch` |
| Негативный | verifySignature: пустая подпись → ошибка | `TestVerifySignature_Empty` |
| Граничный | normalizeSignature: с пробелами, с sha256= | через verifySignature или отдельный тест |

---

## internal/checks

### MatchFile

**Назначение:** сопоставить путь файла с glob-шаблоном (`*`, `?`, `**`).

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Точный путь, `*`, `**`, `?` | `TestMatchFile` |
| Граничный | `*` не переходит через `/`; регистр учитывается | `TestMatchFile` |

### Applicable и Evaluate

**Назначение:** отобрать правила по целевой ветке и оценить `file_blacklist` и `conventional_commits`.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Ветка совпадает только с подходящими правилами | `TestApplicable` |
| Основной | Нет совпадений — success, в том числе при пустом diff | `TestEvaluateFileBlacklist_Success`, `TestEvaluateFileBlacklist_EmptyDiff` |
| Основной | Совпавшие пути в описании failure | `TestEvaluateFileBlacklist_Failure` |
| Основной | Учитывается `previous_filename` | `TestEvaluateFileBlacklist_PreviousFilename` |
| Граничный | Длинное описание обрезается до 255 байт без разрыва UTF-8 | `TestEvaluateFileBlacklist_TruncatesDescription`, `TestEvaluateFileBlacklist_TruncatesOnRuneBoundary` |
| Негативный | Неизвестный тип и пустые настройки | `TestEvaluate_UnknownType`, `TestEvaluate_MissingSpec` |

### Evaluate conventional_commits

**Назначение:** проверить коммиты PR на Conventional Commits и сформировать описание статуса.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Валидные коммиты → success, пустой список → success | `TestEvaluateConventionalCommits_Success`, `TestEvaluateConventionalCommits_EmptyCommits` |
| Основной | Невалидные коммиты → failure со списком `shortSHA: subject`; полный список в `Outcome.Details` | `TestEvaluateConventionalCommits_Failure` |
| Граничный | Merge/Revert пропускаются по умолчанию; при `skip_merge_commits: false` — failure | `TestEvaluateConventionalCommits_SkipsMergeAndRevertByDefault`, `TestEvaluateConventionalCommits_DoesNotSkipWhenDisabled` |
| Граничный | Свои `allowed_types` и типы по умолчанию при пустом списке | `TestEvaluateConventionalCommits_CustomAllowedTypes`, `TestEvaluateConventionalCommits_DefaultTypesWhenSpecEmpty` |
| Негативный | Нет настроек `conventional_commits` или не передан аргумент commits → ошибка | `TestEvaluateConventionalCommits_MissingSettings`, `TestEvaluateConventionalCommits_MissingCommitsArgument` |
| Граничный | Длинное описание обрезается до 255 байт без разрыва UTF-8 | `TestEvaluateConventionalCommits_TruncatesDescription` |
| Граничный | Форматирование SHA/subject: короткий/длинный SHA, нет subject/SHA, пустое сообщение | `TestEvaluateConventionalCommits_InvalidCommitFormatting` |
| Граничный | Правило `file_blacklist` игнорирует необязательные commits | `TestEvaluate_FileRuleIgnoresOptionalCommits` |

### Evaluate open_prs

**Назначение:** проверить открытые PR репозитория на соответствие названий `title_patterns` и сформировать описание статуса без комментария.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Нет открытых PR или ни одно название не совпало → success | `TestEvaluateOpenPRs_Success` |
| Основной | Несколько совпадений → failure со списком `#number: title`, `Details` пуст | `TestEvaluateOpenPRs_Failure` |
| Граничный | PR без номера форматируется только названием | `TestEvaluateOpenPRs_FormatsWithoutNumber` |
| Граничный | Длинное описание обрезается до 255 байт без разрыва UTF-8 | `TestEvaluateOpenPRs_TruncatesDescription` |
| Негативный | Нет настроек, неверный тип правила, отсутствие данных открытых PR в `Evaluate` | `TestEvaluateOpenPRs_MissingSettings`, `TestEvaluateOpenPRs_WrongRuleType`, `TestEvaluate_OpenPRsRequiresData` |
| Граничный | Правило без `Validate` компилирует выражения на лету | `TestEvaluateOpenPRs_UnvalidatedRuleCompilesPatterns` |
| Основной | Название текущего PR под `skip_title_patterns` → success с дефолтным описанием, где указано, что ПР пропущен | `TestEvaluateOpenPRs_SkippedByTitle` |
| Основной | Свой `skip_description` при пропуске и его обрезка до 255 байт | `TestEvaluateOpenPRs_CustomSkipDescription`, `TestEvaluateOpenPRs_SkipDescriptionTruncated` |
| Граничный | `OpenPRsSkipped`: совпадение, несовпадение, правило другого типа, отсутствие настроек | `TestOpenPRsSkipped` |

---

## internal/conventional

### ValidateSubject, FirstLine, TypeSet

**Назначение:** проверить заголовок коммита по Conventional Commits 1.0.0, вернуть `Result` с причиной, поддержать пропуск Merge/Revert и наборы допустимых типов.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Все стандартные типы, scope, `!`, регистр типа, Unicode, тело после первой строки, CRLF/CR | `TestValidateSubject_Valid` |
| Негативный | Пустой заголовок, неверные двоеточие/пробел/scope/`!`, неизвестный тип, пустые `allowed_types` | `TestValidateSubject_Invalid`, `TestValidateSubject_EmptyAllowedTypesRejectsEverything` |
| Основной | Свои типы и нормализация регистра/пробелов | `TestValidateSubject_CustomAllowedTypes`, `TestTypeSet_Normalizes` |
| Граничный | `Merge ...`/`Revert ...` пропускаются только при `skipMerge=true`; `Merge:`/`Revert:` проверяются как обычные типы | `TestValidateSubject_SkipMergeAndRevert`, `TestValidateSubject_MergeAndRevertNotSkippedWhenNotGitPrefix`, `TestValidateSubject_DefaultRevertType` |
| Основной | Стандартный список типов и множество по умолчанию | `TestDefaultAllowedTypes` |
| Граничный | Первая строка для LF/CRLF/CR/пустой строки | `TestFirstLine` |
| Основной | Несколько невалидных сообщений | `TestValidateSubject_MultipleInvalid` |

---

## internal/jobpattern

### Validate / Render / RenderCheck

**Назначение:** общий разбор и исполнение `job_pattern` как Go template: проверка синтаксиса, рендер данными события и проверочный рендер с заглушками (`Number` → `\d+`, остальные поля → `.*`).

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Валидные шаблоны, пробельные варианты `{{.Number}}` / `{{ .Number }}`, поля `Title`, `Repo`, `Sender`, `Timeout` | `TestValidate_ValidTemplates`, `TestRender_WhitespaceVariants`, `TestRender_AllFields` |
| Негативный | Синтаксическая ошибка Go template — ошибка `Validate`/`Render`/`RenderCheck` | `TestValidate_SyntaxError`, `TestRender_SyntaxError`, `TestRenderCheck_SyntaxError` |
| Основной | `RenderCheck` подставляет `Number` как `\d+`, остальные поля как `.*` | `TestRenderCheck_Stubs` |

---

## internal/processor

### New, Start, Stop

**Назначение:** создать процессор с очередью заданного размера; запустить/остановить воркеры.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | New — очередь размера cfg.Server.QueueSize | `TestNew_QueueSize` |
| Основной | Start затем Stop — воркеры завершаются | уже в TestProcessor_* |
| Граничный | Start дважды — второй раз не запускает повторно | `TestProcessor_StartIdempotent` |
| Граничный | Stop без Start — не блокирует | `TestProcessor_StopWithoutStart` |

### Enqueue

**Назначение:** добавить событие в очередь; при переполнении или не запущенном процессоре — ошибка.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Негативный | Процессор не запущен → ошибка | `TestProcessor_EnqueueNotStarted` |
| Негативный | Очередь полная → ошибка | `TestProcessor_EnqueueQueueFull` |

### processEvent и runTriggers

**Назначение:** обработать правило репозитория: выполнить проверки, затем применимые триггеры в порядке объявления; для `jenkins_job_link` — шаблон `job_pattern` → regex, `WaitForJob` с `initial_delay`, шаблон комментария, `PostComment`.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Репо настроен, action opened, джоба найдена → success comment | `TestProcessor_PostsSuccessComment` |
| Основной | Репо настроен, джоба не найдена (timeout) → failure comment | `TestProcessor_PostsFailureCommentWhenNoJobFound` |
| Основной | Триггер выполняется для `opened`, `synchronized`, `reopened` и других действий из `events` | `TestProcessor_TriggersRunForConfiguredEvents` |
| Граничный | Событие не входит в `events` или ветка не совпала с `target_branches` → запросов к Jenkins и комментариев нет | `TestProcessor_TriggerSkippedWhenEventOrBranchDoesNotMatch` |
| Основной | Несколько триггеров выполняются по порядку и публикуют свои комментарии | `TestProcessor_MultipleTriggersRunInOrder` |
| Основной | Ошибка проверки не блокирует триггеры; `closed` запускает триггеры без проверок | `TestProcessor_ChecksFailureDoesNotBlockTriggers`, `TestProcessor_ClosedActionRunsTriggersWithoutChecks` |
| Граничный | Нет применимых триггеров → нет запросов к Jenkins и комментариев | `TestProcessor_NoApplicableTriggersNoJenkinsCallsOrComments` |
| Основной | Данные шаблонов изолированы между триггерами и шаблоном отказа | `TestProcessor_TemplateDataIsolatedBetweenTriggers` |
| Основной | В `WaitForJob` передаётся эффективный `initial_delay` (по умолчанию `10s`, `0s`, явное значение) | `TestProcessor_WaitForJobReceivesEffectiveInitialDelay` |
| Граничный | Ошибки шаблона `job_pattern`, regex и шаблона комментария одного триггера не мешают остальным | `TestProcessor_TriggerTemplateAndRegexErrorsDoNotBlockOthers` |
| Граничный | Ошибка публикации комментария одного триггера не мешает остальным и не повторяется | `TestProcessor_TriggerCommentErrorDoesNotBlockOthers` |
| Граничный | Ошибка Jenkins API → комментарий отказа | `TestProcessor_JenkinsAPIErrorPostsFailureComment` |
| Граничный | Репозиторий без правила → Gitea не вызывается | `TestProcessor_ProcessEvent_RepoNotConfigured` |
| Граничный | action synchronized/reopened/closed при `events: [opened]` → комментарий Jenkins не публикуется | `TestProcessor_ProcessEvent_IgnoredAction` |
| Граничный | repository.full_name пустой → выход без паники | `TestProcessor_ProcessEvent_EmptyRepoName` |
| Граничный | Невалидный job_pattern (некомпилируемый regex после шаблона) → выход без паники, без комментария | `TestProcessor_ProcessEvent_InvalidJobPattern` |
| Граничный | Ошибка шаблона комментария (невалидный синтаксис) → без комментария | `TestProcessor_InvalidCommentTemplate` |
| Граничный | PostComment возвращает ошибку → логирование, без паники | `TestProcessor_PostCommentFails` |
| Граничный | WaitForJob возвращает (job, err) — логирование "error waiting for jenkins job", затем success comment | `TestProcessor_WaitForJobReturnsError` |

### runChecks

**Назначение:** для `opened`/`synchronized`/`reopened` выбрать правила по `base.ref`, получить файлы PR и опубликовать статус коммита. Поиск Jenkins выполняется применимыми триггерами `jenkins_job_link` по их `events` и `target_branches` (например, при `events: [opened]` — только при создании PR).

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Нет файлов из чёрного списка → status success | `TestProcessor_FileBlacklistSuccess` |
| Основной | Изменён файл из списка → status failure с путём | `TestProcessor_FileBlacklistFailure` |
| Основной | Переименование с `previous_filename` из списка → failure | `TestProcessor_FileBlacklistPreviousFilename` |
| Основной | Два правила на одну ветку публикуют два статуса | `TestProcessor_FileBlacklistTwoMatchingRules` |
| Основной | Проверка и комментарий Jenkins на одном событии | `TestProcessor_FileBlacklistWithJenkinsComment` |
| Граничный | Ветка не совпала — файлы не запрашиваются, Jenkins-комментарий остаётся | `TestProcessor_FileBlacklistSkipsUnmatchedBranch` |
| Граничный | `synchronized` выполняет проверку и не вызывает Jenkins | `TestProcessor_FileBlacklistSynchronizedWithoutJenkins` |
| Граничный | `closed` не запускает проверку | `TestProcessor_FileBlacklistIgnoresClosed` |
| Негативный | Ошибка списка файлов → status error | `TestProcessor_FileBlacklistListError` |
| Граничный | Пустой head SHA — статус не публикуется | `TestProcessor_FileBlacklistMissingSHA` |
| Негативный | Ошибка публикации статуса — без паники | `TestProcessor_FileBlacklistStatusPostError` |
| Граничный | Проверки другого репозитория не выполняются | `TestProcessor_FileBlacklistSkipsOtherRepository` |
| Основной | `conventional_commits`: валидные коммиты → success; запросы файлов нет | `TestProcessor_ConventionalCommitsSuccess` |
| Основной | Невалидные коммиты → failure с `shortSHA: subject` и комментарий в PR со списком нарушений | `TestProcessor_ConventionalCommitsFailure` |
| Граничный | Merge/Revert пропускаются по умолчанию и проверяются при `skip_merge_commits: false` (с комментарием в PR) | `TestProcessor_ConventionalCommitsSkipsMergeByDefault`, `TestProcessor_ConventionalCommitsSkipMergeDisabled` |
| Граничный | Свои `allowed_types` (невалидный коммит попадает в комментарий) | `TestProcessor_ConventionalCommitsCustomAllowedTypes` |
| Негативный | Ошибка списка коммитов → status error без комментария о нарушениях | `TestProcessor_ConventionalCommitsListError` |
| Основной | Смешанные правила `file_blacklist` + `conventional_commits` публикуют два статуса | `TestProcessor_MixedChecksBothRun` |
| Основной | При падении только `conventional_commits` в смешанных правилах публикуется один комментарий в PR | `TestProcessor_MixedChecksConventionalFailureCommentsOnce` |
| Основной | Комментарий о нарушениях не заменяет Jenkins-комментарий при `opened` | `TestProcessor_ConventionalCommitsFailureCommentKeepsJenkinsComment` |
| Негативный | Ошибка публикации комментария в PR не мешает статусу и не паникует | `TestProcessor_ConventionalCommitsFailureCommentErrorDoesNotPanic` |
| Граничный | Ошибка файлов не блокирует conventional; ошибка коммитов не блокирует file_blacklist | `TestProcessor_MixedChecksFileListErrorDoesNotBlockConventional`, `TestProcessor_MixedChecksCommitListErrorDoesNotBlockFile` |
| Граничный | Ветка не совпала / пустой head SHA / `closed` — коммиты не запрашиваются, статусов нет | `TestProcessor_ConventionalCommitsSkipsUnmatchedBranch`, `TestProcessor_ConventionalCommitsMissingSHA`, `TestProcessor_ConventionalCommitsIgnoresClosed` |
| Основной | `open_prs`: нет совпадений → success; запросы файлов и коммитов не выполняются, комментариев нет | `TestProcessor_OpenPRsSuccess` |
| Основной | Совпадение названия открытого PR → failure с `#number: title`, комментарий не публикуется | `TestProcessor_OpenPRsFailure` |
| Основной | При `opened` с найденной джобой Jenkins публикуется только Jenkins-комментарий, не комментарий проверки | `TestProcessor_OpenPRsFailureOnlyStatusWithJenkinsComment` |
| Негативный | Ошибка списка открытых PR → status error без комментария | `TestProcessor_OpenPRsListError` |
| Граничный | Ветка не совпала / пустой head SHA / `closed` — открытые PR не запрашиваются, статусов нет | `TestProcessor_OpenPRsSkipsUnmatchedBranch`, `TestProcessor_OpenPRsMissingSHA`, `TestProcessor_OpenPRsIgnoresClosed` |
| Негативный | Ошибка публикации статуса — попытка зафиксирована, без паники | `TestProcessor_OpenPRsStatusPostError` |
| Основной | Два правила `open_prs` на ветку запрашивают открытые PR один раз и публикуют два статуса | `TestProcessor_OpenPRsTwoRulesFetchOnce` |
| Основной | Смешанные правила `file_blacklist` + `conventional_commits` + `open_prs` публикуют три статуса, каждый API вызывается один раз | `TestProcessor_MixedChecksIncludingOpenPRs` |
| Граничный | Ошибка списка открытых PR не блокирует остальные проверки | `TestProcessor_MixedChecksOpenPRsListErrorDoesNotBlockOthers` |
| Основной | `open_prs`: текущий PR под `skip_title_patterns` получает success с описанием пропуска, открытые PR не запрашиваются, комментариев нет | `TestProcessor_OpenPRsSkippedByTitle` |
| Граничный | Пропущенный PR получает success со своим `skip_description` даже при ошибке API открытых PR | `TestProcessor_OpenPRsSkippedCustomDescriptionEvenOnAPIError` |
| Граничный | Skip-шаблон не действует на другое название — публикуется failure | `TestProcessor_OpenPRsSkipDoesNotApplyToOtherTitle` |
| Основной | Смешанные правила `open_prs`: пропущенное и проверяемое; и пропущенное при ошибке API | `TestProcessor_MixedOpenPRsRulesSkippedAndChecked`, `TestProcessor_MixedOpenPRsSkippedRuleIgnoresAPIError` |

### executeTemplate

**Назначение:** выполнить Go-шаблон с данными (покрывается через processEvent с кастомными шаблонами).

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Валидный шаблон и данные → строка | через процессор (success/failure templates) |
| Негативный | Невалидный синтаксис шаблона → ошибка | через процессор с битым шаблоном |

---

## internal/triggers

### Applicable

**Назначение:** выбрать применимые триггеры по вхождению `action` в `events` и совпадению `pull_request.base.ref` с `target_branches`, сохранив порядок объявления.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Совпадение события и ветки, несколько `target_branches`, порядок объявления | `TestApplicable_MatchesEventsAndBranches`, `TestApplicable_PreservesDeclarationOrder` |
| Граничный | Нет совпадения по событию или ветке, неизвестное действие, пустой список | `TestApplicable_MatchesEventsAndBranches`, `TestApplicable_EmptyList` |
| Основной | `TriggerRule.MatchesAction` и `MatchesTargetBranch` | `TestTriggerRule_MatchingMethods` |

---

## internal/jenkins

### GetJobs

**Назначение:** получить список джоб по job_root (tree=jobs[name,url,fullName]).

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | jobRoot пустой — запрос к /api/json, список джоб | уже частично в WaitForJob |
| Основной | jobRoot задан — путь /job/.../api/json, список джоб | `TestWaitForJobWithJobRoot` |
| Основной | Пустой список jobs — 200, jobs: [] | через httptest |
| Негативный | 401/400 → ошибка | `TestGetJobs_Unauthorized`, `TestGetJobs_StatusBadRequest` |
| Негативный | Ошибка Do (сеть) → ошибка | `TestGetJobs_DoFails` |
| Негативный | Невалидный JSON в ответе → ошибка | `TestGetJobs_InvalidJSON` |

### NewClient (jenkins)

**Назначение:** создать клиент; при nil httpClient/logger — дефолты.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Граничный | httpClient == nil → клиент с таймаутом 10s | `TestNewClient_NilHTTPClient` |

### CheckAccessibility

**Назначение:** GET /api/json — доступность и аутентификация.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | 200 → nil | `TestCheckAccessibility_OK` |
| Негативный | 401/403/404/5xx → ошибка | `TestCheckAccessibility_Unauthorized`, `TestCheckAccessibility_Forbidden`, `TestCheckAccessibility_NotFound`, `TestCheckAccessibility_ServerError` |

### CheckJobRootExists

**Назначение:** проверить существование пути job_root (GET .../api/json).

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | jobRoot пустой → nil | `TestCheckJobRootExists_Empty` |
| Основной | Путь существует, 200 → nil | `TestCheckJobRootExists_OK` |
| Негативный | 404/403/5xx → ошибка | `TestCheckJobRootExists_NotFound`, `TestCheckJobRootExists_Forbidden`, `TestCheckJobRootExists_ServerError` |

### findJob (косвенно через WaitForJob)

**Назначение:** среди джоб найти первую по совпадению Name или FullName с regex.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Совпадение по Name | уже в TestWaitForJob |
| Основной | Совпадение по FullName | `TestWaitForJob_MatchFullName` |
| Основной | Несколько джоб, матчится первая | при наличии нескольких в ответе |

### WaitForJob

**Назначение:** выдержать `initial_delay` с учётом отмены контекста, затем опрашивать GetJobs по интервалу до `timeout` (отсчёт после задержки); вернуть найденную джобу или ошибку.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Джоба появляется в течение таймаута → job | `TestWaitForJob` |
| Основной | Таймаут — джоба не найдена → ошибка | `TestWaitForJobTimeout` |
| Граничный | Джобы есть, но ни одна не совпадает с паттерном → таймаут | `TestWaitForJob_NoMatch` |
| Основной | job_root непустой — правильный путь | `TestWaitForJobWithJobRoot` |
| Основной | До истечения `initial_delay` запросов нет, первый запрос сразу после задержки | `TestWaitForJob_InitialDelay` |
| Граничный | `initial_delay: 0` — первый запрос немедленно | `TestWaitForJob_ZeroInitialDelayImmediate` |
| Граничный | Отмена контекста во время задержки прерывает ожидание без запроса | `TestWaitForJob_CancelDuringInitialDelay` |
| Граничный | `timeout` отсчитывается после `initial_delay` | `TestWaitForJob_TimeoutStartsAfterInitialDelay` |

---

## internal/gitea

### NewClient

**Назначение:** создать клиент; baseURL без завершающего слэша; при nil httpClient/logger — дефолты.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Граничный | baseURL с завершающим слэшем → обрезка (проверка через путь в PostComment) | `TestNewClient_TrimTrailingSlash` |
| Граничный | logger == nil → slog.Default() | `TestNewClient_NilLogger` |
| Граничный | httpClient == nil → клиент с таймаутом 10s | `TestNewClient_NilHTTPClient` |

### splitRepoFullName

**Назначение:** разбить "owner/repo" на owner и repo.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | "owner/repo" → owner, repo | `TestSplitRepoFullName_Valid` |
| Основной | "a/b" → a, b | табличный тест |
| Негативный | "single" или "" → ошибка | `TestSplitRepoFullName_Invalid` |

(Функция не экспортирована — тестировать через PostComment с разным repoFullName или вынести в отдельный файл и тестировать в том же пакете.)

### PostComment

**Назначение:** POST .../issues/{index}/comments с телом {"body": "..."}.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | 200/201 → nil | `TestPostComment_OK` |
| Негативный | 500 → ошибка | `TestPostComment_ServerError` |
| Негативный | Ошибка Do (сеть) → ошибка | `TestPostComment_DoFails` |
| Негативный | Неверный repoFullName → ошибка от split | `TestPostComment_InvalidRepoName` |

### ListPullRequestFiles

**Назначение:** GET `/repos/{owner}/{repo}/pulls/{index}/files` постранично по заголовкам `X-HasMore`, `X-Page`, `X-PageCount`.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Две страницы склеиваются, читается `previous_filename` | `TestListPullRequestFiles_Pagination` |
| Граничный | Полная страница и `X-HasMore: false` — следующий запрос не делается | `TestListPullRequestFiles_FullPageWithoutMore` |
| Граничный | Короткая страница и `X-HasMore: true` — запрашивается следующая | `TestListPullRequestFiles_ShortPageWithMore` |
| Граничный | Пустой список, `X-PageCount: 0` | `TestListPullRequestFiles_Empty` |
| Негативный | Нет заголовков пагинации / `X-Page` не совпал с запросом | `TestListPullRequestFiles_MissingPaginationHeaders`, `TestListPullRequestFiles_PageMismatch` |
| Негативный | 404 / невалидный JSON / сеть / неверное имя репозитория / больше 200 страниц | `TestListPullRequestFiles_ServerError`, `TestListPullRequestFiles_InvalidJSON`, `TestListPullRequestFiles_DoFails`, `TestListPullRequestFiles_InvalidRepoName`, `TestListPullRequestFiles_TooManyPages` |

### ListPullRequestCommits

**Назначение:** GET `/repos/{owner}/{repo}/pulls/{index}/commits` постранично (заголовки `X-HasMore`/`X-Page`/`X-PageCount` или fallback по размеру страницы), декодирует `sha` и `commit.message`.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Две страницы по заголовкам, путь/метод/токен/limit, многострочное сообщение | `TestListPullRequestCommits_PaginationWithHeaders` |
| Граничный | Без заголовков: полная страница → следующая, короткая/пустая → остановка | `TestListPullRequestCommits_FallbackPaginationWithoutHeaders`, `TestListPullRequestCommits_FullPageThenEmptyWithoutHeaders` |
| Граничный | Заголовки: полная страница без следующей, короткая со следующей, пустой список | `TestListPullRequestCommits_FullPageWithoutMoreHeader`, `TestListPullRequestCommits_ShortPageWithMoreHeaderRequestsNextPage`, `TestListPullRequestCommits_Empty` |
| Негативный | Битые/частичные заголовки и несовпадение X-Page | `TestListPullRequestCommits_MalformedHeaders` |
| Негативный | Больше 200 страниц / 404 / невалидный JSON / неверный repo / сеть / ошибка чтения тела / ошибка создания запроса | `TestListPullRequestCommits_TooManyPages`, `TestListPullRequestCommits_ServerError`, `TestListPullRequestCommits_InvalidJSON`, `TestListPullRequestCommits_InvalidRepoName`, `TestListPullRequestCommits_DoFails`, `TestListPullRequestCommits_ReadBodyFails`, `TestListPullRequestCommits_RequestCreationFails` |

### ListOpenPullRequests

**Назначение:** GET `/repos/{owner}/{repo}/pulls?state=open` постранично (заголовки `X-HasMore`/`X-Page`/`X-PageCount` или fallback по размеру страницы), декодирует `number`, `title`, `state`.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Две страницы по заголовкам, путь/метод/токен/`state=open`/limit, разбор полей | `TestListOpenPullRequests_PaginationWithHeaders` |
| Граничный | Без заголовков: полная страница → следующая, короткая/пустая → остановка | `TestListOpenPullRequests_FallbackPaginationWithoutHeaders`, `TestListOpenPullRequests_FullPageThenEmptyWithoutHeaders`, `TestListOpenPullRequests_ShortPageWithoutHeadersStops` |
| Граничный | Заголовки: полная страница без следующей, короткая со следующей, пустой список | `TestListOpenPullRequests_FullPageWithoutMoreHeader`, `TestListOpenPullRequests_ShortPageWithMoreHeaderRequestsNextPage`, `TestListOpenPullRequests_Empty` |
| Негативный | Битые/частичные заголовки и несовпадение X-Page | `TestListOpenPullRequests_MalformedHeaders` |
| Негативный | Больше 200 страниц / 404 / невалидный JSON / неверный repo / сеть / ошибка чтения тела / ошибка создания запроса | `TestListOpenPullRequests_TooManyPages`, `TestListOpenPullRequests_ServerError`, `TestListOpenPullRequests_InvalidJSON`, `TestListOpenPullRequests_InvalidRepoName`, `TestListOpenPullRequests_DoFails`, `TestListOpenPullRequests_ReadBodyFails`, `TestListOpenPullRequests_RequestCreationFails` |

### CreateCommitStatus

**Назначение:** POST `/repos/{owner}/{repo}/statuses/{sha}`.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | 201, путь и тело со state/context | `TestCreateCommitStatus_OK` |
| Негативный | Пустой sha, пустой state, неизвестный state, пустой context, неверное имя репозитория | `TestCreateCommitStatus_Validation` |
| Негативный | 500 и ошибка сети | `TestCreateCommitStatus_ServerError`, `TestCreateCommitStatus_DoFails` |

### CheckAccessibility

**Назначение:** GET /user с токеном.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | 200 → nil | `TestCheckAccessibility_OK` |
| Негативный | 401/403/404/5xx → ошибка | `TestCheckAccessibility_Unauthorized`, `TestCheckAccessibility_Forbidden`, `TestCheckAccessibility_NotFound`, `TestCheckAccessibility_ServerError` |

### GetRepository

**Назначение:** GET /repos/{owner}/{repo}.

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | 200 → nil | `TestGetRepository_OK` |
| Негативный | 404/403/401/5xx → ошибка | `TestGetRepository_NotFound`, `TestGetRepository_Forbidden`, `TestGetRepository_Unauthorized`, `TestGetRepository_ServerError` |

---

## pkg/webhook

### PullRequest.DisplayName

**Назначение:** вернуть Title, если не пустой; иначе "PR".

| Тип | Тест-кейс | Тест |
|-----|-----------|------|
| Основной | Title не пустой → Title | `TestDisplayName_WithTitle` |
| Граничный | Title пустой → "PR" | `TestDisplayName_EmptyTitle` |
| Основной | JSON `base`/`head` разбирается в `ref` и `sha` | `TestPullRequest_UnmarshalBaseHead` |

---

## Сводка по файлам тестов

| Пакет | Файл тестов |
|-------|-------------|
| cmd/webhook-service | check_test.go |
| internal/config | config_test.go |
| internal/checks | checks_test.go, conventional_test.go, open_prs_test.go, glob_test.go |
| internal/triggers | triggers_test.go |
| internal/conventional | validate_test.go |
| internal/jobpattern | jobpattern_test.go |
| internal/server | server_test.go |
| internal/processor | processor_test.go, triggers_test.go, checks_test.go, conventional_checks_test.go, open_prs_checks_test.go |
| internal/jenkins | client_test.go |
| internal/gitea | client_test.go, commits_test.go, open_prs_test.go |
| pkg/webhook | types_test.go |

При добавлении новой функции: дополнить этот тест-план и добавить соответствующие тесты в указанные файлы.
