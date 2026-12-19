//go:build e2e

package e2e

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestE2E_AllChecksPassAndJenkinsJob проверяет успешный сценарий:
// безопасный файл + валидный Conventional Commit, обе проверки публикуют success,
// появившаяся позже джоба Jenkins находится опросом и комментируется в PR.
func TestE2E_AllChecksPassAndJenkinsJob(t *testing.T) {
	fx := mustFixture(t)
	sc := newScenario(
		"all-checks-pass-jenkins",
		"PR с безопасным файлом и валидным коммитом: file_blacklist и conventional_commits успешны, Jenkins находит джобу, публикует комментарий и сборка проходит.",
	)
	t.Cleanup(func() { sc.finish(t) })

	branch := "e2e/valid-" + uniq
	filePath := "docs/safe-" + uniq + ".md"
	commitMessage := "feat: add safe documentation " + uniq
	pr := fx.openPR(t, sc, repoDemo, branch, filePath, "safe content", commitMessage, "E2E valid PR "+uniq)

	sc.sc.GiteaURL = fx.giteaPRURL(repoDemo, pr.Number)
	sc.sc.GiteaTitle = fmt.Sprintf("PR #%d — обе проверки success и комментарий Jenkins", pr.Number)

	// Даём сервису несколько циклов опроса без джобы, затем создаём её.
	time.Sleep(2 * time.Second)
	jobName := fx.createJenkinsJob(t, sc, pr.Number, fmt.Sprintf("E2E build for pull request #%d (all checks pass)", pr.Number))
	sc.sc.JenkinsURL = fx.jenkinsJobURL(jobName)
	sc.sc.JenkinsTitle = fmt.Sprintf("Джоба %s — успешная сборка", jobName)
	fx.triggerBuild(t, sc, jobName)

	statuses := fx.waitStatusContexts(t, sc, repoDemo, pr.Head.SHA,
		[]string{ctxFileBlacklist, ctxConventionalCommits}, waitTimeout)
	fileStatus := statusByContext(statuses, ctxFileBlacklist)
	convStatus := statusByContext(statuses, ctxConventionalCommits)

	sc.check(t, "file_blacklist: статус", fileStatus.effectiveState() == "success",
		"success", fileStatus.effectiveState())
	sc.check(t, "file_blacklist: описание", fileStatus.Description == "Файлы из чёрного списка не изменены",
		"Файлы из чёрного списка не изменены", fileStatus.Description)
	sc.check(t, "conventional_commits: статус", convStatus.effectiveState() == "success",
		"success", convStatus.effectiveState())
	sc.check(t, "conventional_commits: описание", convStatus.Description == "Все коммиты соответствуют Conventional Commits",
		"Все коммиты соответствуют Conventional Commits", convStatus.Description)

	comments := fx.waitComment(t, sc, repoDemo, pr.Number,
		[]string{"Jenkins job", jobName, fx.jenkinsJobURL(jobName)}, waitTimeout)
	sc.check(t, "комментарий Jenkins в PR",
		containsComment(comments, []string{"Jenkins job", jobName, fx.jenkinsJobURL(jobName)}),
		fmt.Sprintf("комментарий со ссылкой на %s", fx.jenkinsJobURL(jobName)),
		fmt.Sprintf("найдено комментариев: %d", len(comments)))

	build := fx.waitBuildSuccess(t, sc, jobName, 60*time.Second)
	sc.check(t, "сборка Jenkins завершилась успешно", build.Result == "SUCCESS",
		"SUCCESS", fmt.Sprintf("%s (#%d)", build.Result, build.Number))

	fx.captureFinalState(t, sc, repoDemo, pr.Number, pr.Head.SHA)
}

