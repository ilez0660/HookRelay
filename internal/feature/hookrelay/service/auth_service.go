package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"hookrelay/internal/domain"
)

func (s *Service) Register(ctx context.Context, email, password string) (domain.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(email, "@") || len(password) < 8 {
		return domain.User{}, "", errors.New("valid email and password of at least 8 characters are required")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, "", err
	}
	user, err := s.repository.CreateUser(ctx, email, string(passwordHash))
	if err != nil {
		return domain.User{}, "", err
	}

	token, err := s.createSession(ctx, user.ID)
	return user, token, err
}

func (s *Service) Login(ctx context.Context, email, password string) (domain.User, string, error) {
	user, err := s.repository.UserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return domain.User{}, "", errors.New("invalid email or password")
	}

	token, err := s.createSession(ctx, user.ID)
	return user, token, err
}

func (s *Service) createSession(ctx context.Context, userID int64) (string, error) {
	rawToken := make([]byte, 32)
	if _, err := rand.Read(rawToken); err != nil {
		return "", err
	}

	token := hex.EncodeToString(rawToken)
	expiresAt := time.Now().Add(30 * 24 * time.Hour)
	if err := s.repository.SaveSession(ctx, token, userID, expiresAt); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (int64, error) {
	return s.repository.UserByToken(ctx, token)
}
