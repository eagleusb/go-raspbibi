package utility

import "testing"

func TestHasExtension(t *testing.T) {
	allowed := []string{".mkv", ".mp4"}
	for _, tt := range []struct {
		ext      string
		expected bool
	}{
		{".mkv", true},
		{".mp4", true},
		{".MKV", false}, // matching is case-sensitive by design
		{"mkv", false},
		{"", false},
		{".avi", false},
		{".mp4.part", false},
	} {
		t.Run(tt.ext, func(t *testing.T) {
			if got := HasExtension(tt.ext, allowed); got != tt.expected {
				t.Errorf("HasExtension(%q, allowed) = %v, want %v", tt.ext, got, tt.expected)
			}
		})
	}
}

func TestHasExtensionEmptyList(t *testing.T) {
	if HasExtension(".mkv", nil) {
		t.Error("HasExtension with no allowed extensions must return false")
	}
}

func TestMatchAny(t *testing.T) {
	patterns := []Pattern{
		NewPattern(`(?i).*S[0-9][0-9].*`),
		NewPattern(`(?i)^unsorted`),
	}
	for _, tt := range []struct {
		name     string
		expected bool
	}{
		{"Show.S01.Complete", true},
		{"show s02 finale", true}, // case-insensitive
		{"unsorted.download", true},
		{"Unsorted.Download", true},
		{"movie.2024.1080p", false},
		{"", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := MatchAny(tt.name, patterns); got != tt.expected {
				t.Errorf("MatchAny(%q, patterns) = %v, want %v", tt.name, got, tt.expected)
			}
		})
	}
}

func TestMatchAnyEmptyPatterns(t *testing.T) {
	if MatchAny("anything", nil) {
		t.Error("MatchAny with no patterns must return false")
	}
}
