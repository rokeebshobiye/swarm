package app

import (
	"log/slog"
	"os"

	atlasagent "swarm/agents/atlas"
	forgeagent "swarm/agents/forge"
	hermesagent "swarm/agents/hermes"
	lunaagent "swarm/agents/luna"
	novaagent "swarm/agents/nova"
	sentinelagent "swarm/agents/sentinel"
	"swarm/internal/agents"
	"swarm/internal/orion"
	memqueue "swarm/internal/platform/queue"
	memstore "swarm/internal/platform/store"
	"swarm/internal/runtime"
)

type App struct {
	Store  *memstore.MemoryStore
	Queue  *memqueue.MemoryQueue
	Orion  *orion.Service
	Worker *runtime.Worker
	Logger *slog.Logger
}

func New() *App {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	store := memstore.NewMemoryStore()
	queue := memqueue.NewMemoryQueue(100)
	registry := agents.NewRegistry(
		atlasagent.Agent{},
		novaagent.Agent{},
		lunaagent.Agent{},
		sentinelagent.Agent{},
		forgeagent.Agent{},
		hermesagent.Agent{},
	)

	return &App{
		Store:  store,
		Queue:  queue,
		Orion:  orion.NewService(store, queue),
		Worker: runtime.NewWorker(store, queue, registry, logger, "worker-local"),
		Logger: logger,
	}
}
