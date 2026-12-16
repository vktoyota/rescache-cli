package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPruneRemovesCorruptEntry(t *testing.T) {
	c, err := NewCache(t.TempDir(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(c.dir, "broken.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	removed, err := c.Prune()
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
}
