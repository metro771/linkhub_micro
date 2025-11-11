package postgres

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	db *pgxpool.Pool
}

func NewUserRepo(dsn string) *UserRepo {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("cant create newUserRepo:%v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("newUserRepo ping error:%v", err)
	}
	return &UserRepo{db: pool}
}
