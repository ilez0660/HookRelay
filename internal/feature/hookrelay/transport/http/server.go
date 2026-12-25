package httptransport

import (
	"net/http"

	"go.uber.org/zap"
	"hookrelay/internal/feature/hookrelay/transport/http/handlers"
	"hookrelay/internal/feature/hookrelay/transport/http/middleware"
)

type Server struct {
	handlers *handlers.Handler
	logger   *zap.Logger
}

func New(logic handlers.Logic, logger *zap.Logger, maxBodyBytes int64) *Server {
	return &Server{
		handlers: handlers.New(logic, maxBodyBytes),
		logger:   logger,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	s.registerRoutes(mux)

	var handler http.Handler = mux
	handler = middleware.Recovery(s.logger)(handler)
	handler = middleware.RequestMetadata(handler)
	handler = middleware.Logging(s.logger)(handler)
	return handler
}
