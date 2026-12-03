package pokecache

import (
	"bytes"
	"testing"
	"time"
)

// Long enough that the background reaper never runs during the basic tests.
const testInterval = 5 * time.Second

func newTestCache(interval time.Duration) *Cache {
	c := &Cache{}
	c.NewCache(interval)
	return c
}

func TestAddGet(t *testing.T) {
	cases := []struct {
		key string
		val []byte
	}{
		{key: "https://example.com", val: []byte("testdata")},
		{key: "https://example.com/path", val: []byte("moretestdata")},
		{key: "", val: []byte("empty key")},
		{key: "nil-value", val: nil},
	}

	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			cache := newTestCache(testInterval)
			cache.Add(c.key, c.val)

			got, ok := cache.Get(c.key)
			if !ok {
				t.Fatalf("expected to find key %q", c.key)
			}
			if !bytes.Equal(got, c.val) {
				t.Errorf("Get(%q) = %q, want %q", c.key, got, c.val)
			}
		})
	}
}

func TestAddSetsCreatedAt(t *testing.T) {
	cache := newTestCache(testInterval)
	before := time.Now()
	cache.Add("key", []byte("v"))
	after := time.Now()

	cache.mu.Lock()
	createdAt := cache.m["key"].CreatedAt
	cache.mu.Unlock()

	if createdAt.Before(before) || createdAt.After(after) {
		t.Errorf("CreatedAt = %v, want between %v and %v", createdAt, before, after)
	}
}

func TestGetMissingKey(t *testing.T) {
	cache := newTestCache(testInterval)

	got, ok := cache.Get("does-not-exist")
	if ok {
		t.Errorf("expected ok=false for missing key, got true")
	}
	if got != nil {
		t.Errorf("expected nil value for missing key, got %q", got)
	}

	// A missing key should stay missing after other keys are added.
	cache.Add("present", []byte("value"))
	if _, ok := cache.Get("does-not-exist"); ok {
		t.Errorf("expected ok=false for missing key after adding another key")
	}
}

func TestReplaceValue(t *testing.T) {
	cache := newTestCache(testInterval)
	key := "https://example.com"

	cache.Add(key, []byte("first"))
	cache.Add(key, []byte("second"))

	got, ok := cache.Get(key)
	if !ok {
		t.Fatalf("expected to find key %q", key)
	}
	if !bytes.Equal(got, []byte("second")) {
		t.Errorf("Get(%q) = %q, want %q", key, got, "second")
	}
}

func TestMultipleKeysIndependent(t *testing.T) {
	cache := newTestCache(testInterval)

	entries := map[string][]byte{
		"https://pokeapi.co/api/v2/location-area":           []byte("page1"),
		"https://pokeapi.co/api/v2/location-area?offset=20": []byte("page2"),
		"https://pokeapi.co/api/v2/location-area?offset=40": []byte("page3"),
	}

	for k, v := range entries {
		cache.Add(k, v)
	}

	for k, want := range entries {
		got, ok := cache.Get(k)
		if !ok {
			t.Errorf("expected to find key %q", k)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("Get(%q) = %q, want %q", k, got, want)
		}
	}

	// Replacing one key must not affect the others.
	replaced := "https://pokeapi.co/api/v2/location-area?offset=20"
	cache.Add(replaced, []byte("page2-updated"))

	for k, want := range entries {
		if k == replaced {
			want = []byte("page2-updated")
		}
		got, ok := cache.Get(k)
		if !ok {
			t.Errorf("expected to find key %q after replace", k)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("after replace, Get(%q) = %q, want %q", k, got, want)
		}
	}
}

// reap is called directly with a fake "now", so no waiting is needed.
func TestReapRemovesOnlyOldEntries(t *testing.T) {
	cache := newTestCache(testInterval)
	cache.Add("old", []byte("old"))
	cache.Add("new", []byte("new"))

	// Pretend "old" was created 10s ago and "new" 1s ago.
	now := time.Now()
	cache.mu.Lock()
	old := cache.m["old"]
	old.CreatedAt = now.Add(-10 * time.Second)
	cache.m["old"] = old
	fresh := cache.m["new"]
	fresh.CreatedAt = now.Add(-1 * time.Second)
	cache.m["new"] = fresh
	cache.mu.Unlock()

	cache.reap(now, testInterval)

	if _, ok := cache.Get("old"); ok {
		t.Errorf("expected %q to be reaped", "old")
	}
	if _, ok := cache.Get("new"); !ok {
		t.Errorf("expected %q to survive the reap", "new")
	}
}

// End-to-end: the background reapLoop removes entries on its own.
func TestReapLoop(t *testing.T) {
	const interval = 10 * time.Millisecond
	cache := newTestCache(interval)
	cache.Add("key", []byte("value"))

	if _, ok := cache.Get("key"); !ok {
		t.Fatalf("expected to find key right after Add")
	}

	time.Sleep(interval * 5)

	if _, ok := cache.Get("key"); ok {
		t.Errorf("expected key to be reaped after %v", interval*5)
	}
}
