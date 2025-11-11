package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	delivery "github.com/metro771/linkhub/internal/delivery/http"
	"github.com/metro771/linkhub/internal/delivery/middleware"
	"github.com/metro771/linkhub/internal/infra/postgres"

	"github.com/metro771/linkhub/internal/infra/redis"
	"github.com/metro771/linkhub/internal/usecase/link"
	"github.com/metro771/linkhub/pkg/authclient"
	"github.com/metro771/linkhub/pkg/config"
	"github.com/metro771/linkhub/pkg/logger"
)

func main() {
	config := config.MustLoad()

	logg := logger.New(config.AppEnv)
	logg.Info("Starting service ", "env:", config.AppEnv)

	//postgres
	db := postgres.Create(config.PGDsn)
	defer db.Close()

	cache := redis.New(config.RedisAddr)
	repo := postgres.NewLinkRepo(db)
	service := link.NewLinkService(repo, cache)

	app := fiber.New(fiber.Config{
		AppName: config.AppName,
	})
	log.Println("fiber app created")

	//middleware
	app.Use(middleware.RequestMiddleware(logg))
	app.Use(middleware.RecoverMiddleware())
	app.Use(middleware.ErrorMiddleware())
	log.Println("middlewares are used")

	//grpc client
	log.Print("starting GRPC client creating")
	grpcClient := authclient.NewAuthClient(config.AUTH_GRPC_ADDR)
	log.Println("auth Client created in 50051")

	router := delivery.NewRouter(app, service, grpcClient)
	router.Register()
	log.Println("router created and registered")

	go func() {
		err := app.Listen(config.HTTPAddr)
		// log.Println("httpServer startred in :", config.HTTPAddr)
		logg.Info("server started", "addr", config.HTTPAddr)
		if err != nil {
			log.Fatal("server listen error:", err)
		}
	}()

	// starting Cleaner of DB
	cleaner := link.New(repo, logg)
	cleaner.Start(time.Minute * 2)
	logg.Info("cleaner is started")
	defer cleaner.Stop()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit
	logg.Warn("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		logg.Error("server shutdown failed", "error", err)
	} else {
		logg.Info("server gracefully stopped")
	}
}
