package store

import "sync"

// Store is a generic, concurrency-safe in-memory key-value store.
type Store[K comparable, V any] struct {
	mu   sync.RWMutex
	data map[K]V
}

// NewStore creates and returns an initialized generic Store.
func NewStore[K comparable, V any]() *Store[K, V] {
	return &Store[K, V]{
		data: make(map[K]V),
	}
}

// Set stores or overwrites the value for the given key.
func (s *Store[K, V]) Set(k K, v V) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[k] = v
}

// Get retrieves the value associated with k and reports whether it existed.
func (s *Store[K, V]) Get(k K) (V, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[k]
	return v, ok
}

// Delete removes k from the store and reports whether it existed.
func (s *Store[K, V]) Delete(k K) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[k]; !ok {
		return false
	}
	delete(s.data, k)
	return true
}

// Snapshot returns a shallow copy of all entries currently in the store.
// Returning a copy ensures callers cannot race with concurrent writes or mutate internal state.
func (s *Store[K, V]) Snapshot() map[K]V {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := make(map[K]V, len(s.data))
	for k, v := range s.data {
		cp[k] = v
	}
	return cp
}

// Len returns the number of entries currently in the store without copying the map.
func (s *Store[K, V]) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}
