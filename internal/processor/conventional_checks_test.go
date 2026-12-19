package processor_test

import (
	"errors"
	"testing"
	"time"

	"github.com/example/gitea-jenkins-webhook/internal/config"
	"github.com/example/gitea-jenkins-webhook/internal/gitea"
	"github.com/example/gitea-jenkins-webhook/internal/processor"
)

func conventionalRule(name, contextName string, branches, allowed []string, skip *bool) config.CheckRule {
	return config.CheckRule{
		Name:               name,
		Type:               config.CheckTypeConventionalCommits,
		Context:            contextName,
		TargetBranches:     branches,
		SuccessDescription: "commits ok",
		FailureDescription: "commits bad",
		ConventionalCommits: &config.ConventionalCommitsCheck{
			AllowedTypes:     allowed,
			SkipMergeCommits: skip,
		},
	}
}

func prCommit(sha, message string) gitea.PullRequestCommit {
	var commit gitea.PullRequestCommit
	commit.SHA = sha
	commit.Commit.Message = message
	return commit
}

func TestProcessor_ConventionalCommitsSuccess(t *testing.T) {
	cfg := blacklistConfig(t, nil, conventionalRule("commits", "checks/commits", []string{"^main$"}, nil, nil))
	gc := &recordingGitea{commits: []gitea.PullRequestCommit{
		prCommit("1111111aaaaaaaa", "feat: add thing"),
		prCommit("2222222bbbbbbbb", "fix(api)!: change endpoint\n\nBody"),
	}}
	gc.wg.Add(1)
	proc := processor.New(cfg, unexpectedJenkins{t: t}, gc, nil)
	proc.Start()
	defer proc.Stop()

	if err := proc.Enqueue(prEvent("synchronized", "main", "headsha")); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitWithTimeout(t, &gc.wg, 2*time.Second)

	gc.mu.Lock()
	defer gc.mu.Unlock()
	if len(gc.statuses) != 1 {
		t.Fatalf("statuses = %+v", gc.statuses)
	}
	got := gc.statuses[0]
	if got.sha != "headsha" || got.status.State != "success" || got.status.Context != "checks/commits" || got.status.Description != "commits ok" {
		t.Fatalf("status = %+v", got)
	}
	if gc.commitCalls != 1 || gc.listCalls != 0 {
		t.Fatalf("commitCalls = %d, listCalls = %d", gc.commitCalls, gc.listCalls)
	}
	if len(gc.comments) != 0 {
		t.Fatalf("comments = %+v", gc.comments)
	}
}

func TestProcessor_ConventionalCommitsFailure(t *testing.T) {
	cfg := blacklistConfig(t, nil, conventionalRule("commits", "checks/commits", []string{"^main$"}, nil, nil))
	gc := &recordingGitea{commits: []gitea.PullRequestCommit{
		prCommit("1111111aaaaaaaa", "feat: good"),
		prCommit("abcdef1234567890", "wip: not allowed\n\nBody"),
		prCommit("9999999cccccccc", "bad subject"),
	}}
	gc.wg.Add(1)
	proc := processor.New(cfg, stubJenkins{}, gc, nil)
	proc.Start()
	defer proc.Stop()

	if err := proc.Enqueue(prEvent("reopened", "main", "headsha")); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitWithTimeout(t, &gc.wg, 2*time.Second)

	gc.mu.Lock()
	defer gc.mu.Unlock()
	if len(gc.statuses) != 1 {
		t.Fatalf("statuses = %+v", gc.statuses)
	}
	got := gc.statuses[0].status
	if got.State != "failure" || got.Context != "checks/commits" {
		t.Fatalf("status = %+v", got)
	}
	want := "commits bad: abcdef1: wip: not allowed; 9999999: bad subject"
	if got.Description != want {
		t.Fatalf("description = %q, want %q", got.Description, want)
	}
}

func TestProcessor_ConventionalCommitsSkipsMergeByDefault(t *testing.T) {
	cfg := blacklistConfig(t, nil, conventionalRule("commits", "checks/commits", []string{".*"}, nil, nil))
	gc := &recordingGitea{commits: []gitea.PullRequestCommit{
		prCommit("1111111", "Merge branch 'feature' into main"),
		prCommit("2222222", "Revert \"feat: add thing\""),
		prCommit("3333333", "feat: add thing"),
	}}
	gc.wg.Add(1)
	proc := processor.New(cfg, stubJenkins{}, gc, nil)
	proc.Start()
	defer proc.Stop()

	if err := proc.Enqueue(prEvent("synchronized", "main", "headsha")); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitWithTimeout(t, &gc.wg, 2*time.Second)

	gc.mu.Lock()
	defer gc.mu.Unlock()
	if len(gc.statuses) != 1 || gc.statuses[0].status.State != "success" {
		t.Fatalf("statuses = %+v", gc.statuses)
	}
}

