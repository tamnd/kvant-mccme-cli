// Package kvantmccme fetches articles from the Kvant journal archive at kvant.mccme.ru.
package kvantmccme

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

const DefaultUserAgent = "Mozilla/5.0 (compatible; kvant-mccme-cli/dev; +https://github.com/tamnd/kvant-mccme-cli)"

// Config holds all tuneable client parameters.
type Config struct {
	BaseURL   string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
	UserAgent string
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "http://kvant.mccme.ru",
		Rate:      300 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
		UserAgent: DefaultUserAgent,
	}
}

// Client talks to kvant.mccme.ru.
type Client struct {
	cfg  Config
	http *http.Client
	last time.Time
}

// NewClient returns a Client with the given configuration.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

var (
	issueRe    = regexp.MustCompile(`href="/?(\d{4})/(\d{2})/"`)
	authorRe   = regexp.MustCompile(`<A HREF=[^>]*au/[^>]+><I>([^<]+)</I></A>`)
	titleRe    = regexp.MustCompile(`<B><B>([^<]+)</B></B>`)
	allPagesRe = regexp.MustCompile(`<A HREF="([^"]+)">`)
	htmlRe     = regexp.MustCompile(`<[^>]+>`)
	spaceRe    = regexp.MustCompile(`\s+`)
)

// Issues fetches all issues listed on the Kvant archive root page.
// Results are sorted by year and number ascending.
func (c *Client) Issues(ctx context.Context) ([]Issue, error) {
	body, err := c.fetch(ctx, c.cfg.BaseURL+"/")
	if err != nil {
		return nil, err
	}
	return parseIssues(body, c.cfg.BaseURL), nil
}

func parseIssues(raw []byte, baseURL string) []Issue {
	dec := charmap.Windows1251.NewDecoder()
	utf8, _, err := transform.Bytes(dec, raw)
	if err != nil {
		utf8 = raw
	}
	s := string(utf8)

	type key struct{ year, number int }
	seen := make(map[key]struct{})
	var items []Issue

	for _, m := range issueRe.FindAllStringSubmatch(s, -1) {
		year, err1 := strconv.Atoi(m[1])
		number, err2 := strconv.Atoi(m[2])
		if err1 != nil || err2 != nil {
			continue
		}
		k := key{year, number}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		items = append(items, Issue{
			Year:   year,
			Number: number,
			URL:    fmt.Sprintf("%s/%d/%02d/", baseURL, year, number),
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Year != items[j].Year {
			return items[i].Year < items[j].Year
		}
		return items[i].Number < items[j].Number
	})

	for i := range items {
		items[i].Rank = i + 1
	}
	return items
}

// Articles fetches articles from a specific issue of Kvant.
// year is 4-digit (e.g. 1970), issue is 1-based month (1-12).
func (c *Client) Articles(ctx context.Context, year, issue int) ([]Article, error) {
	url := fmt.Sprintf("%s/%d/%02d/index_n.htm", c.cfg.BaseURL, year, issue)
	body, err := c.fetch(ctx, url)
	if err != nil {
		return nil, err
	}
	return parseArticles(body, year, issue, c.cfg.BaseURL), nil
}

func parseArticles(raw []byte, year, issue int, baseURL string) []Article {
	dec := charmap.Windows1251.NewDecoder()
	utf8, _, err := transform.Bytes(dec, raw)
	if err != nil {
		utf8 = raw
	}
	html := string(utf8)

	blocks := strings.Split(html, "<BR><BR>")

	var articles []Article
	for _, block := range blocks {
		block = strings.TrimSpace(block)
		if block == "" {
			continue
		}

		tm := titleRe.FindStringSubmatch(block)
		if tm == nil {
			continue
		}
		title := cleanText(tm[1])
		if title == "" {
			continue
		}

		authorMatches := authorRe.FindAllStringSubmatch(block, -1)
		var authors []string
		for _, am := range authorMatches {
			if a := cleanText(am[1]); a != "" {
				authors = append(authors, a)
			}
		}
		author := strings.Join(authors, ", ")

		var articleURL string
		afterTitle := block[strings.Index(block, tm[0])+len(tm[0]):]
		if m := allPagesRe.FindStringSubmatch(afterTitle); m != nil {
			href := m[1]
			if !strings.HasPrefix(href, "http") {
				href = strings.TrimPrefix(href, "./../../")
				href = strings.TrimPrefix(href, "../../")
				href = strings.TrimPrefix(href, "../")
				articleURL = fmt.Sprintf("%s/%s", baseURL, href)
			} else {
				articleURL = href
			}
		}
		if articleURL == "" {
			articleURL = fmt.Sprintf("%s/%d/%02d/index_n.htm", baseURL, year, issue)
		}

		articles = append(articles, Article{
			Rank:   len(articles) + 1,
			Year:   year,
			Issue:  issue,
			Author: author,
			Title:  title,
			URL:    articleURL,
		})
	}

	return articles
}

func cleanText(s string) string {
	s = htmlRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	s = strings.ReplaceAll(s, "&laquo;", "«")
	s = strings.ReplaceAll(s, "&raquo;", "»")
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	return strings.TrimSpace(spaceRe.ReplaceAllString(s, " "))
}

func (c *Client) fetch(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("fetch %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	return b, err != nil, err
}

func (c *Client) pace() {
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
