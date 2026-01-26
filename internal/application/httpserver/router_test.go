package httpserver

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/application"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/courier"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/service/delivery"
)

// Minimal smoke test to ensure router registers public endpoints.
func TestSetupRouter_Routes(t *testing.T) {
	t.Parallel()

	// Use nil repos/factory because handlers are not invoked in this test.
	courierSvc := courier.NewCourierService(nil)
	deliverySvc := delivery.NewService(nil, nil, nil, nil, nil)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	r := SetupRouter(courierSvc, deliverySvc, log, application.RateLimiter{})

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected ping 200, got %d", w.Code)
	}

	req = httptest.NewRequest(http.MethodHead, "/healthcheck", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected healthcheck 204, got %d", w.Code)
	}
}
