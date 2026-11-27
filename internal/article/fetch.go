package article

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	readability "codeberg.org/readeck/go-readability/v2"
	"golang.org/x/net/html/charset"
)

const maxArticleSize = 8 << 20

type Article struct {
	Title    string        `json:"title"`
	Byline   string        `json:"byline"`
	SiteName string        `json:"site_name"`
	URL      string        `json:"url"`
	Text     string        `json:"text"`
	CachedAt time.Time     `json:"cached_at,omitempty"`
	Duration time.Duration `json:"-"`
	Outcome  string        `json:"-"`
}

type Client struct {
	HTTP *http.Client
}

func NewClient() *Client {
	return &Client{HTTP: &http.Client{Timeout: 30 * time.Second}}
}

func (client *Client) Fetch(rawURL string) (result Article, err error) {
	started := time.Now()
	defer func() {
		result.Duration = time.Since(started)
		result.Outcome = "ok"
		if err != nil {
			result.Outcome = "error"
		}
	}()
	originalURL, err := resolveGoogleNews(client.HTTP, rawURL)
	if err != nil {
		return Article{}, fmt.Errorf("resolve publisher URL: %w", err)
	}
	parsedURL, err := url.Parse(originalURL)
	if err != nil || parsedURL.Scheme == "" || parsedURL.Host == "" {
		return Article{}, fmt.Errorf("invalid article URL")
	}
	req, err := http.NewRequest(http.MethodGet, originalURL, nil)
	if err != nil {
		return Article{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.8")
	resp, err := client.HTTP.Do(req)
	if err != nil {
		return Article{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return Article{}, fmt.Errorf("publisher returned %s", resp.Status)
	}
	limited := io.LimitReader(resp.Body, maxArticleSize+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return Article{}, err
	}
	if len(data) > maxArticleSize {
		return Article{}, fmt.Errorf("article exceeded the 8 MiB limit")
	}
	reader, err := charset.NewReader(bytes.NewReader(data), resp.Header.Get("Content-Type"))
	if err != nil {
		return Article{}, err
	}
	extracted, err := readability.FromReader(reader, resp.Request.URL)
	if err != nil {
		return Article{}, fmt.Errorf("extract readable content: %w", err)
	}
	var text bytes.Buffer
	if err := extracted.RenderText(&text); err != nil {
		return Article{}, err
	}
	cleaned := strings.TrimSpace(text.String())
	if cleaned == "" {
		return Article{}, fmt.Errorf("no readable article text found; the publisher may require a subscription")
	}
	return Article{
		Title: strings.TrimSpace(extracted.Title()), Byline: strings.TrimSpace(extracted.Byline()),
		SiteName: strings.TrimSpace(extracted.SiteName()), URL: resp.Request.URL.String(), Text: cleaned,
	}, nil
}
