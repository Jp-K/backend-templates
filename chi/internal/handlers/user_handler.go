package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"chi-app/internal/schemas"
	"chi-app/internal/services"

	"github.com/go-playground/validator/v10"
)

type UserHandler struct {
	service  *services.UserService
	validate *validator.Validate
}

func NewUserHandler(service *services.UserService) *UserHandler {
	return &UserHandler{
		service:  service,
		validate: validator.New(),
	}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var userIn schemas.UserCreate
	if err := json.NewDecoder(r.Body).Decode(&userIn); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.validate.Struct(userIn); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.service.CreateUser(userIn)
	if err != nil {
		if errors.Is(err, services.ErrEmailAlreadyRegistered) {
			respondError(w, http.StatusBadRequest, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	userRead := schemas.UserRead{
		ID:       user.ID,
		Email:    user.Email,
		FullName: user.FullName,
	}

	respondJSON(w, http.StatusCreated, userRead)
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.ListUsers(100)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to list users")
		return
	}

	usersRead := make([]schemas.UserRead, len(users))
	for i, user := range users {
		usersRead[i] = schemas.UserRead{
			ID:       user.ID,
			Email:    user.Email,
			FullName: user.FullName,
		}
	}

	respondJSON(w, http.StatusOK, usersRead)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"detail": message})
}
