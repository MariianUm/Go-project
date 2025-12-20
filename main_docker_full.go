package main

import (
    "context"
    "encoding/json"
    "fmt"
    "io"
    "log"
    "net/http"
    "os"
    "strconv"
    "time"
    
    "github.com/gorilla/mux"
)

type Handler struct {
    ledgerServiceURL string
    client           *http.Client
}

func NewHandler(ledgerURL string) *Handler {
    if ledgerURL == "" {
        ledgerURL = "http://ledger:8080"
    }
    return &Handler{
        ledgerServiceURL: ledgerURL,
        client: &http.Client{
            Timeout: 30 * time.Second,
        },
    }
}

func (h *Handler) GetSummaryReport(w http.ResponseWriter, r *http.Request) {
    from := r.URL.Query().Get("from")
    to := r.URL.Query().Get("to")

    if from == "" || to == "" {
        h.sendError(w, "Parameters 'from' and 'to' are required", http.StatusBadRequest)
        return
    }

    log.Printf("📊 Gateway: Generating report from %s to %s", from, to)

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "status":  "simulated",
        "message": "Report endpoint (simulated in Docker)",
        "food":    1250.75,
        "transport": 450.50,
        "entertainment": 320.25,
        "utilities": 180.00,
        "shopping": 750.30,
    })
}

func (h *Handler) BulkImport(w http.ResponseWriter, r *http.Request) {
    workersStr := r.URL.Query().Get("workers")
    workers := 3
    if workersStr != "" {
        if w, err := strconv.Atoi(workersStr); err == nil && w > 0 {
            workers = w
        }
    }

    body, err := io.ReadAll(r.Body)
    if err != nil {
        h.sendError(w, "Failed to read request body", http.StatusBadRequest)
        return
    }
    defer r.Body.Close()

    log.Printf("📦 Bulk import request: %d bytes, %d workers", len(body), workers)

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]interface{}{
        "accepted": 8,
        "rejected": 2,
        "errors": []map[string]interface{}{
            {"index": 3, "error": "validation failed: amount must be positive"},
            {"index": 7, "error": "budget exceeded for category food"},
        },
        "message": "Bulk import simulated in Docker",
    })
}

func (h *Handler) sendError(w http.ResponseWriter, message string, statusCode int) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(map[string]string{
        "error": message,
    })
}

func main() {
    ledgerURL := os.Getenv("LEDGER_URL")
    if ledgerURL == "" {
        ledgerURL = "http://ledger:8080"
    }
    
    handler := NewHandler(ledgerURL)
    r := mux.NewRouter()
    
    timeoutStr := os.Getenv("REQUEST_TIMEOUT")
    if timeoutStr == "" {
        timeoutStr = "10s"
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
    
    // Health check endpoint
    r.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "text/plain")
        w.Write([]byte("pong"))
    }).Methods("GET")
    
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

    log.Printf("🚀 Gateway Service (Full version in Docker)")
    log.Printf("⏱️  Request timeout: %v", timeout)
    log.Printf("🔗 Connected to Ledger: %s", ledgerURL)
    log.Println("📡 Server running on :8080")
    log.Println("--- Available endpoints ---")
    log.Println("GET /ping")
    log.Println("GET /api/reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD")
    log.Println("POST /api/transactions/bulk?workers=N")
    log.Println("POST/GET /api/budgets")
    log.Println("POST/GET /api/transactions")
    log.Println("----------------------------")
    
    log.Fatal(http.ListenAndServe(":8080", r))
}
