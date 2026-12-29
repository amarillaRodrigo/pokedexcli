package pokecache

import (
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	cache := NewCache(5 * time.Second)

	cache.Add("https://example.com/1", []byte("one"))
	cache.Add("https://example.com/2", []byte("two"))

	tests := []struct {
		key  string
		want []byte
	}{
		{key: "https://example.com/1", want: []byte("one")},
		{key: "https://example.com/2", want: []byte("two")},
	}

	for _, tt := range tests {
		got, ok := cache.Get(tt.key)
		if !ok {
			t.Errorf("Get(%q) returned ok=false, want true", tt.key)
			continue
		}
		if string(got) != string(tt.want) {
			t.Errorf("Get(%q) = %q, want %q", tt.key, got, tt.want)
		}
	}
}

func TestGetMissingKey(t *testing.T) {
	cache := NewCache(5 * time.Second)

	got, ok := cache.Get("does-not-exist")
	if ok {
		t.Errorf("Get on missing key returned ok=true, want false")
	}
	if got != nil {
		t.Errorf("Get on missing key returned %v, want nil", got)
	}
}

func TestAddReplacesExistingKey(t *testing.T) {
	cache := NewCache(5 * time.Second)

	cache.Add("key", []byte("old"))
	cache.Add("key", []byte("new"))

	got, ok := cache.Get("key")
	if !ok {
		t.Fatalf("Get after replace returned ok=false, want true")
	}
	if string(got) != "new" {
		t.Errorf("Get after replace = %q, want %q", got, "new")
	}
}

func TestFreshEntryStaysAvailable(t *testing.T) {
	cache := NewCache(500 * time.Millisecond)

	cache.Add("fresh", []byte("data"))

	for i := 0; i < 5; i++ {
		got, ok := cache.Get("fresh")
		if !ok {
			t.Fatalf("fresh entry was removed early on check %d", i)
		}
		if string(got) != "data" {
			t.Fatalf("fresh entry = %q, want %q", got, "data")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestOldEntryIsEventuallyRemoved(t *testing.T) {
	cache := NewCache(10 * time.Millisecond)

	cache.Add("old", []byte("data"))

	deadline := time.Now().Add(time.Second)
	for {
		_, ok := cache.Get("old")
		if !ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("old entry was not removed within the deadline")
		}
		time.Sleep(5 * time.Millisecond)
	}
}
