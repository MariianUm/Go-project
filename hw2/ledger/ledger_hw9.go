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

        log.Printf("📊 Ledger: Generating report from %s to %s", from, to)
        
        // Simulate concurrent processing with heartbeat
        report, err := simulateConcurrentReport(r.Context(), from, to)
        if err != nil {
            if err == context.Canceled || err == context.DeadlineExceeded {
                log.Println("⏰ Ledger: Report generation cancelled due to timeout")
                http.Error(w, `{"error": "Request timeout"}`, http.StatusRequestTimeout)
            } else {
                log.Printf("❌ Ledger: Error generating report: %v", err)
                http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
            }
            return
        }

        w.Header().Set("Content-Type", "application/json")
        if err := json.NewEncoder(w).Encode(report); err != nil {
            http.Error(w, `{"error": "Failed to encode response"}`, http.StatusInternalServerError)
        }
        
        log.Println("✅ Ledger: Report generated successfully")
    }).Methods("GET")

    // Other endpoints for compatibility
    r.HandleFunc("/api/budgets", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{
            "status": "ready",
            "message": "Budgets endpoint",
        })
    }).Methods("POST", "GET")
    
    r.HandleFunc("/api/transactions", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{
            "status": "ready",
            "message": "Transactions endpoint",
        })
    }).Methods("POST", "GET")

    log.Println("🚀 Ledger Service (Homework #9)")
    log.Println("📡 Server running on :8080")
    log.Println("--- Available endpoints ---")
    log.Println("GET /reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD")
    log.Println("GET /api/budgets")
    log.Println("GET /api/transactions")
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
    log.Println("🔄 Starting concurrent report generation...")
    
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
                log.Println("💓 Heartbeat: Stopped")
                return
            case <-ctx.Done():
                log.Println("💓 Heartbeat: Context cancelled")
                return
            }
        }
    }()
    defer close(done)

    // Simulate categories (in real app, get from DB)
    categories := []string{"food", "transport", "entertainment", "utilities", "shopping"}
    log.Printf("📋 Processing %d categories concurrently", len(categories))
    
    var wg sync.WaitGroup
    results := make(map[string]float64)
    var mu sync.Mutex
    
    // Process each category concurrently
    for i, category := range categories {
        wg.Add(1)
        go func(cat string, idx int) {
            defer wg.Done()
            
            // Check for cancellation
            select {
            case <-ctx.Done():
                log.Printf("❌ Category %s (goroutine %d): Cancelled before start", cat, idx)
                return
            default:
                log.Printf("➡️  Category %s (goroutine %d): Starting calculation", cat, idx)
            }
            
            // Simulate database query (different delays for each category)
            delay := time.Duration(100 + (idx * 100)) * time.Millisecond
            time.Sleep(delay)
            
            // Check again for cancellation
            if ctx.Err() != nil {
                log.Printf("❌ Category %s (goroutine %d): Cancelled after sleep", cat, idx)
                return
            }
            
            // Simulated results (in real app, query from DB)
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
            
            log.Printf("✅ Category %s (goroutine %d): Completed - $%.2f", cat, idx, results[cat])
        }(category, i)
    }
    
    log.Println("⏳ Waiting for all goroutines to complete...")
    wg.Wait()
    
    // Check if context was cancelled
    if ctx.Err() != nil {
        log.Printf("⚠️  Report generation cancelled: %v", ctx.Err())
        return nil, ctx.Err()
    }
    
    log.Printf("🎉 Report generation complete! %d categories processed", len(results))
    return results, nil
}
