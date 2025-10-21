package main

import (
	"fmt"
	"log"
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

func (l *Ledger) AddTransaction(t *Transaction) error {
	if err := t.Validate(); err != nil {
		log.Printf("Validation failed for transaction: %v", err)
		return fmt.Errorf("transaction validation failed: %w", err)
	}
	
	l.transactions = append(l.transactions, t)
	log.Printf("Transaction added successfully: %s - %.2f", t.Category, t.Amount)
	return nil
}

func (l *Ledger) AddBudget(b *Budget) error {
	if err := b.Validate(); err != nil {
		log.Printf("Validation failed for budget: %v", err)
		return fmt.Errorf("budget validation failed: %w", err)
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
	var budgetExists bool
	
	for _, budget := range l.budgets {
		if budget.Category == category {
			budgetLimit = budget.Limit
			budgetExists = true
			break
		}
	}
	
	if !budgetExists {
		return 0, 0, false
	}
	
	for _, transaction := range l.transactions {
		if transaction.Category == category && transaction.Type == "expense" {
			totalSpent += transaction.Amount
		}
	}
	
	return totalSpent, budgetLimit, totalSpent > budgetLimit
}
