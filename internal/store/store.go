package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"rsscli/internal/article"
	"rsscli/internal/feed"
	"rsscli/internal/jsonfile"
)

const DefaultCacheLimit int64 = 64 << 20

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
	mu         sync.Mutex
	path       string
	statePath  string
	cacheLimit int64
}

func New() (*Store, error) {
	cacheBase, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	configBase, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	return NewAt(filepath.Join(cacheBase, "rsscli"), filepath.Join(configBase, "rsscli"))
}

func NewAt(cachePath, statePath string) (*Store, error) {
	if err := os.MkdirAll(cachePath, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(statePath, 0o755); err != nil {
		return nil, err
	}
	return &Store{path: cachePath, statePath: statePath, cacheLimit: DefaultCacheLimit}, nil
}

func (store *Store) Path() string {
	return store.path
}

func (store *Store) StatePath() string {
	return store.statePath
}

func (store *Store) ReadPath() string {
	return filepath.Join(store.statePath, "read.json")
}

func (store *Store) CacheLimit() int64 {
	return store.cacheLimit
}

func (store *Store) CacheUsage() (int64, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	feedBytes, feedErr := fileSize(filepath.Join(store.path, "feeds.json"))
	articleBytes, articleErr := fileSize(filepath.Join(store.path, "articles.json"))
	return feedBytes + articleBytes, errors.Join(feedErr, articleErr)
}

func (store *Store) LoadFeeds() (map[string]Entry, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.loadFeeds()
}

func (store *Store) loadFeeds() (map[string]Entry, error) {
	path := filepath.Join(store.path, "feeds.json")
	var cached diskCache
	err := jsonfile.Read(path, &cached)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]Entry{}, nil
	}
	if err != nil {
		return map[string]Entry{}, err
	}
	if cached.Feeds == nil {
		return map[string]Entry{}, jsonfile.BackupCorrupt(path, errors.New("missing feeds object"))
	}
	return cached.Feeds, nil
}

func (store *Store) SaveFeed(result feed.Result) error {
	if result.Err != nil {
		return nil
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	feeds, err := store.loadFeeds()
	if err != nil {
		return err
	}
	fetchedAt := result.FetchedAt
	if fetchedAt.IsZero() {
		fetchedAt = time.Now()
	}
	feeds[result.Source.ID] = Entry{FetchedAt: fetchedAt, UsedURL: result.UsedURL, ETag: result.ETag, LastModified: result.LastModified, Items: result.Items}
	feedData, err := fitFeeds(feeds, store.cacheLimit)
	if err != nil {
		return err
	}
	articlePath := filepath.Join(store.path, "articles.json")
	articleBytes, err := fileSize(articlePath)
	if err != nil {
		return err
	}
	if int64(len(feedData))+articleBytes > store.cacheLimit {
		articles, err := store.loadArticles()
		if err != nil {
			return err
		}
		articleData, err := fitArticles(articles, int64(len(feedData)), store.cacheLimit)
		if err != nil && len(articles) == 0 {
			feedData, err = fitFeeds(feeds, store.cacheLimit-2)
			if err != nil {
				return err
			}
			articleData, err = fitArticles(articles, int64(len(feedData)), store.cacheLimit)
		}
		if err != nil {
			return err
		}
		if err := jsonfile.WriteFile(articlePath, articleData); err != nil {
			return fmt.Errorf("evict downloaded articles: %w", err)
		}
	}
	return jsonfile.WriteFile(filepath.Join(store.path, "feeds.json"), feedData)
}

func (store *Store) LoadRead() (map[string]bool, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.loadRead()
}

func (store *Store) loadRead() (map[string]bool, error) {
	if err := store.migrateRead(); err != nil {
		return map[string]bool{}, err
	}
	return readState(store.ReadPath())
}

func (store *Store) migrateRead() error {
	path := store.ReadPath()
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	legacyPath := filepath.Join(store.path, "read.json")
	read, err := readState(legacyPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("migrate legacy read state: %w", err)
	}
	if err := jsonfile.Write(path, read); err != nil {
		return fmt.Errorf("migrate read state to %s: %w", path, err)
	}
	if err := os.Remove(legacyPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read state migrated to %s, but legacy file could not be removed: %w", path, err)
	}
	return nil
}

func readState(path string) (map[string]bool, error) {
	var read map[string]bool
	err := jsonfile.Read(path, &read)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]bool{}, nil
	}
	if err != nil {
		return map[string]bool{}, err
	}
	if read == nil {
		return map[string]bool{}, jsonfile.BackupCorrupt(path, errors.New("expected an object of story IDs"))
	}
	return read, nil
}

func (store *Store) SetRead(id string, value bool) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	read, err := store.loadRead()
	if err != nil {
		return err
	}
	if value {
		read[id] = true
	} else {
		delete(read, id)
	}
	return jsonfile.Write(store.ReadPath(), read)
}

func (store *Store) LoadArticles() (map[string]article.Article, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.loadArticles()
}

func (store *Store) loadArticles() (map[string]article.Article, error) {
	path := filepath.Join(store.path, "articles.json")
	var articles map[string]article.Article
	err := jsonfile.Read(path, &articles)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]article.Article{}, nil
	}
	if err != nil {
		return map[string]article.Article{}, err
	}
	if articles == nil {
		return map[string]article.Article{}, jsonfile.BackupCorrupt(path, errors.New("expected an object of story IDs"))
	}
	return articles, nil
}

func (store *Store) SaveArticle(id string, full article.Article) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	articles, err := store.loadArticles()
	if err != nil {
		return err
	}
	full.CachedAt = time.Now()
	articles[id] = full
	feedBytes, err := fileSize(filepath.Join(store.path, "feeds.json"))
	if err != nil {
		return err
	}
	data, err := fitArticles(articles, feedBytes, store.cacheLimit)
	if err != nil {
		return err
	}
	return jsonfile.WriteFile(filepath.Join(store.path, "articles.json"), data)
}

func fitFeeds(feeds map[string]Entry, limit int64) ([]byte, error) {
	for {
		data, err := json.Marshal(diskCache{Feeds: feeds})
		if err != nil {
			return nil, err
		}
		if int64(len(data)) <= limit {
			return data, nil
		}
		if len(feeds) == 0 {
			return nil, fmt.Errorf("feed snapshot exceeds the %d-byte cache limit", limit)
		}
		delete(feeds, oldestFeed(feeds))
	}
}

func fitArticles(articles map[string]article.Article, reserved, limit int64) ([]byte, error) {
	for {
		data, err := json.Marshal(articles)
		if err != nil {
			return nil, err
		}
		if reserved+int64(len(data)) <= limit {
			return data, nil
		}
		if len(articles) == 0 {
			return nil, fmt.Errorf("cache limit of %d bytes leaves no room for this article", limit)
		}
		delete(articles, oldestArticle(articles))
	}
}

func oldestFeed(feeds map[string]Entry) string {
	oldest := ""
	for id, entry := range feeds {
		if oldest == "" || entry.FetchedAt.Before(feeds[oldest].FetchedAt) || entry.FetchedAt.Equal(feeds[oldest].FetchedAt) && id < oldest {
			oldest = id
		}
	}
	return oldest
}

func oldestArticle(articles map[string]article.Article) string {
	oldest := ""
	for id, entry := range articles {
		if oldest == "" || entry.CachedAt.Before(articles[oldest].CachedAt) || entry.CachedAt.Equal(articles[oldest].CachedAt) && id < oldest {
			oldest = id
		}
	}
	return oldest
}

func fileSize(path string) (int64, error) {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}
