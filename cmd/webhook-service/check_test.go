package main

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/example/gitea-jenkins-webhook/internal/config"
)

const webhookSecretWarning = "⚠ Warning: server.webhook_secret is not set; webhook signature verification is disabled"

func TestMain(m *testing.M) {
	slog.SetDefault(newDiscardLogger())
	os.Exit(m.Run())
}

func newDiscardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestValidateServerConfig(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*config.ServerConfig)
		wantErr string
	}{
		{
			name: "valid with secret",
			prepare: func(s *config.ServerConfig) {
				s.WebhookSecret = "secret"
			},
		},
		{
			name: "empty webhook secret is allowed",
			prepare: func(s *config.ServerConfig) {
				s.WebhookSecret = ""
			},
		},
		{
			name: "empty listen addr",
			prepare: func(s *config.ServerConfig) {
				s.ListenAddr = ""
			},
			wantErr: "server.listen_addr must be provided",
		},
		{
			name: "non-positive worker pool size",
			prepare: func(s *config.ServerConfig) {
				s.WorkerPoolSize = 0
			},
			wantErr: "server.worker_pool_size must be > 0",
		},
		{
			name: "negative worker pool size",
			prepare: func(s *config.ServerConfig) {
				s.WorkerPoolSize = -1
			},
			wantErr: "server.worker_pool_size must be > 0",
		},
		{
			name: "non-positive queue size",
			prepare: func(s *config.ServerConfig) {
				s.QueueSize = 0
			},
			wantErr: "server.queue_size must be > 0",
		},
		{
			name: "negative queue size",
			prepare: func(s *config.ServerConfig) {
				s.QueueSize = -5
			},
			wantErr: "server.queue_size must be > 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				Server: config.ServerConfig{
					ListenAddr:     ":8080",
					WorkerPoolSize: 4,
					QueueSize:      100,
				},
			}
			tt.prepare(&cfg.Server)

			err := validateServerConfig(cfg)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error %q, got nil", tt.wantErr)
			}
			if err.Error() != tt.wantErr {
				t.Fatalf("expected error %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestRunCheck_EmptyWebhookSecretWarnsAndContinues(t *testing.T) {
	jenkinsServer := newJenkinsMockServer(t)
	giteaServer := newGiteaMockServer(t)

	configPath := writeCheckConfig(t, jenkinsServer.URL, giteaServer.URL, `webhook_secret: ""`)

	var stdout, stderr bytes.Buffer
	code := runCheck(configPath, newDiscardLogger(), &stdout, &stderr)

	if code != 0 {
		t.Fatalf("expected exit code 0, got %d; stderr: %s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}

	out := stdout.String()
	if !strings.Contains(out, webhookSecretWarning) {
		t.Fatalf("expected warning %q in output:\n%s", webhookSecretWarning, out)
	}
	for _, want := range []string{
		"✓ Server configuration is valid",
		"✓ Jenkins is accessible at " + jenkinsServer.URL,
		"✓ Gitea is accessible at " + giteaServer.URL,
		"✓ Gitea repository access verified",
		"  ✓ Repository org/repo exists in Gitea",
		`  ✓ Job root "folder" exists in Jenkins`,
		`  ✓ Found 1 job(s) in root "folder"`,
		"  ✓ Job pattern matches at least one job",
		"Summary: 9 checks passed, 0 errors, 1 warnings",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected output to contain %q:\n%s", want, out)
		}
	}
}

func TestRunCheck_SetWebhookSecretDoesNotWarn(t *testing.T) {
	jenkinsServer := newJenkinsMockServer(t)
	giteaServer := newGiteaMockServer(t)

	configPath := writeCheckConfig(t, jenkinsServer.URL, giteaServer.URL, `webhook_secret: "s3cr3t"`)

	var stdout, stderr bytes.Buffer
	code := runCheck(configPath, newDiscardLogger(), &stdout, &stderr)

	if code != 0 {
		t.Fatalf("expected exit code 0, got %d; stderr: %s", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}

	out := stdout.String()
	if strings.Contains(out, webhookSecretWarning) {
		t.Fatalf("did not expect warning %q in output:\n%s", webhookSecretWarning, out)
	}
	for _, want := range []string{
		"✓ Server configuration is valid",
		"✓ Jenkins is accessible at " + jenkinsServer.URL,
		"✓ Gitea is accessible at " + giteaServer.URL,
		"  ✓ Repository org/repo exists in Gitea",
		"  ✓ Job pattern matches at least one job",
		"Summary: 9 checks passed, 0 errors, 0 warnings",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected output to contain %q:\n%s", want, out)
		}
	}
}

func TestRunCheck_JenkinsUnavailableReturnsError(t *testing.T) {
	jenkinsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusInternalServerError)
	}))
	t.Cleanup(jenkinsServer.Close)
	giteaServer := newGiteaMockServer(t)

	configPath := writeCheckConfig(t, jenkinsServer.URL, giteaServer.URL, `webhook_secret: "s3cr3t"`)

	var stdout, stderr bytes.Buffer
	code := runCheck(configPath, newDiscardLogger(), &stdout, &stderr)

	if code != 1 {
		t.Fatalf("expected exit code 1, got %d; stdout: %s; stderr: %s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "✗ Jenkins is not accessible at "+jenkinsServer.URL) {
		t.Fatalf("expected Jenkins accessibility error in stderr, got %q", stderr.String())
	}
	if strings.Contains(stdout.String(), "Summary:") {
		t.Fatalf("did not expect Summary after fatal Jenkins error:\n%s", stdout.String())
	}
}

