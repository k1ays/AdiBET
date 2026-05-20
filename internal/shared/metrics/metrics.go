package metrics

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Registry struct {
	Registry        *prometheus.Registry
	HTTPRequests    *prometheus.CounterVec
	HTTPLatency     *prometheus.HistogramVec
	GRPCRequests    *prometheus.CounterVec
	GRPCLatency     *prometheus.HistogramVec
	BetsPlaced      prometheus.Counter
	BetsSettled     *prometheus.CounterVec
	ActiveMatches   prometheus.Gauge
	NotificationsSent *prometheus.CounterVec
}

func New(service string) *Registry {
	r := prometheus.NewRegistry()
	r.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	httpRequests := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "adibet", Subsystem: service, Name: "http_requests_total",
	}, []string{"method", "path", "status"})

	httpLatency := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "adibet", Subsystem: service, Name: "http_request_duration_seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path"})

	grpcRequests := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "adibet", Subsystem: service, Name: "grpc_requests_total",
	}, []string{"method", "code"})

	grpcLatency := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "adibet", Subsystem: service, Name: "grpc_request_duration_seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"method"})

	betsPlaced := prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: "adibet", Subsystem: service, Name: "bets_placed_total",
	})

	betsSettled := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "adibet", Subsystem: service, Name: "bets_settled_total",
	}, []string{"result"})

	activeMatches := prometheus.NewGauge(prometheus.GaugeOpts{
		Namespace: "adibet", Subsystem: service, Name: "active_matches",
	})

	notificationsSent := prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "adibet", Subsystem: service, Name: "notifications_sent_total",
	}, []string{"type", "status"})

	r.MustRegister(httpRequests, httpLatency, grpcRequests, grpcLatency, betsPlaced, betsSettled, activeMatches, notificationsSent)

	return &Registry{
		Registry:          r,
		HTTPRequests:      httpRequests,
		HTTPLatency:       httpLatency,
		GRPCRequests:      grpcRequests,
		GRPCLatency:       grpcLatency,
		BetsPlaced:        betsPlaced,
		BetsSettled:       betsSettled,
		ActiveMatches:     activeMatches,
		NotificationsSent: notificationsSent,
	}
}

func (m *Registry) Serve(ctx context.Context, addr string, log *slog.Logger) {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{Registry: m.Registry}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("metrics server", "error", err)
	}
}
