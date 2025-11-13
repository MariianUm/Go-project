package ledger

import (
	"fmt"
	"log"
	"strings"
)

type Ledger struct {
	transactions []*Transaction
	budgets      []*Budget
}

func NewLedger() *Ledger {
	return &Ledger{
		transactions: make([]*Transaction, 0),
		budgets:      make([]*Budget, 0),
	}
}

// Reset очищает все данные для тестов
func (l *Ledger) Reset() {
	l.transactions = make([]*Transaction, 0)
	l.budgets = make([]*Budget, 0)
}

func (l *Ledger) AddTransaction(t *Transaction) error {
	if err := t.Validate(); err != nil {
		log.Printf("Validation failed for transaction: %v", err)
		return fmt.Errorf("transaction validation failed: %w", err)
	}
	
	// Проверяем бюджет перед добавлением
	if exceeded, err := l.wouldExceedBudget(t); exceeded {
		return fmt.Errorf("budget exceeded: %w", err)
	}
	
	l.transactions = append(l.transactions, t)
	log.Printf("Transaction added successfully: %s - %.2f", t.Category, t.Amount)
	return nil
}

// wouldExceedBudget проверяет, не превысит ли транзакция бюджет
func (l *Ledger) wouldExceedBudget(t *Transaction) (bool, error) {
	// Доходы не проверяем на бюджет
	if t.Type == "income" {
		return false, nil
	}
	
	totalSpent, budgetLimit, exists := l.CheckBudget(t.Category)
	
	// ДЕТАЛЬНАЯ ОТЛАДКА
	log.Printf("DEBUG wouldExceedBudget - Category: '%s', Spent: %.2f, Limit: %.2f, Exists: %t", 
		t.Category, totalSpent, budgetLimit, exists)
	
	if !exists {
		log.Printf("DEBUG No budget found for category: '%s'", t.Category)
		return false, nil // Бюджета нет - ограничений нет
	}
	
	// Проверяем, не превысит ли новая транзакция бюджет
	newTotal := totalSpent + t.Amount
	if newTotal > budgetLimit {
		log.Printf("DEBUG Budget exceeded! %.2f + %.2f = %.2f > %.2f", 
			totalSpent, t.Amount, newTotal, budgetLimit)
		return true, ErrBudgetExceeded
	}
	
	log.Printf("DEBUG Budget OK: %.2f + %.2f = %.2f <= %.2f", 
		totalSpent, t.Amount, newTotal, budgetLimit)
	return false, nil
}

func (l *Ledger) AddBudget(b *Budget) error {
	if err := b.Validate(); err != nil {
		log.Printf("Validation failed for budget: %v", err)
		return fmt.Errorf("budget validation failed: %w", err)
	}
	
	// Удаляем старый бюджет для этой категории, если есть
	for i, budget := range l.budgets {
		if strings.EqualFold(strings.TrimSpace(budget.Category), strings.TrimSpace(b.Category)) {
			l.budgets = append(l.budgets[:i], l.budgets[i+1:]...)
			break
		}
	}
	
	l.budgets = append(l.budgets, b)
	log.Printf("Budget added successfully: %s - %.2f", b.Category, b.Limit)
	return nil
}

func (l *Ledger) GetTransactions() []*Transaction {
	return l.transactions
}

func (l *Ledger) GetBudgets() []*Budget {
	return l.budgets
}

func (l *Ledger) CheckBudget(category string) (float64, float64, bool) {
	var totalSpent float64
	var budgetLimit float64
	budgetExists := false
	
	searchCategory := strings.TrimSpace(category)
	
	// Ищем бюджет
	for _, budget := range l.budgets {
		budgetCategory := strings.TrimSpace(budget.Category)
		if strings.EqualFold(budgetCategory, searchCategory) {
			budgetLimit = budget.Limit
			budgetExists = true
			break
		}
	}
	
	// ДЕТАЛЬНАЯ ОТЛАДКА
	log.Printf("DEBUG CheckBudget - Looking for category: '%s', Found: %t", searchCategory, budgetExists)
	if budgetExists {
		log.Printf("DEBUG CheckBudget - Budget details: Limit: %.2f", budgetLimit)
	} else {
		log.Printf("DEBUG CheckBudget - Available budgets:")
		for i, budget := range l.budgets {
			log.Printf("DEBUG   [%d] Category: '%s'", i, strings.TrimSpace(budget.Category))
		}
	}
	
	if !budgetExists {
		return 0, 0, false
	}
	
	// Суммируем расходы по категории
	for _, transaction := range l.transactions {
		transactionCategory := strings.TrimSpace(transaction.Category)
		if strings.EqualFold(transactionCategory, searchCategory) && transaction.Type == "expense" {
			totalSpent += transaction.Amount
		}
	}
	
	log.Printf("DEBUG CheckBudget - Final result: Spent: %.2f, Limit: %.2f, Exists: %t", 
		totalSpent, budgetLimit, budgetExists)
	
	return totalSpent, budgetLimit, budgetExists
}
