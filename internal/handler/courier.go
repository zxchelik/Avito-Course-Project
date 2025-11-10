package handler

import (
	"encoding/json"
	"errors"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service"
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
)

type CourierController struct {
	service CourierService
}

func NewCourierController(service CourierService) *CourierController {
	return &CourierController{
		service: service,
	}
}

// RegisterRoutes регистрирует маршруты Chi
func (c *CourierController) RegisterRoutes(r chi.Router) {
	r.Post("/courier", c.Create)  // Создание
	r.Get("/courier/{id}", c.Get) // Получение по ID
	r.Get("/couriers", c.GetAll)  // Все курьеры
	r.Put("/courier", c.Update)   // Обновление
}

// --- Create ---
func (c *CourierController) Create(w http.ResponseWriter, r *http.Request) {
	var data model.CourierCreate
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	created, err := c.service.Create(r.Context(), data)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrArgumentMissing):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, service.ErrPhoneExists):
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

// --- Get ---
func (c *CourierController) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, service.ErrInvalidId.Error(), http.StatusBadRequest)
		return
	}

	courier, err := c.service.Get(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrCourierNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	writeJSON(w, http.StatusOK, courier)
}

// --- GetAll ---
func (c *CourierController) GetAll(w http.ResponseWriter, r *http.Request) {
	couriers, err := c.service.GetAll(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, couriers)
}

// --- Update ---
func (c *CourierController) Update(w http.ResponseWriter, r *http.Request) {
	var data model.CourierUpdate
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	updated, err := c.service.Update(r.Context(), data)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrArgumentMissing):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, service.ErrCourierNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, service.ErrPhoneExists):
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

// --- Helpers ---

func parseID(idStr string) (int, error) {
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		return 0, service.ErrInvalidId
	}
	return id, nil
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
