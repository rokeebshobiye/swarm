package memory

import "context"

type Store interface {
	Put(context.Context, Record) (Record, error)
	Get(context.Context, string) (Record, error)
	Search(context.Context, SearchRequest) ([]SearchResult, error)
}

type Embedder interface {
	Embed(context.Context, []string) ([][]float32, error)
}
