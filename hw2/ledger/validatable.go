package ledger

import (
	"time"
)

// Validate проверяет валидность транзакции
func (t *Transaction) Validate() error {
	if t.Amount <= 0 {
		return ErrInvalidAmount
	}
	
	if t.Category == "" {
		return ErrInvalidCategory
	}
	
	// Проверяем формат даты (YYYY-MM-DD)
	_, err := time.Parse("2006-01-02", t.Date)
	if err != nil {
		return ErrInvalidDate
	}
	
	// Проверяем тип транзакции
	if t.Type != "income" && t.Type != "expense" {
		return ErrInvalidType
	}
	
	return nil
}

// Validate проверяет валидность бюджета
func (b *Budget) Validate() error {
	if b.Limit <= 0 {
		return ErrInvalidLimit
	}
	
	if b.Category == "" {
		return ErrInvalidCategory
	}
	
	return nil
}