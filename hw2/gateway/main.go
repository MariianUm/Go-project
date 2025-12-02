package main

import (
    "log"
    "net/http"
    "os"
    "time"
    
    "github.com/gorilla/mux"
    "github.com/marybecks/hw2/gateway/internal/api"
)

func main() {
    ledgerURL := os.Getenv("LEDGER_URL")
    if ledgerURL == "" {
        ledgerURL = "http://localhost:8080"
    }
    
    handler := api.NewHandler(ledgerURL)
    r := mux.NewRouter()
    
    timeoutStr := os.Getenv("REQUEST_TIMEOUT")
    if timeoutStr == "" {
        timeoutStr = "10s" // Увеличиваем таймаут для bulk операций
    }
    
    timeout, err := time.ParseDuration(timeoutStr)
    if err != nil {
        log.Printf("Invalid timeout duration %s, using default 10s", timeoutStr)
        timeout = 10 * time.Second
    }
    
    // Timeout middleware
    r.Use(func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            ctx, cancel := context.WithTimeout(r.Context(), timeout)
            defer cancel()
            r = r.WithContext(ctx)
            next.ServeHTTP(w, r)
        })
    })
    
    // Register routes
    r.HandleFunc("/api/reports/summary", handler.GetSummaryReport).Methods("GET")
    r.HandleFunc("/api/transactions/bulk", handler.BulkImport).Methods("POST")
    
    // Existing endpoints
    r.HandleFunc("/api/budgets", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{"status": "ready", "message": "Budgets endpoint"}`))
    }).Methods("POST", "GET")
    
    r.HandleFunc("/api/transactions", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{"status": "ready", "message": "Transactions endpoint"}`))
    }).Methods("POST", "GET")

    log.Printf("🚀 Gateway Service with bulk import (HW10)")
    log.Printf("⏱️  Request timeout: %v", timeout)
    log.Printf("🔗 Connected to Ledger: %s", ledgerURL)
    log.Println("📡 Server running on :8081")
    log.Println("--- Available endpoints ---")
    log.Println("GET /api/reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD")
    log.Println("POST /api/transactions/bulk?workers=N")
    log.Println("POST/GET /api/budgets")
    log.Println("POST/GET /api/transactions")
    log.Println("----------------------------")
    
    log.Fatal(http.ListenAndServe(":8081", r))
}
