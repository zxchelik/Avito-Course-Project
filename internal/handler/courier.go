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
	service courierService
}

func NewCourierController(service courierService) *CourierController {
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

func (c *CourierController) Create(w http.ResponseWriter, r *http.Request) {
	var request courierCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	created, err := c.service.Create(r.Context(), request.toModel())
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

	writeJSON(w, http.StatusCreated, newCourierResponse(created))
}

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

	writeJSON(w, http.StatusOK, newCourierResponse(courier))
}

func (c *CourierController) GetAll(w http.ResponseWriter, r *http.Request) {
	couriers, err := c.service.GetAll(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, newCourierResponseList(couriers))
}

func (c *CourierController) Update(w http.ResponseWriter, r *http.Request) {
	var request courierUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	updated, err := c.service.Update(r.Context(), request.toModel())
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

	writeJSON(w, http.StatusOK, newCourierResponse(updated))
}

// --- Helpers ---

type courierCreateRequest struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

func (r courierCreateRequest) toModel() model.CourierCreate {
	return model.CourierCreate{
		Name:  r.Name,
		Phone: r.Phone,
	}
}

type courierUpdateRequest struct {
	ID     int                 `json:"id"`
	Name   string              `json:"name"`
	Phone  string              `json:"phone"`
	Status model.CourierStatus `json:"status"`
}

func (r courierUpdateRequest) toModel() model.CourierUpdate {
	return model.CourierUpdate{
		ID:     r.ID,
		Name:   r.Name,
		Phone:  r.Phone,
		Status: r.Status,
	}
}

type courierResponse struct {
	ID     int                 `json:"id"`
	Name   string              `json:"name"`
	Phone  string              `json:"phone"`
	Status model.CourierStatus `json:"status"`
}

func newCourierResponse(courier *model.CourierDB) courierResponse {
	return courierResponse{
		ID:     courier.ID,
		Name:   courier.Name,
		Phone:  courier.Phone,
		Status: courier.Status,
	}
}

func newCourierResponseList(couriers []*model.CourierDB) []courierResponse {
	result := make([]courierResponse, 0, len(couriers))
	for _, courier := range couriers {
		result = append(result, newCourierResponse(courier))
	}
	return result
}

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
