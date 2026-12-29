package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/eagleusb/go-raspbibi/internal/smart"
)

func init() {
	features["smart"] = runSmart
}

func runSmart(ctx context.Context, settings config) {
	fs := flag.NewFlagSet("smart", flag.ExitOnError)
	timeout := fs.Duration("timeout", time.Duration(settings.Smart.Timeout), "Maximum SMART query duration per disk")
	fs.Parse(os.Args[1:])
	if fs.NArg() != 0 || *timeout <= 0 {
		fs.Usage()
		os.Exit(1)
	}
	if err := smart.Run(ctx, os.Stdout, settings.Smart.Devices, *timeout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
