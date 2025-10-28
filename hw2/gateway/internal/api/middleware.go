package api

import (
    "fmt"
    "net/http"
    "time"
)

// LoggerMiddleware логирует информацию о запросах
func LoggerMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        
        // Создаем обертку для ResponseWriter для захвата статуса
        wrapped := &responseWriter{w, http.StatusOK}
        
        next.ServeHTTP(wrapped, r)
        
        duration := time.Since(start)
        fmt.Printf("[%s] %s %s %d %v\n", 
            time.Now().Format("2006-01-02 15:04:05"),
            r.Method, 
            r.URL.Path, 
            wrapped.status,
            duration)
    })
}

// responseWriter обертка для захвата статуса ответа
type responseWriter struct {
    http.ResponseWriter
    status int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.status = code
    rw.ResponseWriter.WriteHeader(code)
}