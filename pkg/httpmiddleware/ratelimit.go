package httpmiddleware

import (
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/Avito-courses/course-go-avito-zxchelik.git/pkg/ratelimiter"
	"github.com/prometheus/client_golang/prometheus"
)

func RateLimit(limiter *ratelimiter.Limiter, log *slog.Logger, mode string, exceeded *prometheus.CounterVec) func(http.Handler) http.Handler {
	if limiter == nil {
		return func(next http.Handler) http.Handler { return next }
	}
	if log == nil {
		log = slog.Default()
	}
	keyFn := keyFunc(mode)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := keyFn(r)
			if limiter.Allow(key) {
				next.ServeHTTP(w, r)
				return
			}
			if exceeded != nil {
				exceeded.With(prometheus.Labels{
					"method": r.Method,
					"path":   r.URL.Path,
				}).Inc()
			}
			log.Warn("rate limit exceeded",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("key", key),
			)
			http.Error(w, http.StatusText(http.StatusTooManyRequests), http.StatusTooManyRequests)
		})
	}
}

func keyFunc(mode string) func(*http.Request) string {
	if mode == ratelimiter.ModeIP {
		return clientIP
	}
	return func(*http.Request) string { return ratelimiter.ModeGlobal }
}

func clientIP(r *http.Request) string {
	if r == nil {
		return ratelimiter.ModeGlobal
	}
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		for _, part := range parts {
			ip := strings.TrimSpace(part)
			if ip != "" {
				return ip
			}
		}
	}
	if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
		return realIP
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return ratelimiter.ModeGlobal
}
