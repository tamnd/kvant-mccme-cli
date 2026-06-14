package kvantmccme_test

import (
	"context"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	kvantmccme "github.com/tamnd/kvant-mccme-cli/kvant-mccme"
)

// fakeIssueHTML returns a minimal windows-1251 encoded HTML page
// containing two sample articles.
func fakeIssueHTML() []byte {
	// We'll use ASCII-safe text so no encoding needed for the test
	html := `<html><head><META content="text/html; charset=windows-1251" http-equiv=Content-Type></head>
<body>
<BR><BR><A HREF="au/ivanov_i.htm"><I>Ivanov I.</I></A>,  <B><B>Article One</B></B><BR>
GIF: <A HREF="1970/01/article_one.htm">all pages</A>&nbsp;(100K)
<BR><BR><B><B>Article Two Without Author</B></B><BR>
GIF: <A HREF="1970/01/article_two.htm">all pages</A>&nbsp;(200K)
<BR><BR>
</body></html>`
	// Convert to windows-1251 (ASCII subset is the same, so just use bytes)
	_ = binary.LittleEndian
	return []byte(html)
}

func newTestClient(ts *httptest.Server) *kvantmccme.Client {
	cfg := kvantmccme.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return kvantmccme.NewClient(cfg)
}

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
