// Package rules provides shared media classification and routing rules.
package rules

import (
	"path/filepath"
	"regexp"
	"strings"
)

// Rule matches a media or torrent name against a pattern and maps it to a destination.
// A nil Pattern represents a fallback rule evaluated by callers after pattern rules.
type Rule struct {
	Name        string
	Pattern     *regexp.Regexp
	Destination string
}

// FileKind classifies a file extension as a supported media type.
type FileKind uint8

const (
	// FileOther represents an unsupported file extension.
	FileOther FileKind = iota
	// FileVideo represents a supported video file extension.
	FileVideo
	// FileEbook represents a supported ebook file extension.
	FileEbook
)

// MovieRuleName is the canonical name of the movie routing rule.
const MovieRuleName = "movies"

// EbookRuleName is the canonical name of the ebook fallback routing rule.
const EbookRuleName = "ebooks"

// The first match wins. An empty destination keeps the torrent in place.
var defaultRules = [...]Rule{
	{
		Name:        "plus-belle-la-vie",
		Pattern:     regexp.MustCompile(`(?i)^Plus[.]belle[.]la[.]vie[.]encore[.]plus[.]belle[.]S03E[0-9]{3}([ ._-]|$)`),
		Destination: "/mnt/sdb/mylen/Plus.belle.la.vie.encore.plus.belle/s03",
	},
	{
		Name:        "series",
		Pattern:     regexp.MustCompile(`(?i)(^|[ ._-])(s[0-9]{1,2}(e[0-9]{1,3})?|[0-9]{1,2}x[0-9]{1,3})([ ._-]|$)`),
		Destination: "/mnt/sda/series",
	},
	{
		Name:        MovieRuleName,
		Pattern:     regexp.MustCompile(`(^|[ ._(])(19|20)[0-9]{2}([ ._)]|$)`),
		Destination: "/mnt/sdb/movies-hd",
	},
	{
		Name:        EbookRuleName,
		Destination: "/mnt/sda/ebooks",
	},
}

// DefaultRules returns a copy of the built-in ordered routing rules.
func DefaultRules() []Rule {
	out := make([]Rule, len(defaultRules))
	copy(out, defaultRules[:])
	return out
}

// Match returns the first rule whose pattern matches name.
func Match(rules []Rule, name string) (Rule, bool) {
	for _, rule := range rules {
		if rule.Pattern != nil && rule.Pattern.MatchString(name) {
			return rule, true
		}
	}
	return Rule{}, false
}

// ClassifyFile reports the supported media kind for filename based on its extension.
func ClassifyFile(filename string) FileKind {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".avi", ".flv", ".m2ts", ".m4v", ".mkv", ".mov", ".mp4", ".mpeg", ".mpg", ".webm", ".wmv":
		return FileVideo
	case ".epub", ".pdf", ".mobi", ".azw", ".azw3", ".fb2", ".djvu":
		return FileEbook
	default:
		return FileOther
	}
}
