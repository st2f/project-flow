package project

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) Handler {
	return Handler{service: service}
}

func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var input CreateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	project, err := h.service.Create(ctx, input)
	if err != nil {
		writeCreateError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, project)
}

func writeCreateError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNameRequired):
		writeError(w, http.StatusBadRequest, ErrNameRequired.Error())
	case errors.Is(err, ErrRepoURLRequired):
		writeError(w, http.StatusBadRequest, ErrRepoURLRequired.Error())
	case errors.Is(err, ErrDescriptionRequired):
		writeError(w, http.StatusBadRequest, ErrDescriptionRequired.Error())
	case errors.Is(err, ErrInvalidProject):
		writeError(w, http.StatusBadRequest, "invalid project input")
	default:
		writeError(w, http.StatusInternalServerError, "failed to create project")
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
