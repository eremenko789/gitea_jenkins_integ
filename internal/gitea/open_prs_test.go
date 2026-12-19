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

func openPRPayload(number int, title, state string) map[string]any {
	return map[string]any{
		"number": number,
		"title":  title,
		"state":  state,
	}
}

func openPRPages(count int) []map[string]any {
	pages := make([]map[string]any, count)
	for i := range pages {
		pages[i] = openPRPayload(i+1, fmt.Sprintf("PR %d", i+1), "open")
	}
	return pages
}

func TestListOpenPullRequests_PaginationWithHeaders(t *testing.T) {
	var pages []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s", r.Method)
		}
		if r.URL.Path != "/repos/owner/repo/pulls" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "token token" {
			t.Errorf("Authorization = %q", got)
		}
		if r.URL.Query().Get("state") != "open" {
			t.Errorf("state = %s", r.URL.Query().Get("state"))
		}
		if r.URL.Query().Get("limit") != "50" {
			t.Errorf("limit = %s", r.URL.Query().Get("limit"))
		}
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		if page == "1" {
			setPullFilesPageHeaders(w, true, 1, 2)
			_ = json.NewEncoder(w).Encode(openPRPages(50))
			return
		}
		setPullFilesPageHeaders(w, false, 2, 2)
		_ = json.NewEncoder(w).Encode([]map[string]any{
			openPRPayload(51, "WIP: Automerge failure to dev", "open"),
		})
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "token", &http.Client{Timeout: time.Second}, nil)
	prs, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
	if err != nil {
		t.Fatalf("ListOpenPullRequests: %v", err)
	}
	if len(prs) != 51 {
		t.Fatalf("pull requests = %d, want 51", len(prs))
	}
	if prs[0].Number != 1 || prs[0].Title != "PR 1" || prs[0].State != "open" {
		t.Fatalf("first pull request = %+v", prs[0])
	}
	if prs[50].Number != 51 || prs[50].Title != "WIP: Automerge failure to dev" {
		t.Fatalf("last pull request = %+v", prs[50])
	}
	if len(pages) != 2 || pages[0] != "1" || pages[1] != "2" {
		t.Fatalf("pages = %v", pages)
	}
}

func TestListOpenPullRequests_FallbackPaginationWithoutHeaders(t *testing.T) {
	var pages []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		if page == "1" {
			_ = json.NewEncoder(w).Encode(openPRPages(50))
			return
		}
		_ = json.NewEncoder(w).Encode([]map[string]any{openPRPayload(51, "last", "open")})
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	prs, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
	if err != nil {
		t.Fatalf("ListOpenPullRequests: %v", err)
	}
	if len(prs) != 51 || prs[50].Number != 51 {
		t.Fatalf("pull requests = %d, last = %+v", len(prs), prs[len(prs)-1])
	}
	if len(pages) != 2 || pages[0] != "1" || pages[1] != "2" {
		t.Fatalf("pages = %v", pages)
	}
}

func TestListOpenPullRequests_FullPageThenEmptyWithoutHeaders(t *testing.T) {
	var requests int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.URL.Query().Get("page") == "1" {
			_ = json.NewEncoder(w).Encode(openPRPages(50))
			return
		}
		_, _ = io.WriteString(w, "[]")
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	prs, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
	if err != nil {
		t.Fatalf("ListOpenPullRequests: %v", err)
	}
	if len(prs) != 50 || requests != 2 {
		t.Fatalf("pull requests = %d, requests = %d", len(prs), requests)
	}
}

func TestListOpenPullRequests_ShortPageWithoutHeadersStops(t *testing.T) {
	var requests int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_ = json.NewEncoder(w).Encode([]map[string]any{openPRPayload(1, "only", "open")})
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	prs, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
	if err != nil {
		t.Fatalf("ListOpenPullRequests: %v", err)
	}
	if len(prs) != 1 || requests != 1 {
		t.Fatalf("pull requests = %d, requests = %d", len(prs), requests)
	}
}