// TestE2E_FileBlacklistFailure проверяет провал file_blacklist при изменении
// файла из чёрного списка; conventional_commits при этом остаётся success.
func TestE2E_FileBlacklistFailure(t *testing.T) {
	fx := mustFixture(t)
	sc := newScenario(
		"file-blacklist-failure",
		"PR изменяет файл secrets/**: проверка file_blacklist публикует failure с путём нарушителя, conventional_commits — success.",
	)
	t.Cleanup(func() { sc.finish(t) })

	branch := "e2e/blacklist-" + uniq
	filePath := "secrets/token-" + uniq + ".txt"
	commitMessage := "feat: add secret token " + uniq
	pr := fx.openPR(t, sc, repoDemo, branch, filePath, "secret", commitMessage, "E2E blacklist failure "+uniq)

	sc.sc.GiteaURL = fx.giteaPRURL(repoDemo, pr.Number)
	sc.sc.GiteaTitle = fmt.Sprintf("PR #%d — file_blacklist failure", pr.Number)

	jobName := fx.createJenkinsJob(t, sc, pr.Number, fmt.Sprintf("E2E build for pull request #%d (blacklist failure)", pr.Number))
	sc.sc.JenkinsURL = fx.jenkinsJobURL(jobName)
	sc.sc.JenkinsTitle = fmt.Sprintf("Джоба %s — создана для PR с file_blacklist failure", jobName)

	statuses := fx.waitStatusContexts(t, sc, repoDemo, pr.Head.SHA,
		[]string{ctxFileBlacklist, ctxConventionalCommits}, waitTimeout)
	fileStatus := statusByContext(statuses, ctxFileBlacklist)
	convStatus := statusByContext(statuses, ctxConventionalCommits)

	sc.check(t, "file_blacklist: статус", fileStatus.effectiveState() == "failure",
		"failure", fileStatus.effectiveState())
	sc.check(t, "file_blacklist: в описании указан изменённый файл",
		strings.Contains(fileStatus.Description, filePath),
		"описание содержит "+filePath, fileStatus.Description)
	sc.check(t, "file_blacklist: базовое описание failure",
		strings.Contains(fileStatus.Description, "Изменены файлы из чёрного списка"),
		"Изменены файлы из чёрного списка", fileStatus.Description)
	sc.check(t, "conventional_commits: статус", convStatus.effectiveState() == "success",
		"success", convStatus.effectiveState())

	comments := fx.waitComment(t, sc, repoDemo, pr.Number,
		[]string{"Jenkins job", jobName}, waitTimeout)
	sc.check(t, "комментарий Jenkins в PR",
		containsComment(comments, []string{"Jenkins job", jobName}),
		"комментарий с найденной джобой Jenkins", fmt.Sprintf("найдено комментариев: %d", len(comments)))

	fx.captureFinalState(t, sc, repoDemo, pr.Number, pr.Head.SHA)
}

// TestE2E_ConventionalCommitsFailure проверяет провал conventional_commits
// для коммита без Conventional Commits, статус failure и комментарий со списком нарушений.
func TestE2E_ConventionalCommitsFailure(t *testing.T) {
	fx := mustFixture(t)
	sc := newScenario(
		"conventional-commits-failure",
		"PR с коммитом в неправильном формате: file_blacklist — success, conventional_commits — failure с SHA и заголовком, в PR добавляется комментарий со списком некорректных коммитов.",
	)
	t.Cleanup(func() { sc.finish(t) })

	branch := "e2e/conventional-" + uniq
	filePath := "notes-" + uniq + ".txt"
	invalidSubject := "bad commit message " + uniq
	pr := fx.openPR(t, sc, repoDemo, branch, filePath, "notes", invalidSubject, "E2E conventional failure "+uniq)

	sc.sc.GiteaURL = fx.giteaPRURL(repoDemo, pr.Number)
	sc.sc.GiteaTitle = fmt.Sprintf("PR #%d — conventional_commits failure и комментарий с нарушением", pr.Number)

	jobName := fx.createJenkinsJob(t, sc, pr.Number, fmt.Sprintf("E2E build for pull request #%d (conventional failure)", pr.Number))
	sc.sc.JenkinsURL = fx.jenkinsJobURL(jobName)
	sc.sc.JenkinsTitle = fmt.Sprintf("Джоба %s — создана для PR с conventional_commits failure", jobName)

	statuses := fx.waitStatusContexts(t, sc, repoDemo, pr.Head.SHA,
		[]string{ctxFileBlacklist, ctxConventionalCommits}, waitTimeout)
	fileStatus := statusByContext(statuses, ctxFileBlacklist)
	convStatus := statusByContext(statuses, ctxConventionalCommits)

	sc.check(t, "file_blacklist: статус", fileStatus.effectiveState() == "success",
		"success", fileStatus.effectiveState())
	sc.check(t, "conventional_commits: статус", convStatus.effectiveState() == "failure",
		"failure", convStatus.effectiveState())
	sc.check(t, "conventional_commits: описание содержит невалидный заголовок",
		strings.Contains(convStatus.Description, invalidSubject),
		"описание содержит "+invalidSubject, convStatus.Description)

	required := []string{
		"Проверка Conventional Commits не пройдена",
		ctxConventionalCommits,
		strings.ToLower(invalidSubject),
	}
	comments := fx.waitComment(t, sc, repoDemo, pr.Number, []string{
		"Проверка Conventional Commits не пройдена",
		ctxConventionalCommits,
	}, waitTimeout)
	foundInvalid := false
	for _, c := range comments {
		if strings.Contains(strings.ToLower(c.Body), strings.ToLower(invalidSubject)) &&
			strings.Contains(c.Body, "Проверка Conventional Commits не пройдена") &&
			strings.Contains(c.Body, ctxConventionalCommits) {
			foundInvalid = true
			break
		}
	}
	sc.check(t, "комментарий о нарушении Conventional Commits в PR", foundInvalid,
		"комментарий содержит "+strings.Join(required, ", "),
		fmt.Sprintf("найдено комментариев: %d", len(comments)))

	// Убеждаемся, что комментарий о нарушении не заменён комментарием Jenkins.
	comments = fx.waitComment(t, sc, repoDemo, pr.Number, []string{"Jenkins job", jobName}, waitTimeout)
	sc.check(t, "комментарий Jenkins также опубликован",
		containsComment(comments, []string{"Jenkins job", jobName}),
		"комментарий с найденной джобой Jenkins", fmt.Sprintf("найдено комментариев: %d", len(comments)))

	fx.captureFinalState(t, sc, repoDemo, pr.Number, pr.Head.SHA)
}

