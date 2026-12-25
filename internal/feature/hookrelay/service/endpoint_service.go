package service

import (
	"context"
	"errors"
	"net/url"

	"hookrelay/internal/domain"
)

func (s *Service) CreateEndpoint(ctx context.Context, userID int64, rawURL, description string) (domain.Endpoint, error) {
	parsedURL, err := url.ParseRequestURI(rawURL)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		return domain.Endpoint{}, errors.New("endpoint URL must be an absolute http(s) URL")
	}

	secret, err := GenerateSecret()
	if err != nil {
		return domain.Endpoint{}, err
	}

	return s.repository.CreateEndpoint(ctx, domain.Endpoint{
		UserID:      userID,
		URL:         rawURL,
		Secret:      secret,
		Description: description,
		IsActive:    true,
	})
}

func (s *Service) Endpoints(ctx context.Context, userID int64) ([]domain.Endpoint, error) {
	return s.repository.Endpoints(ctx, userID)
}

func (s *Service) Endpoint(ctx context.Context, userID, endpointID int64) (domain.Endpoint, error) {
	return s.repository.Endpoint(ctx, userID, endpointID)
}

func (s *Service) DeleteEndpoint(ctx context.Context, userID, endpointID int64) error {
	return s.repository.DeleteEndpoint(ctx, userID, endpointID)
}
