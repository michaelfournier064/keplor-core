package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/KeplorStudios/keplor-core/internal/common/errors"
	"github.com/KeplorStudios/keplor-core/internal/common/token"
	"github.com/KeplorStudios/keplor-core/internal/common/utils"
	"github.com/golang-jwt/jwt/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
)

var (
	requestCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)
	requestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)
)

func init() {
	prometheus.MustRegister(requestCounter, requestDuration)
}

// PrometheusHandler returns the Prometheus metrics handler.
func PrometheusHandler() http.Handler {
	return promhttp.Handler()
}

// TracingMiddleware adds OpenTelemetry tracing.
func TracingMiddleware(next http.Handler) http.Handler {
	tracer := otel.Tracer("keplor-core")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracer.Start(r.Context(), r.Method+" "+r.URL.Path)
		defer span.End()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RateLimitMiddleware limits requests per IP.
func RateLimitMiddleware(limit int, window time.Duration) func(http.Handler) http.Handler {
	type client struct {
		lastSeen time.Time
		count    int
	}
	var clients = make(map[string]*client)
	var mu sync.Mutex

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := r.RemoteAddr
			mu.Lock()
			c, ok := clients[ip]
			if !ok || time.Since(c.lastSeen) > window {
				c = &client{lastSeen: time.Now(), count: 1}
				clients[ip] = c
			} else {
				c.count++
				c.lastSeen = time.Now()
			}
			if c.count > limit {
				mu.Unlock()
				err := errors.NewHTTPError(http.StatusTooManyRequests, "Too many requests. Please try again later.", nil)
				status, msg := errors.ToHTTPResponse(err)
				w.WriteHeader(status)
				w.Header().Set("Content-Type", "application/json")
				if _, err := w.Write([]byte(`{"success":false,"message":"` + msg + `"}`)); err != nil {
					_ = err // explicitly ignore error (cannot write to w again)
				}
				return
			}
			mu.Unlock()
			next.ServeHTTP(w, r)
		})
	}
}

// CORSMiddleware sets CORS headers.
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// SecurityHeadersMiddleware sets security headers.
func SecurityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// BruteForceProtectionMiddleware limits failed login attempts per IP.
func BruteForceProtectionMiddleware(maxAttempts int, window time.Duration) func(http.Handler) http.Handler {
	type attempt struct {
		count    int
		lastSeen time.Time
	}
	var attempts = make(map[string]*attempt)
	var mu sync.Mutex

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := r.RemoteAddr
			mu.Lock()
			a, ok := attempts[ip]
			if !ok || time.Since(a.lastSeen) > window {
				a = &attempt{count: 0, lastSeen: time.Now()}
				attempts[ip] = a
			}
			if a.count >= maxAttempts {
				mu.Unlock()
				err := errors.NewHTTPError(http.StatusTooManyRequests, "Too many failed attempts. Please try again later.", nil)
				status, msg := errors.ToHTTPResponse(err)
				w.WriteHeader(status)
				w.Header().Set("Content-Type", "application/json")
				if _, err := w.Write([]byte(`{"success":false,"message":"` + msg + `"}`)); err != nil {
					_ = err // explicitly ignore error (cannot write to w again)
				}
				return
			}
			mu.Unlock()
			rw := &responseWriterWithStatus{ResponseWriter: w, status: 200}
			next.ServeHTTP(rw, r)
			if rw.status == http.StatusUnauthorized {
				mu.Lock()
				a.count++
				a.lastSeen = time.Now()
				mu.Unlock()
			} else if rw.status == http.StatusOK {
				mu.Lock()
				a.count = 0 // reset on success
				mu.Unlock()
			}
		})
	}
}

type responseWriterWithStatus struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriterWithStatus) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

// MetricsMiddleware tracks request metrics.
func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriterWithStatus{ResponseWriter: w, status: 200}
		next.ServeHTTP(rw, r)
		dur := time.Since(start)
		status := rw.status
		requestCounter.WithLabelValues(r.Method, r.URL.Path, http.StatusText(status)).Inc()
		requestDuration.WithLabelValues(r.Method, r.URL.Path, http.StatusText(status)).Observe(dur.Seconds())
		// For error reporting, integrate with Sentry, Honeybadger, etc. here if needed.
	})
}

// JWTAuthMiddleware validates JWT and sets user_id in context.
func JWTAuthMiddleware(secret string, tokenSvc token.TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Missing or invalid Authorization header"})
				return
			}
			tokenStr := strings.TrimPrefix(header, "Bearer ")
			token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(secret), nil
			})
			if err != nil || !token.Valid {
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Invalid token"})
				return
			}
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Invalid token claims"})
				return
			}
			userID, ok := claims["user_id"].(string)
			if !ok || userID == "" {
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Invalid user_id in token"})
				return
			}
			jti, ok := claims["jti"].(string)
			if !ok || jti == "" {
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Invalid session"})
				return
			}
			if tokenSvc != nil {
				if _, err := tokenSvc.ValidateToken(r.Context(), jti, "session"); err != nil {
					w.WriteHeader(http.StatusUnauthorized)
					_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "Invalid session"})
					return
				}
			}
			ctx := r.Context()
			ctx = context.WithValue(ctx, utils.MiddlewareContextKey(), userID)
			ctx = context.WithValue(ctx, utils.MiddlewareSessionKey(), jti)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// MethodMiddleware ensures the request uses the expected HTTP method.
func MethodMiddleware(method string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != method {
				w.WriteHeader(http.StatusMethodNotAllowed)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{"success": false, "message": "method not allowed"})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
