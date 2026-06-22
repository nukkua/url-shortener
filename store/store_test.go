package store

import "testing"

func TestMemoryStoreSaveAndFind(t *testing.T) {
	s := NewMemoryStore()

	url := "https://example.com"
	code := s.Save(url)

	if len(code) != 8 {
		t.Fatalf("expected code length 8, got %d", len(code))
	}

	got, ok := s.Find(code)
	if !ok {
		t.Fatalf("expected to find url for code %q", code)
	}

	if got != url {
		t.Fatalf("expected url %q, got %q", url, got)
	}
}

func TestMemoryStoreFindMissing(t *testing.T) {
	s := NewMemoryStore()

	_, ok := s.Find("notfound")
	if ok {
		t.Fatalf("expected not found for missing code")
	}
}

func TestMemoryStoreSameUrlSameCode(t *testing.T) {
	s := NewMemoryStore()

	url := "https://example.com"

	first := s.Save(url)
	second := s.Save(url)

	if first != second {
		t.Fatalf("expected same code, got %q and %q", first, second)
	}
}
