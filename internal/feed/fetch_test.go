package feed

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

const testFeed = `<rss><channel><item><guid>one</guid><title>Story</title><link>https://example.com/story</link></item></channel></rss>`

func TestFetchConditionalRequestAndNotModified(t *testing.T) {
	var requests atomic.Int32
	var etag, modified string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		etag = r.Header.Get("If-None-Match")
		modified = r.Header.Get("If-Modified-Since")
		if etag == `"v1"` && modified == "Wed, 25 Nov 2026 10:00:00 GMT" {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Header().Set("Last-Modified", "Wed, 25 Nov 2026 10:00:00 GMT")
		fmt.Fprint(w, testFeed)
	}))
	defer server.Close()
	source := Source{ID: "test", Name: "Test", URLs: []string{server.URL}}
	client := NewClient()
	first := client.Fetch(source)
	if first.Err != nil || len(first.Items) != 1 || first.ETag != `"v1"` {
		t.Fatalf("unexpected first result: %#v", first)
	}
	second := client.Fetch(source, first)
	if second.Err != nil || len(second.Items) != 1 {
		t.Fatalf("unexpected 304 result: %#v", second)
	}
	if requests.Load() != 2 || second.FetchedAt.Before(first.FetchedAt) {
		t.Fatalf("conditional refresh did not complete correctly")
	}
	if second.Outcome != "not-modified" || second.Duration <= 0 || second.Attempts != 1 {
		t.Fatalf("unexpected diagnostics: outcome=%q duration=%s attempts=%d", second.Outcome, second.Duration, second.Attempts)
	}
}

func TestFetchFallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/broken" {
			http.Error(w, "broken", http.StatusNotFound)
			return
		}
		fmt.Fprint(w, testFeed)
	}))
	defer server.Close()
	source := Source{ID: "test", Name: "Test", URLs: []string{server.URL + "/broken", server.URL + "/feed"}}
	result := NewClient().Fetch(source)
	if result.Err != nil || result.UsedURL != server.URL+"/feed" || len(result.Items) != 1 {
		t.Fatalf("unexpected fallback result: %#v", result)
	}
	if result.Outcome != "ok" || result.Attempts != 2 || result.Duration <= 0 {
		t.Fatalf("unexpected fallback diagnostics: %#v", result)
	}
}

func TestFetchUsesOverallDeadlineAcrossFallbacks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(150 * time.Millisecond)
		fmt.Fprint(w, testFeed)
	}))
	defer server.Close()
	source := Source{ID: "test", Name: "Test", URLs: []string{server.URL + "/one", server.URL + "/two"}}
	client := NewClient()
	client.overallTimeout = 40 * time.Millisecond
	client.HTTP.Timeout = 500 * time.Millisecond
	started := time.Now()
	result := client.Fetch(source)
	if result.Err == nil {
		t.Fatal("expected timeout")
	}
	if elapsed := time.Since(started); elapsed > 120*time.Millisecond {
		t.Fatalf("fallbacks exceeded overall deadline: %s", elapsed)
	}
}

func TestFetchAcceptsValidEmptyFeed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<rss><channel></channel></rss>`)
	}))
	defer server.Close()
	result := NewClient().Fetch(Source{ID: "empty", Name: "Empty", URLs: []string{server.URL}})
	if result.Err != nil || len(result.Items) != 0 {
		t.Fatalf("unexpected empty-feed result: %#v", result)
	}
}
