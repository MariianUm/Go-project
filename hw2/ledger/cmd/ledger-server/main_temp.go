package main

import (
    "context"
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "sync"
    "time"
    
    "github.com/gorilla/mux"
    _ "github.com/mattn/go-sqlite3"
)

func main() {
    // Use SQLite for testing
    db, err := sql.Open("sqlite3", "./cashcraft.db")
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    defer db.Close()

    // Create tables if not exist
    if err := createTables(db); err != nil {
        log.Fatal("Failed to create tables:", err)
    }

    // Insert test data
    if err := insertTestData(db); err != nil {
        log.Println("Note: Test data insertion failed:", err)
    }

    r := mux.NewRouter()
    
    // Reports endpoint with concurrent processing
    r.HandleFunc("/reports/summary", func(w http.ResponseWriter, r *http.Request) {
        from := r.URL.Query().Get("from")
        to := r.URL.Query().Get("to")
        
        if from == "" || to == "" {
            http.Error(w, `{"error": "Parameters 'from' and 'to' are required"}`, http.StatusBadRequest)
            return
        }

        // Use request context for cancellation
        report, err := generateReportConcurrently(r.Context(), db, from, to)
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

    log.Println("🚀 Ledger Service (SQLite for testing)")
    log.Println("📡 Server running on :8080")
    
    server := &http.Server{
        Addr:         ":8080",
        Handler:      r,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
    }
    
    log.Fatal(server.ListenAndServe())
}

func createTables(db *sql.DB) error {
    transactionsTable := `
    CREATE TABLE IF NOT EXISTS transactions (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        amount REAL NOT NULL,
        category TEXT NOT NULL,
        description TEXT,
        date TEXT NOT NULL,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP
    )`

    budgetsTable := `
    CREATE TABLE IF NOT EXISTS budgets (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        category TEXT UNIQUE NOT NULL,
        limit_amount REAL NOT NULL,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP
    )`

    if _, err := db.Exec(transactionsTable); err != nil {
        return fmt.Errorf("create transactions table: %w", err)
    }
    if _, err := db.Exec(budgetsTable); err != nil {
        return fmt.Errorf("create budgets table: %w", err)
    }
    return nil
}

func insertTestData(db *sql.DB) error {
    // Insert test transactions
    transactions := []struct{
        amount float64
        category string
        description string
        date string
    }{
        {100.50, "food", "Groceries", "2024-01-15"},
        {50.00, "transport", "Bus ticket", "2024-01-16"},
        {200.00, "entertainment", "Cinema", "2024-01-17"},
    }

    for _, t := range transactions {
        _, err := db.Exec(
            "INSERT INTO transactions (amount, category, description, date) VALUES (?, ?, ?, ?)",
            t.amount, t.category, t.description, t.date,
        )
        if err != nil {
            return err
        }
    }
    return nil
}

func generateReportConcurrently(ctx context.Context, db *sql.DB, from, to string) (map[string]float64, error) {
    // Get distinct categories
    rows, err := db.QueryContext(ctx, "SELECT DISTINCT category FROM transactions")
    if err != nil {
        return nil, fmt.Errorf("get categories: %w", err)
    }
    defer rows.Close()

    var categories []string
    for rows.Next() {
        var category string
        if err := rows.Scan(&category); err != nil {
            return nil, err
        }
        categories = append(categories, category)
    }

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

    // Concurrent processing
    var wg sync.WaitGroup
    results := make(map[string]float64)
    var mu sync.Mutex
    errChan := make(chan error, len(categories))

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

            var total float64
            err := db.QueryRowContext(ctx,
                "SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE category = ? AND date BETWEEN ? AND ?",
                cat, from, to,
            ).Scan(&total)
            
            if err != nil {
                errChan <- fmt.Errorf("category %s: %w", cat, err)
                return
            }

            mu.Lock()
            results[cat] = total
            mu.Unlock()
        }(category)
    }

    wg.Wait()
    close(errChan)

    for err := range errChan {
        if err != nil {
            return nil, err
        }
    }

    if ctx.Err() != nil {
        return nil, ctx.Err()
    }

    return results, nil
}
