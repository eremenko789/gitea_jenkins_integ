package gitea_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/example/gitea-jenkins-webhook/internal/gitea"
)

func commitPayload(sha, message string) map[string]any {
	return map[string]any{
		"sha": sha,
		"commit": map[string]any{
			"message": message,
		},
	}
}

func commitPages(count int) []map[string]any {
	pages := make([]map[string]any, count)
	for i := range pages {
		pages[i] = commitPayload(fmt.Sprintf("sha%03d", i), fmt.Sprintf("feat: commit %d", i))
	}
	return pages
}

func TestListPullRequestCommits_PaginationWithHeaders(t *testing.T) {
	var pages []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.Path != "/repos/owner/repo/pulls/7/commits" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "token token" {
			t.Errorf("Authorization = %q", got)
		}
		if r.URL.Query().Get("limit") != "50" {
			t.Errorf("limit = %s", r.URL.Query().Get("limit"))
		}
		if r.URL.Query().Get("files") != "false" || r.URL.Query().Get("verification") != "false" {
			t.Errorf("unexpected files/verification query: %s", r.URL.RawQuery)
		}
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		if page == "1" {
			setPullFilesPageHeaders(w, true, 1, 2)
			_ = json.NewEncoder(w).Encode(commitPages(50))
			return
		}
		setPullFilesPageHeaders(w, false, 2, 2)
		_ = json.NewEncoder(w).Encode([]map[string]any{
			commitPayload("lastsha", "fix(api): last commit\n\nbody line"),
		})
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "token", &http.Client{Timeout: time.Second}, nil)
	commits, err := client.ListPullRequestCommits(context.Background(), "owner/repo", 7)
	if err != nil {
		t.Fatalf("ListPullRequestCommits: %v", err)
	}
	if len(commits) != 51 {
		t.Fatalf("commits = %d, want 51", len(commits))
	}
	if commits[0].SHA != "sha000" || commits[0].Commit.Message != "feat: commit 0" {
		t.Fatalf("first commit = %+v", commits[0])
	}
	if commits[50].SHA != "lastsha" || commits[50].Commit.Message != "fix(api): last commit\n\nbody line" {
		t.Fatalf("last commit = %+v", commits[50])
	}
	if len(pages) != 2 || pages[0] != "1" || pages[1] != "2" {
		t.Fatalf("pages = %v", pages)
	}
}

func TestListPullRequestCommits_FallbackPaginationWithoutHeaders(t *testing.T) {
	var pages []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/repo/pulls/3/commits" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		if page == "1" {
			_ = json.NewEncoder(w).Encode(commitPages(50))
			return
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{commitPayload("tail", "docs: add notes")})
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	commits, err := client.ListPullRequestCommits(context.Background(), "owner/repo", 3)
	if err != nil {
		t.Fatalf("ListPullRequestCommits: %v", err)
	}
	if len(commits) != 51 || commits[50].SHA != "tail" {
		t.Fatalf("commits = %d, last = %+v", len(commits), commits[len(commits)-1])
	}
	if len(pages) != 2 || pages[0] != "1" || pages[1] != "2" {
		t.Fatalf("pages = %v", pages)
	}
}

func TestListPullRequestCommits_FullPageThenEmptyWithoutHeaders(t *testing.T) {
	var requests int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Query().Get("page") == "1" {
			_ = json.NewEncoder(w).Encode(commitPages(50))
			return
		}
		_, _ = io.WriteString(w, "[]")
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	commits, err := client.ListPullRequestCommits(context.Background(), "owner/repo", 1)
	if err != nil {
		t.Fatalf("ListPullRequestCommits: %v", err)
	}
	if len(commits) != 50 {
		t.Fatalf("commits = %d, want 50", len(commits))
	}
	if requests != 2 {
		t.Fatalf("requests = %d, want 2", requests)
	}
}

func TestListPullRequestCommits_FullPageWithoutMoreHeader(t *testing.T) {
	var requests int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		setPullFilesPageHeaders(w, false, 1, 1)
		_ = json.NewEncoder(w).Encode(commitPages(50))
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	commits, err := client.ListPullRequestCommits(context.Background(), "owner/repo", 1)
	if err != nil {
		t.Fatalf("ListPullRequestCommits: %v", err)
	}
	if len(commits) != 50 {
		t.Fatalf("commits = %d, want 50", len(commits))
	}
	if requests != 1 {
		t.Fatalf("requests = %d, want 1", requests)
	}
}

func TestListPullRequestCommits_ShortPageWithMoreHeaderRequestsNextPage(t *testing.T) {
	var pages []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		if page == "1" {
			setPullFilesPageHeaders(w, true, 1, 2)
			_ = json.NewEncoder(w).Encode([]map[string]any{commitPayload("one", "feat: one")})
			return
		}
		setPullFilesPageHeaders(w, false, 2, 2)
		_ = json.NewEncoder(w).Encode([]map[string]any{commitPayload("two", "feat: two")})
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	commits, err := client.ListPullRequestCommits(context.Background(), "owner/repo", 1)
	if err != nil {
		t.Fatalf("ListPullRequestCommits: %v", err)
	}
	if len(commits) != 2 || commits[0].SHA != "one" || commits[1].SHA != "two" {
		t.Fatalf("commits = %+v", commits)
	}
	if len(pages) != 2 || pages[1] != "2" {
		t.Fatalf("pages = %v", pages)
	}
}

