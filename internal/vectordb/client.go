package vectordb

import "context"

type Point struct {
	ID       string
	Vector   []float32
	Metadata map[string]any
}

type SearchResult struct {
	ID       string
	Score    float32
	Metadata map[string]any
}

type Store interface {
	EnsureCollection(ctx context.Context) error
	Upsert(ctx context.Context, p Point) error
	Search(ctx context.Context, vector []float32, k int, filter map[string]any) ([]SearchResult, error)
	Delete(ctx context.Context, id string) error
}
