package main

import (
	"fmt"
	"os/user"
	"strconv"
	"sync"

	"github.com/eagleusb/go-raspbibi/internal/chown"
	"github.com/spf13/cobra"
)

func newChownCmd(settings *config) *cobra.Command {
	path := settings.Chown.Path
	username := settings.Chown.User
	groupname := settings.Chown.Group
	dryRun := settings.Chown.DryRun

	cmd := &cobra.Command{
		Use:   "chown",
		Short: "Reconcile shared ownership and permissions on media directories",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if path == "" {
				return fmt.Errorf("--path is required")
			}

			uid, err := lookupChownUID(username)
			if err != nil {
				return err
			}

			g, err := user.LookupGroup(groupname)
			if err != nil {
				return err
			}
			gid, err := strconv.Atoi(g.Gid)
			if err != nil {
				return fmt.Errorf("invalid GID %q for group %s", g.Gid, groupname)
			}

			cfg := chown.Config{
				Path:   path,
				UID:    uid,
				GID:    gid,
				DryRun: dryRun,
			}
			if username == "jellyfin" {
				cfg.ResolvePartialUID = sync.OnceValues(func() (int, error) {
					return lookupChownUID("debian-transmission")
				})
			}

			return chown.Run(cmd.Context(), cfg)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&path, "path", path, "Target directory")
	flags.StringVar(&username, "user", username, "Owner username")
	flags.StringVar(&groupname, "group", groupname, "Shared group name")
	flags.BoolVar(&dryRun, "dry-run", dryRun, "Show what would happen without making changes")
	return cmd
}

func lookupChownUID(username string) (int, error) {
	u, err := user.Lookup(username)
	if err != nil {
		return 0, err
	}
	uid, err := strconv.Atoi(u.Uid)
	if err != nil {
		return 0, fmt.Errorf("invalid UID %q for user %s", u.Uid, username)
	}
	return uid, nil
}
