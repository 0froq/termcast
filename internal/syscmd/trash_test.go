package syscmd

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestEmptyTrashRemovesContents(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	trash := filepath.Join(home, ".Trash")
	if err := os.MkdirAll(filepath.Join(trash, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(trash, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(trash, ".hidden"), []byte("h"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(trash, "nested", "b.txt"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := emptyTrash(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(trash)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("trash entries remain: %v", entries)
	}
}

func TestEmptyTrashWithoutTrashDir(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := emptyTrash(context.Background(), nil); err != nil {
		t.Fatalf("missing Trash should be a no-op: %v", err)
	}
}
