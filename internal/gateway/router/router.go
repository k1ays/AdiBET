package router

import (
	"net/http"
	"time"

	betv1 "github.com/abuka13/adibet/gen/proto/bet/v1"
	matchv1 "github.com/abuka13/adibet/gen/proto/match/v1"
	notificationv1 "github.com/abuka13/adibet/gen/proto/notification/v1"
	userv1 "github.com/abuka13/adibet/gen/proto/user/v1"
	"github.com/abuka13/adibet/internal/gateway/handlers"
	gmw "github.com/abuka13/adibet/internal/gateway/middleware"
	"github.com/abuka13/adibet/internal/shared/metrics"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type Clients struct {
	User         userv1.UserServiceClient
	Match        matchv1.MatchServiceClient
	Bet          betv1.BetServiceClient
	Notification notificationv1.NotificationServiceClient
}

func New(c Clients, m *metrics.Registry) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(gmw.Metrics(m))

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		ExposedHeaders:   []string{"X-Request-Id"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	rl := gmw.NewRateLimiter(50, 100)
	r.Use(rl.Middleware)

	auth := handlers.NewAuth(c.User)
	matches := handlers.NewMatch(c.Match)
	profile := handlers.NewProfile(c.User)
	bets := handlers.NewBet(c.Bet)
	notif := handlers.NewNotification(c.Notification)

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		})

		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", auth.Register)
			r.Post("/login", auth.Login)
			r.Post("/refresh", auth.Refresh)
		})

		r.Route("/matches", func(r chi.Router) {
			r.Get("/sports", matches.ListSports)
			r.Get("/", matches.ListMatches)
			r.Get("/{id}", matches.GetMatch)
			r.Get("/{id}/odds", matches.GetOdds)
		})

		r.Group(func(r chi.Router) {
			r.Use(gmw.Auth(c.User))
			r.Get("/profile", profile.Me)
			r.Get("/wallet", profile.Wallet)
			r.Post("/wallet/deposit", profile.Deposit)
			r.Post("/wallet/withdraw", profile.Withdraw)
			r.Get("/transactions", profile.Transactions)

			r.Post("/bets", bets.Place)
			r.Get("/bets", bets.Mine)
			r.Get("/bets/leaderboard", bets.Leaderboard)
			r.Get("/bets/{id}", bets.Get)
			r.Post("/bets/{id}/cancel", bets.Cancel)

			r.Get("/notifications", notif.List)

			r.Group(func(r chi.Router) {
				r.Use(gmw.AdminOnly())
				r.Post("/admin/matches", matches.CreateMatch)
				r.Post("/admin/matches/{id}/close", matches.CloseMatch)
				r.Post("/admin/odds", matches.UpdateOdds)
			})
		})
	})

	return r
}
