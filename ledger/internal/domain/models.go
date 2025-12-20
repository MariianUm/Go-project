package domain

import (
    "errors"
    "time"
)

// Domain errors
var (
    ErrBudgetExceeded = errors.New("budget exceeded")
    ErrValidation     = errors.New("validation error")
)

// Budget represents a budget domain model
type Budget struct {
    Category    string  `json:"category"`
    LimitAmount float64 `json:"limit_amount"`
}

// Transaction represents a transaction domain model
type Transaction struct {
    ID          int       `json:"id"`
    Amount      float64   `json:"amount"`
    Category    string    `json:"category"`
    Description string    `json:"description"`
    Date        string    `json:"date"`
    CreatedAt   time.Time `json:"created_at"`
}

// CategorySummary represents summary for a category
type CategorySummary struct {
    Category string  `json:"category"`
    Total    float64 `json:"total"`
}

// ImportResult represents result of bulk import
type ImportResult struct {
    Accepted int64          `json:"accepted"`
    Rejected int64          `json:"rejected"`
    Errors   []ImportError  `json:"errors"`
}

// ImportError represents error for specific transaction in bulk import
type ImportError struct {
    Index   int    `json:"index"`
    Error   string `json:"error"`
}

// Job represents a transaction processing job
type Job struct {
    Index       int
    Transaction Transaction
}

// Result represents result of processing a job
type Result struct {
    Index int
    Error error
}

// Validate validates transaction fields
func (t Transaction) Validate() error {
    if t.Category == "" {
        return errors.New("category is required")
    }
    if t.Amount <= 0 {
        return errors.New("amount must be positive")
    }
    if t.Date == "" {
        return errors.New("date is required")
    }
    return nil
}

// Validate validates budget fields
func (b Budget) Validate() error {
    if b.Category == "" {
        return errors.New("category is required")
    }
    if b.LimitAmount <= 0 {
        return errors.New("limit amount must be positive")
    }
    return nil
}
