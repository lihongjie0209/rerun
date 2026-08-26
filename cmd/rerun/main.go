package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/lihongjie0209/rerun/internal/cli"
)

// Set at build time via -ldflags.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(cli.Run(ctx, os.Args, os.Stdin, os.Stdout, os.Stderr, versionString()))
}

func versionString() string {
	if commit == "none" && date == "unknown" {
		return version
	}
	return version + " (" + commit + " " + date + ")"
}