func TestRunCheck_GiteaUnavailableReturnsError(t *testing.T) {
	jenkinsServer := newJenkinsMockServer(t)
	giteaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusInternalServerError)
	}))
	t.Cleanup(giteaServer.Close)

	configPath := writeCheckConfig(t, jenkinsServer.URL, giteaServer.URL, `webhook_secret: "s3cr3t"`)

	var stdout, stderr bytes.Buffer
	code := runCheck(configPath, newDiscardLogger(), &stdout, &stderr)

	if code != 1 {
		t.Fatalf("expected exit code 1, got %d; stdout: %s; stderr: %s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "✗ Gitea is not accessible at "+giteaServer.URL) {
		t.Fatalf("expected Gitea accessibility error in stderr, got %q", stderr.String())
	}
	if !strings.Contains(stdout.String(), "✓ Jenkins is accessible at "+jenkinsServer.URL) {
		t.Fatalf("expected Jenkins accessibility success before Gitea failure:\n%s", stdout.String())
	}
	if strings.Contains(stdout.String(), "Summary:") {
		t.Fatalf("did not expect Summary after fatal Gitea error:\n%s", stdout.String())
	}
}

func TestRunCheck_RepositoryErrorReturnsErrorAfterSummary(t *testing.T) {
	jenkinsServer := newJenkinsMockServer(t)
	giteaServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user", "/repos/org/ok":
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(giteaServer.Close)

	content := fmt.Sprintf(`server:
  listen_addr: ":0"
  webhook_secret: "s3cr3t"
  worker_pool_size: 1
  queue_size: 10
jenkins:
  base_url: "%s"
gitea:
  base_url: "%s"
  token: "test-token"
repositories:
  - name: "org/missing"
    job_root: "folder"
    job_pattern: "^build-{{ .Number }}$"
  - name: "org/ok"
    job_root: "folder"
    job_pattern: "^build-{{ .Number }}$"
`, jenkinsServer.URL, giteaServer.URL)

	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := runCheck(configPath, newDiscardLogger(), &stdout, &stderr)

	if code != 1 {
		t.Fatalf("expected exit code 1, got %d; stdout: %s; stderr: %s", code, stdout.String(), stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}

	out := stdout.String()
	for _, want := range []string{
		"  ✗ Repository org/missing does not exist in Gitea",
		"  ✓ Repository org/ok exists in Gitea",
		"Summary: 8 checks passed, 1 errors, 1 warnings",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected output to contain %q:\n%s", want, out)
		}
	}
}

