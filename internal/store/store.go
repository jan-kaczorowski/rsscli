package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"rsscli/internal/article"
	"rsscli/internal/feed"
)

type Entry struct {
	FetchedAt    time.Time   `json:"fetched_at"`
	UsedURL      string      `json:"used_url"`
	ETag         string      `json:"etag,omitempty"`
	LastModified string      `json:"last_modified,omitempty"`
	Items        []feed.Item `json:"items"`
}

type diskCache struct {
	Feeds map[string]Entry `json:"feeds"`
}

type Store struct {
	mu   sync.Mutex
	path string
}

func New() (*Store, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	return NewAt(filepath.Join(base, "rsscli"))
}

func NewAt(path string) (*Store, error) {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return nil, err
	}
	return &Store{path: path}, nil
}

func (store *Store) Path() string {
	return store.path
}

func (store *Store) LoadFeeds() map[string]Entry {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.loadFeeds()
}

func (store *Store) loadFeeds() map[string]Entry {
	data, err := os.ReadFile(filepath.Join(store.path, "feeds.json"))
	if err != nil {
		return map[string]Entry{}
	}
	var cached diskCache
	if json.Unmarshal(data, &cached) != nil || cached.Feeds == nil {
		return map[string]Entry{}
	}
	return cached.Feeds
}

func (store *Store) SaveFeed(result feed.Result) error {
	if result.Err != nil {
		return nil
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	feeds := store.loadFeeds()
	fetchedAt := result.FetchedAt
	if fetchedAt.IsZero() {
		fetchedAt = time.Now()
	}
	feeds[result.Source.ID] = Entry{FetchedAt: fetchedAt, UsedURL: result.UsedURL, ETag: result.ETag, LastModified: result.LastModified, Items: result.Items}
	return writeJSON(filepath.Join(store.path, "feeds.json"), diskCache{Feeds: feeds})
}

func (store *Store) LoadRead() map[string]bool {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.loadRead()
}

func (store *Store) loadRead() map[string]bool {
	data, err := os.ReadFile(filepath.Join(store.path, "read.json"))
	if err != nil {
		return map[string]bool{}
	}
	var read map[string]bool
	if json.Unmarshal(data, &read) != nil || read == nil {
		return map[string]bool{}
	}
	return read
}

func (store *Store) SetRead(id string, value bool) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	read := store.loadRead()
	if value {
		read[id] = true
	} else {
		delete(read, id)
	}
	return writeJSON(filepath.Join(store.path, "read.json"), read)
}

func (store *Store) LoadArticles() map[string]article.Article {
	store.mu.Lock()
	defer store.mu.Unlock()
	data, err := os.ReadFile(filepath.Join(store.path, "articles.json"))
	if err != nil {
		return map[string]article.Article{}
	}
	var articles map[string]article.Article
	if json.Unmarshal(data, &articles) != nil || articles == nil {
		return map[string]article.Article{}
	}
	return articles
}

func (store *Store) SaveArticle(id string, full article.Article) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	articles := map[string]article.Article{}
	data, err := os.ReadFile(filepath.Join(store.path, "articles.json"))
	if err == nil {
		_ = json.Unmarshal(data, &articles)
	}
	if articles == nil {
		articles = map[string]article.Article{}
	}
	articles[id] = full
	return writeJSON(filepath.Join(store.path, "articles.json"), articles)
}

func writeJSON(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(temporary, path); err != nil {
		return errors.Join(err, os.Remove(temporary))
	}
	return nil
}
