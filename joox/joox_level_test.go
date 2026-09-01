package joox

import (
	"reflect"
	"testing"
)

func TestJooxLevelURLFields(t *testing.T) {
	cases := []struct {
		level string
		want  []string
	}{
		{"standard", []string{"mp3", "m4a"}},
		{"exhigh", []string{"r320", "r192", "mp3", "m4a"}},
		{"lossless", []string{"r320", "r192", "mp3", "m4a"}},
		{"hires", []string{"r320", "r192", "mp3", "m4a"}},
	}

	for _, c := range cases {
		got := jooxLevelURLFields(c.level)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("jooxLevelURLFields(%q) = %v, want %v", c.level, got, c.want)
		}
	}
}

func TestJooxLevelURLFieldsNormalizesInput(t *testing.T) {
	if got := jooxLevelURLFields("  Standard "); !reflect.DeepEqual(got, []string{"mp3", "m4a"}) {
		t.Fatalf("jooxLevelURLFields should be case-insensitive and trim spaces, got %v", got)
	}
}

func TestJooxLevelURLFieldsInvalidLevelFallsBackToDefault(t *testing.T) {
	for _, level := range []string{"", "   ", "320", "flac", "unknown"} {
		if got := jooxLevelURLFields(level); got != nil {
			t.Fatalf("jooxLevelURLFields(%q) = %v, want nil (default selection)", level, got)
		}
	}
}
