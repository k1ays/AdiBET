package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"

	betv1 "github.com/abuka13/adibet/gen/proto/bet/v1"
	matchv1 "github.com/abuka13/adibet/gen/proto/match/v1"
	userv1 "github.com/abuka13/adibet/gen/proto/user/v1"
	grpcdelivery "github.com/abuka13/adibet/internal/betsvc/delivery/grpc"
	"github.com/abuka13/adibet/internal/betsvc/events"
	"github.com/abuka13/adibet/internal/betsvc/repository"
	"github.com/abuka13/adibet/internal/betsvc/usecase"
	"github.com/abuka13/adibet/internal/shared/config"
	"github.com/abuka13/adibet/internal/shared/grpcserver"
	"github.com/abuka13/adibet/internal/shared/logger"
	"github.com/abuka13/adibet/internal/shared/metrics"
	"github.com/abuka13/adibet/internal/shared/natsbus"
	"github.com/abuka13/adibet/internal/shared/postgres"
	"github.com/abuka13/adibet/internal/shared/redisutil"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cfg := config.Load("bet-service")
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

	userConn, err := grpc.NewClient(cfg.UserServiceGRPC, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Error("user grpc dial", "error", err)
		os.Exit(1)
	}
	defer userConn.Close()
	matchConn, err := grpc.NewClient(cfg.MatchServiceGRPC, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Error("match grpc dial", "error", err)
		os.Exit(1)
	}
	defer matchConn.Close()

	repo := repository.New(pool)
	m := metrics.New(cfg.ServiceName)
	go m.Serve(ctx, ":"+cfg.MetricsPort, log)

	uc := usecase.New(repo, bus, cache,
		userv1.NewUserServiceClient(userConn),
		matchv1.NewMatchServiceClient(matchConn),
		m, log)

	consumer := events.NewConsumer(bus, uc, log)
	if err := consumer.Start(ctx); err != nil {
		log.Error("event consumer", "error", err)
		os.Exit(1)
	}

	handler := grpcdelivery.New(uc)
	srv := grpcserver.New(log, m)
	betv1.RegisterBetServiceServer(srv.Server, handler)

	addr := net.JoinHostPort("", cfg.GRPCPort)
	log.Info("bet-service starting", "addr", addr)
	if err := srv.Serve(ctx, addr); err != nil {
		log.Error("grpc serve", "error", err)
		os.Exit(1)
	}
}
