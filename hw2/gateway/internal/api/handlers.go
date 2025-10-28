package api

import (
    "encoding/json"
    "net/http"
    "ledger" // замените на актуальный путь к модулю ledger
)

type Handler struct {
    ledger *ledger.Ledger
}

func NewHandler(ledger *ledger.Ledger) *Handler {
    return &Handler{ledger: ledger}
}

// CreateTransaction обрабатывает создание транзакции
func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
    var req CreateTransactionRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeError(w, http.StatusBadRequest, "invalid request body")
        return
    }

    tx := req.ToDomain()
    if err := tx.Validate(); err != nil {
        writeError(w, http.StatusBadRequest, err.Error())
        return
    }

    if err := h.ledger.AddTransaction(tx); err != nil {
        switch err.Error() {
        case "budget exceeded":
            writeError(w, http.StatusConflict, "budget exceeded")
        default:
            writeError(w, http.StatusInternalServerError, "internal server error")
        }
        return
    }

    response := TransactionToResponse(tx)
    writeJSON(w, http.StatusCreated, response)
}

// ListTransactions возвращает список транзакций
func (h *Handler) ListTransactions(w http.ResponseWriter, r *http.Request) {
    transactions := h.ledger.ListTransactions()
    response := make([]TransactionResponse, len(transactions))
    
    for i, tx := range transactions {
        response[i] = TransactionToResponse(tx)
    }
    
    writeJSON(w, http.StatusOK, response)
}

// CreateBudget создает или обновляет бюджет
func (h *Handler) CreateBudget(w http.ResponseWriter, r *http.Request) {
    var req CreateBudgetRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeError(w, http.StatusBadRequest, "invalid request body")
        return
    }

    budget := req.ToDomain()
    if err := budget.Validate(); err != nil {
        writeError(w, http.StatusBadRequest, err.Error())
        return
    }

    h.ledger.SetBudget(budget)
    response := BudgetToResponse(budget)
    writeJSON(w, http.StatusCreated, response)
}

// ListBudgets возвращает список бюджетов
func (h *Handler) ListBudgets(w http.ResponseWriter, r *http.Request) {
    budgets := h.ledger.ListBudgets()
    response := make([]BudgetResponse, len(budgets))
    
    for i, budget := range budgets {
        response[i] = BudgetToResponse(budget)
    }
    
    writeJSON(w, http.StatusOK, response)
}

// Вспомогательные функции для ответов
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
    writeJSON(w, status, ErrorResponse{Error: message})
}