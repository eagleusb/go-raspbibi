package transmission

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

var torrentHash = regexp.MustCompile(`(?i)^[0-9a-f]{40}$`)

type Torrent struct {
	Name string
	Hash string
	Dir  string
}

// Run requests relocation of just the hook's torrent. It never renames torrent
// contents, stops/starts torrents, or uses the standalone filesystem mover.
func Run(ctx context.Context, torrent Torrent, client Client, dryRun bool, output io.Writer) error {
	return run(ctx, defaultRules[:], torrent, client, dryRun, output)
}

func run(ctx context.Context, rules []routeRule, torrent Torrent, client Client, dryRun bool, output io.Writer) error {
	if torrent.Name == "" {
		return fmt.Errorf("TR_TORRENT_NAME is required")
	}
	if !torrentHash.MatchString(torrent.Hash) {
		return fmt.Errorf("TR_TORRENT_HASH must be a 40-character hexadecimal info hash")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	rule, matched := matchRoute(rules, torrent.Name)
	if matched && rule.destination == "" {
		fmt.Fprintf(output, "Keeping %q in its existing download folder\n", torrent.Name)
		return nil
	}
	var ebookRule routeRule
	for _, candidate := range rules {
		if candidate.name == "ebooks" && candidate.pattern == nil {
			ebookRule = candidate
			break
		}
	}
	if !matched && ebookRule.name == "" {
		fmt.Fprintf(output, "Keeping %q in its existing download folder\n", torrent.Name)
		return nil
	}
	hasVideo, hasEbook, err := client.FileTypes(ctx, torrent.Hash)
	if err != nil {
		return fmt.Errorf("check torrent files: %w", err)
	}
	if !matched || !hasVideo {
		if hasVideo || !hasEbook || ebookRule.name == "" || ebookRule.destination == "" {
			fmt.Fprintf(output, "Keeping %q: no matching supported files\n", torrent.Name)
			return nil
		}
		rule = ebookRule
	}
	destination := filepath.Clean(rule.destination)
	if dryRun {
		fmt.Fprintf(output, "[DRY-RUN] Would request relocation of %q to %q (rule %q)\n", torrent.Name, destination, rule.name)
		return nil
	}
	if torrent.Dir != "" && filepath.Clean(torrent.Dir) == destination {
		// The hook reports the current data path, which may be an incomplete directory.
		downloadDir, err := client.DownloadDir(ctx, torrent.Hash)
		if err != nil {
			return fmt.Errorf("check torrent download directory: %w", err)
		}
		if filepath.Clean(downloadDir) == destination {
			fmt.Fprintf(output, "Keeping %q: already in %q\n", torrent.Name, destination)
			return nil
		}
	}
	info, err := os.Stat(destination)
	if err != nil {
		return fmt.Errorf("destination %q is unavailable: %w", destination, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("destination %q is not a directory", destination)
	}
	if err := client.Move(ctx, torrent.Hash, destination); err != nil {
		return err
	}
	fmt.Fprintf(output, "Requested relocation of %q to %q (rule %q)\n", torrent.Name, destination, rule.name)
	return nil
}
