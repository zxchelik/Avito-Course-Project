package delivery

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	deliveryservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
	"github.com/golang/mock/gomock"
)

func TestController_Assign(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockUsecase := NewMockdeliveryUsecase(ctrl)
		mockUsecase.EXPECT().
			Assign(gomock.Any(), "order-1").
			Return(&deliveryservice.AssignmentResult{
				CourierID:        1,
				OrderID:          "order-1",
				TransportType:    "car",
				DeliveryDeadline: time.Unix(0, 0).UTC(),
			}, nil)

		controller := NewController(mockUsecase)
		req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(`{"order_id":"order-1"}`))
		rec := httptest.NewRecorder()

		controller.Assign(rec, req)

		if rec.Result().StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Result().StatusCode)
		}
		var resp assignResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if resp.CourierID != 1 || resp.OrderID != "order-1" || resp.TransportType != "car" {
			t.Fatalf("unexpected response: %+v", resp)
		}
	})

	t.Run("invalid_body", func(t *testing.T) {
		t.Parallel()
		controller := NewController(NewMockdeliveryUsecase(gomock.NewController(t)))
		req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader("{"))
		rec := httptest.NewRecorder()

		controller.Assign(rec, req)

		if rec.Result().StatusCode != http.StatusBadRequest {
			t.Fatalf("expected bad request, got %d", rec.Result().StatusCode)
		}
	})

	t.Run("errors", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name   string
			err    error
			status int
		}{
			{"order_required", deliveryservice.ErrOrderIDRequired, http.StatusBadRequest},
			{"no_courier", deliveryservice.ErrNoAvailableCourier, http.StatusConflict},
			{"invalid_transport", deliveryservice.ErrInvalidTransportType, http.StatusInternalServerError},
			{"internal", errors.New("boom"), http.StatusInternalServerError},
		}

		for _, tc := range tests {
			tc := tc
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()
				mockUsecase := NewMockdeliveryUsecase(ctrl)
				mockUsecase.EXPECT().Assign(gomock.Any(), "order-1").Return(nil, tc.err)

				controller := NewController(mockUsecase)
				req := httptest.NewRequest(http.MethodPost, "/delivery/assign", strings.NewReader(`{"order_id":"order-1"}`))
				rec := httptest.NewRecorder()

				controller.Assign(rec, req)

				if rec.Result().StatusCode != tc.status {
					t.Fatalf("expected %d, got %d", tc.status, rec.Result().StatusCode)
				}
			})
		}
	})
}

func TestController_Unassign(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockUsecase := NewMockdeliveryUsecase(ctrl)
		mockUsecase.EXPECT().
			Unassign(gomock.Any(), "order-2").
			Return(&deliveryservice.UnassignResult{OrderID: "order-2", CourierID: 2}, nil)
		controller := NewController(mockUsecase)
		req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(`{"order_id":"order-2"}`))
		rec := httptest.NewRecorder()

		controller.Unassign(rec, req)

		var resp unassignResponse
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if resp.OrderID != "order-2" || resp.CourierID != 2 || resp.Status != "unassigned" {
			t.Fatalf("unexpected response: %+v", resp)
		}
	})

	t.Run("invalid_body", func(t *testing.T) {
		t.Parallel()
		controller := NewController(NewMockdeliveryUsecase(gomock.NewController(t)))
		req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader("{"))
		rec := httptest.NewRecorder()

		controller.Unassign(rec, req)

		if rec.Result().StatusCode != http.StatusBadRequest {
			t.Fatalf("expected bad request, got %d", rec.Result().StatusCode)
		}
	})

	t.Run("errors", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name   string
			err    error
			status int
		}{
			{"order_required", deliveryservice.ErrOrderIDRequired, http.StatusBadRequest},
			{"not_found", deliveryservice.ErrDeliveryNotFound, http.StatusNotFound},
			{"internal", errors.New("boom"), http.StatusInternalServerError},
		}

		for _, tc := range tests {
			tc := tc
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()
				mockUsecase := NewMockdeliveryUsecase(ctrl)
				mockUsecase.EXPECT().
					Unassign(gomock.Any(), "order-2").
					Return(nil, tc.err)
				controller := NewController(mockUsecase)
				req := httptest.NewRequest(http.MethodPost, "/delivery/unassign", strings.NewReader(`{"order_id":"order-2"}`))
				rec := httptest.NewRecorder()

				controller.Unassign(rec, req)

				if rec.Result().StatusCode != tc.status {
					t.Fatalf("expected %d, got %d", tc.status, rec.Result().StatusCode)
				}
			})
		}
	})
}
