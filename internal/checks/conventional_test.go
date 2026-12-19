package checks

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/example/gitea-jenkins-webhook/internal/config"
)

func conventionalRuleForTest(rule config.CheckRule) config.CheckRule {
	if rule.Name == "" {
		rule.Name = "commits"
	}
	rule.Type = config.CheckTypeConventionalCommits
	if rule.ConventionalCommits == nil {
		rule.ConventionalCommits = &config.ConventionalCommitsCheck{}
	}
	if rule.SuccessDescription == "" {
		rule.SuccessDescription = "ok commits"
	}
	if rule.FailureDescription == "" {
		rule.FailureDescription = "bad commits"
	}
	return rule
}

func TestEvaluateConventionalCommits_Success(t *testing.T) {
	rule := conventionalRuleForTest(config.CheckRule{})
	commits := []Commit{
		{SHA: "1111111aaaaaaaa", Message: "feat: add thing"},
		{SHA: "2222222bbbbbbbb", Message: "fix(auth): handle nil user\n\nBody text"},
		{SHA: "3333333cccccccc", Message: "feat(api)!: change endpoint"},
	}
	outcome, err := EvaluateCommits(rule, commits)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if outcome.State != StateSuccess {
		t.Fatalf("state = %s, want success", outcome.State)
	}
	if outcome.Description != "ok commits" {
		t.Fatalf("description = %q", outcome.Description)
	}
}

func TestEvaluateConventionalCommits_EmptyCommits(t *testing.T) {
	rule := conventionalRuleForTest(config.CheckRule{})
	outcome, err := Evaluate(rule, nil, []Commit{})
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if outcome.State != StateSuccess {
		t.Fatalf("state = %s, want success", outcome.State)
	}
}

func TestEvaluateConventionalCommits_Failure(t *testing.T) {
	rule := conventionalRuleForTest(config.CheckRule{})
	commits := []Commit{
		{SHA: "aaaaaaaaaaaaaaaa", Message: "feat: good commit"},
		{SHA: "abc1234deadbeef", Message: "wip: not allowed type\n\nBody"},
		{SHA: "def5678cafebabe", Message: "bad subject"},
	}
	outcome, err := EvaluateCommits(rule, commits)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if outcome.State != StateFailure {
		t.Fatalf("state = %s, want failure", outcome.State)
	}
	want := "bad commits: abc1234: wip: not allowed type; def5678: bad subject"
	if outcome.Description != want {
		t.Fatalf("description = %q, want %q", outcome.Description, want)
	}
	if len(outcome.Details) != 2 || outcome.Details[0] != "abc1234: wip: not allowed type" || outcome.Details[1] != "def5678: bad subject" {
		t.Fatalf("details = %+v", outcome.Details)
	}
}

func TestEvaluateConventionalCommits_SkipsMergeAndRevertByDefault(t *testing.T) {
	rule := conventionalRuleForTest(config.CheckRule{})
	commits := []Commit{
		{SHA: "aaaaaaaa", Message: "Merge branch 'feature' into main"},
		{SHA: "bbbbbbbb", Message: "Revert \"feat: add thing\""},
		{SHA: "cccccccc", Message: "feat: add thing"},
	}
	outcome, err := EvaluateCommits(rule, commits)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if outcome.State != StateSuccess {
		t.Fatalf("state = %s, description = %q", outcome.State, outcome.Description)
	}
}

func TestEvaluateConventionalCommits_DoesNotSkipWhenDisabled(t *testing.T) {
	skip := false
	rule := conventionalRuleForTest(config.CheckRule{
		ConventionalCommits: &config.ConventionalCommitsCheck{SkipMergeCommits: &skip},
	})
	commits := []Commit{
		{SHA: "aaaaaaaa", Message: "Merge branch 'feature' into main"},
		{SHA: "bbbbbbbb", Message: "Revert \"feat: add thing\""},
	}
	outcome, err := EvaluateCommits(rule, commits)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if outcome.State != StateFailure {
		t.Fatalf("state = %s, want failure", outcome.State)
	}
	if !strings.Contains(outcome.Description, "aaaaaaa: Merge branch 'feature' into main") ||
		!strings.Contains(outcome.Description, "bbbbbbb: Revert \"feat: add thing\"") {
		t.Fatalf("description = %q", outcome.Description)
	}
}

func TestEvaluateConventionalCommits_CustomAllowedTypes(t *testing.T) {
	rule := conventionalRuleForTest(config.CheckRule{
		ConventionalCommits: &config.ConventionalCommitsCheck{
			AllowedTypes: []string{" DEPS ", "feature"},
		},
	})
	outcome, err := EvaluateCommits(rule, []Commit{
		{SHA: "aaaaaaaa", Message: "deps: bump module"},
		{SHA: "bbbbbbbb", Message: "FEATURE: add capability"},
	})
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if outcome.State != StateSuccess {
		t.Fatalf("state = %s, description = %q", outcome.State, outcome.Description)
	}
	outcome, err = EvaluateCommits(rule, []Commit{{SHA: "cccccccc", Message: "feat: not in custom list"}})
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if outcome.State != StateFailure || !strings.Contains(outcome.Description, "ccccccc: feat: not in custom list") {
		t.Fatalf("outcome = %+v", outcome)
	}
}

