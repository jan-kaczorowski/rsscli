package feed

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	maxFeedSize        = 10 << 20
	defaultFeedTimeout = 25 * time.Second
)

type Result struct {
	Source       Source
	Items        []Item
	UsedURL      string
	FetchedAt    time.Time
	ETag         string
	LastModified string
	FromCache    bool
	Duration     time.Duration
	Attempts     int
	Outcome      string
	Err          error
}

type Client struct {
	HTTP           *http.Client
	overallTimeout time.Duration
}

type fetchResponse struct {
	items        []Item
	etag         string
	lastModified string
	notModified  bool
}

func NewClient() *Client {
	return &Client{HTTP: &http.Client{}, overallTimeout: defaultFeedTimeout}
}

func (client *Client) Fetch(source Source, previousResults ...Result) (result Result) {
	started := time.Now()
	attempts := 0
	outcome := ""
	defer func() {
		result.Duration = time.Since(started)
		result.Attempts = attempts
		switch {
		case result.Err != nil:
			result.Outcome = "error"
		case outcome != "":
			result.Outcome = outcome
		case len(result.Items) == 0:
			result.Outcome = "empty"
		default:
			result.Outcome = "ok"
		}
	}()
	previous := Result{}
	if len(previousResults) > 0 {
		previous = previousResults[0]
	}
	timeout := client.overallTimeout
	if timeout <= 0 {
		timeout = defaultFeedTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var failures []string
	for _, url := range source.URLs {
		attempts++
		conditional := Result{}
		if previous.UsedURL == url {
			conditional = previous
		}
		response, err := client.fetchURL(ctx, url, source, conditional)
		if err == nil && response.notModified {
			if len(previous.Items) == 0 {
				err = fmt.Errorf("%s returned 304 without cached stories", shortHost(url))
			} else {
				outcome = "not-modified"
				return Result{
					Source: source, Items: previous.Items, UsedURL: url, FetchedAt: time.Now(),
					ETag: first(response.etag, previous.ETag), LastModified: first(response.lastModified, previous.LastModified),
				}
			}
		}
		if err == nil {
			return Result{
				Source: source, Items: response.items, UsedURL: url, FetchedAt: time.Now(),
				ETag: response.etag, LastModified: response.lastModified,
			}
		}
		failures = append(failures, err.Error())
		if ctx.Err() != nil {
			break
		}
	}
	return Result{Source: source, Err: fmt.Errorf("%s", strings.Join(failures, "; "))}
}

func (client *Client) fetchURL(ctx context.Context, url string, source Source, previous Result) (fetchResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fetchResponse{}, err
	}
	req.Header.Set("User-Agent", "rsscli/1.0 (+terminal RSS reader)")
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, text/xml;q=0.9, */*;q=0.5")
	if previous.ETag != "" {
		req.Header.Set("If-None-Match", previous.ETag)
	}
	if previous.LastModified != "" {
		req.Header.Set("If-Modified-Since", previous.LastModified)
	}
	httpClient := client.HTTP
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fetchResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return fetchResponse{
			etag: resp.Header.Get("ETag"), lastModified: resp.Header.Get("Last-Modified"), notModified: true,
		}, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return fetchResponse{}, fmt.Errorf("%s returned %s", shortHost(url), resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxFeedSize+1))
	if err != nil {
		return fetchResponse{}, err
	}
	if len(data) > maxFeedSize {
		return fetchResponse{}, fmt.Errorf("%s exceeded the 10 MiB feed limit", shortHost(url))
	}
	items, err := Parse(bytes.NewReader(data), source)
	if err != nil {
		return fetchResponse{}, fmt.Errorf("%s: %w", shortHost(url), err)
	}
	return fetchResponse{
		items: items, etag: resp.Header.Get("ETag"), lastModified: resp.Header.Get("Last-Modified"),
	}, nil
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
