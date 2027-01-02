package leads

import "testing"

func TestNormalizeBDPhone(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"01712-345678", "01712345678"},
		{"+880 1712 345678", "01712345678"},
		{"008801712345678", "01712345678"},
		{"1712345678", "01712345678"},
		{"01712345678", "01712345678"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := NormalizeBDPhone(tc.in); got != tc.want {
			t.Errorf("NormalizeBDPhone(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDetectAIHandoff(t *testing.T) {
	keywords := []string{"human", "discount", "final price", "ডিসকাউন্ট", "অভিযোগ"}

	if ok, _ := DetectAIHandoff("Hello, I need CCTV info for Savar factory", keywords); ok {
		t.Fatalf("expected no handoff for normal inquiry")
	}
	if ok, reason := DetectAIHandoff("Can you give me a FINAL PRICE or discount?", keywords); !ok || reason == "" {
		t.Fatalf("expected handoff for pricing negotiation, got ok=%v reason=%q", ok, reason)
	}
	if ok, _ := DetectAIHandoff("ভাই ডিসকাউন্ট হবে?", keywords); !ok {
		t.Fatalf("expected handoff for Bangla discount keyword")
	}
}

func TestCleanFollowupDays(t *testing.T) {
	got := CleanFollowupDays([]int{2, 2, -1, 5, 10, 999})
	if len(got) != 3 || got[0] != 2 || got[1] != 5 || got[2] != 10 {
		t.Fatalf("unexpected cleaned followup days: %v", got)
	}
	fallback := CleanFollowupDays([]int{})
	if len(fallback) != 3 || fallback[0] != 2 || fallback[1] != 5 || fallback[2] != 10 {
		t.Fatalf("unexpected fallback followup days: %v", fallback)
	}
}
