package http

import (
	"net/http"
	"slices"
	"time"

	"github.com/go-chi/cors"
)

const corsPreflightCacheLifetime = 10 * time.Minute

func DefaultCORSOrigins() []string {
	return []string{
		"mygo://localhost",      // MyGo macOS/Linux asset server
		"http://mygo.localhost", // MyGo Windows asset server
		"http://127.0.0.1:5174", // repository desktop/Vite dev task
		"http://localhost:5173", // standalone Vite default
	}
}

func corsMiddleware(origins []string) func(http.Handler) http.Handler {
	if len(origins) == 0 {
		return func(next http.Handler) http.Handler { return next }
	}
	opts := cors.Options{
		AllowedMethods: []string{http.MethodGet, http.MethodPost, http.MethodOptions},
		// Browser tracing injects traceparent unconditionally, so omitting the trace
		// headers would fail preflight for every method.
		AllowedHeaders: append(requestHeaders(), "Accept", "traceparent", "tracestate", "baggage"),
		ExposedHeaders: []string{headerRequestID, headerServer, headerMethod, headerRuntimeStore},
		// An unrestricted origin policy must not authorize ambient browser credentials.
		AllowCredentials: !slices.Contains(origins, "*"),
		AllowedOrigins:   origins,
		MaxAge:           int(corsPreflightCacheLifetime / time.Second),
	}
	return cors.Handler(opts)
}
