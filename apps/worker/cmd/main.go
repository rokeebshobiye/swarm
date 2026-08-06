package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"swarm/internal/app"
	"swarm/internal/platform/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	application, err := app.New(ctx, config.Load())
	if err != nil {
		log.Fatalf("initialize application: %v", err)
	}
	defer application.Close()

	log.Println("worker service starting")
	if err := application.Worker.Run(ctx); err != nil {
		log.Fatalf("worker service failed: %v", err)
	}
}
