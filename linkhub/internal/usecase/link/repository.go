package link

import (
	"context"
	"time"

	"github.com/metro771/linkhub/internal/domain"
)

type Repository interface {
	Save(ctx context.Context, link *domain.Link) error
	FindByCode(ctx context.Context, code string) (*domain.Link, error)
	DeleteExpired(ctx context.Context) error
}

type Cache interface {
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Close() error
}
