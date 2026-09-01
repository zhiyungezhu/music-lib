package qianqian

import (
	"reflect"
	"testing"
)

func TestQianqianLevelRates(t *testing.T) {
	cases := []struct {
		level string
		want  []string
	}{
		{"standard", []string{"128", "3000", "320", "64"}},
		{"exhigh", []string{"320", "3000", "128", "64"}},
		{"lossless", []string{"3000", "320", "128", "64"}},
		{"hires", []string{"3000", "320", "128", "64"}},
	}

	for _, c := range cases {
		got := qianqianLevelRates(c.level)
		if !reflect.DeepEqual(got, c.want) {
			t.Fatalf("qianqianLevelRates(%q) = %v, want %v", c.level, got, c.want)
		}
	}
}

func TestQianqianLevelRatesNormalizesInput(t *testing.T) {
	if got := qianqianLevelRates("  ExHigh "); !reflect.DeepEqual(got, []string{"320", "3000", "128", "64"}) {
		t.Fatalf("qianqianLevelRates should be case-insensitive and trim spaces, got %v", got)
	}
}

func TestQianqianLevelRatesInvalidLevelFallsBackToDefault(t *testing.T) {
	for _, level := range []string{"", "   ", "3000", "flac", "unknown"} {
		if got := qianqianLevelRates(level); got != nil {
			t.Fatalf("qianqianLevelRates(%q) = %v, want nil (default order)", level, got)
		}
	}
}
