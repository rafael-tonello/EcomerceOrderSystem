package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"orders-service/internal/application/bootstrap"
	"orders-service/internal/config"
)

func main() {
	cfg := config.Load()
	app, err := bootstrap.New(cfg)
	if err != nil {
		log.Printf("failed to bootstrap application: %v", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("starting orders api on port %s", cfg.AppPort)
	if err := app.Run(ctx); err != nil {
		log.Printf("application stopped with error: %v", err)
		os.Exit(1)
	}
}
