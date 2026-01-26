package delivery

import (
	"encoding/json"
	"errors"
	"net/http"

	deliveryservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
	"github.com/go-chi/chi/v5"
)

type Controller struct {
	usecase deliveryUsecase
}

func NewController(usecase deliveryUsecase) *Controller {
	return &Controller{usecase: usecase}
}

func (c *Controller) RegisterRoutes(r chi.Router) {
	r.Post("/delivery/assign", c.Assign)
	r.Post("/delivery/unassign", c.Unassign)
}

func (c *Controller) Assign(w http.ResponseWriter, r *http.Request) {
	var req assignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	result, err := c.usecase.Assign(r.Context(), req.OrderID)
	if err != nil {
		switch {
		case errors.Is(err, deliveryservice.ErrOrderIDRequired):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, deliveryservice.ErrNoAvailableCourier):
			http.Error(w, err.Error(), http.StatusConflict)
		case errors.Is(err, deliveryservice.ErrInvalidTransportType):
			http.Error(w, err.Error(), http.StatusInternalServerError)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	writeJSON(w, http.StatusOK, newAssignResponse(result))
}

func (c *Controller) Unassign(w http.ResponseWriter, r *http.Request) {
	var req unassignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	result, err := c.usecase.Unassign(r.Context(), req.OrderID)
	if err != nil {
		switch {
		case errors.Is(err, deliveryservice.ErrOrderIDRequired):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, deliveryservice.ErrDeliveryNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	writeJSON(w, http.StatusOK, newUnassignResponse(result))
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
