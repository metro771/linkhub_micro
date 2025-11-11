package postgres

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/metro771/linkhub/internal/domain"
)

type linkRepo struct {
	db *pgxpool.Pool
}

func NewLinkRepo(db *pgxpool.Pool) *linkRepo {
	return &linkRepo{
		db: db,
	}
}

func (r *linkRepo) Save(ctx context.Context, link *domain.Link) error {
	query := `INSERT INTO links(code,url,created_at,expires_at) 
		VALUES($1,$2,$3,$4)
		RETURNING id;`

	return r.db.QueryRow(ctx, query, link.Code, link.URL, link.Created_at, link.Expires_at).Scan(&link.ID)
}

func (r *linkRepo) FindByCode(ctx context.Context, code string) (*domain.Link, error) {
	var link domain.Link

	query := `SELECT id, code, url, created_at, expires_at 
              FROM links 
              WHERE code = $1;`

	err := r.db.QueryRow(ctx, query, code).Scan(
		&link.ID, &link.Code, &link.URL, &link.Created_at, &link.Expires_at,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		slog.Error("postgres error:", "error", pgx.ErrNoRows)
		return nil, domain.ErrLinkNotFound
	}

	if err != nil {
		slog.Error("postgres FindByCode error:", "error", err)
		return nil, err
	}

	return &link, nil
}

func (r *linkRepo) DeleteExpired(ctx context.Context) error {
	query := `DELETE FROM links WHERE expires_at IS NOT NULL AND expires_at<NOW()`
	_, err := r.db.Exec(ctx, query)

	return err
}
