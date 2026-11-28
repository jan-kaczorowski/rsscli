package store

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"rsscli/internal/feed"
	"rsscli/internal/jsonfile"
)

type Bookmark struct {
	Item    feed.Item   `json:"item"`
	Source  feed.Source `json:"source"`
	SavedAt time.Time   `json:"saved_at"`
}

func (store *Store) BookmarkPath() string {
	return filepath.Join(store.statePath, "bookmarks.json")
}

func (store *Store) LoadBookmarks() ([]Bookmark, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.loadBookmarks()
}

func (store *Store) loadBookmarks() ([]Bookmark, error) {
	path := store.BookmarkPath()
	var bookmarks []Bookmark
	err := jsonfile.Read(path, &bookmarks)
	if errors.Is(err, os.ErrNotExist) {
		return []Bookmark{}, nil
	}
	if err != nil {
		return nil, err
	}
	if bookmarks == nil {
		return nil, jsonfile.BackupCorrupt(path, errors.New("expected an array of bookmarks"))
	}
	return bookmarks, nil
}

func (store *Store) SaveBookmark(item feed.Item, source feed.Source) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	bookmarks, err := store.loadBookmarks()
	if err != nil {
		return err
	}
	for _, bookmark := range bookmarks {
		if bookmark.Item.ID == item.ID {
			return nil
		}
	}
	bookmarks = append([]Bookmark{{Item: item, Source: source, SavedAt: time.Now()}}, bookmarks...)
	return jsonfile.WriteIndented(store.BookmarkPath(), bookmarks)
}

func (store *Store) DeleteBookmark(id string) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	bookmarks, err := store.loadBookmarks()
	if err != nil {
		return err
	}
	for index, bookmark := range bookmarks {
		if bookmark.Item.ID == id {
			bookmarks = append(bookmarks[:index], bookmarks[index+1:]...)
			return jsonfile.WriteIndented(store.BookmarkPath(), bookmarks)
		}
	}
	return nil
}
