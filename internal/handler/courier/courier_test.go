package courier

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
	courierservice "github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/courier"
	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
)

func TestCourierController_Create(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := NewMockcourierService(ctrl)
		mockSvc.EXPECT().
			Create(gomock.Any(), model.CourierCreate{Name: "John", Phone: "123", TransportType: model.CourierTransportTypeCar}).
			Return(&model.Courier{ID: 1, Name: "John", Phone: "123", TransportType: model.CourierTransportTypeCar, Status: model.CourierStatusAvailable}, nil)

		controller := NewCourierController(mockSvc)
		body := `{"name":"John","phone":"123","transport_type":"car"}`
		req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(body))
		rec := httptest.NewRecorder()

		controller.Create(rec, req)

		res := rec.Result()
		defer func() { _ = res.Body.Close() }()

		if res.StatusCode != http.StatusCreated {
			t.Fatalf("expected status %d, got %d", http.StatusCreated, res.StatusCode)
		}
		var response courierResponse
		if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if response.ID != 1 || response.TransportType != model.CourierTransportTypeCar {
			t.Fatalf("unexpected response: %+v", response)
		}
	})

	t.Run("invalid_body", func(t *testing.T) {
		t.Parallel()
		controller := NewCourierController(NewMockcourierService(gomock.NewController(t)))
		req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader("{"))
		rec := httptest.NewRecorder()

		controller.Create(rec, req)

		if rec.Result().StatusCode != http.StatusBadRequest {
			t.Fatalf("expected bad request, got %d", rec.Result().StatusCode)
		}
	})

	t.Run("validation_and_conflict_errors", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name       string
			err        error
			statusCode int
		}{
			{"missing_argument", courierservice.ErrArgumentMissing, http.StatusBadRequest},
			{"invalid_transport", courierservice.ErrInvalidTransportType, http.StatusBadRequest},
			{"phone_exists", courierservice.ErrPhoneExists, http.StatusConflict},
			{"unknown_error", errors.New("boom"), http.StatusInternalServerError},
		}

		for _, tc := range tests {
			tc := tc
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()
				mockSvc := NewMockcourierService(ctrl)
				mockSvc.EXPECT().
					Create(gomock.Any(), gomock.Any()).
					Return(nil, tc.err)
				controller := NewCourierController(mockSvc)
				req := httptest.NewRequest(http.MethodPost, "/courier", strings.NewReader(`{"name":"John","phone":"123"}`))
				rec := httptest.NewRecorder()

				controller.Create(rec, req)

				if rec.Result().StatusCode != tc.statusCode {
					t.Fatalf("expected %d, got %d", tc.statusCode, rec.Result().StatusCode)
				}
			})
		}
	})
}

func TestCourierController_Get(t *testing.T) {
	t.Parallel()

	t.Run("invalid_id", func(t *testing.T) {
		t.Parallel()
		controller := NewCourierController(NewMockcourierService(gomock.NewController(t)))
		req := httptest.NewRequest(http.MethodGet, "/courier/abc", nil)
		rec := httptest.NewRecorder()
		rc := chi.NewRouteContext()
		rc.URLParams.Add("id", "abc")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))

		controller.Get(rec, req)

		if rec.Result().StatusCode != http.StatusBadRequest {
			t.Fatalf("expected bad request, got %d", rec.Result().StatusCode)
		}
	})

	t.Run("not_found_and_error", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name   string
			err    error
			status int
		}{
			{"not_found", courierservice.ErrCourierNotFound, http.StatusNotFound},
			{"internal_error", errors.New("boom"), http.StatusInternalServerError},
		}

		for _, tc := range tests {
			tc := tc
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()
				mockSvc := NewMockcourierService(ctrl)
				mockSvc.EXPECT().Get(gomock.Any(), 1).Return(nil, tc.err)
				controller := NewCourierController(mockSvc)
				req := httptest.NewRequest(http.MethodGet, "/courier/1", nil)
				reqCtx := chi.NewRouteContext()
				reqCtx.URLParams.Add("id", "1")
				req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, reqCtx))
				rec := httptest.NewRecorder()

				controller.Get(rec, req)

				if rec.Result().StatusCode != tc.status {
					t.Fatalf("expected %d, got %d", tc.status, rec.Result().StatusCode)
				}
			})
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := NewMockcourierService(ctrl)
		mockSvc.EXPECT().Get(gomock.Any(), 2).Return(&model.Courier{ID: 2, Name: "John"}, nil)
		controller := NewCourierController(mockSvc)
		req := httptest.NewRequest(http.MethodGet, "/courier/2", nil)
		reqCtx := chi.NewRouteContext()
		reqCtx.URLParams.Add("id", "2")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, reqCtx))
		rec := httptest.NewRecorder()

		controller.Get(rec, req)

		var response courierResponse
		if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if response.ID != 2 || response.Name != "John" {
			t.Fatalf("unexpected response: %+v", response)
		}
	})
}

