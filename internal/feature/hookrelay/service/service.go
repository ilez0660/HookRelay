package service

import (
	"context"
	"encoding/json"
	"time"

	"hookrelay/internal/domain"
)

type Repository interface {
	CreateUser(context.Context, string, string) (domain.User, error)
	UserByEmail(context.Context, string) (domain.User, error)
	SaveSession(context.Context, string, int64, time.Time) error
	UserByToken(context.Context, string) (int64, error)
	CreateEndpoint(context.Context, domain.Endpoint) (domain.Endpoint, error)
	Endpoints(context.Context, int64) ([]domain.Endpoint, error)
	Endpoint(context.Context, int64, int64) (domain.Endpoint, error)
	DeleteEndpoint(context.Context, int64, int64) error
	CreateEvent(context.Context, int64, string, json.RawMessage) (domain.Event, error)
	Event(context.Context, int64, int64) (domain.Event, error)
	Deliveries(context.Context, int64) ([]domain.Delivery, error)
	Delivery(context.Context, int64, int64) (domain.Delivery, []domain.Attempt, error)
	Retry(context.Context, int64, int64) error
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}
