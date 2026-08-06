package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"swarm/internal/app"
)

func main() {
	application := app.New()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("worker service starting")
	if err := application.Worker.Run(ctx); err != nil {
		log.Fatalf("worker service failed: %v", err)
	}
}
