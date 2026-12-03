package pokecache

import (
	"sync"
	"time"
)

type CacheEntry struct {
	CreatedAt time.Time
	Val       []byte
}
type Cache struct {
	mu sync.Mutex
	m  map[string]CacheEntry
}

func (C *Cache) NewCache(interval time.Duration) {
	C.m = make(map[string]CacheEntry)
	go C.reapLoop(interval)
}

func (C *Cache) Add(key string, val []byte) {
	C.mu.Lock()
	defer C.mu.Unlock()
	C.m[key] = CacheEntry{
		CreatedAt: time.Now(),
		Val:       val,
	}
}

func (C *Cache) Get(key string) ([]byte, bool) {
	C.mu.Lock()
	defer C.mu.Unlock()
	val, found := C.m[key]

	if !found {
		return nil, false
	}

	return val.Val, true
}

func (C *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		C.reap(time.Now(), interval)
	}
}

func (C *Cache) reap(now time.Time, last time.Duration) {
	C.mu.Lock()
	defer C.mu.Unlock()
	for k, v := range C.m {
		if v.CreatedAt.Before(now.Add(-last)) {
			delete(C.m, k)
		}
	}
}
