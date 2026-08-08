package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var ErrInvalidJSON = errors.New("body is not valid json")

type Entry struct {
	Key       string          `json:"key"`
	Hash      string          `json:"hash"`
	Body      json.RawMessage `json:"body"`
	StoredAt  time.Time       `json:"stored_at"`
	ExpiresAt time.Time       `json:"expires_at"`
}

type Cache struct {
	dir string
	ttl time.Duration
	now func() time.Time
}

func NewCache(dir string, ttl time.Duration) (*Cache, error) {
	if dir == "" {
		return nil, errors.New("cache dir is required")
	}
	if ttl <= 0 {
		return nil, errors.New("ttl must be positive")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}
	return &Cache{dir: dir, ttl: ttl, now: time.Now}, nil
}

func hashKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func (c *Cache) path(key string) string {
	return filepath.Join(c.dir, hashKey(key)+".json")
}

func (c *Cache) Put(key string, body []byte) (Entry, error) {
	if strings.TrimSpace(key) == "" {
		return Entry{}, errors.New("key is required")
	}
	if !json.Valid(body) {
		return Entry{}, ErrInvalidJSON
	}
	now := c.now().UTC()
	entry := Entry{
		Key:       key,
		Hash:      hashKey(key),
		Body:      append(json.RawMessage(nil), body...),
		StoredAt:  now,
		ExpiresAt: now.Add(c.ttl),
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return Entry{}, err
	}
	tmp, err := os.CreateTemp(c.dir, ".entry-*.tmp")
	if err != nil {
		return Entry{}, err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return Entry{}, err
	}
	if err := tmp.Close(); err != nil {
		return Entry{}, err
	}
	if err := os.Rename(name, c.path(key)); err != nil {
		return Entry{}, err
	}
	return entry, nil
}

func (c *Cache) Get(key string) ([]byte, bool, error) {
	if strings.TrimSpace(key) == "" {
		return nil, false, errors.New("key is required")
	}
	data, err := os.ReadFile(c.path(key))
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var entry Entry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, false, fmt.Errorf("decode entry: %w", err)
	}
	if entry.Key != key || entry.Hash != hashKey(key) {
		return nil, false, errors.New("cache entry key mismatch")
	}
	if !entry.ExpiresAt.After(c.now().UTC()) {
		_ = os.Remove(c.path(key))
		return nil, false, nil
	}
	return append([]byte(nil), entry.Body...), true, nil
}

func (c *Cache) Delete(key string) error {
	if strings.TrimSpace(key) == "" {
		return errors.New("key is required")
	}
	err := os.Remove(c.path(key))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func (c *Cache) Prune() (int, error) {
	items, err := os.ReadDir(c.dir)
	if err != nil {
		return 0, err
	}
	now := c.now().UTC()
	removed := 0
	for _, item := range items {
		if item.IsDir() || !strings.HasSuffix(item.Name(), ".json") {
			continue
		}
		path := filepath.Join(c.dir, item.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return removed, err
		}
		var entry Entry
		if err := json.Unmarshal(data, &entry); err != nil {
			if os.Remove(path) == nil {
				removed++
			}
			continue
		}
		if !entry.ExpiresAt.After(now) {
			if err := os.Remove(path); err != nil {
				return removed, err
			}
			removed++
		}
	}
	return removed, nil
}
