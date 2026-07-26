package pixhost

import "testing"

func TestNormalizeDirectURL(t *testing.T) {
	tests := map[string]string{
		"https://t1.pixhost.to/thumbs/123/shot.png":  "https://img1.pixhost.to/images/123/shot.png",
		"https://t2.pixhost.cc/thumbs/9565/shot.png": "https://img2.pixhost.cc/images/9565/shot.png",
	}
	for input, want := range tests {
		got, err := normalizeDirectURL(input)
		if err != nil {
			t.Fatalf("normalizeDirectURL(%q) error = %v", input, err)
		}
		if got != want {
			t.Errorf("normalizeDirectURL(%q) = %q, want %q", input, got, want)
		}
	}
}
