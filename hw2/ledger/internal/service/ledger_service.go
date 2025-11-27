package service

import (
    "context"
    "github.com/marybecks/hw2/ledger/internal/domain"
)

// LedgerService defines the application service interface
type LedgerService interface {
    SetBudget(ctx context.Context, budget domain.Budget) error
    ListBudgets(ctx context.Context) ([]domain.Budget, error)
    AddTransaction(ctx context.Context, transaction domain.Transaction) error
    ListTransactions(ctx context.Context) ([]domain.Transaction, error)
}

type ledgerService struct {
    budgetRepo     domain.BudgetRepository
    transactionRepo domain.TransactionRepository
}

// NewLedgerService creates a new ledger service
func NewLedgerService(
    budgetRepo domain.BudgetRepository,
    transactionRepo domain.TransactionRepository,
) LedgerService {
    return &ledgerService{
        budgetRepo:     budgetRepo,
        transactionRepo: transactionRepo,
    }
}

func (s *ledgerService) SetBudget(ctx context.Context, budget domain.Budget) error {
    if err := budget.Validate(); err != nil {
        return domain.ErrValidation
    }
    return s.budgetRepo.CreateOrUpdate(ctx, budget)
}

func (s *ledgerService) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
    return s.budgetRepo.FindAll(ctx)
}

func (s *ledgerService) AddTransaction(ctx context.Context, transaction domain.Transaction) error {
    // Validate transaction
    if err := transaction.Validate(); err != nil {
        return domain.ErrValidation
    }

    // Check budget constraints
    budget, err := s.budgetRepo.FindByCategory(ctx, transaction.Category)
    if err != nil {
        return err
    }

    // If budget exists, check if transaction would exceed it
    if budget != nil {
        spent, err := s.transactionRepo.SumAmountByCategory(ctx, transaction.Category)
        if err != nil {
            return err
        }

        if spent+transaction.Amount > budget.LimitAmount {
            return domain.ErrBudgetExceeded
        }
    }

    // Create transaction
    return s.transactionRepo.Create(ctx, transaction)
}

func (s *ledgerService) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
    return s.transactionRepo.FindAll(ctx)
}
