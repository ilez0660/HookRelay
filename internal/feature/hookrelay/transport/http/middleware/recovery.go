package middleware

import (
	"net/http"
	"runtime/debug"

	"go.uber.org/zap"
	"hookrelay/internal/feature/hookrelay/transport/http/response"
)

func Recovery(logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recovered := recover(); recovered != nil {
					logger.Error("panic recovered", zap.Any("panic", recovered), zap.ByteString("stack", debug.Stack()))
					response.InternalError(w)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
