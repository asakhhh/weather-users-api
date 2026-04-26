package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"gorm-users-crud/internal/dto"
	"gorm-users-crud/internal/repository"
	"gorm-users-crud/internal/service"

	"github.com/go-chi/chi/v5"
)

type UserHandler struct {
	service service.UserService
}

func NewUserHandler(service service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) RegisterRoutes(r chi.Router) {
	r.Route("/users", func(r chi.Router) {
		// users
		r.Post("/", h.CreateUser)
		r.Get("/", h.ListUsers)
		r.Get("/{id}", h.GetUserByID)
		r.Put("/{id}", h.UpdateUser)
		r.Delete("/{id}", h.DeleteUser)

		// cities
		r.Post("/{id}/cities", h.AddCity)
		r.Get("/{id}/cities", h.ListCities)
		r.Delete("/{id}/cities/{city_id}", h.DeleteCity)
		r.Get("/{id}/weather", h.GetUserWeather)
		r.Get("/{id}/weather/history", h.GetUserWeatherHistory)
	})
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var request dto.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	response, err := h.service.CreateUser(r.Context(), request)
	if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusCreated, response)
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	response, err := h.service.ListUsers(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, response)
}

func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	response, err := h.service.GetUserByID(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, response)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var request dto.UpdateUserRequest
	if err = json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	response, err := h.service.UpdateUser(r.Context(), id, request)
	if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, response)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err = h.service.DeleteUser(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) AddCity(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var request dto.AddCityRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err = h.service.AddCity(r.Context(), id, request); err != nil {
		h.handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *UserHandler) ListCities(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	response, err := h.service.ListCities(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, response)
}

func (h *UserHandler) DeleteCity(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	cityID, err := parseID(chi.URLParam(r, "city_id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid city id")
		return
	}

	if err = h.service.DeleteCity(r.Context(), id, cityID); err != nil {
		h.handleError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) GetUserWeather(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	response, err := h.service.GetUserWeather(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, response)
}

func (h *UserHandler) GetUserWeatherHistory(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}

	limit := 0
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		parsedLimit, parseErr := strconv.Atoi(rawLimit)
		if parseErr != nil || parsedLimit < 1 {
			respondError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		limit = parsedLimit
	}

	offset := 0
	if rawOffset := r.URL.Query().Get("offset"); rawOffset != "" {
		parsedOffset, parseErr := strconv.Atoi(rawOffset)
		if parseErr != nil || parsedOffset < 0 {
			respondError(w, http.StatusBadRequest, "invalid offset")
			return
		}
		offset = parsedOffset
	}

	response, err := h.service.GetUserWeatherHistory(r.Context(), id, r.URL.Query().Get("city"), limit, offset)
		if err != nil {
		h.handleError(w, err)
		return
	}

	respondJSON(w, http.StatusOK, response)
}

func (h *UserHandler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrValidation):
		respondError(w, http.StatusBadRequest, "email, password_hash, first_name and last_name are required")
	case errors.Is(err, service.ErrInvalidCityID):
		respondError(w, http.StatusBadRequest, "invalid city id")
	case errors.Is(err, service.ErrEmailExists):
		respondError(w, http.StatusConflict, "email already exists")
	case errors.Is(err, service.ErrUserNotFound):
		respondError(w, http.StatusNotFound, "user not found")
	case errors.Is(err, service.ErrCityNotFound):
		respondError(w, http.StatusNotFound, "city not found")
	case errors.Is(err, repository.ErrCityAlreadyAdded):
		respondError(w, http.StatusConflict, "city already added")
	default:
		respondError(w, http.StatusInternalServerError, "internal server error")
	}
}

func parseID(rawID string) (uint, error) {
	id, err := strconv.ParseUint(rawID, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
