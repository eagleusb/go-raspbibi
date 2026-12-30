// raspbibi automates routine maintenance on a Raspberry Pi media server.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := loadConfig(configPath)
	if err != nil {
		return fmt.Errorf("configuration: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	exited := make(chan struct{})
	watcherDone := make(chan struct{})
	go func() {
		defer close(watcherDone)
		select {
		case <-ctx.Done():
			fmt.Fprintln(os.Stderr, "\nInterrupted. Stopping after current operation completes...")
		case <-exited:
		}
	}()
	defer func() {
		close(exited)
		<-watcherDone
		stop()
	}()

	rootCmd := newRootCmd(&cfg)
	if args := resolveArgs(os.Args[1:], os.Getenv); args != nil {
		rootCmd.SetArgs(args)
	}
	return rootCmd.ExecuteContext(ctx)
}

func newRootCmd(cfg *config) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:           "raspbibi",
		Short:         "Automate routine maintenance on a Raspberry Pi media server",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	rootCmd.AddCommand(
		newChownCmd(cfg),
		newMoverCmd(cfg),
		newPruneCmd(cfg),
		newRouteCmd(cfg),
		newSmartCmd(cfg),
	)
	return rootCmd
}

func resolveArgs(args []string, getenv func(string) string) []string {
	if len(args) == 0 && getenv("TR_APP_VERSION") != "" {
		return []string{"route"}
	}
	return nil
}
