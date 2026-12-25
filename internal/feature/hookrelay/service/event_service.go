package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"hookrelay/internal/domain"
)

func (s *Service) CreateEvent(ctx context.Context, userID int64, eventType string, payload json.RawMessage) (domain.Event, error) {
	if strings.TrimSpace(eventType) == "" {
		return domain.Event{}, errors.New("event_type is required")
	}
	if len(payload) == 0 || !json.Valid(payload) || string(payload) == "null" {
		return domain.Event{}, errors.New("payload must contain valid JSON")
	}
	return s.repository.CreateEvent(ctx, userID, eventType, payload)
}

func (s *Service) Event(ctx context.Context, userID, eventID int64) (domain.Event, error) {
	return s.repository.Event(ctx, userID, eventID)
}