func TestProcessor_ConventionalCommitsSkipMergeDisabled(t *testing.T) {
	skip := false
	cfg := blacklistConfig(t, nil, conventionalRule("commits", "checks/commits", []string{"^main$"}, nil, &skip))
	gc := &recordingGitea{commits: []gitea.PullRequestCommit{
		prCommit("abcdef1", "Merge branch 'feature' into main"),
	}}
	gc.wg.Add(1)
	proc := processor.New(cfg, stubJenkins{}, gc, nil)
	proc.Start()
	defer proc.Stop()

	if err := proc.Enqueue(prEvent("synchronized", "main", "headsha")); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitWithTimeout(t, &gc.wg, 2*time.Second)

	gc.mu.Lock()
	defer gc.mu.Unlock()
	if len(gc.statuses) != 1 || gc.statuses[0].status.State != "failure" {
		t.Fatalf("statuses = %+v", gc.statuses)
	}
	if got := gc.statuses[0].status.Description; got != "commits bad: abcdef1: Merge branch 'feature' into main" {
		t.Fatalf("description = %q", got)
	}
}

func TestProcessor_ConventionalCommitsCustomAllowedTypes(t *testing.T) {
	cfg := blacklistConfig(t, nil, conventionalRule("commits", "checks/commits", []string{"^main$"}, []string{"DEPS"}, nil))
	gc := &recordingGitea{commits: []gitea.PullRequestCommit{
		prCommit("1111111", "deps: bump module"),
		prCommit("2222222", "feat: not allowed"),
	}}
	gc.wg.Add(1)
	proc := processor.New(cfg, stubJenkins{}, gc, nil)
	proc.Start()
	defer proc.Stop()

	if err := proc.Enqueue(prEvent("synchronized", "main", "headsha")); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitWithTimeout(t, &gc.wg, 2*time.Second)

	gc.mu.Lock()
	defer gc.mu.Unlock()
	if len(gc.statuses) != 1 || gc.statuses[0].status.State != "failure" {
		t.Fatalf("statuses = %+v", gc.statuses)
	}
	if got := gc.statuses[0].status.Description; got != "commits bad: 2222222: feat: not allowed" {
		t.Fatalf("description = %q", got)
	}
}

func TestProcessor_ConventionalCommitsListError(t *testing.T) {
	cfg := blacklistConfig(t, nil, conventionalRule("commits", "checks/commits", []string{"^main$"}, nil, nil))
	gc := &recordingGitea{commitsErr: errors.New("gitea down")}
	gc.wg.Add(1)
	proc := processor.New(cfg, stubJenkins{}, gc, nil)
	proc.Start()
	defer proc.Stop()

	if err := proc.Enqueue(prEvent("synchronized", "main", "headsha")); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitWithTimeout(t, &gc.wg, 2*time.Second)

	gc.mu.Lock()
	defer gc.mu.Unlock()
	if len(gc.statuses) != 1 || gc.statuses[0].status.State != "error" {
		t.Fatalf("statuses = %+v", gc.statuses)
	}
	if got := gc.statuses[0].status.Description; got != "Не удалось получить список коммитов pull request" {
		t.Fatalf("description = %q", got)
	}
	if gc.commitCalls != 1 {
		t.Fatalf("commitCalls = %d", gc.commitCalls)
	}
}

func TestProcessor_MixedChecksBothRun(t *testing.T) {
	cfg := blacklistConfig(t, nil,
		fileRule("forbidden", "checks/forbidden", []string{"^main$"}, []string{"go.sum"}),
		conventionalRule("commits", "checks/commits", []string{"^main$"}, nil, nil),
	)
	gc := &recordingGitea{
		files:   []gitea.PullRequestFile{{Filename: "main.go", Status: "modified"}},
		commits: []gitea.PullRequestCommit{prCommit("1111111", "feat: add thing")},
	}
	gc.wg.Add(2)
	proc := processor.New(cfg, unexpectedJenkins{t: t}, gc, nil)
	proc.Start()
	defer proc.Stop()

	if err := proc.Enqueue(prEvent("synchronized", "main", "headsha")); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitWithTimeout(t, &gc.wg, 2*time.Second)

	gc.mu.Lock()
	defer gc.mu.Unlock()
	if len(gc.statuses) != 2 {
		t.Fatalf("statuses = %+v", gc.statuses)
	}
	states := map[string]string{}
	for _, status := range gc.statuses {
		states[status.status.Context] = status.status.State
	}
	if states["checks/forbidden"] != "success" || states["checks/commits"] != "success" {
		t.Fatalf("states = %+v", states)
	}
	if gc.listCalls != 1 || gc.commitCalls != 1 {
		t.Fatalf("listCalls = %d, commitCalls = %d", gc.listCalls, gc.commitCalls)
	}
}

