package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	matchv1 "github.com/abuka13/adibet/gen/proto/match/v1"
	grpcdelivery "github.com/abuka13/adibet/internal/matchsvc/delivery/grpc"
	"github.com/abuka13/adibet/internal/matchsvc/repository"
	"github.com/abuka13/adibet/internal/matchsvc/usecase"
	"github.com/abuka13/adibet/internal/shared/config"
	"github.com/abuka13/adibet/internal/shared/grpcserver"
	"github.com/abuka13/adibet/internal/shared/logger"
	"github.com/abuka13/adibet/internal/shared/metrics"
	"github.com/abuka13/adibet/internal/shared/natsbus"
	"github.com/abuka13/adibet/internal/shared/postgres"
	"github.com/abuka13/adibet/internal/shared/redisutil"
)

func main() {
	cfg := config.Load("match-service")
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

	repo := repository.New(pool)
	uc := usecase.New(repo, bus, cache)
	handler := grpcdelivery.New(uc)

	m := metrics.New(cfg.ServiceName)
	go m.Serve(ctx, ":"+cfg.MetricsPort, log)

	go uc.RunSimulator(ctx, 30*time.Second, func(msg string, args ...any) {
		log.Info(msg, args...)
	})

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if n, err := repo.CountActive(ctx); err == nil {
					m.ActiveMatches.Set(float64(n))
				}
			}
		}
	}()

	srv := grpcserver.New(log, m)
	matchv1.RegisterMatchServiceServer(srv.Server, handler)

	addr := net.JoinHostPort("", cfg.GRPCPort)
	log.Info("match-service starting", "addr", addr)
	if err := srv.Serve(ctx, addr); err != nil {
		log.Error("grpc serve", "error", err)
		os.Exit(1)
	}
}
