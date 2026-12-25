package domain

import (
	"encoding/json"
	"time"
)

type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}
type Endpoint struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"-"`
	URL         string    `json:"url"`
	Secret      string    `json:"secret,omitempty"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}
type Event struct {
	ID        int64           `json:"id"`
	UserID    int64           `json:"-"`
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
}
type Delivery struct {
	ID             int64      `json:"id"`
	EventID        int64      `json:"event_id"`
	EndpointID     int64      `json:"endpoint_id"`
	EndpointURL    string     `json:"endpoint_url,omitempty"`
	Status         string     `json:"status"`
	Attempts       int        `json:"attempts"`
	NextAttemptAt  time.Time  `json:"next_attempt_at"`
	LastHTTPStatus *int       `json:"last_http_status,omitempty"`
	LastError      *string    `json:"last_error,omitempty"`
	LastAttemptAt  *time.Time `json:"last_attempt_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
type Attempt struct {
	ID            int64     `json:"id"`
	DeliveryID    int64     `json:"delivery_id"`
	AttemptNumber int       `json:"attempt_number"`
	HTTPStatus    *int      `json:"http_status,omitempty"`
	ResponseBody  *string   `json:"response_body,omitempty"`
	Error         *string   `json:"error,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}
