package bilibili

import (
	"reflect"
	"testing"
)

func TestBilibiliLevelAudioIDs(t *testing.T) {
	cases := []struct {
		level string
		want  []int
	}{
		{"standard", []int{30216, 30232, 30280}},
		{"exhigh", []int{30280, 30232, 30216}},
		{"lossless", []int{30280, 30232, 30216}},
		{"hires", []int{30280, 30232, 30216}},
	}

	for _, c := range cases {
		got := bilibiliLevelAudioIDs(c.level)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("bilibiliLevelAudioIDs(%q) = %v, want %v", c.level, got, c.want)
		}
	}
}

func TestBilibiliLevelAudioIDsNormalizesInput(t *testing.T) {
	if got := bilibiliLevelAudioIDs("  HiRes "); !reflect.DeepEqual(got, []int{30280, 30232, 30216}) {
		t.Fatalf("bilibiliLevelAudioIDs should be case-insensitive and trim spaces, got %v", got)
	}
}

func TestBilibiliLevelAudioIDsInvalidLevelFallsBackToDefault(t *testing.T) {
	for _, level := range []string{"", "   ", "flac", "192k", "unknown"} {
		if got := bilibiliLevelAudioIDs(level); got != nil {
			t.Fatalf("bilibiliLevelAudioIDs(%q) = %v, want nil (default highest-ID logic)", level, got)
		}
	}
}
