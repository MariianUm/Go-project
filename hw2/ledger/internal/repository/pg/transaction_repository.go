package pg

import (
    "context"
    "database/sql"
    "fmt"
    "log"
    "github.com/marybecks/hw2/ledger/internal/domain"
)

type TransactionRepository struct {
    db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
    return &TransactionRepository{db: db}
}

// GetCategories returns distinct categories from transactions
func (r *TransactionRepository) GetCategories(ctx context.Context) ([]string, error) {
    query := `SELECT DISTINCT category FROM transactions`
    
    rows, err := r.db.QueryContext(ctx, query)
    if err != nil {
        return nil, fmt.Errorf("failed to get categories: %w", err)
    }
    defer rows.Close()

    var categories []string
    for rows.Next() {
        var category string
        if err := rows.Scan(&category); err != nil {
            return nil, err
        }
        categories = append(categories, category)
    }

    return categories, nil
}

// GetSumByCategory calculates total amount for a category in period
func (r *TransactionRepository) GetSumByCategory(ctx context.Context, category, from, to string) (float64, error) {
    query := `SELECT COALESCE(SUM(amount), 0) FROM transactions 
              WHERE category = $1 AND date BETWEEN $2 AND $3`
    
    var total float64
    err := r.db.QueryRowContext(ctx, query, category, from, to).Scan(&total)
    if err != nil {
        return 0, fmt.Errorf("failed to get sum for category %s: %w", category, err)
    }

    return total, nil
}

// Create transaction method
func (r *TransactionRepository) Create(ctx context.Context, transaction *domain.Transaction) error {
    query := `INSERT INTO transactions (amount, category, description, date) 
              VALUES ($1, $2, $3, $4) RETURNING id, created_at`
    
    err := r.db.QueryRowContext(ctx, query,
        transaction.Amount,
        transaction.Category,
        transaction.Description,
        transaction.Date,
    ).Scan(&transaction.ID, &transaction.CreatedAt)
    
    if err != nil {
        return fmt.Errorf("failed to create transaction: %w", err)
    }
    
    return nil
}

// CheckBudget проверяет, не превышен ли бюджет для категории
func (r *TransactionRepository) CheckBudget(ctx context.Context, category string, amount float64) (bool, error) {
    query := `SELECT 
        COALESCE(SUM(t.amount), 0) as spent,
        COALESCE(b.limit_amount, 0) as budget_limit
    FROM transactions t
    LEFT JOIN budgets b ON t.category = b.category
    WHERE t.category = $1
    GROUP BY b.limit_amount`
    
    var spent, limit float64
    err := r.db.QueryRowContext(ctx, query, category).Scan(&spent, &limit)
    
    if err != nil && err != sql.ErrNoRows {
        return false, fmt.Errorf("failed to check budget: %w", err)
    }
    
    // Если бюджет не установлен, всегда разрешаем
    if limit == 0 {
        return true, nil
    }
    
    // Проверяем, не превысит ли новая транзакция бюджет
    return (spent + amount) <= limit, nil
}

// BulkCreate создает несколько транзакций (для простоты, но мы будем использовать worker pool)
func (r *TransactionRepository) BulkCreate(ctx context.Context, transactions []domain.Transaction) (int64, []domain.ImportError, error) {
    // Этот метод не будет использоваться в worker pool, оставляем для совместимости
    return 0, nil, nil
}
