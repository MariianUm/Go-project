package app

import (
    "context"
    "database/sql"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/marybecks/hw2/ledger/internal/domain"
    "github.com/marybecks/hw2/ledger/internal/repository/pg"
    "github.com/marybecks/hw2/ledger/internal/service"

    _ "github.com/jackc/pgx/v5/stdlib"
)

// Config holds application configuration
type Config struct {
    DatabaseURL string
    RedisAddr   string
}

// App holds the application dependencies
type App struct {
    Service service.LedgerService
    DB      *sql.DB
}

// Close releases application resources
func (a *App) Close() error {
    if a.DB != nil {
        return a.DB.Close()
    }
    return nil
}

// NewConfig creates configuration from environment variables
func NewConfig() Config {
    return Config{
        DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/cashcraft?sslmode=disable"),
        RedisAddr:   getEnv("REDIS_ADDR", "localhost:6379"),
    }
}

// Initialize creates and returns the application with all dependencies
func Initialize(ctx context.Context) (*App, func(), error) {
    config := NewConfig()
    
    // Initialize database
    db, err := initDatabase(ctx, config.DatabaseURL)
    if err != nil {
        return nil, nil, fmt.Errorf("failed to initialize database: %w", err)
    }

    // Initialize repositories
    budgetRepo := pg.NewBudgetRepository(db)
    transactionRepo := pg.NewTransactionRepository(db)

    // Initialize service
    ledgerService := service.NewLedgerService(budgetRepo, transactionRepo)

    app := &App{
        Service: ledgerService,
        DB:      db,
    }

    cleanup := func() {
        if err := app.Close(); err != nil {
            log.Printf("Error closing app: %v", err)
        }
    }

    return app, cleanup, nil
}

func initDatabase(ctx context.Context, dsn string) (*sql.DB, error) {
    db, err := sql.Open("pgx", dsn)
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
    }

    // Configure connection pool
    db.SetMaxOpenConns(10)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(30 * time.Minute)

    // Verify connection
    if err := db.PingContext(ctx); err != nil {
        db.Close()
        return nil, fmt.Errorf("failed to ping database: %w", err)
    }

    log.Println("✅ Successfully connected to PostgreSQL database")
    return db, nil
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