func TestProcessor_MixedChecksFileListErrorDoesNotBlockConventional(t *testing.T) {
	cfg := blacklistConfig(t, nil,
		fileRule("forbidden", "checks/forbidden", []string{"^main$"}, []string{"go.sum"}),
		conventionalRule("commits", "checks/commits", []string{"^main$"}, nil, nil),
	)
	gc := &recordingGitea{
		listErr: errors.New("files down"),
		commits: []gitea.PullRequestCommit{prCommit("1111111", "feat: add thing")},
	}
	gc.wg.Add(2)
	proc := processor.New(cfg, stubJenkins{}, gc, nil)
	proc.Start()
	defer proc.Stop()

	if err := proc.Enqueue(prEvent("synchronized", "main", "headsha")); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitWithTimeout(t, &gc.wg, 2*time.Second)

	gc.mu.Lock()
	defer gc.mu.Unlock()
	states := map[string]string{}
	descriptions := map[string]string{}
	for _, status := range gc.statuses {
		states[status.status.Context] = status.status.State
		descriptions[status.status.Context] = status.status.Description
	}
	if states["checks/forbidden"] != "error" || states["checks/commits"] != "success" {
		t.Fatalf("states = %+v", states)
	}
	if descriptions["checks/forbidden"] != "Не удалось получить список файлов pull request" {
		t.Fatalf("descriptions = %+v", descriptions)
	}
}

func TestProcessor_MixedChecksCommitListErrorDoesNotBlockFile(t *testing.T) {
	cfg := blacklistConfig(t, nil,
		fileRule("forbidden", "checks/forbidden", []string{"^main$"}, []string{"go.sum"}),
		conventionalRule("commits", "checks/commits", []string{"^main$"}, nil, nil),
	)
	gc := &recordingGitea{
		files:      []gitea.PullRequestFile{{Filename: "main.go", Status: "modified"}},
		commitsErr: errors.New("commits down"),
	}
	gc.wg.Add(2)
	proc := processor.New(cfg, stubJenkins{}, gc, nil)
	proc.Start()
	defer proc.Stop()

	if err := proc.Enqueue(prEvent("synchronized", "main", "headsha")); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitWithTimeout(t, &gc.wg, 2*time.Second)

	gc.mu.Lock()
	defer gc.mu.Unlock()
	states := map[string]string{}
	descriptions := map[string]string{}
	for _, status := range gc.statuses {
		states[status.status.Context] = status.status.State
		descriptions[status.status.Context] = status.status.Description
	}
	if states["checks/forbidden"] != "success" || states["checks/commits"] != "error" {
		t.Fatalf("states = %+v", states)
	}
	if descriptions["checks/commits"] != "Не удалось получить список коммитов pull request" {
		t.Fatalf("descriptions = %+v", descriptions)
	}
}

func TestProcessor_ConventionalCommitsSkipsUnmatchedBranch(t *testing.T) {
	cfg := blacklistConfig(t, nil, conventionalRule("commits", "checks/commits", []string{"^main$"}, nil, nil))
	gc := &recordingGitea{commits: []gitea.PullRequestCommit{prCommit("1111111", "bad subject")}}
	proc := processor.New(cfg, stubJenkins{}, gc, nil)
	proc.Start()
	defer proc.Stop()

	if err := proc.Enqueue(prEvent("synchronized", "develop", "headsha")); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	time.Sleep(200 * time.Millisecond)

	gc.mu.Lock()
	defer gc.mu.Unlock()
	if gc.commitCalls != 0 || len(gc.statuses) != 0 {
		t.Fatalf("unmatched branch must skip conventional check, commitCalls = %d, statuses = %+v", gc.commitCalls, gc.statuses)
	}
}

func TestProcessor_ConventionalCommitsMissingSHA(t *testing.T) {
	cfg := blacklistConfig(t, nil, conventionalRule("commits", "checks/commits", []string{".*"}, nil, nil))
	gc := &recordingGitea{commits: []gitea.PullRequestCommit{prCommit("1111111", "feat: ok")}}
	proc := processor.New(cfg, stubJenkins{}, gc, nil)
	proc.Start()
	defer proc.Stop()

	if err := proc.Enqueue(prEvent("synchronized", "main", "")); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	time.Sleep(200 * time.Millisecond)

	gc.mu.Lock()
	defer gc.mu.Unlock()
	if gc.commitCalls != 0 || len(gc.statuses) != 0 {
		t.Fatalf("missing sha must skip check, commitCalls = %d, statuses = %+v", gc.commitCalls, gc.statuses)
	}
}

func TestProcessor_ConventionalCommitsIgnoresClosed(t *testing.T) {
	cfg := blacklistConfig(t, nil, conventionalRule("commits", "checks/commits", []string{".*"}, nil, nil))
	gc := &recordingGitea{commits: []gitea.PullRequestCommit{prCommit("1111111", "bad subject")}}
	proc := processor.New(cfg, stubJenkins{}, gc, nil)
	proc.Start()
	defer proc.Stop()

	if err := proc.Enqueue(prEvent("closed", "main", "headsha")); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	time.Sleep(200 * time.Millisecond)

	gc.mu.Lock()
	defer gc.mu.Unlock()
	if gc.commitCalls != 0 || len(gc.statuses) != 0 {
		t.Fatalf("closed action must skip check, commitCalls = %d, statuses = %+v", gc.commitCalls, gc.statuses)
	}
}
