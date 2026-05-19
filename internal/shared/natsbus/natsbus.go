package natsbus

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
)

type Bus struct {
	conn *nats.Conn
}

func Connect(ctx context.Context, url string) (*Bus, error) {
	var conn *nats.Conn
	var err error
	for attempt := 0; attempt < 30; attempt++ {
		conn, err = nats.Connect(url,
			nats.RetryOnFailedConnect(true),
			nats.MaxReconnects(-1),
			nats.ReconnectWait(2*time.Second),
		)
		if err == nil && conn.IsConnected() {
			return &Bus{conn: conn}, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return nil, fmt.Errorf("nats connection failed: %w", err)
}

func (b *Bus) Close() {
	if b.conn != nil {
		_ = b.conn.Drain()
	}
}

func (b *Bus) Conn() *nats.Conn {
	return b.conn
}

func (b *Bus) Publish(subject string, payload any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	return b.conn.Publish(subject, data)
}

func (b *Bus) Subscribe(subject string, handler func([]byte)) (*nats.Subscription, error) {
	return b.conn.Subscribe(subject, func(m *nats.Msg) {
		handler(m.Data)
	})
}

func (b *Bus) QueueSubscribe(subject, queue string, handler func([]byte)) (*nats.Subscription, error) {
	return b.conn.QueueSubscribe(subject, queue, func(m *nats.Msg) {
		handler(m.Data)
	})
}
