package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"hookrelay/internal/feature/hookrelay/repository"
	"hookrelay/internal/feature/hookrelay/transport/http/middleware"
	"hookrelay/internal/feature/hookrelay/transport/http/response"
)

func userID(r *http.Request) int64 {
	return middleware.UserID(r.Context())
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

func handleResourceError(w http.ResponseWriter, err error) {
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "resource not found")
		return
	}
	response.InternalError(w)
}
