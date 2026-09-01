package jamendo

import (
	"reflect"
	"testing"
)

func TestJamendoLevelFormatOrder(t *testing.T) {
	cases := []struct {
		level string
		want  []string
	}{
		{"standard", []string{"mp3", "mp32", "mp33", "flac", "ogg"}},
		{"exhigh", []string{"mp33", "flac", "mp32", "mp3", "ogg"}},
		{"lossless", []string{"flac", "mp33", "mp32", "mp3", "ogg"}},
		{"hires", []string{"flac", "mp33", "mp32", "mp3", "ogg"}},
	}

	for _, c := range cases {
		got := jamendoLevelFormatOrder(c.level)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("jamendoLevelFormatOrder(%q) = %v, want %v", c.level, got, c.want)
		}
	}
}

func TestJamendoLevelFormatOrderInvalidLevelFallsBackToDefault(t *testing.T) {
	for _, level := range []string{"", "   ", "320", "wav", "unknown"} {
		if got := jamendoLevelFormatOrder(level); got != nil {
			t.Fatalf("jamendoLevelFormatOrder(%q) = %v, want nil (default order)", level, got)
		}
	}
}

func TestPickBestQualityInOrder(t *testing.T) {
	streams := map[string]string{
		"flac": "flac-url",
		"mp33": "mp33-url",
		"mp3":  "mp3-url",
		"ogg":  "ogg-url",
	}

	// standard 顺序应先命中 mp3（128k）
	url, ext := pickBestQualityInOrder(streams, jamendoLevelFormatOrder("standard"))
	if url != "mp3-url" || ext != "mp3" {
		t.Fatalf("pickBestQualityInOrder with standard level = %q/%q, want mp3-url/mp3", url, ext)
	}

	// lossless 顺序应先命中 flac
	url, ext = pickBestQualityInOrder(streams, jamendoLevelFormatOrder("lossless"))
	if url != "flac-url" || ext != "flac" {
		t.Fatalf("pickBestQualityInOrder with lossless level = %q/%q, want flac-url/flac", url, ext)
	}

	// 指定档缺失时按顺序降级到 mp33（ext 统一报告为 mp3）
	url, ext = pickBestQualityInOrder(map[string]string{"mp33": "mp33-url"}, jamendoLevelFormatOrder("standard"))
	if url != "mp33-url" || ext != "mp3" {
		t.Fatalf("pickBestQualityInOrder fallback = %q/%q, want mp33-url/mp3", url, ext)
	}
}

func TestPickBestQualityKeepsDefaultOrder(t *testing.T) {
	// 未指定档位时保持原有默认顺序（flac 优先）
	url, ext := pickBestQuality(map[string]string{"flac": "flac-url", "mp33": "mp33-url"})
	if url != "flac-url" || ext != "flac" {
		t.Fatalf("pickBestQuality default = %q/%q, want flac-url/flac", url, ext)
	}
}
