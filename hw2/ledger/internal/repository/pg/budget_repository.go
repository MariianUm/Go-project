package pg

import (
    "context"
    "database/sql"
    "github.com/marybecks/hw2/ledger/internal/domain"

    _ "github.com/jackc/pgx/v5/stdlib"
)

type budgetRepository struct {
    db *sql.DB
}

// NewBudgetRepository creates a new PostgreSQL budget repository
func NewBudgetRepository(db *sql.DB) domain.BudgetRepository {
    return &budgetRepository{db: db}
}

func (r *budgetRepository) CreateOrUpdate(ctx context.Context, budget domain.Budget) error {
    query := `
        INSERT INTO budgets (category, limit_amount) 
        VALUES ($1, $2) 
        ON CONFLICT (category) 
        DO UPDATE SET limit_amount = EXCLUDED.limit_amount
    `
    _, err := r.db.ExecContext(ctx, query, budget.Category, budget.LimitAmount)
    return err
}

func (r *budgetRepository) FindByCategory(ctx context.Context, category string) (*domain.Budget, error) {
    query := `SELECT category, limit_amount FROM budgets WHERE category = $1`
    
    var budget domain.Budget
    err := r.db.QueryRowContext(ctx, query, category).Scan(&budget.Category, &budget.LimitAmount)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    
    return &budget, nil
}

func (r *budgetRepository) FindAll(ctx context.Context) ([]domain.Budget, error) {
    query := `SELECT category, limit_amount FROM budgets ORDER BY category`
    
    rows, err := r.db.QueryContext(ctx, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var budgets []domain.Budget
    for rows.Next() {
        var budget domain.Budget
        if err := rows.Scan(&budget.Category, &budget.LimitAmount); err != nil {
            return nil, err
        }
        budgets = append(budgets, budget)
    }
    
    return budgets, nil
}
