package main

import "testing"

func TestMatchOrigin(t *testing.T) {
	t.Setenv("ALLOWED_ORIGIN", "https://epistemic.technology, https://staging.example.com")

	cases := []struct {
		name    string
		origin  string
		matched string
	}{
		{"first origin", "https://epistemic.technology", "https://epistemic.technology"},
		{"second origin", "https://staging.example.com", "https://staging.example.com"},
		{"case insensitive", "https://Staging.Example.com", "https://staging.example.com"},
		{"unknown origin falls back to first", "https://evil.example.com", "https://epistemic.technology"},
		{"missing origin falls back to first", "", "https://epistemic.technology"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchOrigin(tc.origin); got != tc.matched {
				t.Errorf("matchOrigin(%q) = %q, want %q", tc.origin, got, tc.matched)
			}
		})
	}
}

func TestMatchOriginWildcard(t *testing.T) {
	t.Setenv("ALLOWED_ORIGIN", "*")
	if got := matchOrigin("https://anything.example.com"); got != "*" {
		t.Errorf("matchOrigin with wildcard = %q, want *", got)
	}
}

func TestMatchOriginUnset(t *testing.T) {
	t.Setenv("ALLOWED_ORIGIN", "")
	if got := matchOrigin("https://epistemic.technology"); got != "" {
		t.Errorf("matchOrigin with no allowed origins = %q, want empty", got)
	}
}
