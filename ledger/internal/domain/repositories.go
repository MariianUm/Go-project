package domain

import "context"

// BudgetRepository defines the interface for budget data access
type BudgetRepository interface {
    CreateOrUpdate(ctx context.Context, budget Budget) error
    FindByCategory(ctx context.Context, category string) (*Budget, error)
    FindAll(ctx context.Context) ([]Budget, error)
}

// TransactionRepository defines the interface for transaction data access
type TransactionRepository interface {
    Create(ctx context.Context, transaction Transaction) error
    FindAll(ctx context.Context) ([]Transaction, error)
    SumAmountByCategory(ctx context.Context, category string) (float64, error)
}
