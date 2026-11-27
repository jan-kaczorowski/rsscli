package jsonfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicReplacementLeavesValidJSONAndNoTemporaryFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := Write(path, map[string]bool{"first": true}); err != nil {
		t.Fatal(err)
	}
	if err := Write(path, map[string]bool{"second": true}); err != nil {
		t.Fatal(err)
	}
	var value map[string]bool
	if err := Read(path, &value); err != nil {
		t.Fatal(err)
	}
	if len(value) != 1 || !value["second"] {
		t.Fatalf("unexpected replacement: %#v", value)
	}
	temporary, err := filepath.Glob(filepath.Join(filepath.Dir(path), ".state.json.tmp-*"))
	if err != nil || len(temporary) != 0 {
		t.Fatalf("temporary files remain: %v, %v", temporary, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("unexpected state permissions: %v, %v", info.Mode(), err)
	}
}

func TestSerializationFailurePreservesPreviousValidFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := WriteFile(path, []byte(`{"valid":true}`)); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Write(path, map[string]chan int{"invalid": nil}); err == nil {
		t.Fatal("expected serialization failure")
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != string(before) {
		t.Fatalf("failed write changed valid file: %q, %v", after, err)
	}
}

func TestRenameFailureCleansTemporaryFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(path, []byte(`{}`)); err == nil {
		t.Fatal("expected rename failure")
	}
	temporary, err := filepath.Glob(filepath.Join(filepath.Dir(path), ".state.json.tmp-*"))
	if err != nil || len(temporary) != 0 {
		t.Fatalf("failed write left temporary files: %v, %v", temporary, err)
	}
}
