package order_assigner

import (
	"context"
	"log/slog"
	"time"

	ordergateway "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/gateway/order"
	deliveryservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
)

type assigner interface {
	Assign(ctx context.Context, orderID string) (*deliveryservice.AssignmentResult, error)
}

type Worker struct {
	gateway  ordergateway.Gateway
	assigner assigner
	log      *slog.Logger
	interval time.Duration
	cursor   time.Time
}

func New(gateway ordergateway.Gateway, assigner assigner, log *slog.Logger, interval time.Duration) *Worker {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	return &Worker{
		gateway:  gateway,
		assigner: assigner,
		log:      log,
		interval: interval,
	}
}

func (w *Worker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	if w.cursor.IsZero() {
		w.cursor = time.Now().UTC().Add(-w.interval)
	}

	for {
		select {
		case <-ctx.Done():
			return
		case tickTime := <-ticker.C:
			w.tick(ctx, tickTime)
		}
	}
}

func (w *Worker) tick(ctx context.Context, tickTime time.Time) {
	from := w.cursor
	if from.IsZero() {
		from = tickTime.Add(-w.interval)
	}

	orders, err := w.gateway.ListFrom(ctx, from)
	if err != nil {
		w.logError("failed to fetch orders", err)
		return
	}

	maxCreatedAt := from
	for _, order := range orders {
		if order.CreatedAt.After(maxCreatedAt) {
			maxCreatedAt = order.CreatedAt
		}
		if order.ID == "" {
			continue
		}
		result, err := w.assigner.Assign(ctx, order.ID)
		if err != nil {
			w.logError("failed to assign courier", err)
			continue
		}
		if w.log != nil {
			w.log.Info(
				"courier assigned",
				slog.String("order_id", result.OrderID),
				slog.Int("courier_id", result.CourierID),
				slog.Time("delivery_deadline", result.DeliveryDeadline),
				slog.String("transport_type", string(result.TransportType)),
			)
		}
	}

	if !maxCreatedAt.Equal(from) {
		w.cursor = maxCreatedAt.Add(time.Nanosecond)
		return
	}

	nextCursor := tickTime.Add(-w.interval)
	if nextCursor.After(w.cursor) {
		w.cursor = nextCursor
	}
}

func (w *Worker) logError(msg string, err error) {
	if w.log == nil {
		return
	}
	w.log.Error(msg, slog.String("error", err.Error()))
}
