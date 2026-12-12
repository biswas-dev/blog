package utils

import "testing"

func TestDiscoveryValues(t *testing.T) {
	for input, want := range map[string]string{
		"/static/test cover.jpg":        PublicOrigin + "/static/test%20cover.jpg",
		"uploads/example.png":           PublicOrigin + "/static/uploads/example.png",
		"https://example.org/image.png": "https://example.org/image.png",
		"javascript:bad":                "", "//example.org/img": "", "image.jpg": "", "": ""} {
		if got := PublicImage(input); got != want {
			t.Errorf("image %q: got %q, want %q", input, got, want)
		}
	}
	for input, want := range map[string]string{"January 2, 2026": "2026-01-02", "2026-03-12": "2026-03-12", "2026-01-01T10:00:00Z": "2026-01-01T10:00:00Z", "unknown": ""} {
		if got := ISODate(input); got != want {
			t.Errorf("date %q: got %q", input, got)
		}
	}
}
