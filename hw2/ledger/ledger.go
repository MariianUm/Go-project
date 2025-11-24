package ledger

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"ledger/internal/cache"
	"ledger/internal/db"
)

type Ledger struct {
	// Теперь данные хранятся в БД, локальные структуры не нужны
}

func NewLedger() *Ledger {
	// Инициализируем подключения
	if err := db.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	if err := cache.InitRedis(); err != nil {
		log.Printf("Warning: Failed to initialize Redis: %v", err)
		log.Println("Continuing without cache...")
	}

	return &Ledger{}
}

// Reset теперь не нужен для продакшена, но оставим для тестов
func (l *Ledger) Reset() {
	// Для тестов можно очистить таблицы, но в продакшене это опасно
	log.Println("Reset called - this is no-op in production")
}

func (l *Ledger) AddTransaction(t *Transaction) error {
	if err := t.Validate(); err != nil {
		return fmt.Errorf("transaction validation failed: %w", err)
	}

	// Проверяем бюджет перед добавлением
	if exceeded, err := l.wouldExceedBudget(t); exceeded {
		return fmt.Errorf("budget exceeded: %w", err)
	}

	// Вставляем транзакцию в БД
	query := `INSERT INTO expenses (amount, category, description, date) 
	          VALUES ($1, $2, $3, $4) RETURNING id`
	
	var id int
	err := db.DB.QueryRow(query, t.Amount, t.Category, "", t.Date).Scan(&id)
	if err != nil {
		return fmt.Errorf("failed to insert transaction: %w", err)
	}

	t.ID = fmt.Sprintf("%d", id)
	t.CreatedAt = time.Now()

	log.Printf("Transaction added successfully: %s - %.2f", t.Category, t.Amount)
	
	// Инвалидируем кэш отчетов
	l.invalidateReportCache()
	
	return nil
}

func (l *Ledger) wouldExceedBudget(t *Transaction) (bool, error) {
	// Доходы не проверяем на бюджет
	if t.Type == "income" {
		return false, nil
	}

	// Находим бюджет для категории
	var budgetLimit float64
	err := db.DB.QueryRow(
		"SELECT limit_amount FROM budgets WHERE category = $1", 
		t.Category,
	).Scan(&budgetLimit)

	if err == sql.ErrNoRows {
		// Бюджета нет - ограничений нет
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to query budget: %w", err)
	}

	// Считаем уже потраченную сумму
	var totalSpent float64
	err = db.DB.QueryRow(
		"SELECT COALESCE(SUM(amount), 0) FROM expenses WHERE category = $1",
		t.Category,
	).Scan(&totalSpent)

	if err != nil {
		return false, fmt.Errorf("failed to calculate spent amount: %w", err)
	}

	// Проверяем, не превысит ли новая транзакция бюджет
	if (totalSpent + t.Amount) > budgetLimit {
		return true, ErrBudgetExceeded
	}

	return false, nil
}

func (l *Ledger) AddBudget(b *Budget) error {
	if err := b.Validate(); err != nil {
		return fmt.Errorf("budget validation failed: %w", err)
	}

	// UPSERT бюджета
	query := `INSERT INTO budgets (category, limit_amount) 
	          VALUES ($1, $2) 
	          ON CONFLICT (category) 
	          DO UPDATE SET limit_amount = EXCLUDED.limit_amount`
	
	_, err := db.DB.Exec(query, b.Category, b.Limit)
	if err != nil {
		return fmt.Errorf("failed to upsert budget: %w", err)
	}

	log.Printf("Budget added successfully: %s - %.2f", b.Category, b.Limit)
	
	// Инвалидируем кэш бюджетов
	l.invalidateBudgetsCache()
	
	return nil
}

func (l *Ledger) GetTransactions() []*Transaction {
	query := `SELECT id, amount, category, description, date 
	          FROM expenses 
	          ORDER BY date DESC, id DESC`
	
	rows, err := db.DB.Query(query)
	if err != nil {
		log.Printf("Failed to query transactions: %v", err)
		return []*Transaction{}
	}
	defer rows.Close()

	var transactions []*Transaction
	for rows.Next() {
		var t Transaction
		var id int
		var description sql.NullString
		
		err := rows.Scan(&id, &t.Amount, &t.Category, &description, &t.Date)
		if err != nil {
			log.Printf("Failed to scan transaction: %v", err)
			continue
		}
		
		t.ID = fmt.Sprintf("%d", id)
		t.Type = "expense" // Все транзакции в expenses - расходы
		if description.Valid {
			// Можно добавить поле Description в Transaction при необходимости
		}
		
		transactions = append(transactions, &t)
	}

	return transactions
}

func (l *Ledger) GetBudgets() []*Budget {
	// Пробуем получить из кэша
	if budgets, err := l.getBudgetsFromCache(); err == nil {
		log.Println("Budgets retrieved from cache")
		return budgets
	}

	// Если нет в кэше, получаем из БД
	query := "SELECT category, limit_amount FROM budgets ORDER BY category"
	
	rows, err := db.DB.Query(query)
	if err != nil {
		log.Printf("Failed to query budgets: %v", err)
		return []*Budget{}
	}
	defer rows.Close()

	var budgets []*Budget
	for rows.Next() {
		var b Budget
		err := rows.Scan(&b.Category, &b.Limit)
		if err != nil {
			log.Printf("Failed to scan budget: %v", err)
			continue
		}
		
		budgets = append(budgets, &b)
	}

	// Сохраняем в кэш
	l.setBudgetsToCache(budgets)
	
	return budgets
}

