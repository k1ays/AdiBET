package grpcserver

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"time"

	"github.com/abuka13/adibet/internal/shared/metrics"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	*grpc.Server
	log *slog.Logger
}

func New(log *slog.Logger, m *metrics.Registry) *Server {
	s := grpc.NewServer(
		grpc.UnaryInterceptor(unaryInterceptor(log, m)),
		grpc.ChainUnaryInterceptor(recoveryInterceptor(log)),
	)
	return &Server{Server: s, log: log}
}

func (s *Server) Serve(ctx context.Context, addr string) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	go func() {
		<-ctx.Done()
		s.GracefulStop()
	}()
	s.log.Info("grpc listening", "addr", addr)
	if err := s.Server.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		return err
	}
	return nil
}

func unaryInterceptor(log *slog.Logger, m *metrics.Registry) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		code := status.Code(err).String()
		dur := time.Since(start).Seconds()
		if m != nil {
			m.GRPCRequests.WithLabelValues(info.FullMethod, code).Inc()
			m.GRPCLatency.WithLabelValues(info.FullMethod).Observe(dur)
		}
		if err != nil {
			log.Warn("grpc call", "method", info.FullMethod, "code", code, "duration_ms", time.Since(start).Milliseconds(), "error", err.Error())
		} else {
			log.Debug("grpc call", "method", info.FullMethod, "code", code, "duration_ms", time.Since(start).Milliseconds())
		}
		return resp, err
	}
}

func recoveryInterceptor(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("grpc panic", "method", info.FullMethod, "panic", r)
				err = status.Errorf(codes.Internal, "internal server error")
			}
		}()
		return handler(ctx, req)
	}
}
