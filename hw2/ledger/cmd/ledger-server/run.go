package main

import (
    "context"
    "encoding/json"
    "log"
    "net/http"
    "sync"
    "time"
    
    "github.com/gorilla/mux"
)

func main() {
    r := mux.NewRouter()
    
    // Reports endpoint with concurrent processing
    r.HandleFunc("/reports/summary", func(w http.ResponseWriter, r *http.Request) {
        from := r.URL.Query().Get("from")
        to := r.URL.Query().Get("to")
        
        if from == "" || to == "" {
            http.Error(w, `{"error": "Parameters 'from' and 'to' are required"}`, http.StatusBadRequest)
            return
        }

        // Simulate concurrent processing
        report, err := simulateConcurrentReport(r.Context(), from, to)
        if err != nil {
            if err == context.Canceled || err == context.DeadlineExceeded {
                http.Error(w, `{"error": "Request timeout"}`, http.StatusRequestTimeout)
            } else {
                http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
            }
            return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(report)
    }).Methods("GET")

    // Other endpoints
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

    log.Println("🚀 Ledger Service (Homework #9)")
    log.Println("📡 Server running on :8080")
    log.Println("--- Available endpoints ---")
    log.Println("GET /reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD")
    log.Println("POST/GET /api/budgets")
    log.Println("POST/GET /api/transactions")
    log.Println("----------------------------")
    
    server := &http.Server{
        Addr:         ":8080",
        Handler:      r,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
    }
    
    log.Fatal(server.ListenAndServe())
}

func simulateConcurrentReport(ctx context.Context, from, to string) (map[string]float64, error) {
    // Start heartbeat
    ticker := time.NewTicker(300 * time.Millisecond)
    defer ticker.Stop()
    
    done := make(chan bool)
    
    go func() {
        for {
            select {
            case <-ticker.C:
                log.Println("💓 Heartbeat: Calculating report...")
            case <-done:
                return
            case <-ctx.Done():
                log.Println("💓 Heartbeat: Context cancelled")
                return
            }
        }
    }()
    defer close(done)

    // Simulate categories
    categories := []string{"food", "transport", "entertainment", "utilities", "shopping"}
    
    var wg sync.WaitGroup
    results := make(map[string]float64)
    var mu sync.Mutex
    errChan := make(chan error, len(categories))

    // Process each category concurrently
    for _, category := range categories {
        wg.Add(1)
        go func(cat string) {
            defer wg.Done()
            
            // Check for cancellation
            select {
            case <-ctx.Done():
                return
            default:
            }
            
            // Simulate database query (100-500ms delay)
            time.Sleep(time.Duration(100 + (time.Now().UnixNano()%400)) * time.Millisecond)
            
            // Check again for cancellation
            if ctx.Err() != nil {
                return
            }
            
            // Simulate results
            mu.Lock()
            switch cat {
            case "food":
                results[cat] = 1250.75
            case "transport":
                results[cat] = 450.50
            case "entertainment":
                results[cat] = 320.25
            case "utilities":
                results[cat] = 180.00
            case "shopping":
                results[cat] = 750.30
            }
            mu.Unlock()
        }(category)
    }
    
    wg.Wait()
    close(errChan)
    
    // Check for errors
    for err := range errChan {
        if err != nil {
            return nil, err
        }
    }
    
    // Check if context was cancelled
    if ctx.Err() != nil {
        return nil, ctx.Err()
    }
    
    return results, nil
}
