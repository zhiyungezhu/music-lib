package qq

import (
	"reflect"
	"testing"
)

func TestQQLevelStartPrefix(t *testing.T) {
	cases := []struct {
		level string
		want  string
	}{
		{"standard", "M500"},
		{"exhigh", "M800"},
		{"lossless", "F000"},
		{"hires", "RS01"},
		{"atmos", "Q000"},
		{"atmos_plus", "Q001"},
		{"master", "AI00"},
		{"", ""},
		{"  LossLess ", "F000"},
		{"  ATMOS_PLUS ", "Q001"},
		{"flac", ""},
		{"unknown", ""},
	}

	for _, c := range cases {
		if got := qqLevelStartPrefix(c.level); got != c.want {
			t.Fatalf("qqLevelStartPrefix(%q) = %q, want %q", c.level, got, c.want)
		}
	}
}

func TestMoveQualityToFrontVIPPrefixes(t *testing.T) {
	prefixes := []string{"AI00", "Q001", "Q000", "RS01", "F000", "O801", "M800", "M500"}
	exts := []string{"flac", "flac", "flac", "flac", "flac", "ogg", "mp3", "mp3"}

	gotPrefixes, gotExts := moveQualityToFront(prefixes, exts, "M800")
	wantPrefixes := []string{"M800", "AI00", "Q001", "Q000", "RS01", "F000", "O801", "M500"}
	wantExts := []string{"mp3", "flac", "flac", "flac", "flac", "flac", "ogg", "mp3"}

	if !reflect.DeepEqual(gotPrefixes, wantPrefixes) {
		t.Fatalf("moveQualityToFront prefixes = %v, want %v", gotPrefixes, wantPrefixes)
	}
	if !reflect.DeepEqual(gotExts, wantExts) {
		t.Fatalf("moveQualityToFront exts = %v, want %v", gotExts, wantExts)
	}
}

func TestMoveQualityToFrontKeepsOriginalOrderForRest(t *testing.T) {
	prefixes := []string{"AI00", "Q001", "Q000", "RS01", "F000", "O801", "M800", "M500"}
	exts := []string{"flac", "flac", "flac", "flac", "flac", "ogg", "mp3", "mp3"}

	// standard: M500 提前，其余保持从高到低
	gotPrefixes, gotExts := moveQualityToFront(prefixes, exts, "M500")
	wantPrefixes := []string{"M500", "AI00", "Q001", "Q000", "RS01", "F000", "O801", "M800"}
	wantExts := []string{"mp3", "flac", "flac", "flac", "flac", "flac", "ogg", "mp3"}

	if !reflect.DeepEqual(gotPrefixes, wantPrefixes) {
		t.Fatalf("moveQualityToFront prefixes = %v, want %v", gotPrefixes, wantPrefixes)
	}
	if !reflect.DeepEqual(gotExts, wantExts) {
		t.Fatalf("moveQualityToFront exts = %v, want %v", gotExts, wantExts)
	}

	// hires: RS01 提前（Hi-Res 与母带、全景声是不同档位）
	gotPrefixes, gotExts = moveQualityToFront(prefixes, exts, "RS01")
	wantPrefixes = []string{"RS01", "AI00", "Q001", "Q000", "F000", "O801", "M800", "M500"}
	wantExts = []string{"flac", "flac", "flac", "flac", "flac", "ogg", "mp3", "mp3"}

	if !reflect.DeepEqual(gotPrefixes, wantPrefixes) {
		t.Fatalf("moveQualityToFront(RS01) prefixes = %v, want %v", gotPrefixes, wantPrefixes)
	}
	if !reflect.DeepEqual(gotExts, wantExts) {
		t.Fatalf("moveQualityToFront(RS01) exts = %v, want %v", gotExts, wantExts)
	}
}

func TestMoveQualityToFrontNoopCases(t *testing.T) {
	prefixes := []string{"M800", "M500"}
	exts := []string{"mp3", "mp3"}

	// 目标已是最前：原样返回
	gotPrefixes, gotExts := moveQualityToFront(prefixes, exts, "M800")
	if !reflect.DeepEqual(gotPrefixes, prefixes) || !reflect.DeepEqual(gotExts, exts) {
		t.Fatalf("moveQualityToFront should return input untouched when target is first, got %v / %v", gotPrefixes, gotExts)
	}

	// 目标不在梯子中（非 VIP 指定 lossless/hires）：原样返回
	gotPrefixes, gotExts = moveQualityToFront(prefixes, exts, "F000")
	if !reflect.DeepEqual(gotPrefixes, prefixes) || !reflect.DeepEqual(gotExts, exts) {
		t.Fatalf("moveQualityToFront should return input untouched when target is missing, got %v / %v", gotPrefixes, gotExts)
	}
}
