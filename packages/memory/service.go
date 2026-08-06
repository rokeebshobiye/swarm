package memory

import (
	"context"
	"errors"
	"strings"
	"time"

	"swarm/internal/platform/id"
)

var ErrInvalidMemory = errors.New("invalid memory")

type Service struct {
	store    Store
	embedder Embedder
}

func NewService(store Store, embedder Embedder) *Service {
	return &Service{store: store, embedder: embedder}
}

func (s *Service) Put(ctx context.Context, request PutRequest) (Record, error) {
	if strings.TrimSpace(request.ProjectID) == "" {
		return Record{}, errors.Join(ErrInvalidMemory, errors.New("project_id is required"))
	}
	if strings.TrimSpace(request.Content) == "" {
		return Record{}, errors.Join(ErrInvalidMemory, errors.New("content is required"))
	}
	if request.Scope == "" {
		request.Scope = ScopeProject
	}
	if request.Type == "" {
		request.Type = TypeTaskSummary
	}

	embeddings, err := s.embedder.Embed(ctx, []string{request.Content})
	if err != nil {
		return Record{}, err
	}

	now := time.Now().UTC()
	record := Record{
		ID:           id.New("mem"),
		ProjectID:    request.ProjectID,
		RepositoryID: request.RepositoryID,
		WorkflowID:   request.WorkflowID,
		Agent:        request.Agent,
		Scope:        request.Scope,
		Type:         request.Type,
		Content:      request.Content,
		Metadata:     request.Metadata,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if len(embeddings) > 0 {
		record.Embedding = embeddings[0]
	}

	return s.store.Put(ctx, record)
}

func (s *Service) Search(ctx context.Context, request SearchRequest) ([]SearchResult, error) {
	if request.Limit <= 0 {
		request.Limit = 10
	}
	if strings.TrimSpace(request.Query) != "" && len(request.QueryEmbedding) == 0 {
		embeddings, err := s.embedder.Embed(ctx, []string{request.Query})
		if err != nil {
			return nil, err
		}
		if len(embeddings) > 0 {
			request.QueryEmbedding = embeddings[0]
		}
	}
	return s.store.Search(ctx, request)
}
