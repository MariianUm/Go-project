package main

import (
    "database/sql"
    "fmt"
    "log"
    "os"
    
    _ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
    dsn := "postgres://postgres:postgres@localhost:5432/cashcraft?sslmode=disable"
    if envDSN := os.Getenv("DATABASE_URL"); envDSN != "" {
        dsn = envDSN
    }
    
    db, err := sql.Open("pgx", dsn)
    if err != nil {
        log.Fatal("Failed to open database:", err)
    }
    defer db.Close()
    
    // Проверяем существование таблиц
    tables := []string{"budgets", "expenses"}
    for _, table := range tables {
        var exists bool
        err = db.QueryRow("SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = $1)", table).Scan(&exists)
        if err != nil {
            log.Printf("Error checking table %s: %v", table, err)
            continue
        }
        if exists {
            fmt.Printf("✅ Table '%s' exists\n", table)
        } else {
            fmt.Printf("❌ Table '%s' does not exist\n", table)
        }
    }
}
