package fivesing

import "testing"

func TestNormalizeDownloadLevelFivesing(t *testing.T) {
	// 5sing 为单档平台：所有合法档位均退化映射到同一取流路径，
	// normalizeDownloadLevel 仅用于契约统一（档位规范化）。
	valid := []string{"standard", "exhigh", "lossless", "hires"}
	for _, level := range valid {
		if got := normalizeDownloadLevel(level); got != level {
			t.Fatalf("normalizeDownloadLevel(%q) = %q, want %q", level, got, level)
		}
	}

	// 大小写不敏感 + 忽略首尾空白
	if got := normalizeDownloadLevel("  LossLess "); got != "lossless" {
		t.Fatalf("normalizeDownloadLevel should be case-insensitive and trim spaces, got %q", got)
	}

	// 非法值一律视为空，走默认路径
	for _, level := range []string{"", "   ", "flac", "320", "unknown"} {
		if got := normalizeDownloadLevel(level); got != "" {
			t.Fatalf("normalizeDownloadLevel(%q) = %q, want empty string", level, got)
		}
	}
}
