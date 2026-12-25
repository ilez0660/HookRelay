package handlers

import (
	"encoding/json"
	"net/http"

	"hookrelay/internal/feature/hookrelay/transport/http/response"
)

type createEventRequest struct {
	EventType string          `json:"event_type"`
	Payload   json.RawMessage `json:"payload"`
}

func (h *Handler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var request createEventRequest
	if !h.decodeJSON(w, r, &request) {
		return
	}

	event, err := h.logic.CreateEvent(r.Context(), userID(r), request.EventType, request.Payload)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(w, http.StatusAccepted, event)
}

func (h *Handler) GetEvent(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	event, err := h.logic.Event(r.Context(), userID(r), id)
	if err != nil {
		handleResourceError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, event)
}
