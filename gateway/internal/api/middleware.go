package api

import (
    "context"
    "net/http"
    "time"
)

// TimeoutMiddleware creates a middleware that sets timeout for requests
func TimeoutMiddleware(timeout time.Duration) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Create context with timeout
            ctx, cancel := context.WithTimeout(r.Context(), timeout)
            defer cancel()

            // Create new request with timeout context
            r = r.WithContext(ctx)

            // Proceed with request handling
            next.ServeHTTP(w, r)
        })
    }
}
