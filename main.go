// SPDX-License-Identifier: GPL-3.0-or-later
// Areon-CLI: offline Martian chronometry and planetary ephemeris.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"areon-cli/internal/cli"
)

func main() {
	os.Exit(execute())
}

func execute() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, time.Now)
}
