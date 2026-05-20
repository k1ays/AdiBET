package events

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/abuka13/adibet/internal/betsvc/usecase"
	"github.com/abuka13/adibet/internal/shared/events"
	"github.com/abuka13/adibet/internal/shared/natsbus"
)

type Consumer struct {
	bus *natsbus.Bus
	uc  *usecase.UseCase
	log *slog.Logger
}

func NewConsumer(bus *natsbus.Bus, uc *usecase.UseCase, log *slog.Logger) *Consumer {
	return &Consumer{bus: bus, uc: uc, log: log}
}

func (c *Consumer) Start(ctx context.Context) error {
	_, err := c.bus.QueueSubscribe(events.SubjectMatchFinished, "bet-service", func(data []byte) {
		var evt events.MatchFinished
		if err := json.Unmarshal(data, &evt); err != nil {
			c.log.Error("decode match.finished", "error", err)
			return
		}
		if err := c.uc.SettleMatch(ctx, evt.MatchID, evt); err != nil {
			c.log.Error("settle match", "match_id", evt.MatchID, "error", err)
		}
	})
	return err
}
