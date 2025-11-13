package api

import (
	"encoding/json"
	"net/http"
	"time"

	"ledger"
)

type Handler struct {
	Ledger *ledger.Ledger
}

func NewHandler(l *ledger.Ledger) *Handler {
	return &Handler{Ledger: l}
}

func (h *Handler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	transactions := h.Ledger.GetTransactions()
	respondWithJSON(w, http.StatusOK, transactions)
}

func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var transaction ledger.Transaction
	if err := json.NewDecoder(r.Body).Decode(&transaction); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	transaction.CreatedAt = time.Now()

	if err := h.Ledger.AddTransaction(&transaction); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, transaction)
}

func (h *Handler) GetBudgets(w http.ResponseWriter, r *http.Request) {
	budgets := h.Ledger.GetBudgets()
	respondWithJSON(w, http.StatusOK, budgets)
}

func (h *Handler) CreateBudget(w http.ResponseWriter, r *http.Request) {
	var budget ledger.Budget
	if err := json.NewDecoder(r.Body).Decode(&budget); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := h.Ledger.AddBudget(&budget); err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, budget)
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}