// TestE2E_SynchronizedUpdatesStatuses проверяет, что при добавлении коммита
// в ветку PR статусы обеих проверок обновляются на новом head SHA.
func TestE2E_SynchronizedUpdatesStatuses(t *testing.T) {
	fx := mustFixture(t)
	sc := newScenario(
		"synchronized-updates-statuses",
		"После открытия PR добавляется коммит с файлом secrets/** и невалидным сообщением: по событию synchronized статусы на новом head SHA меняются с success на failure, появляется комментарий о нарушении Conventional Commits; комментарий Jenkins не дублируется.",
	)
	t.Cleanup(func() { sc.finish(t) })

	branch := "e2e/sync-" + uniq
	initialFile := "docs/sync-initial-" + uniq + ".md"
	pr := fx.openPR(t, sc, repoDemo, branch, initialFile, "initial", "fix: add initial note "+uniq, "E2E synchronized "+uniq)

	sc.sc.GiteaURL = fx.giteaPRURL(repoDemo, pr.Number)
	sc.sc.GiteaTitle = fmt.Sprintf("PR #%d — статусы обновлены после synchronized", pr.Number)

	jobName := fx.createJenkinsJob(t, sc, pr.Number, fmt.Sprintf("E2E build for pull request #%d (synchronized)", pr.Number))
	sc.sc.JenkinsURL = fx.jenkinsJobURL(jobName)
	sc.sc.JenkinsTitle = fmt.Sprintf("Джоба %s — создана для PR со synchronized", jobName)

	initialStatuses := fx.waitStatusContexts(t, sc, repoDemo, pr.Head.SHA,
		[]string{ctxFileBlacklist, ctxConventionalCommits}, waitTimeout)
	initialFileStatus := statusByContext(initialStatuses, ctxFileBlacklist)
	initialConvStatus := statusByContext(initialStatuses, ctxConventionalCommits)
	sc.check(t, "исходный file_blacklist: статус", initialFileStatus.effectiveState() == "success",
		"success", initialFileStatus.effectiveState())
	sc.check(t, "исходный conventional_commits: статус", initialConvStatus.effectiveState() == "success",
		"success", initialConvStatus.effectiveState())

	secondFile := "secrets/sync-" + uniq + ".txt"
	invalidSubject := "broken commit message " + uniq
	sc.requireNoError(t, "добавить коммит в ветку PR",
		fx.gitea.createFile(repoDemo, branch, secondFile, "secret", invalidSubject))

	newSHA, err := waitPRHead(fx, repoDemo, pr.Number, pr.Head.SHA)
	sc.requireNoError(t, "head SHA pull request обновился", err)

	newStatuses := fx.waitStatusContexts(t, sc, repoDemo, newSHA,
		[]string{ctxFileBlacklist, ctxConventionalCommits}, waitTimeout)
	newFileStatus := statusByContext(newStatuses, ctxFileBlacklist)
	newConvStatus := statusByContext(newStatuses, ctxConventionalCommits)
	sc.check(t, "новый file_blacklist: статус", newFileStatus.effectiveState() == "failure",
		"failure", newFileStatus.effectiveState())
	sc.check(t, "новый file_blacklist: путь нарушителя в описании",
		strings.Contains(newFileStatus.Description, secondFile),
		"описание содержит "+secondFile, newFileStatus.Description)
	sc.check(t, "новый conventional_commits: статус", newConvStatus.effectiveState() == "failure",
		"failure", newConvStatus.effectiveState())
	sc.check(t, "новый conventional_commits: заголовок нарушения в описании",
		strings.Contains(newConvStatus.Description, invalidSubject),
		"описание содержит "+invalidSubject, newConvStatus.Description)

	comments := fx.waitComment(t, sc, repoDemo, pr.Number,
		[]string{"Проверка Conventional Commits не пройдена", strings.ToLower(invalidSubject)}, waitTimeout)
	foundInvalid := false
	jenkinsCommentCount := 0
	for _, c := range comments {
		if strings.Contains(strings.ToLower(c.Body), strings.ToLower(invalidSubject)) &&
			strings.Contains(c.Body, "Проверка Conventional Commits не пройдена") {
			foundInvalid = true
		}
		if strings.Contains(c.Body, jobName) {
			jenkinsCommentCount++
		}
	}
	sc.check(t, "комментарий о нарушении после synchronized", foundInvalid,
		"комментарий содержит невалидный коммит", fmt.Sprintf("найдено комментариев: %d", len(comments)))
	sc.check(t, "комментарий Jenkins опубликован один раз", jenkinsCommentCount == 1,
		"1 комментарий", fmt.Sprintf("%d комментариев", jenkinsCommentCount))

	fx.captureFinalState(t, sc, repoDemo, pr.Number, newSHA)
}

