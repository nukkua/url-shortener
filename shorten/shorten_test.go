package shorten

import "testing"

func TestEncode(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{
			name: "example url",
			url:  "https://example.com",
		},
		{
			name: "go website",
			url:  "https://go.dev",
		},
		{
			name: "empty string",
			url:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code := Encode(tt.url)

			if len(code) != 8 {
				t.Fatalf("expected code length 8, got %d", len(code))
			}
		})
	}
}

func TestEncodeDeterministic(t *testing.T) {
	url := "https://example.com"

	first := Encode(url)
	second := Encode(url)

	if first != second {
		t.Fatalf("expected same code, got %q and %q", first, second)
	}
}
