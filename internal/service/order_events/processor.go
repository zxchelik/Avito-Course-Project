package order_events

import (
	"context"
	"errors"
	"log/slog"

	deliveryservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
)

type StatusGateway interface {
	GetStatus(ctx context.Context, orderID string) (string, error)
}

type action interface {
	Execute(ctx context.Context, orderID string) error
}

type Processor struct {
	actions       map[string]action
	gateway       StatusGateway
	verifyStatus  bool
	log           *slog.Logger
	allowedStatus map[string]struct{}
}

func NewProcessor(gateway StatusGateway, delivery *deliveryservice.Service, log *slog.Logger, verifyStatus bool) *Processor {
	actions := map[string]action{
		"created":   assignAction{delivery: delivery},
		"canceled":  unassignAction{delivery: delivery},
		"cancelled": unassignAction{delivery: delivery},
		"completed": completeAction{delivery: delivery},
	}

	allowedStatus := make(map[string]struct{}, len(actions))
	for k := range actions {
		allowedStatus[k] = struct{}{}
	}

	return &Processor{
		actions:       actions,
		gateway:       gateway,
		verifyStatus:  verifyStatus,
		log:           log,
		allowedStatus: allowedStatus,
	}
}

func (p *Processor) Handle(ctx context.Context, event Event) error {
	if event.OrderID == "" {
		return errors.New("order_id is empty")
	}
	if _, ok := p.allowedStatus[event.Status]; !ok {
		p.logDebug("skip event with unsupported status", event)
		return nil
	}

	p.logInfo("start event process", event)

	if p.verifyStatus && p.gateway != nil {
		current, err := p.gateway.GetStatus(ctx, event.OrderID)
		if err != nil {
			return err
		}
		if current != event.Status {
			p.logDebug("skip event due to status mismatch", event)
			return nil
		}
	}

	act, ok := p.actions[event.Status]
	if !ok {
		return nil
	}

	if err := act.Execute(ctx, event.OrderID); err != nil {
		return err
	}
	p.logInfo("event processed", event)
	return nil
}

func (p *Processor) logDebug(msg string, event Event) {
	if p.log == nil {
		return
	}
	p.log.Debug(msg, slog.String("order_id", event.OrderID), slog.String("status", event.Status))
}

func (p *Processor) logInfo(msg string, event Event) {
	if p.log == nil {
		return
	}
	p.log.Info(msg, slog.String("order_id", event.OrderID), slog.String("status", event.Status))
}

type assignAction struct {
	delivery *deliveryservice.Service
}

func (a assignAction) Execute(ctx context.Context, orderID string) error {
	_, err := a.delivery.Assign(ctx, orderID)
	return err
}

type unassignAction struct {
	delivery *deliveryservice.Service
}

func (a unassignAction) Execute(ctx context.Context, orderID string) error {
	_, err := a.delivery.Unassign(ctx, orderID)
	return err
}

type completeAction struct {
	delivery *deliveryservice.Service
}

func (a completeAction) Execute(ctx context.Context, orderID string) error {
	_, err := a.delivery.Release(ctx, orderID)
	return err
}
