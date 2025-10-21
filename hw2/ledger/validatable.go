package main

import (
	"errors"
	"time"
)

type Validatable interface {
	Validate() error
}

func (t *Transaction) Validate() error {
	if t.Amount <= 0 {
		return errors.New("amount must be positive")
	}
	if t.Category == "" {
		return errors.New("category cannot be empty")
	}
	if t.Date != "" {
		_, err := time.Parse("2006-01-02", t.Date)
		if err != nil {
			return errors.New("date must be in YYYY-MM-DD format")
		}
	}
	return nil
}

func (b *Budget) Validate() error {
	if b.Limit <= 0 {
		return errors.New("budget limit must be positive")
	}
	if b.Category == "" {
		return errors.New("budget category cannot be empty")
	}
	return nil
}
