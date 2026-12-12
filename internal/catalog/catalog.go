package catalog

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("product not found")

// repository.go
type Repository interface {
	GetByID(ctx context.Context, id uuid.UUID) (Product, error)
}

type Product struct {
	ID          uuid.UUID
	Name        string
	Description *string
	Category    string
	Price       int64
	Stock       int64
	CreatedAt   time.Time
}
