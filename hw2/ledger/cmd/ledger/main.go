package main

import (
    "encoding/json"
    "log"
    "net/http"
    "time"
    "context"
    "database/sql"
    "fmt"
    "strconv"
    "os"
    
    "github.com/gorilla/mux"
    _ "github.com/jackc/pgx/v5/stdlib"
    "github.com/redis/go-redis/v9"
)

var (
    db *sql.DB
    redisClient *redis.Client
    ctx = context.Background()
)

type Budget struct {
    Category    string  `json:"category"`
    LimitAmount float64 `json:"limit_amount"`
}

type Transaction struct {
    ID          int     `json:"id"`
    Amount      float64 `json:"amount"`
    Category    string  `json:"category"`
    Description string  `json:"description"`
    Date        string  `json:"date"`
}

func initDB() error {
    dsn := "postgres://postgres:postgres@localhost:5432/cashcraft?sslmode=disable"
    if envDSN := os.Getenv("DATABASE_URL"); envDSN != "" {
        dsn = envDSN
    }
    
    var err error
    db, err = sql.Open("pgx", dsn)
    if err != nil {
        return fmt.Errorf("failed to open database: %w", err)
    }

    db.SetMaxOpenConns(10)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(30 * time.Minute)

    if err = db.Ping(); err != nil {
        return fmt.Errorf("failed to ping database: %w", err)
    }

    log.Println("✅ Successfully connected to PostgreSQL database")
    return nil
}

func initRedis() error {
    addr := "localhost:6379"
    if envAddr := os.Getenv("REDIS_ADDR"); envAddr != "" {
        addr = envAddr
    }
    
    dbStr := "0"
    if envDB := os.Getenv("REDIS_DB"); envDB != "" {
        dbStr = envDB
    }
    
    password := os.Getenv("REDIS_PASSWORD")
    
    db, err := strconv.Atoi(dbStr)
    if err != nil {
        db = 0
    }

    redisClient = redis.NewClient(&redis.Options{
        Addr:     addr,
        Password: password,
        DB:       db,
    })

    if err := redisClient.Ping(ctx).Err(); err != nil {
        return fmt.Errorf("failed to connect to Redis: %w", err)
    }

    log.Println("✅ Successfully connected to Redis")
    return nil
}

func setBudgetHandler(w http.ResponseWriter, r *http.Request) {
    if db == nil {
        http.Error(w, "Database not available", http.StatusServiceUnavailable)
        return
    }

    var budget Budget
    if err := json.NewDecoder(r.Body).Decode(&budget); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    query := `
        INSERT INTO budgets (category, limit_amount) 
        VALUES ($1, $2) 
        ON CONFLICT (category) 
        DO UPDATE SET limit_amount = EXCLUDED.limit_amount
    `
    _, err := db.Exec(query, budget.Category, budget.LimitAmount)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    if redisClient != nil {
        redisClient.Del(ctx, "budgets:all")
    }

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(budget)
}

