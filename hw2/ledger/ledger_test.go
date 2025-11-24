package ledger

import (
	"testing"
	"time"
)

// TestTransaction_Validate остается без изменений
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
		// ... остальные тест-кейсы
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

// TestBudget_Validate остается без изменений  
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
		// ... остальные тест-кейсы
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

// Остальные тесты могут потребовать адаптации под работу с БД
// В реальном проекте нужно использовать тестовую БД
