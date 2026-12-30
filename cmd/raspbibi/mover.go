package main

import (
	"fmt"

	"github.com/eagleusb/go-raspbibi/internal/mover"
	"github.com/spf13/cobra"
)

func newMoverCmd(settings *config) *cobra.Command {
	src := settings.Mover.Src
	dst := settings.Mover.Dst
	algo := settings.Mover.Algo
	dryRun := settings.Mover.DryRun

	cmd := &cobra.Command{
		Use:   "mover",
		Short: "Recursively sanitize and move movie files to a destination directory",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if src == "" || dst == "" {
				return fmt.Errorf("--src and --dst are required")
			}
			if algo != "sampling" && algo != "full" {
				return fmt.Errorf("invalid algo %q, must be 'sampling' or 'full'", algo)
			}

			return mover.Run(cmd.Context(), mover.Config{
				Src:    src,
				Dst:    dst,
				Algo:   algo,
				DryRun: dryRun,
			})
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&src, "src", src, "Source directory")
	flags.StringVar(&dst, "dst", dst, "Destination directory")
	flags.StringVar(&algo, "algo", algo, "Checksum algorithm: sampling (default) or full")
	flags.BoolVar(&dryRun, "dry-run", dryRun, "Show what would happen without actually moving files")
	return cmd
}
