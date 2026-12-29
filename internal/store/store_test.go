package store

import (
	"fmt"
	"sync"
	"testing"
)

func TestStoreCRUD(t *testing.T) {
	s := NewStore[string, string]()

	if _, ok := s.Get("missing"); ok {
		t.Fatal("expected missing key not to be found")
	}

	if snap := s.Snapshot(); snap == nil || len(snap) != 0 {
		t.Fatalf("expected empty non-nil snapshot, got %#v", snap)
	}

	s.Set("k1", "v1")
	s.Set("k2", "v2")

	v, ok := s.Get("k1")
	if !ok || v != "v1" {
		t.Fatalf("expected (v1, true), got (%q, %v)", v, ok)
	}

	// Overwrite existing key.
	s.Set("k1", "v1-updated")
	v, ok = s.Get("k1")
	if !ok || v != "v1-updated" {
		t.Fatalf("expected (v1-updated, true), got (%q, %v)", v, ok)
	}

	// Mutating Snapshot must not affect the store.
	snap := s.Snapshot()
	snap["k1"] = "tampered"
	snap["k3"] = "injected"
	v, ok = s.Get("k1")
	if !ok || v != "v1-updated" {
		t.Fatalf("snapshot mutation leaked into store: got (%q, %v)", v, ok)
	}
	if _, ok := s.Get("k3"); ok {
		t.Fatal("snapshot insertion leaked into store")
	}

	if !s.Delete("k1") {
		t.Fatal("expected Delete(k1) to return true")
	}
	if s.Delete("k1") {
		t.Fatal("expected second Delete(k1) to return false")
	}
	if _, ok := s.Get("k1"); ok {
		t.Fatal("expected k1 to be absent after Delete")
	}
}

func TestStoreLen(t *testing.T) {
	s := NewStore[string, string]()
	if got := s.Len(); got != 0 {
		t.Fatalf("expected Len()=0, got %d", got)
	}
	s.Set("a", "1")
	s.Set("b", "2")
	if got := s.Len(); got != 2 {
		t.Fatalf("expected Len()=2, got %d", got)
	}
	s.Set("a", "updated")
	if got := s.Len(); got != 2 {
		t.Fatalf("expected Len()=2 after overwrite, got %d", got)
	}
	s.Delete("a")
	if got := s.Len(); got != 1 {
		t.Fatalf("expected Len()=1 after delete, got %d", got)
	}
}

func TestStoreConcurrentAccess(t *testing.T) {
	s := NewStore[string, int]()
	const goroutines = 20
	const ops = 50

	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < ops; i++ {
				key := fmt.Sprintf("g%d-k%d", id, i)
				s.Set(key, i)
				_, _ = s.Get(key)
				if i%5 == 0 {
					_ = s.Snapshot()
				}
				if i%7 == 0 {
					_ = s.Delete(key)
				}
			}
		}(g)
	}
	wg.Wait()
}
