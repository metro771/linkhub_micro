package postgres

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Create(dsn string) *pgxpool.Pool {
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("Faild to connect to Postgres:%v", err)
	}
	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("faild to ping postgres:%v", err)
	}
	log.Println("Postgres connected alredy")
	return pool
}
