package thirdtask

import "sync"

// ini struktur buat cache sederhana.
// pake map buat nyimpen data, plus mutex biar aman dipake bareng-bareng.
type simpleCache[K comparable, V any] struct {
	mu    sync.RWMutex // mutex buat jaga map dari race condition
	items map[K]V      // map beneran tempat data disimpen
}

// bikin cache baru yang kosong.
// pake generic, jadi pas dipanggil nanti bisa: NewSimpleCache[string, User]()
func NewSimpleCache[K comparable, V any]() Cache[K, V] {
	return &simpleCache[K, V]{
		items: make(map[K]V),
	}
}

// simpen data ke cache.
// lock dulu biar nggak bentrok sama goroutine lain.
func (c *simpleCache[K, V]) Set(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = value
}

// ambil data dari cache.
// pake RLock karena cuma baca (boleh dibaca bareng-bareng, nggak perlu full lock).
func (c *simpleCache[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, ok := c.items[key]
	return value, ok
}

// hapus data berdasarkan key.
func (c *simpleCache[K, V]) Delete(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}
