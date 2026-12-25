package service

import (
	"testing"
	"time"
)

func TestBackoff(t *testing.T) {
	tests := []struct {
		attempt int
		want    time.Duration
	}{
		{attempt: 1, want: time.Second},
		{attempt: 2, want: 2 * time.Second},
		{attempt: 3, want: 4 * time.Second},
		{attempt: 4, want: 8 * time.Second},
		{attempt: 5, want: 16 * time.Second},
		{attempt: 0, want: time.Second},
	}

	for _, test := range tests {
		if got := Backoff(test.attempt); got != test.want {
			t.Errorf("Backoff(%d) = %s, want %s", test.attempt, got, test.want)
		}
	}
}

func TestSignature(t *testing.T) {
	body := []byte(`{"event":"order.created"}`)
	first := Signature(body, "secret")
	if first != Signature(body, "secret") {
		t.Fatal("signature must be deterministic")
	}
	if first == Signature([]byte(`{"event":"order.updated"}`), "secret") {
		t.Fatal("signature must depend on request body")
	}
	if first == Signature(body, "another-secret") {
		t.Fatal("signature must depend on secret")
	}
}
