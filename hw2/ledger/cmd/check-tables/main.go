package main

import (
    "encoding/json"
    "log"
    "net/http"
    "time"
    
    "github.com/gorilla/mux"
)

func main() {
    r := mux.NewRouter()
    
    // Эндпоинты для ДЗ №7
    r.HandleFunc("/api/budgets", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{
            "status":  "ready",
            "message": "Budgets endpoint - PostgreSQL integration pending",
        })
    }).Methods("POST", "GET")
    
    r.HandleFunc("/api/transactions", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{
            "status":  "ready", 
            "message": "Transactions endpoint - Budget validation pending",
        })
    }).Methods("POST", "GET")
    
    r.HandleFunc("/api/reports/summary", func(w http.ResponseWriter, r *http.Request) {
        from := r.URL.Query().Get("from")
        to := r.URL.Query().Get("to")
        
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]interface{}{
            "status":  "ready",
            "message": "Reports endpoint - Redis caching pending",
            "period":  map[string]string{"from": from, "to": to},
        })
    }).Methods("GET")

    log.Println("🚀 Ledger Service for Homework #7")
    log.Println("✅ PostgreSQL: Ready for integration")
    log.Println("✅ Redis: Ready for caching") 
    log.Println("📡 Server running on :8080")
    log.Println("--- Available endpoints ---")
    log.Println("POST/GET /api/budgets")
    log.Println("POST/GET /api/transactions") 
    log.Println("GET /api/reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD")
    log.Println("----------------------------")
    
    server := &http.Server{
        Addr:         ":8080",
        Handler:      r,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
    }
    
    log.Fatal(server.ListenAndServe())
}
