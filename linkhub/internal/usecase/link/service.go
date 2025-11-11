package link

import (
	"context"
	"log"
	"log/slog"
	"time"

	"github.com/metro771/linkhub/internal/domain"
	"github.com/metro771/linkhub/pkg/gencode"
)

type Service interface {
	Create(ctx context.Context, url string, expiredAt *time.Time) (*domain.Link, error)
	GetByCode(ctx context.Context, code string) (*domain.Link, error)
}

type linkService struct {
	repo  Repository
	cache Cache
}

func NewLinkService(repo Repository, cache Cache) Service { //возвращаем интерфейс ,для гибкости в дальнейшем
	return &linkService{
		repo:  repo,
		cache: cache,
	}
}

func (s *linkService) Create(ctx context.Context, url string, expiredAt *time.Time) (*domain.Link, error) {
	if url == "" {
		return nil, domain.ErrInvalidLink
	}

	link := &domain.Link{
		URL:        url,
		Code:       gencode.Generate(7),
		Created_at: time.Now().UTC(),
		Expires_at: expiredAt,
	}

	if err := s.repo.Save(ctx, link); err != nil {
		slog.Error("usecase service Create error:", "error", err)
		return nil, err
	}

	if err := s.cache.Set(ctx, link.Code, link.URL, time.Minute*2); err != nil {
		log.Printf("cache set failed: %v", err)
	}

	return link, nil
}

func (s *linkService) GetByCode(ctx context.Context, code string) (*domain.Link, error) {
	if code == "" {
		return nil, domain.ErrInvalidLink
	}
	//trying in cache
	if s.cache != nil {
		if cachLink, err := s.cache.Get(ctx, code); err == nil {
			return &domain.Link{Code: code, URL: cachLink}, nil
		}

	}
	//trying in postgres
	link, err := s.repo.FindByCode(ctx, code)
	if err != nil {
		log.Printf("postgres FindByCode error:%v", err)
		return nil, err
	}

	if link.IsExpired() {
		return nil, domain.ErrLinkExpired
	}

	//putting into cache
	if err := s.cache.Set(ctx, code, link.URL, 24*time.Hour); err != nil {
		log.Println("REDIS SET ERROR:", err)
	}

	return link, nil
}