// TestE2E_JenkinsJobTimeoutComment проверяет таймаут ожидания джобы Jenkins:
// для репозитория с коротким timeout сервис публикует комментарий об отсутствии джобы.
func TestE2E_JenkinsJobTimeoutComment(t *testing.T) {
	fx := mustFixture(t)
	sc := newScenario(
		"jenkins-job-timeout",
		"PR в репозитории с timeout 3s без соответствующей джобы Jenkins: сервис не находит джобу за отведённое время и публикует комментарий об отсутствии.",
	)
	t.Cleanup(func() { sc.finish(t) })

	branch := "e2e/timeout-" + uniq
	filePath := "docs/timeout-" + uniq + ".md"
	pr := fx.openPR(t, sc, repoTimeout, branch, filePath, "timeout", "feat: add timeout case "+uniq, "E2E Jenkins timeout "+uniq)

	sc.sc.GiteaURL = fx.giteaPRURL(repoTimeout, pr.Number)
	sc.sc.GiteaTitle = fmt.Sprintf("PR #%d — комментарий об отсутствии джобы Jenkins (timeout)", pr.Number)

	required := []string{
		"Jenkins job not detected",
		fmt.Sprintf("PR %d", pr.Number),
		"3s",
	}
	comments := fx.waitComment(t, sc, repoTimeout, pr.Number, required, 15*time.Second)
	sc.check(t, "комментарий об отсутствии джобы Jenkins",
		containsComment(comments, required),
		"комментарий содержит: "+strings.Join(required, ", "),
		fmt.Sprintf("найдено комментариев: %d", len(comments)))
	sc.check(t, "PR не имеет статусов проверок",
		len(comments) > 0 && !commentsContainStatusMarker(comments),
		"комментарий только о таймауте Jenkins",
		fmt.Sprintf("найдено комментариев: %d", len(comments)))

	fx.captureFinalState(t, sc, repoTimeout, pr.Number, pr.Head.SHA)
}

func waitPRHead(fx *fixture, repo string, index int64, oldSHA string) (string, error) {
	var head string
	err := waitFor(10*time.Second, "обновление head SHA pull request", func() (bool, error) {
		pr, err := fx.gitea.getPR(repo, index)
		if err != nil {
			return false, err
		}
		head = pr.Head.SHA
		return head != "" && head != oldSHA, nil
	})
	return head, err
}

func commentsContainStatusMarker(comments []issueComment) bool {
	for _, c := range comments {
		if strings.Contains(c.Body, ctxFileBlacklist) || strings.Contains(c.Body, ctxConventionalCommits) {
			return true
		}
	}
	return false
}
