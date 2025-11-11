package config

import (
	"log"
	"os"
	"time"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	AUTH_GRPC_ADDR string `env:"AUTH_GRPC_ADDR"`
	AppName        string `env:"APP_NAME" envDefault:"linkhub"`
	AppEnv         string `env:"APP_ENV"  envDefault:"dev"`
	HTTPAddr       string `env:"HTTP_ADDR" envDefault:":8080"`

	// Postgres
	PGDsn      string        `env:"PG_DSN,notEmpty"`
	PGMaxConns int32         `env:"PG_MAX_CONNS" envDefault:"10"`
	PGLifetime time.Duration `env:"PG_LIFETIME" envDefault:"30m"`

	RedisAddr string `env:"REDIS_ADDR" envDefault:"127.0.0.1:6380"`
}

func MustLoad() *Config {
	os.Setenv("TZ", "UTC")

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	var conf Config
	if err := env.Parse(&conf); err != nil {
		log.Fatal("Cant parse .env :", err)
	}

	return &conf
}
