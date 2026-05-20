package events

import (
	"context"
	"encoding/json"
	"log/slog"

	userv1 "github.com/abuka13/adibet/gen/proto/user/v1"
	"github.com/abuka13/adibet/internal/notificationsvc/domain"
	"github.com/abuka13/adibet/internal/notificationsvc/usecase"
	"github.com/abuka13/adibet/internal/shared/events"
	"github.com/abuka13/adibet/internal/shared/natsbus"
)

type Consumer struct {
	bus  *natsbus.Bus
	uc   *usecase.UseCase
	log  *slog.Logger
	user userv1.UserServiceClient
}

func NewConsumer(bus *natsbus.Bus, uc *usecase.UseCase, user userv1.UserServiceClient, log *slog.Logger) *Consumer {
	return &Consumer{bus: bus, uc: uc, log: log, user: user}
}

func (c *Consumer) Start(ctx context.Context) error {
	if _, err := c.bus.QueueSubscribe(events.SubjectUserRegistered, "notification-service", func(data []byte) {
		var evt events.UserRegistered
		if err := json.Unmarshal(data, &evt); err != nil {
			c.log.Error("decode user.registered", "error", err)
			return
		}
		_ = c.uc.Enqueue(ctx, evt.UserID, evt.Email, domain.TypeRegistration, map[string]any{
			"Username": evt.Username, "Email": evt.Email,
		})
	}); err != nil {
		return err
	}

	if _, err := c.bus.QueueSubscribe(events.SubjectBetCreated, "notification-service", func(data []byte) {
		var evt events.BetCreated
		if err := json.Unmarshal(data, &evt); err != nil {
			c.log.Error("decode bet.created", "error", err)
			return
		}
		_ = c.uc.Enqueue(ctx, evt.UserID, "", domain.TypeBetConfirmation, map[string]any{
			"BetID": evt.BetID, "Stake": evt.Stake, "PossibleWin": evt.PossibleWin,
		})
	}); err != nil {
		return err
	}

	if _, err := c.bus.QueueSubscribe(events.SubjectBetWon, "notification-service", func(data []byte) {
		var evt events.BetSettled
		if err := json.Unmarshal(data, &evt); err != nil {
			c.log.Error("decode bet.won", "error", err)
			return
		}
		_ = c.uc.Enqueue(ctx, evt.UserID, "", domain.TypeWinningNotification, map[string]any{
			"BetID": evt.BetID, "Payout": evt.Payout,
		})
	}); err != nil {
		return err
	}

	if _, err := c.bus.QueueSubscribe(events.SubjectBetLost, "notification-service", func(data []byte) {
		var evt events.BetSettled
		if err := json.Unmarshal(data, &evt); err != nil {
			c.log.Error("decode bet.lost", "error", err)
			return
		}
		_ = c.uc.Enqueue(ctx, evt.UserID, "", domain.TypeBetLost, map[string]any{
			"BetID": evt.BetID,
		})
	}); err != nil {
		return err
	}

	return nil
}
