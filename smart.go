package main

import (
	"fmt"
	"time"

	"github.com/eagleusb/go-raspbibi/internal/smart"
	"github.com/spf13/cobra"
)

func newSmartCmd(settings *config) *cobra.Command {
	timeout := time.Duration(settings.Smart.Timeout)

	cmd := &cobra.Command{
		Use:   "smart",
		Short: "Show SMART disk health overview for configured block devices",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if timeout <= 0 {
				return fmt.Errorf("--timeout must be greater than 0")
			}
			return smart.Run(cmd.Context(), cmd.OutOrStdout(), settings.Smart.Devices, timeout)
		},
	}

	cmd.Flags().DurationVar(&timeout, "timeout", timeout, "Maximum SMART query duration per disk")
	return cmd
}
