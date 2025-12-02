package service

import (
    "context"
    "fmt"
    "log"
    "sync"
    "time"
)

type TransactionRepository interface {
    GetCategories(ctx context.Context) ([]string, error)
    GetSumByCategory(ctx context.Context, category, from, to string) (float64, error)
}

type BudgetRepository interface {
    // Add methods as needed
}

type LedgerService struct {
    transactionRepo TransactionRepository
    budgetRepo      BudgetRepository
}

func NewLedgerService(transactionRepo TransactionRepository, budgetRepo BudgetRepository) *LedgerService {
    return &LedgerService{
        transactionRepo: transactionRepo,
        budgetRepo:      budgetRepo,
    }
}

// GenerateSummaryReport calculates category summaries concurrently
func (s *LedgerService) GenerateSummaryReport(ctx context.Context, from, to string) (map[string]float64, error) {
    // Get all categories
    categories, err := s.transactionRepo.GetCategories(ctx)
    if err != nil {
        return nil, fmt.Errorf("failed to get categories: %w", err)
    }

    // Start heartbeat
    stopHeartbeat := s.startHeartbeat(ctx)
    defer stopHeartbeat()

    // Prepare for concurrent processing
    var wg sync.WaitGroup
    results := make(map[string]float64)
    var mu sync.Mutex
    errors := make(chan error, len(categories))

    // Process each category in separate goroutine
    for _, category := range categories {
        wg.Add(1)
        go func(cat string) {
            defer wg.Done()

            // Check if context was cancelled
            select {
            case <-ctx.Done():
                return
            default:
                // Continue processing
            }

            total, err := s.transactionRepo.GetSumByCategory(ctx, cat, from, to)
            if err != nil {
                errors <- fmt.Errorf("category %s: %w", cat, err)
                return
            }

            mu.Lock()
            results[cat] = total
            mu.Unlock()
        }(category)
    }

    // Wait for all goroutines to complete
    wg.Wait()
    close(errors)

    // Check for errors
    for err := range errors {
        if err != nil {
            return nil, err
        }
    }

    // Check if context was cancelled during processing
    if ctx.Err() != nil {
        return nil, ctx.Err()
    }

    return results, nil
}

// startHeartbeat starts a ticker that logs progress
func (s *LedgerService) startHeartbeat(ctx context.Context) func() {
    ticker := time.NewTicker(300 * time.Millisecond)
    done := make(chan bool)

    go func() {
        for {
            select {
            case <-ticker.C:
                log.Println("💓 Heartbeat: Calculating report...")
            case <-done:
                return
            case <-ctx.Done():
                log.Println("💓 Heartbeat: Stopped due to context cancellation")
                return
            }
        }
    }()

    return func() {
        ticker.Stop()
        done <- true
    }
}
