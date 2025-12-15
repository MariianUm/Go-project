package main

import (
    "encoding/json"
    "log"
    "net/http"
    "time"
)

func main() {
    mux := http.NewServeMux()
    
    mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "text/plain")
        w.Write([]byte("pong"))
    })
    
    mux.HandleFunc("/api/budgets", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{
            "status": "ready",
            "message": "Budgets endpoint (Docker)",
        })
    })
    
    mux.HandleFunc("/api/transactions", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{
            "status": "ready",
            "message": "Transactions endpoint (Docker)",
        })
    })
    
    mux.HandleFunc("/api/reports/summary", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]interface{}{
            "status": "simulated",
            "message": "Report endpoint (Docker)",
            "food": 1250.75,
            "transport": 450.50,
            "entertainment": 320.25,
        })
    })
    
    mux.HandleFunc("/api/transactions/bulk", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]interface{}{
            "accepted": 5,
            "rejected": 0,
            "errors": []string{},
            "message": "Bulk import simulated (Docker)",
        })
    })

    server := &http.Server{
        Addr:         ":8080",
        Handler:      mux,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
    }
    
    log.Println("🚀 Gateway Service (Docker)")
    log.Println("📡 Server running on :8080")
    
    log.Fatal(server.ListenAndServe())
}
