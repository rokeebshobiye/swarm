package postgresstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"swarm/packages/memory"
)

var ErrNotFound = errors.New("memory not found")

type Store struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() error {
	s.pool.Close()
	return nil
}

func (s *Store) Put(ctx context.Context, record memory.Record) (memory.Record, error) {
	metadata, err := json.Marshal(record.Metadata)
	if err != nil {
		return memory.Record{}, err
	}
	embedding, err := json.Marshal(record.Embedding)
	if err != nil {
		return memory.Record{}, err
	}

	_, err = s.pool.Exec(ctx, `
		INSERT INTO memories (id, project_id, repository_id, workflow_id, agent, scope, type, content, metadata, embedding, embedding_vector, created_at, updated_at)
		VALUES ($1, $2, nullif($3, ''), nullif($4, ''), nullif($5, ''), $6, $7, $8, $9, $10, $11::vector, $12, $13)
		ON CONFLICT (id) DO UPDATE
		SET project_id = EXCLUDED.project_id,
		    repository_id = EXCLUDED.repository_id,
		    workflow_id = EXCLUDED.workflow_id,
		    agent = EXCLUDED.agent,
		    scope = EXCLUDED.scope,
		    type = EXCLUDED.type,
		    content = EXCLUDED.content,
		    metadata = EXCLUDED.metadata,
		    embedding = EXCLUDED.embedding,
		    embedding_vector = EXCLUDED.embedding_vector,
		    updated_at = EXCLUDED.updated_at
	`, record.ID, record.ProjectID, record.RepositoryID, record.WorkflowID, record.Agent, string(record.Scope), string(record.Type), record.Content, metadata, embedding, VectorLiteral(record.Embedding), record.CreatedAt, record.UpdatedAt)
	return record, err
}

func (s *Store) Get(ctx context.Context, id string) (memory.Record, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, project_id, repository_id, workflow_id, agent, scope, type, content, metadata, embedding, created_at, updated_at
		FROM memories
		WHERE id = $1
	`, id)
	return scanRecord(row)
}

func (s *Store) Search(ctx context.Context, request memory.SearchRequest) ([]memory.SearchResult, error) {
	if len(request.QueryEmbedding) > 0 {
		return s.searchVector(ctx, request)
	}
	return s.searchLexical(ctx, request)
}

func (s *Store) searchVector(ctx context.Context, request memory.SearchRequest) ([]memory.SearchResult, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, project_id, repository_id, workflow_id, agent, scope, type, content, metadata, embedding, created_at, updated_at,
		       1 - (embedding_vector <=> $5::vector) AS score
		FROM memories
		WHERE project_id = $1
		  AND ($2 = '' OR repository_id = $2)
		  AND ($3 = '' OR scope = $3)
		  AND embedding_vector IS NOT NULL
		ORDER BY embedding_vector <=> $5::vector ASC
		LIMIT $4
	`, request.ProjectID, request.RepositoryID, string(request.Scope), request.Limit, VectorLiteral(request.QueryEmbedding))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSearchResults(rows)
}

func (s *Store) searchLexical(ctx context.Context, request memory.SearchRequest) ([]memory.SearchResult, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, project_id, repository_id, workflow_id, agent, scope, type, content, metadata, embedding, created_at, updated_at,
		       CASE WHEN $4 = '' THEN 1 ELSE 0.5 END AS score
		FROM memories
		WHERE project_id = $1
		  AND ($2 = '' OR repository_id = $2)
		  AND ($3 = '' OR scope = $3)
		  AND ($4 = '' OR content ILIKE '%' || $4 || '%')
		ORDER BY created_at DESC
		LIMIT $5
	`, request.ProjectID, request.RepositoryID, string(request.Scope), request.Query, request.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSearchResults(rows)
}

type recordScanner interface {
	Scan(dest ...any) error
}

func scanRecord(row recordScanner) (memory.Record, error) {
	var record memory.Record
	var repositoryID, workflowID, agent *string
	var scope, recordType string
	var metadata []byte
	var embedding []byte
	if err := row.Scan(&record.ID, &record.ProjectID, &repositoryID, &workflowID, &agent, &scope, &recordType, &record.Content, &metadata, &embedding, &record.CreatedAt, &record.UpdatedAt); err != nil {
		if err == pgx.ErrNoRows {
			return memory.Record{}, ErrNotFound
		}
		return memory.Record{}, err
	}
	if repositoryID != nil {
		record.RepositoryID = *repositoryID
	}
	if workflowID != nil {
		record.WorkflowID = *workflowID
	}
	if agent != nil {
		record.Agent = *agent
	}
	record.Scope = memory.Scope(scope)
	record.Type = memory.Type(recordType)
	if len(metadata) > 0 {
		if err := json.Unmarshal(metadata, &record.Metadata); err != nil {
			return memory.Record{}, err
		}
	}
	if len(embedding) > 0 {
		if err := json.Unmarshal(embedding, &record.Embedding); err != nil {
			return memory.Record{}, err
		}
	}
	return record, nil
}

func scanSearchResults(rows pgx.Rows) ([]memory.SearchResult, error) {
	results := make([]memory.SearchResult, 0)
	for rows.Next() {
		var score float64
		record, err := scanRecordWithScore(rows, &score)
		if err != nil {
			return nil, err
		}
		results = append(results, memory.SearchResult{Record: record, Score: score})
	}
	return results, rows.Err()
}

func scanRecordWithScore(row recordScanner, score *float64) (memory.Record, error) {
	var record memory.Record
	var repositoryID, workflowID, agent *string
	var scope, recordType string
	var metadata []byte
	var embedding []byte
	if err := row.Scan(&record.ID, &record.ProjectID, &repositoryID, &workflowID, &agent, &scope, &recordType, &record.Content, &metadata, &embedding, &record.CreatedAt, &record.UpdatedAt, score); err != nil {
		return memory.Record{}, err
	}
	if repositoryID != nil {
		record.RepositoryID = *repositoryID
	}
	if workflowID != nil {
		record.WorkflowID = *workflowID
	}
	if agent != nil {
		record.Agent = *agent
	}
	record.Scope = memory.Scope(scope)
	record.Type = memory.Type(recordType)
	if len(metadata) > 0 {
		if err := json.Unmarshal(metadata, &record.Metadata); err != nil {
			return memory.Record{}, err
		}
	}
	if len(embedding) > 0 {
		if err := json.Unmarshal(embedding, &record.Embedding); err != nil {
			return memory.Record{}, err
		}
	}
	return record, nil
}

func VectorLiteral(vector []float32) string {
	if len(vector) == 0 {
		return "[]"
	}
	parts := make([]string, 0, len(vector))
	for _, value := range vector {
		parts = append(parts, strconv.FormatFloat(float64(value), 'f', -1, 32))
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func RequiredDimensionError(expected int, actual int) error {
	return fmt.Errorf("memory embedding dimension mismatch: expected %d, got %d", expected, actual)
}
