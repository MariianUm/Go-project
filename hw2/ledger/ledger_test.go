package ledger

import (
	"testing"
	"time"
)

func TestTransaction_Validate(t *testing.T) {
	tests := []struct {
		name string
		tx   *Transaction
		want error
	}{
		{
			name: "valid expense transaction",
			tx: &Transaction{
				ID:       "1",
				Amount:   1000,
				Category: "food",
				Date:     time.Now().Format("2006-01-02"),
				Type:     "expense",
			},
			want: nil,
		},
		{
			name: "valid income transaction",
			tx: &Transaction{
				ID:       "2",
				Amount:   5000,
				Category: "salary",
				Date:     time.Now().Format("2006-01-02"),
				Type:     "income",
			},
			want: nil,
		},
		{
			name: "zero amount - should error",
			tx: &Transaction{
				ID:       "3",
				Amount:   0,
				Category: "food",
				Date:     time.Now().Format("2006-01-02"),
				Type:     "expense",
			},
			want: ErrInvalidAmount,
		},
		{
			name: "negative amount - should error",
			tx: &Transaction{
				ID:       "4",
				Amount:   -100,
				Category: "food",
				Date:     time.Now().Format("2006-01-02"),
				Type:     "expense",
			},
			want: ErrInvalidAmount,
		},
		{
			name: "empty category - should error",
			tx: &Transaction{
				ID:       "5",
				Amount:   1000,
				Category: "",
				Date:     time.Now().Format("2006-01-02"),
				Type:     "expense",
			},
			want: ErrInvalidCategory,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.tx.Validate()
			if err != tt.want {
				t.Errorf("Validate() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestBudget_Validate(t *testing.T) {
	tests := []struct {
		name   string
		budget *Budget
		want   error
	}{
		{
			name: "valid budget",
			budget: &Budget{
				Category: "food",
				Limit:    5000,
			},
			want: nil,
		},
		{
			name: "zero limit - should error",
			budget: &Budget{
				Category: "food",
				Limit:    0,
			},
			want: ErrInvalidLimit,
		},
		{
			name: "negative limit - should error",
			budget: &Budget{
				Category: "food",
				Limit:    -100,
			},
			want: ErrInvalidLimit,
		},
		{
			name: "empty category - should error",
			budget: &Budget{
				Category: "",
				Limit:    5000,
			},
			want: ErrInvalidCategory,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.budget.Validate()
			if err != tt.want {
				t.Errorf("Validate() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestLedger_BudgetConstraints(t *testing.T) {
	ledger := NewLedger()
	t.Cleanup(func() {
		ledger.Reset()
	})

	// Set up budget first
	err := ledger.AddBudget(&Budget{Category: "food", Limit: 5000})
	if err != nil {
		t.Fatalf("AddBudget failed: %v", err)
	}

	t.Run("expense within budget - should succeed", func(t *testing.T) {
		tx := &Transaction{
			ID:       "1",
			Amount:   3000,
			Category: "food",
			Date:     time.Now().Format("2006-01-02"),
			Type:     "expense",
		}

		err := ledger.AddTransaction(tx)
		if err != nil {
			t.Errorf("AddTransaction() error = %v, want nil", err)
		}
	})

	t.Run("expense exceeding budget - should fail", func(t *testing.T) {
		initialCount := len(ledger.GetTransactions())
		
		tx := &Transaction{
			ID:       "2",
			Amount:   3000, // Total would be 6000 > 5000
			Category: "food",
			Date:     time.Now().Format("2006-01-02"),
			Type:     "expense",
		}

		err := ledger.AddTransaction(tx)
		if err == nil {
			t.Error("AddTransaction() expected error for budget exceed, got nil")
		}

		// Check that transaction wasn't added
		finalCount := len(ledger.GetTransactions())
		if finalCount != initialCount {
			t.Errorf("Expected transaction count to remain %d, got %d", initialCount, finalCount)
		}
	})
}