func TestListPullRequestCommits_Empty(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "[]")
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	commits, err := client.ListPullRequestCommits(context.Background(), "owner/repo", 1)
	if err != nil {
		t.Fatalf("ListPullRequestCommits: %v", err)
	}
	if len(commits) != 0 {
		t.Fatalf("commits = %+v", commits)
	}
}

func TestListPullRequestCommits_MalformedHeaders(t *testing.T) {
	tests := []struct {
		name  string
		serve func(w http.ResponseWriter)
		want  string
	}{
		{
			name: "missing pagination fields",
			serve: func(w http.ResponseWriter) {
				w.Header().Set("X-HasMore", "true")
				_, _ = io.WriteString(w, "[]")
			},
			want: "X-HasMore",
		},
		{
			name: "invalid has more",
			serve: func(w http.ResponseWriter) {
				w.Header().Set("X-HasMore", "maybe")
				w.Header().Set("X-Page", "1")
				w.Header().Set("X-PageCount", "1")
				_, _ = io.WriteString(w, "[]")
			},
			want: "X-HasMore",
		},
		{
			name: "page mismatch",
			serve: func(w http.ResponseWriter) {
				setPullFilesPageHeaders(w, false, 3, 3)
				_, _ = io.WriteString(w, "[]")
			},
			want: "X-Page",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				tt.serve(w)
			}))
			defer ts.Close()
			client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
			_, err := client.ListPullRequestCommits(context.Background(), "owner/repo", 1)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
		})
	}
}

func TestListPullRequestCommits_TooManyPages(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if page < 1 {
			page = 1
		}
		setPullFilesPageHeaders(w, true, page, 1000)
		_ = json.NewEncoder(w).Encode(commitPages(50))
	}))
	defer ts.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, logger)
	_, err := client.ListPullRequestCommits(context.Background(), "owner/repo", 1)
	if err == nil || !strings.Contains(err.Error(), "exceeded") {
		t.Fatalf("expected page limit error, got %v", err)
	}
}

func TestListPullRequestCommits_ServerError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	_, err := client.ListPullRequestCommits(context.Background(), "owner/repo", 1)
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("expected status error, got %v", err)
	}
}

func TestListPullRequestCommits_InvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"sha":`)
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	_, err := client.ListPullRequestCommits(context.Background(), "owner/repo", 1)
	if err == nil || !strings.Contains(err.Error(), "decode") {
		t.Fatalf("expected decode error, got %v", err)
	}
}

func TestListPullRequestCommits_InvalidRepoName(t *testing.T) {
	client := gitea.NewClient("http://localhost", "t", &http.Client{Timeout: time.Second}, nil)
	_, err := client.ListPullRequestCommits(context.Background(), "single", 1)
	if err == nil {
		t.Fatal("expected error for invalid repo name")
	}
}

func TestListPullRequestCommits_DoFails(t *testing.T) {
	wantErr := errors.New("network failure")
	client := gitea.NewClient("http://localhost", "t", &http.Client{
		Transport: errTransport{err: wantErr},
		Timeout:   time.Second,
	}, nil)
	_, err := client.ListPullRequestCommits(context.Background(), "owner/repo", 1)
	if err == nil || !strings.Contains(err.Error(), wantErr.Error()) {
		t.Fatalf("expected network error, got %v", err)
	}
}

type failingBody struct{}

func (failingBody) Read([]byte) (int, error) { return 0, errors.New("read failed") }
func (failingBody) Close() error             { return nil }

type failingBodyTransport struct{}

func (failingBodyTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       failingBody{},
		Request:    &http.Request{},
	}, nil
}

func TestListPullRequestCommits_ReadBodyFails(t *testing.T) {
	client := gitea.NewClient("http://localhost", "t", &http.Client{
		Transport: failingBodyTransport{},
		Timeout:   time.Second,
	}, nil)
	_, err := client.ListPullRequestCommits(context.Background(), "owner/repo", 1)
	if err == nil || !strings.Contains(err.Error(), "read pull request commits") {
		t.Fatalf("expected read error, got %v", err)
	}
}

func TestListPullRequestCommits_RequestCreationFails(t *testing.T) {
	client := gitea.NewClient("http://[::1", "t", &http.Client{Timeout: time.Second}, nil)
	_, err := client.ListPullRequestCommits(context.Background(), "owner/repo", 1)
	if err == nil || !strings.Contains(err.Error(), "create request") {
		t.Fatalf("expected create request error, got %v", err)
	}
}
