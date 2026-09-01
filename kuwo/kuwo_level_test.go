package kuwo

import (
	"reflect"
	"testing"
)

func TestKuwoLevelQualities(t *testing.T) {
	cases := []struct {
		level string
		want  []string
	}{
		{"standard", []string{"128kmp3", "320kmp3", "flac", "2000kflac"}},
		{"exhigh", []string{"320kmp3", "128kmp3", "flac", "2000kflac"}},
		{"lossless", []string{"flac", "128kmp3", "320kmp3", "2000kflac"}},
		{"hires", []string{"2000kflac", "128kmp3", "320kmp3", "flac"}},
	}

	for _, c := range cases {
		got := kuwoLevelQualities(c.level)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("kuwoLevelQualities(%q) = %v, want %v", c.level, got, c.want)
		}
	}
}

func TestKuwoLevelQualitiesNormalizesInput(t *testing.T) {
	if got := kuwoLevelQualities("  HIRES "); !reflect.DeepEqual(got, []string{"2000kflac", "128kmp3", "320kmp3", "flac"}) {
		t.Fatalf("kuwoLevelQualities should be case-insensitive and trim spaces, got %v", got)
	}
}

func TestKuwoLevelQualitiesInvalidLevelFallsBackToDefault(t *testing.T) {
	for _, level := range []string{"", "   ", "flac", "320kmp3", "unknown"} {
		if got := kuwoLevelQualities(level); got != nil {
			t.Fatalf("kuwoLevelQualities(%q) = %v, want nil (default order)", level, got)
		}
	}
}
