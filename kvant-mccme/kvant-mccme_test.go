package kvantmccme_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	kvantmccme "github.com/tamnd/kvant-mccme-cli/kvant-mccme"
)

// fakeIssueHTML returns a minimal HTML page containing two sample articles.
// ASCII-safe so no encoding conversion is needed in tests.
func fakeIssueHTML() []byte {
	html := `<html><head><META content="text/html; charset=windows-1251" http-equiv=Content-Type></head>
<body>
<BR><BR><A HREF="au/ivanov_i.htm"><I>Ivanov I.</I></A>,  <B><B>Article One</B></B><BR>
GIF: <A HREF="1970/01/article_one.htm">all pages</A>&nbsp;(100K)
<BR><BR><B><B>Article Two Without Author</B></B><BR>
GIF: <A HREF="1970/01/article_two.htm">all pages</A>&nbsp;(200K)
<BR><BR>
</body></html>`
	return []byte(html)
}

// fakeRootHTML returns a minimal root-page HTML with four issue links.
func fakeRootHTML() []byte {
	html := `<!DOCTYPE html><html><body>
<a href="/1970/01/">1970/01</a>
<a href="/1997/01/">1997/01</a>
<a href="/1997/02/">1997/02</a>
<a href="/2024/01/">2024/01</a>
</body></html>`
	return []byte(html)
}

func newTestClient(ts *httptest.Server) *kvantmccme.Client {
	cfg := kvantmccme.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return kvantmccme.NewClient(cfg)
}

// TestArticles verifies the basic article parsing.
func TestArticles(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, string(fakeIssueHTML()))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	articles, err := c.Articles(context.Background(), 1970, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) < 2 {
		t.Fatalf("want at least 2 articles, got %d", len(articles))
	}
	if articles[0].Title != "Article One" {
		t.Errorf("first title = %q, want Article One", articles[0].Title)
	}
	if articles[0].Author != "Ivanov I." {
		t.Errorf("first author = %q, want Ivanov I.", articles[0].Author)
	}
	if articles[0].Year != 1970 {
		t.Errorf("year = %d, want 1970", articles[0].Year)
	}
	if articles[1].Author != "" {
		t.Errorf("second author = %q, want empty", articles[1].Author)
	}
}

// TestArticlesRankAssigned verifies that ranks are assigned 1, 2, ...
func TestArticlesRankAssigned(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, string(fakeIssueHTML()))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	articles, err := c.Articles(context.Background(), 1970, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) < 2 {
		t.Fatalf("want at least 2 articles, got %d", len(articles))
	}
	if articles[0].Rank != 1 {
		t.Errorf("first rank = %d, want 1", articles[0].Rank)
	}
	if articles[1].Rank != 2 {
		t.Errorf("second rank = %d, want 2", articles[1].Rank)
	}
}

// TestIssuesParsesItems verifies that all four issue links are extracted.
func TestIssuesParsesItems(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, string(fakeRootHTML()))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	issues, err := c.Issues(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 4 {
		t.Fatalf("want 4 issues, got %d", len(issues))
	}
	if issues[0].Year != 1970 || issues[0].Number != 1 {
		t.Errorf("first issue = %d/%d, want 1970/1", issues[0].Year, issues[0].Number)
	}
	if issues[3].Year != 2024 || issues[3].Number != 1 {
		t.Errorf("last issue = %d/%d, want 2024/1", issues[3].Year, issues[3].Number)
	}
}

// TestIssuesLimitRespected verifies that a limit is applied correctly.
func TestIssuesLimitRespected(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, string(fakeRootHTML()))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	issues, err := c.Issues(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// Apply limit at the caller level (as the CLI does).
	limit := 2
	if len(issues) > limit {
		issues = issues[:limit]
	}
	if len(issues) != limit {
		t.Errorf("want %d issues after limit, got %d", limit, len(issues))
	}
}

// TestIssuesFiltersByYear verifies year filtering.
func TestIssuesFiltersByYear(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, string(fakeRootHTML()))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	issues, err := c.Issues(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	// Filter at caller level (as the CLI does).
	var filtered []kvantmccme.Issue
	for _, iss := range issues {
		if iss.Year == 1997 {
			filtered = append(filtered, iss)
		}
	}
	if len(filtered) != 2 {
		t.Fatalf("want 2 issues for 1997, got %d", len(filtered))
	}
	for _, iss := range filtered {
		if iss.Year != 1997 {
			t.Errorf("unexpected year %d in filtered results", iss.Year)
		}
	}
}

// TestIssuesRetriesOn503 verifies that the client retries on HTTP 503.
func TestIssuesRetriesOn503(t *testing.T) {
	var calls atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if n <= 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, string(fakeRootHTML()))
	}))
	defer ts.Close()

	cfg := kvantmccme.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 3
	c := kvantmccme.NewClient(cfg)

	issues, err := c.Issues(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 4 {
		t.Fatalf("want 4 issues after retries, got %d", len(issues))
	}
	if calls.Load() != 3 {
		t.Errorf("want 3 calls (2 failures + 1 success), got %d", calls.Load())
	}
}
