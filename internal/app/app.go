package app

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	atlasagent "swarm/agents/atlas"
	forgeagent "swarm/agents/forge"
	hermesagent "swarm/agents/hermes"
	lunaagent "swarm/agents/luna"
	novaagent "swarm/agents/nova"
	sentinelagent "swarm/agents/sentinel"
	"swarm/internal/agents"
	"swarm/internal/domain"
	"swarm/internal/orion"
	"swarm/internal/platform/config"
	memqueue "swarm/internal/platform/queue"
	memstore "swarm/internal/platform/store"
	"swarm/internal/runtime"
)

type App struct {
	Store   domain.Store
	Queue   domain.Queue
	Orion   *orion.Service
	Worker  *runtime.Worker
	Logger  *slog.Logger
	closers []io.Closer
}

func New(ctx context.Context, cfg config.Config) (*App, error) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	store, storeCloser, err := buildStore(ctx, cfg)
	if err != nil {
		return nil, err
	}
	queue, queueCloser, err := buildQueue(ctx, cfg)
	if err != nil {
		if storeCloser != nil {
			_ = storeCloser.Close()
		}
		return nil, err
	}

	registry := agents.NewRegistry(
		atlasagent.Agent{},
		novaagent.Agent{},
		lunaagent.Agent{},
		sentinelagent.Agent{},
		forgeagent.Agent{},
		hermesagent.Agent{},
	)

	return &App{
		Store:   store,
		Queue:   queue,
		Orion:   orion.NewService(store, queue),
		Worker:  runtime.NewWorker(store, queue, registry, logger, "worker-local"),
		Logger:  logger,
		closers: compactClosers(storeCloser, queueCloser),
	}, nil
}

func (a *App) Close() error {
	var closeErr error
	for _, closer := range a.closers {
		if err := closer.Close(); err != nil && closeErr == nil {
			closeErr = err
		}
	}
	return closeErr
}

func buildStore(ctx context.Context, cfg config.Config) (domain.Store, io.Closer, error) {
	switch cfg.StoreDriver {
	case "memory":
		return memstore.NewMemoryStore(), nil, nil
	case "postgres":
		store, err := memstore.NewPostgresStore(ctx, cfg.DatabaseURL)
		if err != nil {
			return nil, nil, err
		}
		return store, storeCloser{store}, nil
	default:
		return nil, nil, fmt.Errorf("unsupported STORE_DRIVER %q", cfg.StoreDriver)
	}
}

func buildQueue(ctx context.Context, cfg config.Config) (domain.Queue, io.Closer, error) {
	switch cfg.QueueDriver {
	case "memory":
		return memqueue.NewMemoryQueue(100), nil, nil
	case "redis":
		queue, err := memqueue.NewRedisQueue(ctx, cfg.RedisURL)
		if err != nil {
			return nil, nil, err
		}
		return queue, queue, nil
	default:
		return nil, nil, fmt.Errorf("unsupported QUEUE_DRIVER %q", cfg.QueueDriver)
	}
}

func compactClosers(closers ...io.Closer) []io.Closer {
	compacted := make([]io.Closer, 0, len(closers))
	for _, closer := range closers {
		if closer != nil {
			compacted = append(compacted, closer)
		}
	}
	return compacted
}

type storeCloser struct {
	store *memstore.PostgresStore
}

func (c storeCloser) Close() error {
	c.store.Close()
	return nil
}
