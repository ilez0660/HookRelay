package handlers

import (
	"net/http"

	"hookrelay/internal/feature/hookrelay/transport/http/response"
)

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
