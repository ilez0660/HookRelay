package handlers

import (
	"context"
	"encoding/json"

	"hookrelay/internal/domain"
)

type Logic interface {
	Register(context.Context, string, string) (domain.User, string, error)
	Login(context.Context, string, string) (domain.User, string, error)
	Authenticate(context.Context, string) (int64, error)
	CreateEndpoint(context.Context, int64, string, string) (domain.Endpoint, error)
	Endpoints(context.Context, int64) ([]domain.Endpoint, error)
	Endpoint(context.Context, int64, int64) (domain.Endpoint, error)
	DeleteEndpoint(context.Context, int64, int64) error
	CreateEvent(context.Context, int64, string, json.RawMessage) (domain.Event, error)
	Event(context.Context, int64, int64) (domain.Event, error)
	Deliveries(context.Context, int64) ([]domain.Delivery, error)
	Delivery(context.Context, int64, int64) (domain.Delivery, []domain.Attempt, error)
	Retry(context.Context, int64, int64) error
}

type Handler struct {
	logic       Logic
	maxBodySize int64
}

func New(logic Logic, maxBodySize int64) *Handler {
	return &Handler{logic: logic, maxBodySize: maxBodySize}
}

func (h *Handler) Authenticate(ctx context.Context, token string) (int64, error) {
	return h.logic.Authenticate(ctx, token)
}