func TestListOpenPullRequests_FullPageWithoutMoreHeader(t *testing.T) {
	var requests int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		setPullFilesPageHeaders(w, false, 1, 1)
		_ = json.NewEncoder(w).Encode(openPRPages(50))
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	prs, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
	if err != nil {
		t.Fatalf("ListOpenPullRequests: %v", err)
	}
	if len(prs) != 50 || requests != 1 {
		t.Fatalf("pull requests = %d, requests = %d", len(prs), requests)
	}
}

func TestListOpenPullRequests_ShortPageWithMoreHeaderRequestsNextPage(t *testing.T) {
	var pages []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		if page == "1" {
			setPullFilesPageHeaders(w, true, 1, 2)
			_ = json.NewEncoder(w).Encode([]map[string]any{openPRPayload(1, "one", "open")})
			return
		}
		setPullFilesPageHeaders(w, false, 2, 2)
		_ = json.NewEncoder(w).Encode([]map[string]any{openPRPayload(2, "two", "open")})
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	prs, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
	if err != nil {
		t.Fatalf("ListOpenPullRequests: %v", err)
	}
	if len(prs) != 2 || prs[0].Title != "one" || prs[1].Title != "two" {
		t.Fatalf("pull requests = %+v", prs)
	}
	if len(pages) != 2 || pages[1] != "2" {
		t.Fatalf("pages = %v", pages)
	}
}

func TestListOpenPullRequests_Empty(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "[]")
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	prs, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
	if err != nil {
		t.Fatalf("ListOpenPullRequests: %v", err)
	}
	if len(prs) != 0 {
		t.Fatalf("pull requests = %+v", prs)
	}
}

func TestListOpenPullRequests_MalformedHeaders(t *testing.T) {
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
			_, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
		})
	}
}

func TestListOpenPullRequests_TooManyPages(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if page < 1 {
			page = 1
		}
		setPullFilesPageHeaders(w, true, page, 1000)
		_ = json.NewEncoder(w).Encode(openPRPages(50))
	}))
	defer ts.Close()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, logger)
	_, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
	if err == nil || !strings.Contains(err.Error(), "exceeded") {
		t.Fatalf("expected page limit error, got %v", err)
	}
}

func TestListOpenPullRequests_ServerError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	_, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("expected status error, got %v", err)
	}
}

func TestListOpenPullRequests_InvalidJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"number":`)
	}))
	defer ts.Close()

	client := gitea.NewClient(ts.URL, "t", &http.Client{Timeout: time.Second}, nil)
	_, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
	if err == nil || !strings.Contains(err.Error(), "decode") {
		t.Fatalf("expected decode error, got %v", err)
	}
}

func TestListOpenPullRequests_InvalidRepoName(t *testing.T) {
	client := gitea.NewClient("http://localhost", "t", &http.Client{Timeout: time.Second}, nil)
	_, err := client.ListOpenPullRequests(context.Background(), "single")
	if err == nil {
		t.Fatal("expected error for invalid repo name")
	}
}

func TestListOpenPullRequests_DoFails(t *testing.T) {
	wantErr := errors.New("network failure")
	client := gitea.NewClient("http://localhost", "t", &http.Client{
		Transport: errTransport{err: wantErr},
		Timeout:   time.Second,
	}, nil)
	_, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
	if err == nil || !strings.Contains(err.Error(), wantErr.Error()) {
		t.Fatalf("expected network error, got %v", err)
	}
}

func TestListOpenPullRequests_ReadBodyFails(t *testing.T) {
	client := gitea.NewClient("http://localhost", "t", &http.Client{
		Transport: failingBodyTransport{},
		Timeout:   time.Second,
	}, nil)
	_, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
	if err == nil || !strings.Contains(err.Error(), "read open pull requests") {
		t.Fatalf("expected read error, got %v", err)
	}
}

func TestListOpenPullRequests_RequestCreationFails(t *testing.T) {
	client := gitea.NewClient("http://[::1", "t", &http.Client{Timeout: time.Second}, nil)
	_, err := client.ListOpenPullRequests(context.Background(), "owner/repo")
	if err == nil || !strings.Contains(err.Error(), "create request") {
		t.Fatalf("expected create request error, got %v", err)
	}
}
