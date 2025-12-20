package pg

import (
    "database/sql"
)

type BudgetRepository struct {
    db *sql.DB
}

func NewBudgetRepository(db *sql.DB) *BudgetRepository {
    return &BudgetRepository{db: db}
}

// Add methods as needed
