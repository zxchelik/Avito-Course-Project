package statusHandler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPing(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	rec := httptest.NewRecorder()

	Ping(rec, req)

	if rec.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Result().StatusCode)
	}
	if contentType := rec.Result().Header.Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("unexpected content type: %s", contentType)
	}
}

func TestHealthCheck(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodHead, "/healthcheck", nil)
	rec := httptest.NewRecorder()

	HealthCheck(rec, req)

	if rec.Result().StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Result().StatusCode)
	}
}
