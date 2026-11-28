package store

import (
	"errors"
	"os"
	"path/filepath"

	"rsscli/internal/jsonfile"
)

type View struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	SourceID string `json:"source_id,omitempty"`
	Query    string `json:"query,omitempty"`
}

func (store *Store) ViewPath() string {
	return filepath.Join(store.statePath, "views.json")
}

func (store *Store) LoadViews() ([]View, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.loadViews()
}

func (store *Store) loadViews() ([]View, error) {
	path := store.ViewPath()
	var views []View
	err := jsonfile.Read(path, &views)
	if errors.Is(err, os.ErrNotExist) {
		return []View{}, nil
	}
	if err != nil {
		return nil, err
	}
	if views == nil {
		return nil, jsonfile.BackupCorrupt(path, errors.New("expected an array of saved views"))
	}
	return views, nil
}

func (store *Store) SaveView(view View) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	views, err := store.loadViews()
	if err != nil {
		return err
	}
	for index, candidate := range views {
		if candidate.ID == view.ID {
			views[index] = view
			return jsonfile.WriteIndented(store.ViewPath(), views)
		}
	}
	views = append(views, view)
	return jsonfile.WriteIndented(store.ViewPath(), views)
}

func (store *Store) DeleteView(id string) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	views, err := store.loadViews()
	if err != nil {
		return err
	}
	for index, view := range views {
		if view.ID == id {
			views = append(views[:index], views[index+1:]...)
			return jsonfile.WriteIndented(store.ViewPath(), views)
		}
	}
	return nil
}
