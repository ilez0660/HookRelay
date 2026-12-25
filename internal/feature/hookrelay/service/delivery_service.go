package service

import (
	"context"

	"hookrelay/internal/domain"
)

func (s *Service) Deliveries(ctx context.Context, userID int64) ([]domain.Delivery, error) {
	return s.repository.Deliveries(ctx, userID)
}

func (s *Service) Delivery(ctx context.Context, userID, deliveryID int64) (domain.Delivery, []domain.Attempt, error) {
	return s.repository.Delivery(ctx, userID, deliveryID)
}

func (s *Service) Retry(ctx context.Context, userID, deliveryID int64) error {
	return s.repository.Retry(ctx, userID, deliveryID)
}
