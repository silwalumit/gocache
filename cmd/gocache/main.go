package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/silwalumit/gocache/internal/cache"
	"github.com/silwalumit/gocache/internal/config"
	"github.com/silwalumit/gocache/internal/server"
)

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	c := cache.New()
	c.StartCleaner(ctx, cfg.CleanupInterval)

	srv := server.New(fmt.Sprintf(":%d", cfg.Port), server.NewDispatcher(c))
	if cfg.Verbose {
		srv.SetLogger(server.NewLogger(log.Default()))
	}

	if err := srv.Start(ctx); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
