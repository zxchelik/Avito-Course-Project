package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/order_events"
	"log/slog"
	"strings"
	"time"

	"github.com/IBM/sarama"
)

type Handler interface {
	Handle(ctx context.Context, event order_events.Event) error
}

type Consumer struct {
	group   sarama.ConsumerGroup
	topic   string
	handler Handler
	log     *slog.Logger
}

type Config struct {
	Brokers       string
	Topic         string
	ConsumerGroup string
}

func NewConsumer(cfg Config, handler Handler, log *slog.Logger) (*Consumer, error) {
	if handler == nil {
		return nil, errors.New("handler is nil")
	}
	brokers := strings.Split(cfg.Brokers, ",")
	if len(brokers) == 0 || brokers[0] == "" {
		return nil, errors.New("kafka brokers are empty")
	}
	if cfg.Topic == "" {
		return nil, errors.New("kafka topic is empty")
	}
	if cfg.ConsumerGroup == "" {
		return nil, errors.New("kafka consumer group is empty")
	}

	cfgSarama := sarama.NewConfig()
	cfgSarama.Version = sarama.V3_6_0_0
	cfgSarama.Consumer.Offsets.Initial = sarama.OffsetNewest

	group, err := sarama.NewConsumerGroup(brokers, cfg.ConsumerGroup, cfgSarama)
	if err != nil {
		return nil, err
	}

	return &Consumer{
		group:   group,
		topic:   cfg.Topic,
		handler: handler,
		log:     log,
	}, nil
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := c.group.Consume(ctx, []string{c.topic}, c); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
	}
}

func (c *Consumer) Close() error {
	return c.group.Close()
}

func (c *Consumer) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (c *Consumer) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }

func (c *Consumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		event, err := decodeEvent(msg.Value)
		if err != nil {
			c.logError("failed to decode order event", err)
			session.MarkMessage(msg, "decode_error")
			continue
		}

		if err := c.handler.Handle(session.Context(), event); err != nil {
			c.logError("failed to handle order event", err)
			session.MarkMessage(msg, "handle_error")
			continue
		}

		session.MarkMessage(msg, "processed")
	}

	return nil
}

type rawEvent struct {
	OrderID   string `json:"order_id"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

func decodeEvent(payload []byte) (order_events.Event, error) {
	var raw rawEvent
	if err := json.Unmarshal(payload, &raw); err != nil {
		return order_events.Event{}, err
	}

	var createdAt time.Time
	if raw.CreatedAt != "" {
		parsed, err := time.Parse(time.RFC3339, raw.CreatedAt)
		if err != nil {
			return order_events.Event{}, err
		}
		createdAt = parsed
	}

	return order_events.Event{
		OrderID:   raw.OrderID,
		Status:    raw.Status,
		CreatedAt: createdAt,
	}, nil
}

func (c *Consumer) logError(msg string, err error) {
	if c.log == nil {
		return
	}
	c.log.Error(msg, slog.String("error", err.Error()))
}
