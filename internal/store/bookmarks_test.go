package store

import (
	"errors"
	"os"
	"testing"

	"rsscli/internal/feed"
	"rsscli/internal/jsonfile"
)

func TestBookmarksPersistWithoutFeedOrSource(t *testing.T) {
	cachePath, statePath := t.TempDir(), t.TempDir()
	storage, err := NewAt(cachePath, statePath)
	if err != nil {
		t.Fatal(err)
	}
	item := feed.Item{ID: "saved", SourceID: "removed", Title: "Saved story", Link: "https://example.com/saved", Summary: "Full snapshot"}
	source := feed.Source{ID: "removed", Name: "Removed Source", Channel: "World", Note: "Original context"}
	if err := storage.SaveBookmark(item, source); err != nil {
		t.Fatal(err)
	}
	if err := storage.SaveBookmark(item, source); err != nil {
		t.Fatal(err)
	}
	restarted, err := NewAt(cachePath, statePath)
	if err != nil {
		t.Fatal(err)
	}
	bookmarks, err := restarted.LoadBookmarks()
	if err != nil || len(bookmarks) != 1 || bookmarks[0].Item.Summary != "Full snapshot" || bookmarks[0].Source.Note != "Original context" {
		t.Fatalf("bookmark snapshot did not survive: %#v, %v", bookmarks, err)
	}
	if err := restarted.DeleteBookmark(item.ID); err != nil {
		t.Fatal(err)
	}
	bookmarks, _ = restarted.LoadBookmarks()
	if len(bookmarks) != 0 {
		t.Fatal("bookmark was not removed")
	}
}

func TestCorruptBookmarksAreNotReplaced(t *testing.T) {
	storage, err := NewAt(t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(storage.BookmarkPath(), []byte(`{"invalid":`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = storage.LoadBookmarks()
	var corrupt *jsonfile.CorruptError
	if !errors.As(err, &corrupt) {
		t.Fatalf("expected visible corruption, got %v", err)
	}
	if err := storage.SaveBookmark(feed.Item{ID: "new"}, feed.Source{}); err == nil {
		t.Fatal("corrupt bookmark history was overwritten")
	}
}
