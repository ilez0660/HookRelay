package httptransport

import (
	"net/http"

	"hookrelay/internal/feature/hookrelay/transport/http/middleware"
)

func (s *Server) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", s.handlers.Health)
	mux.HandleFunc("POST /api/v1/auth/register", s.handlers.Register)
	mux.HandleFunc("POST /api/v1/auth/login", s.handlers.Login)

	auth := func(handler http.HandlerFunc) http.Handler {
		return middleware.RequireAuth(s.handlers, handler)
	}

	mux.Handle("POST /api/v1/endpoints", auth(s.handlers.CreateEndpoint))
	mux.Handle("GET /api/v1/endpoints", auth(s.handlers.ListEndpoints))
	mux.Handle("GET /api/v1/endpoints/{id}", auth(s.handlers.GetEndpoint))
	mux.Handle("DELETE /api/v1/endpoints/{id}", auth(s.handlers.DeleteEndpoint))

	mux.Handle("POST /api/v1/events", auth(s.handlers.CreateEvent))
	mux.Handle("GET /api/v1/events/{id}", auth(s.handlers.GetEvent))

	mux.Handle("GET /api/v1/deliveries", auth(s.handlers.ListDeliveries))
	mux.Handle("GET /api/v1/deliveries/{id}", auth(s.handlers.GetDelivery))
	mux.Handle("POST /api/v1/deliveries/{id}/retry", auth(s.handlers.RetryDelivery))
}
