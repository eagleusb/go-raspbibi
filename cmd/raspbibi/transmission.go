package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/eagleusb/go-raspbibi/internal/transmission"
	"github.com/spf13/cobra"
)

func newRouteCmd(settings *config) *cobra.Command {
	dryRun := settings.Route.DryRun
	timeout := time.Duration(settings.Route.Timeout)

	cmd := &cobra.Command{
		Use:   "route",
		Short: "Classify and relocate a newly added Transmission torrent",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if timeout <= 0 {
				return fmt.Errorf("--timeout must be greater than 0")
			}
			client, err := newTransmissionClient()
			if err != nil {
				return fmt.Errorf("route: %w", err)
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()
			err = transmission.Run(ctx, transmission.Torrent{
				Name: os.Getenv("TR_TORRENT_NAME"),
				Hash: os.Getenv("TR_TORRENT_HASH"),
				Dir:  os.Getenv("TR_TORRENT_DIR"),
			}, client, dryRun, cmd.OutOrStdout())
			if err != nil {
				return fmt.Errorf("route: %w", err)
			}
			return nil
		},
	}

	flags := cmd.Flags()
	flags.BoolVar(&dryRun, "dry-run", dryRun, "Show the matched destination using a read-only RPC request")
	flags.DurationVar(&timeout, "timeout", timeout, "Maximum RPC request duration")
	return cmd
}

func newPruneCmd(settings *config) *cobra.Command {
	dryRun := settings.Prune.DryRun
	timeout := time.Duration(settings.Prune.Timeout)

	cmd := &cobra.Command{
		Use:   "prune",
		Short: "Remove completed Transmission torrents after 10 days of seeding",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if timeout <= 0 {
				return fmt.Errorf("--timeout must be greater than 0")
			}
			client, err := newTransmissionClient()
			if err != nil {
				return fmt.Errorf("prune: %w", err)
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()
			if err := transmission.Prune(ctx, client, dryRun, cmd.OutOrStdout()); err != nil {
				return fmt.Errorf("prune: %w", err)
			}
			return nil
		},
	}

	flags := cmd.Flags()
	flags.BoolVar(&dryRun, "dry-run", dryRun, "List expired torrents without removing them")
	flags.DurationVar(&timeout, "timeout", timeout, "Maximum duration of the pruning RPC calls")
	return cmd
}

func newTransmissionClient() (transmission.Client, error) {
	return transmission.NewClient(
		os.Getenv("TRANSMISSION_RPC_URL"),
		os.Getenv("TRANSMISSION_RPC_USERNAME"),
		os.Getenv("TRANSMISSION_RPC_PASSWORD"),
	)
}
