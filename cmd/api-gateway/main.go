package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	betv1 "github.com/abuka13/adibet/gen/proto/bet/v1"
	matchv1 "github.com/abuka13/adibet/gen/proto/match/v1"
	notificationv1 "github.com/abuka13/adibet/gen/proto/notification/v1"
	userv1 "github.com/abuka13/adibet/gen/proto/user/v1"
	"github.com/abuka13/adibet/internal/gateway/router"
	"github.com/abuka13/adibet/internal/shared/config"
	"github.com/abuka13/adibet/internal/shared/logger"
	"github.com/abuka13/adibet/internal/shared/metrics"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cfg := config.Load("api-gateway")
	log := logger.New(cfg.ServiceName, cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	userConn := dial(log, "user", cfg.UserServiceGRPC)
	matchConn := dial(log, "match", cfg.MatchServiceGRPC)
	betConn := dial(log, "bet", cfg.BetServiceGRPC)
	notifConn := dial(log, "notification", cfg.NotificationServiceGRPC)
	defer userConn.Close()
	defer matchConn.Close()
	defer betConn.Close()
	defer notifConn.Close()

	m := metrics.New(cfg.ServiceName)
	go m.Serve(ctx, ":"+cfg.MetricsPort, log)

	clients := router.Clients{
		User:         userv1.NewUserServiceClient(userConn),
		Match:        matchv1.NewMatchServiceClient(matchConn),
		Bet:          betv1.NewBetServiceClient(betConn),
		Notification: notificationv1.NewNotificationServiceClient(notifConn),
	}

	handler := router.New(clients, m)
	srv := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Info("api-gateway listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("http serve", "error", err)
		os.Exit(1)
	}
}

func dial(log interface {
	Info(msg string, args ...any)
	Error(msg string, args ...any)
}, name, addr string) *grpc.ClientConn {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Error("grpc dial", "service", name, "error", err)
		os.Exit(1)
	}
	log.Info("grpc client", "service", name, "addr", addr)
	return conn
}
