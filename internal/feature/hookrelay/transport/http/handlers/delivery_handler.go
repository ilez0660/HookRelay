package handlers

import (
	"net/http"

	"hookrelay/internal/feature/hookrelay/transport/http/response"
)

func (h *Handler) ListDeliveries(w http.ResponseWriter, r *http.Request) {
	deliveries, err := h.logic.Deliveries(r.Context(), userID(r))
	if err != nil {
		response.InternalError(w)
		return
	}
	response.JSON(w, http.StatusOK, deliveries)
}

func (h *Handler) GetDelivery(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	delivery, attempts, err := h.logic.Delivery(r.Context(), userID(r), id)
	if err != nil {
		handleResourceError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{
		"delivery": delivery,
		"attempts": attempts,
	})
}

func (h *Handler) RetryDelivery(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.logic.Retry(r.Context(), userID(r), id); err != nil {
		handleResourceError(w, err)
		return
	}
	response.JSON(w, http.StatusAccepted, map[string]string{"status": "queued"})
}
