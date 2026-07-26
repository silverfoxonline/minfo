package pixhost

import "testing"

func TestNormalizeHost(t *testing.T) {
	tests := map[string]string{
		"":           HostPixhostTo,
		"pixhost":    HostPixhostTo,
		"pixhost.to": HostPixhostTo,
		"pixhost_cc": HostPixhostCC,
		"pixhost.cc": HostPixhostCC,
		"imgbox":     HostImgbox,
		"imgbb":      HostImgBB,
		"unknown":    "",
	}
	for input, want := range tests {
		if got := normalizeHost(input); got != want {
			t.Errorf("normalizeHost(%q) = %q, want %q", input, got, want)
		}
	}
}
