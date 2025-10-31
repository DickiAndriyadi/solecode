package thirdtask

import (
	"sync"
	"time"
)

// item ini menampung nilai + waktu kadaluarsanya.
// semisalkan nilai = "halo", expired = jam 10.05 -> jam 10.06 udah nggak valid.
type item[V any] struct {
	value      V
	expiration time.Time
}

// validasi untuk mengecek apakah item ini udah lewat masa berlakunya.
func (i *item[V]) IsExpired() bool {
	// kalau expiration-nya kosong (zero value), berarti nggak expired.
	// dan kalau udah lewat dari sekarang → expired!
	return !i.expiration.IsZero() && time.Now().After(i.expiration)
}

// struktur cache yang support TTL.
type ttlCache[K comparable, V any] struct {
	mu    sync.RWMutex
	items map[K]*item[V] // simpan pointer ke item, biar bisa cek expired
}

// bikin cache TTL baru.
func NewTTLCache[K comparable, V any]() *ttlCache[K, V] {
	return &ttlCache[K, V]{
		items: make(map[K]*item[V]),
	}
}

// simpan data dengan waktu kadaluarsa.
// semisalkan: SetWithTTL("token", "abc", 5*time.Minute)
func (c *ttlCache[K, V]) SetWithTTL(key K, value V, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var expiration time.Time
	if ttl > 0 {
		expiration = time.Now().Add(ttl) // hitung kapan expired
	}
	// simpan item baru (bisa expired atau nggak)
	c.items[key] = &item[V]{value: value, expiration: expiration}
}

// versi Set biasa (tanpa TTL) -> dianggap "nggak pernah expired".
func (c *ttlCache[K, V]) Set(key K, value V) {
	c.SetWithTTL(key, value, 0) // 0 = nggak expired
}

// ambil data — tapi cek dulu expired atau belum!
func (c *ttlCache[K, V]) Get(key K) (V, bool) {
	// Baca dulu pake RLock (ringan)
	c.mu.RLock()
	it, ok := c.items[key]
	c.mu.RUnlock()

	// kalau nggak ada, atau udah expired -> bersihin & balikin false
	if !ok || it.IsExpired() {
		c.mu.Lock()
		// double check pastiin item ini belum dihapus orang lain
		if current, exists := c.items[key]; exists && current == it {
			delete(c.items, key)
		}
		c.mu.Unlock()

		var zero V // bikin nilai kosong sesuai tipe V (misal "" atau 0)
		return zero, false
	}

	// kalau masih valid, balikin nilainya
	return it.value, true
}

// hapus manual (langsung ilang, nggak peduli expired atau nggak)
func (c *ttlCache[K, V]) Delete(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}