func TestRunCheck_JobPatternRendering(t *testing.T) {
	jenkinsServer := newJenkinsMockServer(t)
	giteaServer := newGiteaMockServer(t)

	tests := []struct {
		name        string
		pattern     string
		wantCode    int
		wantContain []string
	}{
		{
			name:     "compact number placeholder",
			pattern:  `^build-{{.Number}}$`,
			wantCode: 0,
			wantContain: []string{
				"  ✓ Job pattern matches at least one job",
			},
		},
		{
			name:     "spaced title placeholder",
			pattern:  `^build-{{ .Title }}$`,
			wantCode: 0,
			wantContain: []string{
				"  ✓ Job pattern matches at least one job",
			},
		},
		{
			name:     "invalid regex after stub substitution",
			pattern:  `^build-{{ .Number }}-[`,
			wantCode: 1,
			wantContain: []string{
				"  ✗ Invalid job pattern",
			},
		},
		{
			name:     "no matching jobs",
			pattern:  `^nomatch-{{ .Number }}$`,
			wantCode: 1,
			wantContain: []string{
				`  ✗ No jobs match pattern "^nomatch-{{ .Number }}$"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := fmt.Sprintf(`server:
  listen_addr: ":0"
  webhook_secret: "s3cr3t"
  worker_pool_size: 1
  queue_size: 10
jenkins:
  base_url: "%s"
gitea:
  base_url: "%s"
  token: "test-token"
repositories:
  - name: "org/repo"
    job_root: "folder"
    job_pattern: %q
`, jenkinsServer.URL, giteaServer.URL, tt.pattern)

			configPath := filepath.Join(t.TempDir(), "config.yaml")
			if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
				t.Fatalf("failed to write config: %v", err)
			}

			var stdout, stderr bytes.Buffer
			code := runCheck(configPath, newDiscardLogger(), &stdout, &stderr)
			if code != tt.wantCode {
				t.Fatalf("expected exit code %d, got %d; stdout: %s; stderr: %s", tt.wantCode, code, stdout.String(), stderr.String())
			}
			for _, want := range tt.wantContain {
				if !strings.Contains(stdout.String(), want) {
					t.Fatalf("expected output to contain %q:\n%s", want, stdout.String())
				}
			}
		})
	}
}

func TestRunCheck_JobPatternExecutionError(t *testing.T) {
	jenkinsServer := newJenkinsMockServer(t)
	giteaServer := newGiteaMockServer(t)

	content := fmt.Sprintf(`server:
  listen_addr: ":0"
  webhook_secret: "s3cr3t"
  worker_pool_size: 1
  queue_size: 10
jenkins:
  base_url: "%s"
gitea:
  base_url: "%s"
  token: "test-token"
repositories:
  - name: "org/repo"
    job_root: "folder"
    job_pattern: "^{{ .Number.Missing }}$"
`, jenkinsServer.URL, giteaServer.URL)

	configPath := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := runCheck(configPath, newDiscardLogger(), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("expected exit code 1, got %d; stdout: %s; stderr: %s", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "  ✗ Invalid job pattern") {
		t.Fatalf("expected invalid job pattern error in output:\n%s", stdout.String())
	}
}

func newJenkinsMockServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/json", "/job/folder/api/json":
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"jobs":[{"name":"build-42","url":"http://jenkins.example/job/build-42","fullName":"folder/build-42"}]}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func newGiteaMockServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user", "/repos/org/repo":
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func writeCheckConfig(t *testing.T, jenkinsURL, giteaURL, secretLine string) string {
	t.Helper()
	content := fmt.Sprintf(`server:
  listen_addr: ":0"
  %s
  worker_pool_size: 1
  queue_size: 10
jenkins:
  base_url: "%s"
gitea:
  base_url: "%s"
  token: "test-token"
repositories:
  - name: "org/repo"
    job_root: "folder"
    job_pattern: "^build-{{ .Number }}$"
`, secretLine, jenkinsURL, giteaURL)

	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	return path
}
