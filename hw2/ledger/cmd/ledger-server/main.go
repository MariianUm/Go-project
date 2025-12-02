package main

import (
    "context"
    "encoding/json"
    "log"
    "net/http"
    "os"
    "time"
    
    "github.com/gorilla/mux"
    "github.com/marybecks/hw2/ledger/internal/db"
    "github.com/marybecks/hw2/ledger/internal/repository/pg"
    "github.com/marybecks/hw2/ledger/internal/service"
)

func main() {
    // Initialize database
    databaseURL := os.Getenv("DATABASE_URL")
    if databaseURL == "" {
        log.Fatal("DATABASE_URL environment variable is required")
    }

    database, err := db.NewDatabase(databaseURL)
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    defer database.Close()

    // Initialize repositories and service
    transactionRepo := pg.NewTransactionRepository(database.DB)
    ledgerService := service.NewLedgerService(transactionRepo, nil) // budgetRepo as nil for now

    r := mux.NewRouter()
    
    // Reports endpoint with context support
    r.HandleFunc("/reports/summary", func(w http.ResponseWriter, r *http.Request) {
        from := r.URL.Query().Get("from")
        to := r.URL.Query().Get("to")
        
        if from == "" || to == "" {
            http.Error(w, `{"error": "Parameters 'from' and 'to' are required"}`, http.StatusBadRequest)
            return
        }

        // Use request context for cancellation
        report, err := ledgerService.GenerateSummaryReport(r.Context(), from, to)
        if err != nil {
            log.Printf("Error generating report: %v", err)
            
            if err == context.Canceled || err == context.DeadlineExceeded {
                http.Error(w, `{"error": "Request cancelled or timeout"}`, http.StatusRequestTimeout)
            } else {
                http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
            }
            return
        }

        w.Header().Set("Content-Type", "application/json")
        if err := json.NewEncoder(w).Encode(report); err != nil {
            http.Error(w, `{"error": "Failed to encode response"}`, http.StatusInternalServerError)
        }
    }).Methods("GET")

    // Existing endpoints
    r.HandleFunc("/api/budgets", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{
            "status":  "ready",
            "message": "Budgets endpoint",
        })
    }).Methods("POST", "GET")
    
    r.HandleFunc("/api/transactions", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{
            "status":  "ready", 
            "message": "Transactions endpoint",
        })
    }).Methods("POST", "GET")

    log.Println("🚀 Ledger Service with concurrent reporting")
    log.Println("📡 Server running on :8080")
    
    server := &http.Server{
        Addr:         ":8080",
        Handler:      r,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
    }
    
    log.Fatal(server.ListenAndServe())
}
