package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://example.com",
			val: []byte("testdata"),
		},
		{
			key: "https://pokeapi.co",
			val: []byte("moretestdata"),
		},
	}

	cache := NewCache(interval)

	for _, c := range cases {
		cache.Add(c.key, c.val)
		actual, ok := cache.Get(c.key)
		if !ok {
			t.Errorf("expected to find key %q", c.key)
			continue
		}
		if !bytes.Equal(actual, c.val) {
			t.Errorf("got %q, want %q", string(actual), string(c.val))
		}
	}

	for _, c := range cases {
		actual, ok := cache.Get(c.key)
		if !ok || !bytes.Equal(actual, c.val) {
			t.Errorf("key %q was overwritten or lost", c.key)
		}
	}
}

func TestGetMissingKey(t *testing.T) {
	cache := NewCache(5 * time.Second)

	val, ok := cache.Get("https://does-not-exist.com")
	if ok {
		t.Errorf("expected ok to be false for missing key, got true")
	}
	if val != nil {
		t.Errorf("expected nil value for missing key, got %v", val)
	}
}

func TestOverwriteKey(t *testing.T) {
	cache := NewCache(5 * time.Second)
	key := "https://example.com"

	cache.Add(key, []byte("initial"))
	cache.Add(key, []byte("updated"))

	actual, ok := cache.Get(key)
	if !ok {
		t.Fatalf("expected to find key %q", key)
	}
	if !bytes.Equal(actual, []byte("updated")) {
		t.Errorf("got %q, want %q", string(actual), "updated")
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond

	cache := NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	// Fresh entry should still be available immediately
	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find fresh key")
		return
	}

	// Wait past the reaping interval for the background ticker to remove it
	time.Sleep(waitTime)

	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("expected old key to be reaped")
		return
	}
}