func TestCourierController_GetAll(t *testing.T) {
	t.Parallel()

	t.Run("error", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := NewMockcourierService(ctrl)
		mockSvc.EXPECT().GetAll(gomock.Any()).Return(nil, errors.New("fail"))
		controller := NewCourierController(mockSvc)
		req := httptest.NewRequest(http.MethodGet, "/couriers", nil)
		rec := httptest.NewRecorder()

		controller.GetAll(rec, req)

		if rec.Result().StatusCode != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", rec.Result().StatusCode)
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := NewMockcourierService(ctrl)
		mockSvc.EXPECT().GetAll(gomock.Any()).
			Return([]*model.Courier{{ID: 1}, {ID: 2}}, nil)
		controller := NewCourierController(mockSvc)
		req := httptest.NewRequest(http.MethodGet, "/couriers", nil)
		rec := httptest.NewRecorder()

		controller.GetAll(rec, req)

		var list []courierResponse
		if err := json.NewDecoder(rec.Body).Decode(&list); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if len(list) != 2 {
			t.Fatalf("unexpected len %d", len(list))
		}
	})
}

func TestCourierController_Update(t *testing.T) {
	t.Parallel()

	t.Run("invalid_body", func(t *testing.T) {
		t.Parallel()
		controller := NewCourierController(NewMockcourierService(gomock.NewController(t)))
		req := httptest.NewRequest(http.MethodPut, "/courier", bytes.NewBufferString("{"))
		rec := httptest.NewRecorder()

		controller.Update(rec, req)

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
			{"missing_argument", courierservice.ErrArgumentMissing, http.StatusBadRequest},
			{"invalid_transport", courierservice.ErrInvalidTransportType, http.StatusBadRequest},
			{"not_found", courierservice.ErrCourierNotFound, http.StatusNotFound},
			{"phone_exists", courierservice.ErrPhoneExists, http.StatusConflict},
			{"internal", errors.New("boom"), http.StatusInternalServerError},
		}
		for _, tc := range tests {
			tc := tc
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				ctrl := gomock.NewController(t)
				defer ctrl.Finish()
				mockSvc := NewMockcourierService(ctrl)
				mockSvc.EXPECT().Update(gomock.Any(), gomock.Any()).Return(nil, tc.err)
				controller := NewCourierController(mockSvc)
				req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(`{"id":1}`))
				rec := httptest.NewRecorder()

				controller.Update(rec, req)

				if rec.Result().StatusCode != tc.status {
					t.Fatalf("expected %d, got %d", tc.status, rec.Result().StatusCode)
				}
			})
		}
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		mockSvc := NewMockcourierService(ctrl)
		mockSvc.EXPECT().Update(gomock.Any(), gomock.Any()).
			Return(&model.Courier{ID: 3, Name: "Updated", Status: model.CourierStatusPaused}, nil)
		controller := NewCourierController(mockSvc)
		req := httptest.NewRequest(http.MethodPut, "/courier", strings.NewReader(`{"id":3}`))
		rec := httptest.NewRecorder()

		controller.Update(rec, req)

		var response courierResponse
		if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if response.ID != 3 || response.Status != model.CourierStatusPaused {
			t.Fatalf("unexpected response: %+v", response)
		}
	})
}
