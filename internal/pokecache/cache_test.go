package pokecache

import (
	"bytes"
	"testing"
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

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cache := NewCache()
			cache.Add(c.key, c.val)

			got, ok := cache.Get(c.key)
			if !ok {
				t.Fatalf("expected to find key %q", c.key)
			}
			if !bytes.Equal(got, c.val) {
				t.Errorf("expected value %q, got %q", c.val, got)
			}
		})
	}
}

func TestGetMissing(t *testing.T) {
	cache := NewCache()
	cache.Add("key", []byte("val"))

	got, ok := cache.Get("missing")
	if ok {
		t.Errorf("expected missing key to report ok=false")
	}
	if got != nil {
		t.Errorf("expected nil value for missing key, got %q", got)
	}
}

func TestGetOnEmptyCache(t *testing.T) {
	cache := NewCache()

	if _, ok := cache.Get("anything"); ok {
		t.Errorf("expected empty cache to report ok=false")
	}
}

func TestAddOverwrites(t *testing.T) {
	cache := NewCache()
	cache.Add("key", []byte("first"))
	cache.Add("key", []byte("second"))

	got, ok := cache.Get("key")
	if !ok {
		t.Fatal("expected to find key")
	}
	if string(got) != "second" {
		t.Errorf("expected value %q, got %q", "second", got)
	}
}

func TestAddCopiesValue(t *testing.T) {
	cache := NewCache()
	val := []byte("original")
	cache.Add("key", val)

	val[0] = 'X'

	got, ok := cache.Get("key")
	if !ok {
		t.Fatal("expected to find key")
	}
	if string(got) != "original" {
		t.Errorf("expected cache to hold a copy %q, got %q", "original", got)
	}
}

func TestAddOnZeroValueCache(t *testing.T) {
	cache := &Cache{}
	cache.Add("key", []byte("val"))

	got, ok := cache.Get("key")
	if !ok {
		t.Fatal("expected to find key in zero-value cache")
	}
	if string(got) != "val" {
		t.Errorf("expected value %q, got %q", "val", got)
	}
}

func TestMultipleEntries(t *testing.T) {
	cache := NewCache()
	entries := map[string]string{
		"a": "one",
		"b": "two",
		"c": "three",
	}

	for k, v := range entries {
		cache.Add(k, []byte(v))
	}

	for k, v := range entries {
		got, ok := cache.Get(k)
		if !ok {
			t.Errorf("expected to find key %q", k)
			continue
		}
		if string(got) != v {
			t.Errorf("key %q: expected %q, got %q", k, v, got)
		}
	}
}
