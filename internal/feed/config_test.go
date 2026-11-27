package feed

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"rsscli/internal/jsonfile"
)

func TestCorruptSourceConfigurationIsBackedUp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sources.json")
	original := []byte(`{"sources":`)
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := loadSourcesAt(path)
	var corrupt *jsonfile.CorruptError
	if !errors.As(err, &corrupt) {
		t.Fatalf("expected corruption error with paths, got %v", err)
	}
	backup, err := os.ReadFile(corrupt.BackupPath)
	if err != nil || string(backup) != string(original) {
		t.Fatalf("source backup differs: %q, %v", backup, err)
	}
	current, err := os.ReadFile(path)
	if err != nil || string(current) != string(original) {
		t.Fatalf("source original changed: %q, %v", current, err)
	}
}

func TestSourceConfigurationRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "sources.json")
	sources := []Source{{ID: "example", Name: "Example", URLs: []string{"https://example.com/feed"}}}
	if err := writeSourceConfig(path, sources); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadSourcesAt(path)
	if err != nil || len(loaded) != 1 || loaded[0].ID != "example" {
		t.Fatalf("source configuration did not round-trip: %#v, %v", loaded, err)
	}
}
