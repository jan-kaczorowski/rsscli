package store

import (
	"testing"
	"time"

	"rsscli/internal/feed"
)

func TestFeedValidatorsAndReadStatePersist(t *testing.T) {
	storage, err := NewAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	result := feed.Result{
		Source: feed.Source{ID: "test", Name: "Test"}, Items: []feed.Item{{ID: "one", SourceID: "test", Title: "Story"}},
		UsedURL: "https://example.com/feed", FetchedAt: time.Now(), ETag: `"v1"`, LastModified: "yesterday",
	}
	if err := storage.SaveFeed(result); err != nil {
		t.Fatal(err)
	}
	entry := storage.LoadFeeds()["test"]
	if entry.ETag != `"v1"` || entry.LastModified != "yesterday" || len(entry.Items) != 1 {
		t.Fatalf("unexpected cache entry: %#v", entry)
	}
	if err := storage.SetRead("one", true); err != nil {
		t.Fatal(err)
	}
	if err := storage.SetRead("two", true); err != nil {
		t.Fatal(err)
	}
	if err := storage.SetRead("one", false); err != nil {
		t.Fatal(err)
	}
	read := storage.LoadRead()
	if read["one"] || !read["two"] || len(read) != 1 {
		t.Fatalf("unexpected read state: %#v", read)
	}
}