func TestEvaluateConventionalCommits_DefaultTypesWhenSpecEmpty(t *testing.T) {
	rule := conventionalRuleForTest(config.CheckRule{
		ConventionalCommits: &config.ConventionalCommitsCheck{},
	})
	outcome, err := EvaluateCommits(rule, []Commit{
		{SHA: "aaaaaaaa", Message: "docs: update README"},
		{SHA: "bbbbbbbb", Message: "ci: run tests"},
	})
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if outcome.State != StateSuccess {
		t.Fatalf("state = %s, description = %q", outcome.State, outcome.Description)
	}
}

func TestEvaluateConventionalCommits_MissingCommitsArgument(t *testing.T) {
	rule := conventionalRuleForTest(config.CheckRule{})
	_, err := Evaluate(rule, nil)
	if err == nil || !strings.Contains(err.Error(), "commits are required") {
		t.Fatalf("expected error for missing commits argument, got %v", err)
	}
}

func TestEvaluateConventionalCommits_MissingSettings(t *testing.T) {
	_, err := Evaluate(config.CheckRule{Name: "commits", Type: config.CheckTypeConventionalCommits}, nil, []Commit{{Message: "feat: x"}})
	if err == nil {
		t.Fatal("expected error for missing conventional_commits settings")
	}
}

func TestEvaluateConventionalCommits_TruncatesDescription(t *testing.T) {
	rule := conventionalRuleForTest(config.CheckRule{})
	var commits []Commit
	for i := 0; i < 20; i++ {
		commits = append(commits, Commit{
			SHA:     strings.Repeat("a", 40),
			Message: "bad subject " + strings.Repeat("я", 30),
		})
	}
	outcome, err := EvaluateCommits(rule, commits)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if outcome.State != StateFailure {
		t.Fatalf("state = %s", outcome.State)
	}
	if len(outcome.Description) > maxStatusDescriptionLen {
		t.Fatalf("description length = %d, want <= %d", len(outcome.Description), maxStatusDescriptionLen)
	}
	if !utf8.ValidString(outcome.Description) || !strings.HasSuffix(outcome.Description, "…") {
		t.Fatalf("description = %q", outcome.Description)
	}
	if len(outcome.Details) != 20 {
		t.Fatalf("details len = %d, want 20 (must not be truncated)", len(outcome.Details))
	}
}

func TestEvaluateConventionalCommits_InvalidCommitFormatting(t *testing.T) {
	rule := conventionalRuleForTest(config.CheckRule{})
	tests := []struct {
		name   string
		commit Commit
		want   string
	}{
		{
			name:   "long sha shortened and subject first line",
			commit: Commit{SHA: "1234567890abcdef", Message: "bad subject\nsecond line"},
			want:   "bad commits: 1234567: bad subject",
		},
		{
			name:   "short sha kept",
			commit: Commit{SHA: "abc", Message: "bad subject"},
			want:   "bad commits: abc: bad subject",
		},
		{
			name:   "sha without subject",
			commit: Commit{SHA: "abcdef123456", Message: "   "},
			want:   "bad commits: abcdef1",
		},
		{
			name:   "subject without sha",
			commit: Commit{Message: "bad subject"},
			want:   "bad commits: bad subject",
		},
		{
			name:   "empty message and sha",
			commit: Commit{},
			want:   "bad commits: (empty commit message)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outcome, err := EvaluateCommits(rule, []Commit{tt.commit})
			if err != nil {
				t.Fatalf("evaluate: %v", err)
			}
			if outcome.State != StateFailure {
				t.Fatalf("state = %s", outcome.State)
			}
			if outcome.Description != tt.want {
				t.Fatalf("description = %q, want %q", outcome.Description, tt.want)
			}
			wantDetail := strings.TrimPrefix(tt.want, "bad commits: ")
			if len(outcome.Details) != 1 || outcome.Details[0] != wantDetail {
				t.Fatalf("details = %+v, want [%q]", outcome.Details, wantDetail)
			}
		})
	}
}

func TestEvaluate_FileRuleIgnoresOptionalCommits(t *testing.T) {
	rule := fileRule(t, []string{"go.sum"})
	outcome, err := Evaluate(rule, []FileChange{{Filename: "main.go"}}, []Commit{{SHA: "a", Message: "bad"}})
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if outcome.State != StateSuccess {
		t.Fatalf("state = %s", outcome.State)
	}
}
