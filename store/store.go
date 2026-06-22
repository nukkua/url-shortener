package store

import (
	"sync"
	"url_shortener/shorten"
)

type Store interface {
	Save(url string) string
	Find(code string) (string, bool)
}

type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string]string),
	}
}

// Save stores url and returns its short code.
func (s *MemoryStore) Save(url string) string {
	code := shorten.Encode(url)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[code] = url

	return code
}

// Find looks up url by code.
func (s *MemoryStore) Find(code string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	url, ok := s.data[code]
	return url, ok
}
