package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"

	notificationv1 "github.com/abuka13/adibet/gen/proto/notification/v1"
	userv1 "github.com/abuka13/adibet/gen/proto/user/v1"
	grpcdelivery "github.com/abuka13/adibet/internal/notificationsvc/delivery/grpc"
	"github.com/abuka13/adibet/internal/notificationsvc/events"
	"github.com/abuka13/adibet/internal/notificationsvc/repository"
	"github.com/abuka13/adibet/internal/notificationsvc/usecase"
	"github.com/abuka13/adibet/internal/shared/config"
	"github.com/abuka13/adibet/internal/shared/grpcserver"
	"github.com/abuka13/adibet/internal/shared/logger"
	"github.com/abuka13/adibet/internal/shared/metrics"
	"github.com/abuka13/adibet/internal/shared/natsbus"
	"github.com/abuka13/adibet/internal/shared/postgres"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cfg := config.Load("notification-service")
	log := logger.New(cfg.ServiceName, cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("postgres connect", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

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
	userClient := userv1.NewUserServiceClient(userConn)

	repo := repository.New(pool)
	m := metrics.New(cfg.ServiceName)
	go m.Serve(ctx, ":"+cfg.MetricsPort, log)

	uc := usecase.New(repo, usecase.SMTPConfig{
		Host: cfg.SMTPHost, Port: cfg.SMTPPort,
		User: cfg.SMTPUser, Password: cfg.SMTPPassword, From: cfg.SMTPFrom,
	}, userClient, m, log)

	consumer := events.NewConsumer(bus, uc, userClient, log)
	if err := consumer.Start(ctx); err != nil {
		log.Error("event consumer", "error", err)
		os.Exit(1)
	}

	handler := grpcdelivery.New(uc)
	srv := grpcserver.New(log, m)
	notificationv1.RegisterNotificationServiceServer(srv.Server, handler)

	addr := net.JoinHostPort("", cfg.GRPCPort)
	log.Info("notification-service starting", "addr", addr)
	if err := srv.Serve(ctx, addr); err != nil {
		log.Error("grpc serve", "error", err)
		os.Exit(1)
	}
}
