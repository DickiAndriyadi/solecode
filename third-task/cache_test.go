package thirdtask

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// test cache biasa pake tipe string -> string
func TestSimpleCache_Generic(t *testing.T) {
	cache := NewSimpleCache[string, string]()

	cache.Set("name", "Alice")
	val, ok := cache.Get("name")
	if !ok || val != "Alice" {
		t.Errorf("Harusnya Alice, malah %q (ok=%v)", val, ok)
	}

	cache.Delete("name")
	_, ok = cache.Get("name")
	if ok {
		t.Error("Key udah dihapus, harusnya nggak ketemu!")
	}
}

// test cache TTL
func TestTTLCache_Generic(t *testing.T) {
	cache := NewTTLCache[string, int]()

	// simpan angka 42, expired dalam 100ms
	cache.SetWithTTL("count", 42, 100*time.Millisecond)
	val, ok := cache.Get("count")
	if !ok || val != 42 {
		t.Errorf("Belum expired, harusnya 42! Dapet %d", val)
	}

	// tunggu sampe lewat 100ms
	time.Sleep(150 * time.Millisecond)
	_, ok = cache.Get("count")
	if ok {
		t.Error("Harusnya udah expired, kok masih ada?")
	}
}

// test dipake bareng-bareng (concurrent)
func TestConcurrentAccess_Generic(t *testing.T) {
	cache := NewTTLCache[string, string]()
	const n = 1000
	var wg sync.WaitGroup

	// bikin 10 goroutine yang nulis & baca barengan
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < n; j++ {
				key := fmt.Sprintf("key-%d", j)
				cache.SetWithTTL(key, fmt.Sprintf("val-%d", id), time.Minute)
				cache.Get(key)
				cache.Delete(key)
			}
		}(i)
	}

	wg.Wait() // tunggu semua selesai
	// kalau nggak crash & nggak race -> berarti aman!
}
