package utility

import "testing"

func TestReplaceCharacters(t *testing.T) {
	for _, tt := range []struct {
		name     string
		input    string
		expected string
	}{
		{"unchanged", "Movie.2024.1080p", "Movie.2024.1080p"},
		{"spaces to dots", "The Movie 2024 1080p", "The.Movie.2024.1080p"},
		{"parentheses removed", "Movie (2024)", "Movie.2024"},
		{"brackets removed", "[Group] Movie", "Group.Movie"},
		{"commas removed", "Movie, The", "Movie.The"},
		{"empty", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := ReplaceCharacters(tt.input); got != tt.expected {
				t.Errorf("ReplaceCharacters(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestFilterUnicode(t *testing.T) {
	for _, tt := range []struct {
		name     string
		input    string
		expected string
	}{
		{"keeps letters digits dots spaces hyphens", "Movie-2024.1080p Part 2", "Movie-2024.1080p Part 2"},
		{"drops underscores", "Movie_name", "Moviename"},
		{"drops punctuation but keeps spaces", ` !"#'$%&'()*+,:;<=>?@[]^_` + "`" + `{|}~/\ `, "  "},
		{"keeps accented letters", "Movi\u00e9.2024", "Movi\u00e9.2024"},
		{"drops emoji", "Movie\U0001F44D.2024", "Movie.2024"},
		{"drops combining marks", "Movi\u0301", "Movi"},
		{"empty", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := FilterUnicode(tt.input); got != tt.expected {
				t.Errorf("FilterUnicode(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

// TestSanitizationCollision documents that distinct source names can map to
// the same sanitized destination, which mover treats as an overwrite.
func TestSanitizationCollision(t *testing.T) {
	const want = "Movie.2024"
	for _, source := range []string{"Movie (2024)", "Movie 2024"} {
		if got := FilterUnicode(ReplaceCharacters(source)); got != want {
			t.Errorf("sanitized basename for %q = %q, want %q", source, got, want)
		}
	}
}
