package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/DementevVV/sshwatch/internal/ui"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ui.MustStart(ctx)
}
