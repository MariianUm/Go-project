package main

import (
    "context"
    "encoding/json"
    "fmt"
    "io"
    "log"
    "net/http"
    "os"
    "time"
    
    "github.com/gorilla/mux"
)

func main() {
    // Get ledger URL from environment or use default
    ledgerURL := os.Getenv("LEDGER_URL")
    if ledgerURL == "" {
        ledgerURL = "http://localhost:8080"
    }
    
    // Create HTTP client
    client := &http.Client{
        Timeout: 30 * time.Second,
    }

    r := mux.NewRouter()
    
    // Apply timeout middleware to all routes
    timeoutStr := os.Getenv("REQUEST_TIMEOUT")
    if timeoutStr == "" {
        timeoutStr = "2s" // Default timeout
    }
    
    timeout, err := time.ParseDuration(timeoutStr)
    if err != nil {
        log.Printf("Invalid timeout duration %s, using default 2s", timeoutStr)
        timeout = 2 * time.Second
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
    
    // Reports endpoint
    r.HandleFunc("/api/reports/summary", func(w http.ResponseWriter, r *http.Request) {
        from := r.URL.Query().Get("from")
        to := r.URL.Query().Get("to")

        if from == "" || to == "" {
            sendError(w, "Parameters 'from' and 'to' are required", http.StatusBadRequest)
            return
        }

        if !isValidDate(from) || !isValidDate(to) {
            sendError(w, "Invalid date format. Use YYYY-MM-DD", http.StatusBadRequest)
            return
        }

        log.Printf("📊 Gateway: Requesting report from %s to %s", from, to)

        // Create request to ledger service
        ledgerReqURL := fmt.Sprintf("%s/reports/summary?from=%s&to=%s", 
            ledgerURL, from, to)
        
        req, err := http.NewRequestWithContext(r.Context(), "GET", ledgerReqURL, nil)
        if err != nil {
            sendError(w, "Failed to create request", http.StatusInternalServerError)
            return
        }

        // Execute request
        resp, err := client.Do(req)
        if err != nil {
            if r.Context().Err() == context.DeadlineExceeded {
                log.Println("⏰ Gateway: Request timeout")
                sendError(w, "Request timeout", http.StatusGatewayTimeout)
            } else {
                log.Printf("❌ Gateway: Failed to get report: %v", err)
                sendError(w, "Failed to get report: "+err.Error(), http.StatusInternalServerError)
            }
            return
        }
        defer resp.Body.Close()

        if resp.StatusCode != http.StatusOK {
            body, _ := io.ReadAll(resp.Body)
            log.Printf("⚠️ Gateway: Ledger service error: %d - %s", resp.StatusCode, string(body))
            sendError(w, fmt.Sprintf("Ledger service error: %s", string(body)), resp.StatusCode)
            return
        }

        // Forward successful response
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        
        _, err = io.Copy(w, resp.Body)
        if err != nil {
            sendError(w, "Failed to write response", http.StatusInternalServerError)
        }
    }).Methods("GET")
    
    // Other endpoints
    r.HandleFunc("/api/budgets", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{"status": "ready", "message": "Budgets endpoint"}`))
    }).Methods("POST", "GET")
    
    r.HandleFunc("/api/transactions", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{"status": "ready", "message": "Transactions endpoint"}`))
    }).Methods("POST", "GET")

    log.Printf("🚀 Gateway Service with timeout: %v", timeout)
    log.Printf("🔗 Connected to Ledger: %s", ledgerURL)
    log.Println("📡 Server running on :8081")
    log.Println("--- Available endpoints ---")
    log.Println("GET /api/reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD")
    log.Println("POST/GET /api/budgets")
    log.Println("POST/GET /api/transactions")
    log.Println("----------------------------")
    
    log.Fatal(http.ListenAndServe(":8081", r))
}

func sendError(w http.ResponseWriter, message string, statusCode int) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(map[string]string{
        "error": message,
    })
}

func isValidDate(date string) bool {
    if len(date) != 10 {
        return false
    }
    _, err := time.Parse("2006-01-02", date)
    return err == nil
}
