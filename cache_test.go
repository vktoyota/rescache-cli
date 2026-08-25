package main

import (
	"os"
	"testing"
	"time"
)

func TestPutGet(t *testing.T) {
	c, err := NewCache(t.TempDir(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := c.Put("dns/a", []byte(`{"status":"ok"}`))
	if err != nil {
		t.Fatal(err)
	}
	if entry.Hash == "" {
		t.Fatal("missing hash")
	}
	body, ok, err := c.Get("dns/a")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("expected hit")
	}
	if string(body) != `{"status":"ok"}` {
		t.Fatalf("body = %s", body)
	}
}

func TestInvalidJSON(t *testing.T) {
	c, err := NewCache(t.TempDir(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Put("dns/a", []byte("{")); err == nil {
		t.Fatal("expected invalid json error")
	}
}

func TestExpiredGetRemovesEntry(t *testing.T) {
	c, err := NewCache(t.TempDir(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return now }
	if _, err := c.Put("dns/a", []byte(`{"ok":true}`)); err != nil {
		t.Fatal(err)
	}
	c.now = func() time.Time { return now.Add(2 * time.Minute) }
	if _, ok, err := c.Get("dns/a"); err != nil {
		t.Fatal(err)
	} else if ok {
		t.Fatal("expected expired miss")
	}
	if _, err := os.Stat(c.path("dns/a")); !os.IsNotExist(err) {
		t.Fatalf("expired entry still present: %v", err)
	}
}

func TestPrune(t *testing.T) {
	c, err := NewCache(t.TempDir(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return now }
	if _, err := c.Put("dns/a", []byte(`{"n":1}`)); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Put("dns/b", []byte(`{"n":2}`)); err != nil {
		t.Fatal(err)
	}
	c.now = func() time.Time { return now.Add(2 * time.Minute) }
	removed, err := c.Prune()
	if err != nil {
		t.Fatal(err)
	}
	if removed != 2 {
		t.Fatalf("removed = %d, want 2", removed)
	}
}

func TestDeleteMissing(t *testing.T) {
	c, err := NewCache(t.TempDir(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Delete("dns/missing"); err != nil {
		t.Fatal(err)
	}
}
