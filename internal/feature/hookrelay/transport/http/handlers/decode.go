package handlers

import (
	"encoding/json"
	"io"
	"net/http"

	"hookrelay/internal/feature/hookrelay/transport/http/response"
)

func (h *Handler) decodeJSON(w http.ResponseWriter, r *http.Request, destination any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxBodySize)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(destination); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		response.Error(w, http.StatusBadRequest, "request must contain exactly one JSON value")
		return false
	}
	return true
}
