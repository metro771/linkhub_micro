package main

import (
	delivery "auth/internal/delivery/grpc"
	"auth/internal/infra/postgres"
	"auth/internal/usecase"
	"auth/pkg/config"
	jwtutil "auth/pkg/jwt"
	authpb "auth/proto"
	"log"
	"net"

	"google.golang.org/grpc"
)

func main() {
	cfg := config.MustLoad()

	jwt := jwtutil.INIt([]byte(cfg.JWTKey))

	repo := postgres.NewUserRepo(cfg.Postgres_dsn)
	service := usecase.NewAuthService(repo, jwt)
	server := delivery.NewAuthServer(service)
	log.Println("repo , service and server created")

	lis, err := net.Listen("tcp", cfg.GRPC_port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()

	authpb.RegisterAuthServiceServer(s, server)
	log.Println("auth serviceServer registered")

	log.Printf("starting grpc server in %s", cfg.GRPC_port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("tcp serve error :%v", err)
	}
}
