package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	cases := []struct {
		name string
		key  string
		val  []byte
	}{
		{
			name: "simple key",
			key:  "https://example.com",
			val:  []byte("testdata"),
		},
		{
			name: "path key",
			key:  "https://example.com/path",
			val:  []byte("moretestdata"),
		},
		{
			name: "empty key",
			key:  "",
			val:  []byte("emptykey"),
		},
		{
			name: "empty value",
			key:  "https://example.com/empty",
			val:  []byte{},
		},
		{
			name: "nil value",
			key:  "https://example.com/nil",
			val:  nil,
		},
	}

	cache := NewCache(time.Hour)

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cache.Add(c.key, c.val)

			entry, ok := cache.Get(c.key)
			if !ok {
				t.Fatalf("expected to find key %q", c.key)
			}
			if !bytes.Equal(entry.val, c.val) {
				t.Errorf("expected value %q, got %q", c.val, entry.val)
			}
		})
	}
}

func TestGetMissing(t *testing.T) {
	cache := NewCache(time.Hour)
	cache.Add("key", []byte("val"))

	entry, ok := cache.Get("missing")
	if ok {
		t.Errorf("expected missing key to report ok=false")
	}
	if entry.val != nil {
		t.Errorf("expected zero-value entry for missing key, got %q", entry.val)
	}
}

func TestGetOnEmptyCache(t *testing.T) {
	cache := NewCache(time.Hour)

	if _, ok := cache.Get("anything"); ok {
		t.Errorf("expected empty cache to report ok=false")
	}
}

func TestAddOverwrites(t *testing.T) {
	cache := NewCache(time.Hour)
	cache.Add("key", []byte("first"))
	cache.Add("key", []byte("second"))

	entry, ok := cache.Get("key")
	if !ok {
		t.Fatal("expected to find key")
	}
	if string(entry.val) != "second" {
		t.Errorf("expected value %q, got %q", "second", entry.val)
	}
}

func TestAddSetsCreatedAt(t *testing.T) {
	cache := NewCache(time.Hour)

	before := time.Now()
	cache.Add("key", []byte("val"))
	after := time.Now()

	entry, ok := cache.Get("key")
	if !ok {
		t.Fatal("expected to find key")
	}
	if entry.createdAt.Before(before) || entry.createdAt.After(after) {
		t.Errorf("expected createdAt between %v and %v, got %v", before, after, entry.createdAt)
	}
}

func TestAddOnZeroValueCache(t *testing.T) {
	cache := &Cache{}
	cache.Add("key", []byte("val"))

	entry, ok := cache.Get("key")
	if !ok {
		t.Fatal("expected to find key in zero-value cache")
	}
	if string(entry.val) != "val" {
		t.Errorf("expected value %q, got %q", "val", entry.val)
	}
}

func TestMultipleEntries(t *testing.T) {
	cache := NewCache(time.Hour)
	entries := map[string]string{
		"a": "one",
		"b": "two",
		"c": "three",
	}

	for k, v := range entries {
		cache.Add(k, []byte(v))
	}

	for k, v := range entries {
		entry, ok := cache.Get(k)
		if !ok {
			t.Errorf("expected to find key %q", k)
			continue
		}
		if string(entry.val) != v {
			t.Errorf("key %q: expected %q, got %q", k, v, entry.val)
		}
	}
}

func TestReapRemovesOldEntries(t *testing.T) {
	cache := &Cache{cache: make(map[string]cacheEntry)}

	cache.Add("old", []byte("stale"))
	time.Sleep(20 * time.Millisecond)
	cache.Add("new", []byte("fresh"))

	cache.reap(time.Now(), 10*time.Millisecond)

	if _, ok := cache.Get("old"); ok {
		t.Errorf("expected old entry to be reaped")
	}
	if _, ok := cache.Get("new"); !ok {
		t.Errorf("expected new entry to survive reap")
	}
}

func TestReapKeepsRecentEntries(t *testing.T) {
	cache := &Cache{cache: make(map[string]cacheEntry)}
	cache.Add("key", []byte("val"))

	cache.reap(time.Now(), time.Hour)

	if _, ok := cache.Get("key"); !ok {
		t.Errorf("expected recent entry to survive reap")
	}
}

func TestReapLoopRemovesEntriesOverTime(t *testing.T) {
	cache := NewCache(10 * time.Millisecond)
	cache.Add("key", []byte("val"))

	if _, ok := cache.Get("key"); !ok {
		t.Fatal("expected entry to be present immediately after Add")
	}

	deadline := time.Now().Add(1 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := cache.Get("key"); !ok {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("expected reapLoop to remove the entry within 1s")
}

func TestConcurrentAddGet(t *testing.T) {
	cache := NewCache(time.Hour)
	done := make(chan struct{})

	go func() {
		for range 100 {
			cache.Add("key", []byte("val"))
		}
		close(done)
	}()

	for range 100 {
		cache.Get("key")
	}
	<-done
}
