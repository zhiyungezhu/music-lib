package migu

import (
	"strings"
	"testing"
)

func TestMiguLevelToneFlag(t *testing.T) {
	cases := []struct {
		level string
		want  string
	}{
		{"standard", "PQ"},
		{"exhigh", "HQ"},
		{"lossless", "SQ"},
		{"hires", "SQ"},
		{"", ""},
		{" ExHigh ", "HQ"},
		{"SQ", ""},
		{"unknown", ""},
	}

	for _, c := range cases {
		if got := miguLevelToneFlag(c.level); got != c.want {
			t.Fatalf("miguLevelToneFlag(%q) = %q, want %q", c.level, got, c.want)
		}
	}
}

func TestMiguLevelToneFlagInURL(t *testing.T) {
	apiURL := buildMiguListenSongURL("contentID", "2", "SQ")
	if !strings.Contains(apiURL, "toneFlag=SQ") {
		t.Fatalf("buildMiguListenSongURL should set toneFlag=SQ, got %s", apiURL)
	}
	if !strings.Contains(apiURL, "contentId=contentID") {
		t.Fatalf("buildMiguListenSongURL should set contentId, got %s", apiURL)
	}
	if !strings.Contains(apiURL, "resourceType=2") {
		t.Fatalf("buildMiguListenSongURL should set resourceType, got %s", apiURL)
	}
}
