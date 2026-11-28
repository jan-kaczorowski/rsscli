package store

import (
	"errors"
	"os"
	"testing"

	"rsscli/internal/jsonfile"
)

func TestSavedViewsPersistUpdateAndDelete(t *testing.T) {
	cachePath, statePath := t.TempDir(), t.TempDir()
	storage, err := NewAt(cachePath, statePath)
	if err != nil {
		t.Fatal(err)
	}
	view := View{ID: "morning", Name: "Morning", SourceID: "bbc-world", Query: "world"}
	if err := storage.SaveView(view); err != nil {
		t.Fatal(err)
	}
	restarted, err := NewAt(cachePath, statePath)
	if err != nil {
		t.Fatal(err)
	}
	views, err := restarted.LoadViews()
	if err != nil || len(views) != 1 || views[0].Query != "world" {
		t.Fatalf("saved view did not survive restart: %#v, %v", views, err)
	}
	view.Query = "latest"
	if err := restarted.SaveView(view); err != nil {
		t.Fatal(err)
	}
	views, _ = restarted.LoadViews()
	if len(views) != 1 || views[0].Query != "latest" {
		t.Fatalf("view update created a duplicate: %#v", views)
	}
	if err := restarted.DeleteView(view.ID); err != nil {
		t.Fatal(err)
	}
	views, _ = restarted.LoadViews()
	if len(views) != 0 {
		t.Fatalf("view was not deleted: %#v", views)
	}
}

func TestCorruptViewsAreNotReplaced(t *testing.T) {
	storage, err := NewAt(t.TempDir(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(storage.ViewPath(), []byte(`{"not":"an array"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err = storage.LoadViews()
	var corrupt *jsonfile.CorruptError
	if !errors.As(err, &corrupt) {
		t.Fatalf("expected corruption error, got %v", err)
	}
	if err := storage.SaveView(View{ID: "new", Name: "New"}); err == nil {
		t.Fatal("save replaced a corrupt views file")
	}
}
