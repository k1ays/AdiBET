package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"

	userv1 "github.com/abuka13/adibet/gen/proto/user/v1"
	"github.com/abuka13/adibet/internal/shared/config"
	"github.com/abuka13/adibet/internal/shared/grpcserver"
	"github.com/abuka13/adibet/internal/shared/jwtutil"
	"github.com/abuka13/adibet/internal/shared/logger"
	"github.com/abuka13/adibet/internal/shared/metrics"
	"github.com/abuka13/adibet/internal/shared/natsbus"
	"github.com/abuka13/adibet/internal/shared/postgres"
	"github.com/abuka13/adibet/internal/shared/redisutil"
	grpcdelivery "github.com/abuka13/adibet/internal/usersvc/delivery/grpc"
	"github.com/abuka13/adibet/internal/usersvc/repository"
	"github.com/abuka13/adibet/internal/usersvc/usecase"
)

func main() {
	cfg := config.Load("user-service")
	log := logger.New(cfg.ServiceName, cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("postgres connect", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	cache, err := redisutil.Connect(ctx, cfg.RedisURL)
	if err != nil {
		log.Error("redis connect", "error", err)
		os.Exit(1)
	}
	defer cache.Close()

	bus, err := natsbus.Connect(ctx, cfg.NatsURL)
	if err != nil {
		log.Error("nats connect", "error", err)
		os.Exit(1)
	}
	defer bus.Close()

	jwtMgr := jwtutil.NewManager(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	repo := repository.New(pool)
	uc := usecase.New(repo, jwtMgr, bus, cache)
	handler := grpcdelivery.New(uc)

	m := metrics.New(cfg.ServiceName)
	go m.Serve(ctx, ":"+cfg.MetricsPort, log)

	srv := grpcserver.New(log, m)
	userv1.RegisterUserServiceServer(srv.Server, handler)

	addr := net.JoinHostPort("", cfg.GRPCPort)
	log.Info("user-service starting", "addr", addr)
	if err := srv.Serve(ctx, addr); err != nil {
		log.Error("grpc serve", "error", err)
		os.Exit(1)
	}
	log.Info("user-service stopped")
}
