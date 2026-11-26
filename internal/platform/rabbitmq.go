package platform

import (
	"context"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/Ashrjz/mlpipe/internal/config"
)

type RabbitMQ struct {
	url string
}

func NewRabbitMQ(cfg config.Config) *RabbitMQ {
	return &RabbitMQ{url: cfg.RabbitMQURL}
}

// Ping dials a fresh connection, opens a channel, and closes both. amqp091
// does not reconnect, so a long-lived connection would stay dead after a
// broker restart and readiness would never recover. The long-lived,
// reconnecting connection arrives in Stage 3.
func (r *RabbitMQ) Ping(ctx context.Context) error {
	timeout := 2 * time.Second
	if dl, ok := ctx.Deadline(); ok {
		timeout = time.Until(dl)
	}

	conn, err := amqp.DialConfig(r.url, amqp.Config{
		Dial: amqp.DefaultDial(timeout),
	})
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	return ch.Close()
}
