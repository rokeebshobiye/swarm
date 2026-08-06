package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"swarm/internal/api"
	"swarm/internal/app"
	"swarm/internal/platform/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	application, err := app.New(ctx, cfg)
	if err != nil {
		log.Fatalf("initialize application: %v", err)
	}
	defer application.Close()

	server := &http.Server{
		Addr:              cfg.Port,
		Handler:           api.NewServer(application).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	if cfg.RunEmbeddedWorker {
		go func() {
			if err := application.Worker.Run(ctx); err != nil {
				application.Logger.Error("worker stopped", "error", err)
			}
		}()
		go func() {
			if err := application.Scheduler.Run(ctx); err != nil {
				application.Logger.Error("scheduler stopped", "error", err)
			}
		}()
	}

	go func() {
		log.Printf("api service listening on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("api service failed: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}
