package handlers

import (
	"net/http"

	"hookrelay/internal/feature/hookrelay/transport/http/response"
)

type createEndpointRequest struct {
	URL         string `json:"url"`
	Description string `json:"description"`
}

func (h *Handler) CreateEndpoint(w http.ResponseWriter, r *http.Request) {
	var request createEndpointRequest
	if !h.decodeJSON(w, r, &request) {
		return
	}

	endpoint, err := h.logic.CreateEndpoint(r.Context(), userID(r), request.URL, request.Description)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, endpoint)
}

func (h *Handler) ListEndpoints(w http.ResponseWriter, r *http.Request) {
	endpoints, err := h.logic.Endpoints(r.Context(), userID(r))
	if err != nil {
		response.InternalError(w)
		return
	}
	for i := range endpoints {
		endpoints[i].Secret = ""
	}
	response.JSON(w, http.StatusOK, endpoints)
}

func (h *Handler) GetEndpoint(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}

	endpoint, err := h.logic.Endpoint(r.Context(), userID(r), id)
	if err != nil {
		handleResourceError(w, err)
		return
	}
	endpoint.Secret = ""
	response.JSON(w, http.StatusOK, endpoint)
}

func (h *Handler) DeleteEndpoint(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.logic.DeleteEndpoint(r.Context(), userID(r), id); err != nil {
		handleResourceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
