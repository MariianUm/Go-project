package pg

import (
    "context"
    "database/sql"
    "github.com/marybecks/hw2/ledger/internal/domain"

    _ "github.com/jackc/pgx/v5/stdlib"
)

type transactionRepository struct {
    db *sql.DB
}

// NewTransactionRepository creates a new PostgreSQL transaction repository
func NewTransactionRepository(db *sql.DB) domain.TransactionRepository {
    return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(ctx context.Context, transaction domain.Transaction) error {
    query := `INSERT INTO expenses (amount, category, description, date) VALUES ($1, $2, $3, $4) RETURNING id`
    return r.db.QueryRowContext(ctx, query, transaction.Amount, transaction.Category, transaction.Description, transaction.Date).Scan(&transaction.ID)
}

func (r *transactionRepository) FindAll(ctx context.Context) ([]domain.Transaction, error) {
    query := `SELECT id, amount, category, description, date FROM expenses ORDER BY date DESC, id DESC`
    
    rows, err := r.db.QueryContext(ctx, query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var transactions []domain.Transaction
    for rows.Next() {
        var transaction domain.Transaction
        if err := rows.Scan(&transaction.ID, &transaction.Amount, &transaction.Category, &transaction.Description, &transaction.Date); err != nil {
            return nil, err
        }
        transactions = append(transactions, transaction)
    }
    
    return transactions, nil
}

func (r *transactionRepository) SumAmountByCategory(ctx context.Context, category string) (float64, error) {
    query := `SELECT COALESCE(SUM(amount), 0) FROM expenses WHERE category = $1`
    
    var total float64
    err := r.db.QueryRowContext(ctx, query, category).Scan(&total)
    if err != nil {
        return 0, err
    }
    
    return total, nil
}
