package db

import (
    "database/sql"
    "fmt"
    _ "github.com/lib/pq"
)

type Database struct {
    DB *sql.DB
}

// NewDatabase creates a new database connection
func NewDatabase(databaseURL string) (*Database, error) {
    db, err := sql.Open("postgres", databaseURL)
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
    }

    // Test connection
    if err := db.Ping(); err != nil {
        return nil, fmt.Errorf("failed to ping database: %w", err)
    }

    return &Database{DB: db}, nil
}

// Close closes the database connection
func (d *Database) Close() error {
    return d.DB.Close()
}
