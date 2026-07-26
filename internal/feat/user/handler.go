package user

import (
	"net/http"

	"awe-api/pkg"
	"awe-api/pkg/httpx"
)

type Handler struct {
	service *Service
}

// NewHandler returns a new user handler.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Create creates a new user.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequestImpl

	if err := pkg.DecodeJSON(r.Body, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	if err := req.Validate(); err != nil {
		httpx.HandleError(w, err, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	user, err := h.service.Create(r.Context(), req)
	if err != nil {
		httpx.HandleError(w, err, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
		return
	}

	httpx.JSON(w, http.StatusCreated, UserResponse{
		ID:       user.ID,
		Nickname: user.Nickname,
		Email:    user.Email,
	})
}

// Authenticate authenticates a user.
func (h *Handler) Authenticate(w http.ResponseWriter, r *http.Request) {
	var req AuthenticateRequestImpl

	if err := pkg.DecodeJSON(r.Body, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "INVALID_JSON", "Invalid request body")
		return
	}

	if err := req.Validate(); err != nil {
		httpx.HandleError(w, err, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
		return
	}

	user, err := h.service.Authenticate(r.Context(), req)
	if err != nil {
		httpx.HandleError(w, err, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
		return
	}

	httpx.JSON(w, http.StatusOK, UserResponse{
		ID:       user.ID,
		Nickname: user.Nickname,
		Email:    user.Email,
	})
}