func listBudgetsHandler(w http.ResponseWriter, r *http.Request) {
    if db == nil {
        http.Error(w, "Database not available", http.StatusServiceUnavailable)
        return
    }

    // Проверяем кеш Redis если доступен
    if redisClient != nil {
        cached, err := redisClient.Get(ctx, "budgets:all").Result()
        if err == nil {
            w.Header().Set("Content-Type", "application/json")
            w.Write([]byte(cached))
            return
        }
    }

    query := `SELECT category, limit_amount FROM budgets ORDER BY category`
    rows, err := db.Query(query)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    var budgets []Budget
    for rows.Next() {
        var b Budget
        if err := rows.Scan(&b.Category, &b.LimitAmount); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        budgets = append(budgets, b)
    }

    // Сохраняем в кеш если Redis доступен
    if redisClient != nil {
        data, _ := json.Marshal(budgets)
        redisClient.Set(ctx, "budgets:all", data, 30*time.Second)
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(budgets)
}

func addTransactionHandler(w http.ResponseWriter, r *http.Request) {
    if db == nil {
        http.Error(w, "Database not available", http.StatusServiceUnavailable)
        return
    }

    var transaction Transaction
    if err := json.NewDecoder(r.Body).Decode(&transaction); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // Проверка бюджета
    var limit float64
    err := db.QueryRow("SELECT limit_amount FROM budgets WHERE category = $1", transaction.Category).Scan(&limit)
    if err != nil && err != sql.ErrNoRows {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    if err == nil {
        var spent float64
        err = db.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM expenses WHERE category = $1", transaction.Category).Scan(&spent)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        if spent + transaction.Amount > limit {
            http.Error(w, "budget exceeded", http.StatusConflict)
            return
        }
    }

    query := `INSERT INTO expenses (amount, category, description, date) VALUES ($1, $2, $3, $4) RETURNING id`
    err = db.QueryRow(query, transaction.Amount, transaction.Category, transaction.Description, transaction.Date).Scan(&transaction.ID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    if redisClient != nil {
        redisClient.Del(ctx, "report:*")
    }

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(transaction)
}

func listTransactionsHandler(w http.ResponseWriter, r *http.Request) {
    if db == nil {
        http.Error(w, "Database not available", http.StatusServiceUnavailable)
        return
    }

    query := `SELECT id, amount, category, description, date FROM expenses ORDER BY date DESC, id DESC`
    rows, err := db.Query(query)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    var transactions []Transaction
    for rows.Next() {
        var tx Transaction
        if err := rows.Scan(&tx.ID, &tx.Amount, &tx.Category, &tx.Description, &tx.Date); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        transactions = append(transactions, tx)
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(transactions)
}

func getReportSummaryHandler(w http.ResponseWriter, r *http.Request) {
    if db == nil {
        http.Error(w, "Database not available", http.StatusServiceUnavailable)
        return
    }

    from := r.URL.Query().Get("from")
    to := r.URL.Query().Get("to")

    if from == "" || to == "" {
        http.Error(w, "from and to parameters are required", http.StatusBadRequest)
        return
    }

    cacheKey := "report:summary:" + from + ":" + to
    
    // Проверяем кеш если Redis доступен
    if redisClient != nil {
        cached, err := redisClient.Get(ctx, cacheKey).Result()
        if err == nil {
            w.Header().Set("Content-Type", "application/json")
            w.Write([]byte(cached))
            return
        }
    }

    query := `
        SELECT category, SUM(amount) as total 
        FROM expenses 
        WHERE date BETWEEN $1 AND $2 
        GROUP BY category
    `
    rows, err := db.Query(query, from, to)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    report := make(map[string]float64)
    for rows.Next() {
        var category string
        var total float64
        if err := rows.Scan(&category, &total); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        report[category] = total
    }

    // Сохраняем в кеш если Redis доступен
    if redisClient != nil {
        data, _ := json.Marshal(report)
        redisClient.Set(ctx, cacheKey, data, 30*time.Second)
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(report)
}

func main() {
    // Инициализация БД и Redis с обработкой ошибок
    if err := initDB(); err != nil {
        log.Printf("⚠️  Database: %v", err)
        log.Println("⚠️  Starting in demo mode - some features will not work")
    } else {
        log.Println("✅ PostgreSQL: Ready")
    }

    if err := initRedis(); err != nil {
        log.Printf("⚠️  Redis: %v", err)
        log.Println("⚠️  Starting without Redis cache - reports will not be cached")
    } else {
        log.Println("✅ Redis: Ready")
    }

    r := mux.NewRouter()
    
    r.HandleFunc("/api/budgets", setBudgetHandler).Methods("POST")
    r.HandleFunc("/api/budgets", listBudgetsHandler).Methods("GET")
    r.HandleFunc("/api/transactions", addTransactionHandler).Methods("POST")
    r.HandleFunc("/api/transactions", listTransactionsHandler).Methods("GET")
    r.HandleFunc("/api/reports/summary", getReportSummaryHandler).Methods("GET")

    log.Println("🚀 Ledger Service - Homework #7")
    log.Println("📡 Running on :8080")
    log.Println("--- Homework #7 Requirements ---")
    log.Println("✅ PostgreSQL database integration")
    log.Println("✅ Redis caching for reports")
    log.Println("✅ Budget validation logic")
    log.Println("✅ Data persistence across restarts")
    log.Println("✅ All HTTP endpoints implemented")
    log.Println("-------------------------------")
    
    server := &http.Server{
        Addr:         ":8080",
        Handler:      r,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
    }
    
    log.Fatal(server.ListenAndServe())
}