func (l *Ledger) CheckBudget(category string) (float64, float64, bool) {
	var totalSpent float64
	var budgetLimit float64

	// Получаем бюджет
	err := db.DB.QueryRow(
		"SELECT limit_amount FROM budgets WHERE category = $1", 
		category,
	).Scan(&budgetLimit)

	if err == sql.ErrNoRows {
		return 0, 0, false
	}
	if err != nil {
		log.Printf("Failed to query budget: %v", err)
		return 0, 0, false
	}

	// Считаем потраченную сумму
	err = db.DB.QueryRow(
		"SELECT COALESCE(SUM(amount), 0) FROM expenses WHERE category = $1",
		category,
	).Scan(&totalSpent)

	if err != nil {
		log.Printf("Failed to calculate spent amount: %v", err)
		return 0, 0, false
	}

	return totalSpent, budgetLimit, true
}

// GetReportSummary возвращает сводку отчетов с кэшированием
func (l *Ledger) GetReportSummary(from, to string) (map[string]interface{}, error) {
	// Пробуем получить из кэша
	if report, err := l.getReportFromCache(from, to); err == nil {
		log.Println("Report retrieved from cache")
		return report, nil
	}

	// Если нет в кэше, вычисляем
	report, err := l.calculateReport(from, to)
	if err != nil {
		return nil, err
	}

	// Сохраняем в кэш
	l.setReportToCache(from, to, report)
	
	return report, nil
}

func (l *Ledger) calculateReport(from, to string) (map[string]interface{}, error) {
	query := `SELECT category, SUM(amount) as total 
	          FROM expenses 
	          WHERE date BETWEEN $1 AND $2 
	          GROUP BY category 
	          ORDER BY total DESC`
	
	rows, err := db.DB.Query(query, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate report: %w", err)
	}
	defer rows.Close()

	report := make(map[string]interface{})
	categories := make([]map[string]interface{}, 0)
	total := 0.0

	for rows.Next() {
		var category string
		var amount float64
		
		err := rows.Scan(&category, &amount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan report row: %w", err)
		}
		
		categories = append(categories, map[string]interface{}{
			"category": category,
			"amount":   amount,
		})
		total += amount
	}

	report["period"] = map[string]string{"from": from, "to": to}
	report["categories"] = categories
	report["total"] = total
	report["generated_at"] = time.Now().Format(time.RFC3339)

	return report, nil
}

// Методы для работы с кэшем
func (l *Ledger) getBudgetsFromCache() ([]*Budget, error) {
	if cache.Client == nil {
		return nil, errors.New("redis not available")
	}

	ctx := context.Background()
	data, err := cache.Client.Get(ctx, "budgets:all").Result()
	if err == redis.Nil {
		return nil, errors.New("not found in cache")
	}
	if err != nil {
		return nil, err
	}

	var budgets []*Budget
	err = json.Unmarshal([]byte(data), &budgets)
	return budgets, err
}

func (l *Ledger) setBudgetsToCache(budgets []*Budget) error {
	if cache.Client == nil {
		return nil
	}

	ctx := context.Background()
	data, err := json.Marshal(budgets)
	if err != nil {
		return err
	}

	return cache.Client.Set(ctx, "budgets:all", data, 30*time.Second).Err()
}

func (l *Ledger) invalidateBudgetsCache() error {
	if cache.Client == nil {
		return nil
	}

	ctx := context.Background()
	return cache.Client.Del(ctx, "budgets:all").Err()
}

func (l *Ledger) getReportFromCache(from, to string) (map[string]interface{}, error) {
	if cache.Client == nil {
		return nil, errors.New("redis not available")
	}

	ctx := context.Background()
	key := fmt.Sprintf("report:summary:%s:%s", from, to)
	data, err := cache.Client.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, errors.New("not found in cache")
	}
	if err != nil {
		return nil, err
	}

	var report map[string]interface{}
	err = json.Unmarshal([]byte(data), &report)
	return report, err
}

func (l *Ledger) setReportToCache(from, to string, report map[string]interface{}) error {
	if cache.Client == nil {
		return nil
	}

	ctx := context.Background()
	key := fmt.Sprintf("report:summary:%s:%s", from, to)
	data, err := json.Marshal(report)
	if err != nil {
		return err
	}

	return cache.Client.Set(ctx, key, data, 30*time.Second).Err()
}

func (l *Ledger) invalidateReportCache() error {
	if cache.Client == nil {
		return nil
	}

	ctx := context.Background()
	// Удаляем все ключи отчетов (можно улучшить)
	keys, err := cache.Client.Keys(ctx, "report:summary:*").Result()
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		return cache.Client.Del(ctx, keys...).Err()
	}
	return nil
}

// Run запускает сервис Ledger с поддержкой PostgreSQL и Redis
func Run() {
    // Инициализация базы данных
    if err := db.InitDB(); err != nil {
        log.Fatal("Failed to initialize database:", err)
    }

    // Инициализация Redis
    if err := cache.InitRedis(); err != nil {
        log.Fatal("Failed to initialize Redis:", err)
    }

    log.Println("✅ Database and Redis initialized successfully")
    log.Println("🚀 Ledger service is ready")
    
    // TODO: Здесь будет запуск HTTP сервера
    // Пока просто ждем, чтобы сервис не завершался сразу
    log.Println("Service is running... Press Ctrl+C to stop")
    select {}
}
