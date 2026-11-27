package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"rsscli/internal/article"
	"rsscli/internal/feed"
	"rsscli/internal/jsonfile"
)

func TestFeedValidatorsAndReadStatePersist(t *testing.T) {
	cachePath, statePath := t.TempDir(), t.TempDir()
	storage, err := NewAt(cachePath, statePath)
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
	entries, err := storage.LoadFeeds()
	if err != nil {
		t.Fatal(err)
	}
	entry := entries["test"]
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
	read, err := storage.LoadRead()
	if err != nil {
		t.Fatal(err)
	}
	if read["one"] || !read["two"] || len(read) != 1 {
		t.Fatalf("unexpected read state: %#v", read)
	}
	if storage.ReadPath() != filepath.Join(statePath, "read.json") {
		t.Fatalf("read state is not durable: %s", storage.ReadPath())
	}
	restarted, err := NewAt(cachePath, statePath)
	if err != nil {
		t.Fatal(err)
	}
	read, err = restarted.LoadRead()
	if err != nil || !read["two"] || len(read) != 1 {
		t.Fatalf("read state did not survive restart: %#v, %v", read, err)
	}
}

func TestReadStateMigratesOutOfCache(t *testing.T) {
	cachePath, statePath := t.TempDir(), t.TempDir()
	legacyPath := filepath.Join(cachePath, "read.json")
	if err := os.WriteFile(legacyPath, []byte(`{"old":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	storage, err := NewAt(cachePath, statePath)
	if err != nil {
		t.Fatal(err)
	}
	read, err := storage.LoadRead()
	if err != nil || !read["old"] {
		t.Fatalf("migration failed: %#v, %v", read, err)
	}
	if _, err := os.Stat(storage.ReadPath()); err != nil {
		t.Fatalf("durable state was not created: %v", err)
	}
	if _, err := os.Stat(legacyPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("legacy state remains after migration: %v", err)
	}
	if err := storage.SetRead("new", true); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(storage.ReadPath())
	if err != nil || !strings.Contains(string(data), `"new":true`) {
		t.Fatalf("new state was not saved to durable path: %s, %v", data, err)
	}
}

func TestCorruptFilesAreBackedUpAndNeverOverwritten(t *testing.T) {
	validFeed := feed.Result{Source: feed.Source{ID: "test"}, Items: []feed.Item{{ID: "one"}}, FetchedAt: time.Now()}
	tests := []struct {
		name string
		file func(*Store) string
		load func(*Store) error
		save func(*Store) error
	}{
		{
			name: "feeds", file: func(storage *Store) string { return filepath.Join(storage.Path(), "feeds.json") },
			load: func(storage *Store) error { _, err := storage.LoadFeeds(); return err },
			save: func(storage *Store) error { return storage.SaveFeed(validFeed) },
		},
		{
			name: "articles", file: func(storage *Store) string { return filepath.Join(storage.Path(), "articles.json") },
			load: func(storage *Store) error { _, err := storage.LoadArticles(); return err },
			save: func(storage *Store) error { return storage.SaveArticle("one", article.Article{Text: "text"}) },
		},
		{
			name: "read", file: (*Store).ReadPath,
			load: func(storage *Store) error { _, err := storage.LoadRead(); return err },
			save: func(storage *Store) error { return storage.SetRead("one", true) },
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			storage, err := NewAt(t.TempDir(), t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			path := test.file(storage)
			original := []byte(`{"unfinished":`)
			if err := os.WriteFile(path, original, 0o600); err != nil {
				t.Fatal(err)
			}
			err = test.load(storage)
			var corrupt *jsonfile.CorruptError
			if !errors.As(err, &corrupt) {
				t.Fatalf("expected visible corruption error, got %v", err)
			}
			backup, err := os.ReadFile(corrupt.BackupPath)
			if err != nil || string(backup) != string(original) {
				t.Fatalf("corrupt backup was not preserved: %q, %v", backup, err)
			}
			if err := test.save(storage); err == nil {
				t.Fatal("save unexpectedly replaced corrupt data")
			}
			current, err := os.ReadFile(path)
			if err != nil || string(current) != string(original) {
				t.Fatalf("corrupt original changed: %q, %v", current, err)
			}
		})
	}
}

func TestConcurrentReadWritesAreSerialized(t *testing.T) {
	storage, err := NewAt(t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	errorsChannel := make(chan error, 20)
	for index := 0; index < 20; index++ {
		workers.Add(1)
		go func(index int) {
			defer workers.Done()
			if err := storage.SetRead(fmt.Sprintf("story-%d", index), true); err != nil {
				errorsChannel <- err
			}
		}(index)
	}
	workers.Wait()
	close(errorsChannel)
	for err := range errorsChannel {
		t.Error(err)
	}
	read, err := storage.LoadRead()
	if err != nil || len(read) != 20 {
		t.Fatalf("serialized writes lost updates: %d stories, %v", len(read), err)
	}
}

func TestCacheEvictionPreservesFeedAndReadState(t *testing.T) {
	storage, err := NewAt(t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	storage.cacheLimit = 1000
	if err := storage.SetRead("first", true); err != nil {
		t.Fatal(err)
	}
	if err := storage.SaveFeed(feed.Result{Source: feed.Source{ID: "feed"}, Items: []feed.Item{{ID: "story", Title: strings.Repeat("f", 100)}}, FetchedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"first", "second", "third"} {
		if err := storage.SaveArticle(id, article.Article{Text: strings.Repeat(id+" ", 30)}); err != nil {
			t.Fatal(err)
		}
	}
	articles, err := storage.LoadArticles()
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := articles["first"]; exists {
		t.Fatal("oldest article was not evicted")
	}
	if _, exists := articles["third"]; !exists || len(articles) >= 3 {
		t.Fatalf("unexpected article cache after eviction: %#v", articles)
	}
	usage, err := storage.CacheUsage()
	if err != nil || usage > storage.cacheLimit {
		t.Fatalf("cache exceeds budget: %d > %d, %v", usage, storage.cacheLimit, err)
	}
	read, readErr := storage.LoadRead()
	entries, feedErr := storage.LoadFeeds()
	if readErr != nil || feedErr != nil || !read["first"] || len(entries) != 1 {
		t.Fatalf("eviction removed durable or feed state: read=%v feeds=%d errors=%v/%v", read, len(entries), readErr, feedErr)
	}
}

func TestOldFeedSnapshotsEvictWhenTheyExceedBudget(t *testing.T) {
	storage, err := NewAt(t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	storage.cacheLimit = 600
	for _, id := range []string{"old", "new"} {
		result := feed.Result{Source: feed.Source{ID: id}, Items: []feed.Item{{ID: id, Title: strings.Repeat(id, 60)}}, FetchedAt: time.Now()}
		if err := storage.SaveFeed(result); err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Millisecond)
	}
	entries, err := storage.LoadFeeds()
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := entries["old"]; exists || len(entries) != 1 {
		t.Fatalf("old feed was not evicted: %#v", entries)
	}
	if _, exists := entries["new"]; !exists {
		t.Fatal("latest feed was evicted")
	}
	usage, err := storage.CacheUsage()
	if err != nil || usage > storage.cacheLimit {
		t.Fatalf("feed cache exceeds budget: %d > %d, %v", usage, storage.cacheLimit, err)
	}
}

func TestFailedCacheSavePreservesPreviousSnapshot(t *testing.T) {
	storage, err := NewAt(t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	original := feed.Result{Source: feed.Source{ID: "original"}, Items: []feed.Item{{ID: "one", Title: "kept"}}, FetchedAt: time.Now()}
	if err := storage.SaveFeed(original); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(storage.Path(), "feeds.json"))
	if err != nil {
		t.Fatal(err)
	}
	storage.cacheLimit = 10
	err = storage.SaveFeed(feed.Result{Source: feed.Source{ID: "replacement"}, Items: []feed.Item{{ID: "two", Title: "too large"}}, FetchedAt: time.Now()})
	if err == nil {
		t.Fatal("expected cache budget failure")
	}
	after, readErr := os.ReadFile(filepath.Join(storage.Path(), "feeds.json"))
	if readErr != nil || string(after) != string(before) {
		t.Fatalf("failed save changed previous snapshot: %q, %v", after, readErr)
	}
}
