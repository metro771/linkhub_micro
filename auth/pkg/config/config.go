package config

import (
	"log"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	Postgres_dsn string `env:"POSTGRES_DSN"`
	GRPC_port    string `env:"GRPC_PORT"`
	JWTKey       string `env:"JWT_SECRETKEY"`
}

func MustLoad() *Config {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("auth_service .env load error:%v", err)
	}
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		log.Fatalf("auth_service .env parsing error:%v", err)
	}
	return &cfg
}
