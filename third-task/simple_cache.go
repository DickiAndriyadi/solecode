package thirdtask

import "sync"

// Ini struktur buat cache sederhana.
// Pake map buat nyimpen data, plus mutex biar aman dipake bareng-bareng.
type simpleCache[K comparable, V any] struct {
	mu    sync.RWMutex // Mutex buat jaga map dari race condition
	items map[K]V      // Map beneran tempat data disimpen
}

// Bikin cache baru yang kosong.
// Pake generic, jadi pas dipanggil nanti bisa: NewSimpleCache[string, User]()
func NewSimpleCache[K comparable, V any]() Cache[K, V] {
	return &simpleCache[K, V]{
		items: make(map[K]V), // Bikin map kosong
	}
}

// Simpen data ke cache.
// Lock dulu biar nggak bentrok sama goroutine lain.
func (c *simpleCache[K, V]) Set(key K, value V) {
	c.mu.Lock()          // Jaga-jaga: jangan ada yang ganggu pas lagi nulis
	defer c.mu.Unlock()  // Pastiin unlock pas fungsi selesai
	c.items[key] = value // Simpen ke map
}

// Ambil data dari cache.
// Pake RLock karena cuma baca (boleh dibaca bareng-bareng, nggak perlu full lock).
func (c *simpleCache[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()              // Lock baca (lebih ringan)
	defer c.mu.RUnlock()      // Unlock baca
	value, ok := c.items[key] // Coba ambil
	return value, ok          // Balikin nilainya + status ketemu/nggak
}

// Hapus data berdasarkan key.
func (c *simpleCache[K, V]) Delete(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key) // Hapus dari map
}
