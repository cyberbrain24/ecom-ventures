package catalog

import "testing"

func TestNormalizeVideoURLs(t *testing.T) {
	list, primary := NormalizeVideoURLs(
		[]string{"  https://youtu.be/abc  ", "", "https://youtu.be/abc", "https://cdn.example.com/demo.mp4"},
		"",
	)
	if len(list) != 2 {
		t.Fatalf("expected 2 unique videos, got %d: %+v", len(list), list)
	}
	if list[0] != "https://youtu.be/abc" || list[1] != "https://cdn.example.com/demo.mp4" {
		t.Fatalf("unexpected order/values: %+v", list)
	}
	if primary != "https://youtu.be/abc" {
		t.Fatalf("expected primary mirrored to first video, got %s", primary)
	}

	// Legacy single fallback
	fb, fbPrimary := NormalizeVideoURLs(nil, " https://youtube.com/watch?v=xyz ")
	if len(fb) != 1 || fbPrimary != "https://youtube.com/watch?v=xyz" {
		t.Fatalf("expected legacy fallback, got %+v / %s", fb, fbPrimary)
	}
}
