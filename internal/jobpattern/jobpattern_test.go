package jobpattern_test

import (
	"testing"
	"time"

	"github.com/example/gitea-jenkins-webhook/internal/jobpattern"
)

func TestValidate_ValidTemplates(t *testing.T) {
	templates := []string{
		`^job-{{ .Number }}$`,
		`^job-{{.Number}}$`,
		`{{ .Title }}-{{ .Repo }}-{{ .Sender }}-{{ .Timeout }}`,
		`plain-regex`,
	}
	for _, tpl := range templates {
		t.Run(tpl, func(t *testing.T) {
			if err := jobpattern.Validate(tpl); err != nil {
				t.Fatalf("expected valid template %q, got %v", tpl, err)
			}
		})
	}
}

func TestValidate_SyntaxError(t *testing.T) {
	for _, tpl := range []string{`{{ .Number `, `{{ if .Number }}`, `{{ end }}`} {
		t.Run(tpl, func(t *testing.T) {
			if err := jobpattern.Validate(tpl); err == nil {
				t.Fatalf("expected syntax error for %q", tpl)
			}
		})
	}
}

func TestRender_WhitespaceVariants(t *testing.T) {
	data := map[string]any{"Number": int64(42)}
	for _, tpl := range []string{`^build-{{.Number}}$`, `^build-{{ .Number }}$`} {
		t.Run(tpl, func(t *testing.T) {
			got, err := jobpattern.Render(tpl, data)
			if err != nil {
				t.Fatalf("render %q: %v", tpl, err)
			}
			if got != `^build-42$` {
				t.Fatalf("render %q = %q, want %q", tpl, got, `^build-42$`)
			}
		})
	}
}

func TestRender_AllFields(t *testing.T) {
	data := map[string]any{
		"Number":  int64(7),
		"Title":   "feat: add",
		"Repo":    "org/repo",
		"Sender":  "alice",
		"Timeout": 5 * time.Minute,
	}
	got, err := jobpattern.Render(`{{ .Number }}|{{ .Title }}|{{ .Repo }}|{{ .Sender }}|{{ .Timeout }}`, data)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	want := "7|feat: add|org/repo|alice|5m0s"
	if got != want {
		t.Fatalf("render = %q, want %q", got, want)
	}
}

func TestRender_SyntaxError(t *testing.T) {
	if _, err := jobpattern.Render(`{{ .Number `, map[string]any{"Number": 1}); err == nil {
		t.Fatal("expected syntax error")
	}
}

func TestRenderCheck_Stubs(t *testing.T) {
	for _, tpl := range []string{
		`^build-{{ .Number }}$`,
		`^build-{{.Number}}$`,
	} {
		t.Run(tpl, func(t *testing.T) {
			got, err := jobpattern.RenderCheck(tpl)
			if err != nil {
				t.Fatalf("render check %q: %v", tpl, err)
			}
			if got != `^build-\d+$` {
				t.Fatalf("render check %q = %q, want %q", tpl, got, `^build-\d+$`)
			}
		})
	}

	got, err := jobpattern.RenderCheck(`{{ .Number }}|{{ .Title }}|{{ .Repo }}|{{ .Sender }}|{{ .Timeout }}`)
	if err != nil {
		t.Fatalf("render check all fields: %v", err)
	}
	want := `\d+|.*|.*|.*|.*`
	if got != want {
		t.Fatalf("render check = %q, want %q", got, want)
	}
}

func TestRenderCheck_SyntaxError(t *testing.T) {
	if _, err := jobpattern.RenderCheck(`{{ .Number `); err == nil {
		t.Fatal("expected syntax error")
	}
}
