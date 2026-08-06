package memorystore

import (
	"context"
	"errors"
	"math"
	"sort"
	"strings"
	"sync"

	"swarm/packages/memory"
)

var ErrNotFound = errors.New("memory not found")

type Store struct {
	mu      sync.RWMutex
	records map[string]memory.Record
}

func New() *Store {
	return &Store{records: map[string]memory.Record{}}
}

func (s *Store) Put(_ context.Context, record memory.Record) (memory.Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records[record.ID] = record
	return record, nil
}

func (s *Store) Get(_ context.Context, id string) (memory.Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	record, ok := s.records[id]
	if !ok {
		return memory.Record{}, ErrNotFound
	}
	return record, nil
}

func (s *Store) Search(_ context.Context, request memory.SearchRequest) ([]memory.SearchResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	results := make([]memory.SearchResult, 0)
	for _, record := range s.records {
		if request.ProjectID != "" && record.ProjectID != request.ProjectID {
			continue
		}
		if request.RepositoryID != "" && record.RepositoryID != request.RepositoryID {
			continue
		}
		if request.Scope != "" && record.Scope != request.Scope {
			continue
		}

		score := lexicalScore(record.Content, request.Query)
		if score <= 0 {
			continue
		}
		results = append(results, memory.SearchResult{Record: record, Score: score})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})
	if request.Limit > 0 && len(results) > request.Limit {
		results = results[:request.Limit]
	}
	return results, nil
}

func lexicalScore(content string, query string) float64 {
	content = strings.ToLower(content)
	query = strings.ToLower(query)
	terms := strings.Fields(query)
	if len(terms) == 0 {
		return 1
	}
	matches := 0
	for _, term := range terms {
		if strings.Contains(content, term) {
			matches++
		}
	}
	return float64(matches) / math.Max(float64(len(terms)), 1)
}
