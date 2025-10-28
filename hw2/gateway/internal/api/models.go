package api

import (
    "time"
    "ledger" // замените на актуальный путь к модулю ledger
)

// CreateTransactionRequest - запрос на создание транзакции
type CreateTransactionRequest struct {
    Amount      float64   `json:"amount"`
    Category    string    `json:"category"`
    Description string    `json:"description"`
    Date        time.Time `json:"date"`
}

// TransactionResponse - ответ с транзакцией
type TransactionResponse struct {
    ID          string    `json:"id"`
    Amount      float64   `json:"amount"`
    Category    string    `json:"category"`
    Description string    `json:"description"`
    Date        time.Time `json:"date"`
}

// CreateBudgetRequest - запрос на создание/обновление бюджета
type CreateBudgetRequest struct {
    Category string  `json:"category"`
    Limit    float64 `json:"limit"`
}

// BudgetResponse - ответ с бюджетом
type BudgetResponse struct {
    Category string  `json:"category"`
    Limit    float64 `json:"limit"`
    Spent    float64 `json:"spent"`
}

// ErrorResponse - ответ с ошибкой
type ErrorResponse struct {
    Error string `json:"error"`
}

// Преобразование CreateTransactionRequest в доменную модель
func (r *CreateTransactionRequest) ToDomain() ledger.Transaction {
    return ledger.Transaction{
        Amount:      r.Amount,
        Category:    r.Category,
        Description: r.Description,
        Date:        r.Date,
    }
}

// Преобразование доменной модели в TransactionResponse
func TransactionToResponse(t ledger.Transaction) TransactionResponse {
    return TransactionResponse{
        ID:          t.ID,
        Amount:      t.Amount,
        Category:    t.Category,
        Description: t.Description,
        Date:        t.Date,
    }
}

// Преобразование CreateBudgetRequest в доменную модель
func (r *CreateBudgetRequest) ToDomain() ledger.Budget {
    return ledger.Budget{
        Category: r.Category,
        Limit:    r.Limit,
    }
}

// Преобразование доменной модели в BudgetResponse
func BudgetToResponse(b ledger.Budget) BudgetResponse {
    return BudgetResponse{
        Category: b.Category,
        Limit:    b.Limit,
        Spent:    b.Spent,
    }
}