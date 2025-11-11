package link_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/metro771/linkhub/internal/domain"
	"github.com/metro771/linkhub/internal/usecase/link"
)

type repo struct {
	db map[string]*domain.Link
}

func (r *repo) Save(ctx context.Context, link *domain.Link) error {
	if link == nil {
		return errors.New("empty link")
	}
	r.db[link.Code] = link
	return nil
}

func (r *repo) FindByCode(ctx context.Context, code string) (*domain.Link, error) {
	link, ok := r.db[code]
	if !ok {
		return nil, errors.New("link not found in db")
	}
	return link, nil
}

func (r *repo) DeleteExpired(ctx context.Context) error {
	return nil
}

type cache struct {
	db map[string]string
}

func (c *cache) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	c.db[key] = value
	return nil
}

func (c *cache) Get(ctx context.Context, key string) (string, error) {
	value, ok := c.db[key]
	if !ok {
		return "", errors.New("not found in cache")
	}
	return value, nil
}
func (c *cache) Close() error {
	return nil
}

func Test_Create(t *testing.T) {
	repo := repo{db: make(map[string]*domain.Link)}
	cache := cache{db: make(map[string]string)}
	svc := link.NewLinkService(&repo, &cache)

	ctx := context.Background()

	exp := time.Now().Add(time.Hour * 24)
	_, err := svc.Create(ctx, "test_url", &exp)
	if err != nil {
		t.Fatalf("creating error:%v", err)
	}
}

func Test_GetByCode(t *testing.T) {
	repo := repo{db: make(map[string]*domain.Link)}
	repo.db["test_code"] = &domain.Link{
		ID:         000,
		Code:       "test_code",
		URL:        "test_link",
		Created_at: time.Now(),
		Expires_at: nil,
	}
	cache := cache{db: make(map[string]string)}
	cache.db["test_code"] = "test_link"

	svc := link.NewLinkService(&repo, &cache)

	ctx := context.Background()

	got, err := svc.GetByCode(ctx, "test_code")
	if err != nil {
		t.Fatalf("getByCode error:%v", err)
	}
	if got.URL != "test_link" {
		t.Fatalf("excepted 'test_link',got %s", got.URL)
	}
}
