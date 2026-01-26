package httpmiddleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/pkg/ratelimiter"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestRateLimitMiddleware(t *testing.T) {
	limiter := ratelimiter.New(ratelimiter.Config{
		RPS:   1,
		Burst: 1,
	})
	if limiter == nil {
		t.Fatal("expected limiter to be created")
	}

	counter := prometheus.NewCounterVec(
		prometheus.CounterOpts{Name: "rate_limit_exceeded_total", Help: "test"},
		[]string{"method", "path"},
	)

	handler := RateLimit(limiter, nil, ratelimiter.ModeGlobal, counter)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status 429, got %d", w.Code)
	}

	if got := testutil.ToFloat64(counter.WithLabelValues(http.MethodGet, "/test")); got != 1 {
		t.Fatalf("expected counter to be 1, got %v", got)
	}
}
