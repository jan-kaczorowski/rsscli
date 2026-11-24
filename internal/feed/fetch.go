package feed

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const maxFeedSize = 10 << 20

type Result struct {
	Source    Source
	Items     []Item
	UsedURL   string
	FromCache bool
	Err       error
}

type Client struct {
	HTTP *http.Client
}

func NewClient() *Client {
	return &Client{HTTP: &http.Client{Timeout: 22 * time.Second}}
}

func (client *Client) Fetch(source Source) Result {
	var failures []string
	for _, url := range source.URLs {
		items, err := client.fetchURL(url, source)
		if err == nil {
			return Result{Source: source, Items: items, UsedURL: url}
		}
		failures = append(failures, err.Error())
	}
	return Result{Source: source, Err: fmt.Errorf("%s", strings.Join(failures, "; "))}
}

func (client *Client) fetchURL(url string, source Source) ([]Item, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "rsscli/1.0 (+terminal RSS reader)")
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, text/xml;q=0.9, */*;q=0.5")
	resp, err := client.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("%s returned %s", shortHost(url), resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxFeedSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxFeedSize {
		return nil, fmt.Errorf("%s exceeded the 10 MiB feed limit", shortHost(url))
	}
	items, err := Parse(bytes.NewReader(data), source)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", shortHost(url), err)
	}
	return items, nil
}

func shortHost(url string) string {
	if end := strings.Index(url, "://"); end >= 0 {
		url = url[end+3:]
	}
	if end := strings.IndexByte(url, '/'); end >= 0 {
		url = url[:end]
	}
	return url
}
