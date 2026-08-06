package memory_test

import (
	"context"
	"testing"

	"swarm/packages/memory"
	"swarm/packages/memory/deterministic"
	"swarm/packages/memory/memorystore"
)

func TestServicePutAndSearch(t *testing.T) {
	service := memory.NewService(memorystore.New(), deterministic.Embedder{})

	record, err := service.Put(context.Background(), memory.PutRequest{
		ProjectID: "proj_test",
		Scope:     memory.ScopeProject,
		Type:      memory.TypeArchitectureDecision,
		Content:   "Use a modular monolith before extracting microservices.",
	})
	if err != nil {
		t.Fatalf("put memory: %v", err)
	}
	if record.ID == "" {
		t.Fatal("memory id is empty")
	}
	if len(record.Embedding) == 0 {
		t.Fatal("memory embedding is empty")
	}

	results, err := service.Search(context.Background(), memory.SearchRequest{
		ProjectID: "proj_test",
		Query:     "modular monolith",
		Limit:     5,
	})
	if err != nil {
		t.Fatalf("search memory: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("result count = %d, want 1", len(results))
	}
}

func TestServiceEmbedsSearchQuery(t *testing.T) {
	store := &capturingStore{}
	service := memory.NewService(store, deterministic.Embedder{})

	_, err := service.Search(context.Background(), memory.SearchRequest{
		ProjectID: "proj_test",
		Query:     "modular monolith",
	})
	if err != nil {
		t.Fatalf("search memory: %v", err)
	}
	if len(store.request.QueryEmbedding) == 0 {
		t.Fatal("query embedding is empty")
	}
}

type capturingStore struct {
	request memory.SearchRequest
}

func (s *capturingStore) Put(_ context.Context, record memory.Record) (memory.Record, error) {
	return record, nil
}

func (s *capturingStore) Get(context.Context, string) (memory.Record, error) {
	return memory.Record{}, nil
}

func (s *capturingStore) Search(_ context.Context, request memory.SearchRequest) ([]memory.SearchResult, error) {
	s.request = request
	return nil, nil
}
