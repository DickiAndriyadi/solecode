package thirdtask

// Cache is a generic cache interface.
type Cache[K comparable, V any] interface {
	Set(key K, value V)
	Get(key K) (V, bool)
	Delete(key K)
}
