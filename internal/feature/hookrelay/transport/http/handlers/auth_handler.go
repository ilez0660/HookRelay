package handlers

import (
	"net/http"

	"hookrelay/internal/feature/hookrelay/transport/http/response"
)

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var request credentialsRequest
	if !h.decodeJSON(w, r, &request) {
		return
	}

	user, token, err := h.logic.Register(r.Context(), request.Email, request.Password)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, map[string]any{"user": user, "token": token})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var request credentialsRequest
	if !h.decodeJSON(w, r, &request) {
		return
	}

	user, token, err := h.logic.Login(r.Context(), request.Email, request.Password)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"user": user, "token": token})
}
