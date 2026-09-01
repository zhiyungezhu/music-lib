package kugou

import (
	"reflect"
	"testing"

	"github.com/guohuiyuan/music-lib/model"
)

func TestKugouLevelHashOrder(t *testing.T) {
	cases := []struct {
		level string
		first string
		second string
	}{
		{"standard", "ogg_128_hash", "file_hash"},
		{"exhigh", "hq_hash", "ogg_320_hash"},
		{"lossless", "sq_hash", "hash"},
		{"hires", "res_hash", "sq_hash"},
	}

	allKeys := []string{"hash", "sq_hash", "hq_hash", "res_hash", "ogg_320_hash", "file_hash", "ogg_128_hash"}
	for _, c := range cases {
		got := kugouLevelHashOrder(c.level)
		if got == nil {
			t.Fatalf("kugouLevelHashOrder(%q) = nil, want an ordered key list", c.level)
		}
		if got[0] != c.first || got[1] != c.second {
			t.Fatalf("kugouLevelHashOrder(%q) starts with %v, want first two %q, %q", c.level, got[:2], c.first, c.second)
		}
		if !reflect.DeepEqual(got, dedupeKeys(got)) {
			t.Fatalf("kugouLevelHashOrder(%q) contains duplicate keys: %v", c.level, got)
		}
		for _, key := range allKeys {
			if !containsString(got, key) {
				t.Fatalf("kugouLevelHashOrder(%q) misses key %q", c.level, key)
			}
		}
	}
}

func TestKugouLevelHashOrderInvalidLevel(t *testing.T) {
	for _, level := range []string{"", "   ", "flac", "sq", "unknown"} {
		if got := kugouLevelHashOrder(level); got != nil {
			t.Fatalf("kugouLevelHashOrder(%q) = %v, want nil (default order)", level, got)
		}
	}
}

func TestCollectCandidateHashesWithLevel(t *testing.T) {
	baseExtra := map[string]string{
		"hash":         "a-hash",
		"sq_hash":      "sq-hash",
		"hq_hash":      "hq-hash",
		"res_hash":     "res-hash",
		"ogg_320_hash": "ogg320-hash",
		"file_hash":    "file-hash",
		"ogg_128_hash": "ogg128-hash",
	}

	// 无 level：保持原有顺序
	wantDefault := []string{"a-hash", "sq-hash", "hq-hash", "res-hash", "ogg320-hash", "file-hash", "ogg128-hash", "id-hash"}
	got := collectCandidateHashes(&model.Song{ID: "id-hash", Extra: baseExtra})
	if !reflect.DeepEqual(got, wantDefault) {
		t.Fatalf("collectCandidateHashes without level = %v, want %v", got, wantDefault)
	}

	// 非法 level：与无 level 一致（向后兼容）
	got = collectCandidateHashes(&model.Song{ID: "id-hash", Extra: withKugouLevel(baseExtra, "flac")})
	if !reflect.DeepEqual(got, wantDefault) {
		t.Fatalf("collectCandidateHashes with invalid level = %v, want %v", got, wantDefault)
	}

	// standard: ogg_128 → file → hash → ...
	got = collectCandidateHashes(&model.Song{ID: "id-hash", Extra: withKugouLevel(baseExtra, "standard")})
	if len(got) < 3 || got[0] != "ogg128-hash" || got[1] != "file-hash" || got[2] != "a-hash" {
		t.Fatalf("collectCandidateHashes with standard level should prefer ogg_128/file/hash, got %v", got)
	}

	// exhigh: hq → ogg_320 → hash
	got = collectCandidateHashes(&model.Song{ID: "id-hash", Extra: withKugouLevel(baseExtra, "exhigh")})
	if len(got) < 3 || got[0] != "hq-hash" || got[1] != "ogg320-hash" || got[2] != "a-hash" {
		t.Fatalf("collectCandidateHashes with exhigh level should prefer hq/ogg_320/hash, got %v", got)
	}

	// lossless: sq → hash
	got = collectCandidateHashes(&model.Song{ID: "id-hash", Extra: withKugouLevel(baseExtra, "lossless")})
	if len(got) < 2 || got[0] != "sq-hash" || got[1] != "a-hash" {
		t.Fatalf("collectCandidateHashes with lossless level should prefer sq, got %v", got)
	}

	// hires（大小写不敏感）: res → sq → hash
	got = collectCandidateHashes(&model.Song{ID: "id-hash", Extra: withKugouLevel(baseExtra, "HIRES")})
	if len(got) < 3 || got[0] != "res-hash" || got[1] != "sq-hash" || got[2] != "a-hash" {
		t.Fatalf("collectCandidateHashes with hires level should prefer res/sq/hash, got %v", got)
	}
}

func TestCollectCandidateHashesFallbackToSongID(t *testing.T) {
	got := collectCandidateHashes(&model.Song{ID: "only-id-hash"})
	if len(got) != 1 || got[0] != "only-id-hash" {
		t.Fatalf("collectCandidateHashes should fall back to song ID, got %v", got)
	}
}

func withKugouLevel(extra map[string]string, level string) map[string]string {
	withLevel := make(map[string]string, len(extra)+1)
	for k, v := range extra {
		withLevel[k] = v
	}
	withLevel["level"] = level
	return withLevel
}

func dedupeKeys(keys []string) []string {
	seen := make(map[string]struct{}, len(keys))
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}
	return out
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
