package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ledger"
)

func setupTest() (*ledger.Ledger, *Handler) {
	l := ledger.NewLedger()
	handler := NewHandler(l)
	return l, handler
}

func TestBasicLedger(t *testing.T) {
	l := ledger.NewLedger()
	
	// Простая проверка что можем создать бюджет
	budget := &ledger.Budget{
		ID:       "1",
		Category: "test",
		Limit:    1000,
		Period:   "monthly",
	}
	
	err := l.AddBudget(budget)
	if err != nil {
		t.Fatalf("Failed to add budget: %v", err)
	}
	
	// Проверим что бюджет добавился
	budgets := l.GetBudgets()
	if len(budgets) != 1 {
		t.Errorf("Expected 1 budget, got %d", len(budgets))
	}
	
	t.Log("Basic ledger test passed")
}

func TestCreateBudget(t *testing.T) {
	l, handler := setupTest()
	defer l.Reset()

	t.Run("create valid budget", func(t *testing.T) {
		budget := map[string]interface{}{
			"id":       "1",
			"category": "food",
			"limit":    5000,
			"period":   "monthly",
		}
		body, _ := json.Marshal(budget)

		req := httptest.NewRequest("POST", "/api/budgets", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.CreateBudget(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("Expected status 201, got %d", w.Code)
		}

		contentType := w.Header().Get("Content-Type")
		if contentType != "application/json" {
			t.Errorf("Expected Content-Type application/json, got %s", contentType)
		}
	})

	t.Run("create invalid budget - negative limit", func(t *testing.T) {
		budget := map[string]interface{}{
			"id":       "2",
			"category": "transport",
			"limit":    -100,
			"period":   "monthly",
		}
		body, _ := json.Marshal(budget)

		req := httptest.NewRequest("POST", "/api/budgets", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.CreateBudget(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", w.Code)
		}
	})
}

func TestCreateTransaction(t *testing.T) {
	l, handler := setupTest()
	defer l.Reset()

	// Сначала создаем бюджет
	budget := map[string]interface{}{
		"id":       "1",
		"category": "food",
		"limit":    5000,
		"period":   "monthly",
	}
	body, _ := json.Marshal(budget)
	req := httptest.NewRequest("POST", "/api/budgets", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.CreateBudget(w, req)

	t.Run("create valid transaction", func(t *testing.T) {
		transaction := map[string]interface{}{
			"id":       "1",
			"amount":   1000,
			"category": "food",
			"date":     "2024-01-15",
			"type":     "expense",
		}
		body, _ := json.Marshal(transaction)

		req := httptest.NewRequest("POST", "/api/transactions", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.CreateTransaction(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("Expected status 201, got %d", w.Code)
		}
	})

	t.Run("create transaction exceeding budget", func(t *testing.T) {
		transaction := map[string]interface{}{
			"id":       "2",
			"amount":   5000, // Превышает бюджет 5000
			"category": "food",
			"date":     "2024-01-15",
			"type":     "expense",
		}
		body, _ := json.Marshal(transaction)

		req := httptest.NewRequest("POST", "/api/transactions", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.CreateTransaction(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 for budget exceeded, got %d", w.Code)
		}
	})
}
