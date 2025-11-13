package main

import (
	"fmt"
	"log"
)

func main() {
	ledgerService := NewLedger()

	fmt.Println("=== Testing Validatable Interface ===")

	// Тест 1: Валидная транзакция
	validTransaction := &Transaction{
		ID:       "1",
		Date:     "2024-01-15",
		Amount:   100.50,
		Category: "Food",
		Type:     "expense",
	}

	fmt.Println("\n1. Testing valid transaction:")
	err := CheckValid(validTransaction)
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		fmt.Println("✓ Transaction is valid")
		ledgerService.AddTransaction(validTransaction)
	}

	// Тест 2: Невалидная транзакция (отрицательная сумма)
	invalidTransaction := &Transaction{
		ID:       "2",
		Date:     "2024-01-15",
		Amount:   -50.0,
		Category: "Entertainment",
		Type:     "expense",
	}

	fmt.Println("\n2. Testing invalid transaction (negative amount):")
	err = CheckValid(invalidTransaction)
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		ledgerService.AddTransaction(invalidTransaction)
	}

	// Тест 3: Валидный бюджет
	validBudget := &Budget{
		ID:       "1",
		Category: "Food",
		Limit:    500.0,
		Period:   "monthly",
	}

	fmt.Println("\n3. Testing valid budget:")
	err = CheckValid(validBudget)
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		fmt.Println("✓ Budget is valid")
		ledgerService.AddBudget(validBudget)
	}

	fmt.Println("\n=== Final State ===")
	fmt.Printf("Total transactions: %d\n", len(ledgerService.GetTransactions()))
	fmt.Printf("Total budgets: %d\n", len(ledgerService.GetBudgets()))
}
