package store

import "context"

type StoreTypes string

const (
	FileStore StoreTypes = "file"
	InMemory  StoreTypes = "in-memory"
)

type Store[T any] interface {
	Create(ctx context.Context, entity *T) error
	Read(ctx context.Context, id string) (*T, error)
	ReadAll(ctx context.Context) ([]T, error)
	Update(ctx context.Context, entity *T) error
	Delete(ctx context.Context, id string) error
}
