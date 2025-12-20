package bulk

import (
    "context"
    "fmt"
    "log"
    "sync"
    "sync/atomic"
    "time"
    "github.com/marybecks/hw2/ledger/internal/domain"
)

type TransactionRepository interface {
    Create(ctx context.Context, transaction *domain.Transaction) error
    CheckBudget(ctx context.Context, category string, amount float64) (bool, error)
}

type BulkImporter struct {
    repo TransactionRepository
}

func NewBulkImporter(repo TransactionRepository) *BulkImporter {
    return &BulkImporter{repo: repo}
}

// Import выполняет массовый импорт транзакций с использованием worker pool
func (bi *BulkImporter) Import(ctx context.Context, transactions []domain.Transaction, workers int) domain.ImportResult {
    if workers <= 0 {
        workers = 3 // Значение по умолчанию
    }

    totalJobs := len(transactions)
    if totalJobs == 0 {
        return domain.ImportResult{}
    }

    log.Printf("🚀 Starting bulk import of %d transactions with %d workers", totalJobs, workers)

    // Каналы для заданий и результатов
    jobs := make(chan domain.Job, totalJobs)
    results := make(chan domain.Result, totalJobs)

    // Используем atomic для потокобезопасного подсчета
    var accepted atomic.Int64
    var rejected atomic.Int64
    var errors sync.Map // Используем sync.Map для безопасного хранения ошибок

    // WaitGroup для ожидания завершения воркеров
    var wg sync.WaitGroup

    // Запускаем воркеров
    for i := 1; i <= workers; i++ {
        wg.Add(1)
        go bi.worker(ctx, i, &wg, jobs, results, &accepted, &rejected, &errors)
    }

    // Горутина для отправки заданий
    go func() {
        for i, tx := range transactions {
            select {
            case <-ctx.Done():
                log.Printf("⏹️ Job sending cancelled")
                return
            default:
                jobs <- domain.Job{Index: i, Transaction: tx}
            }
        }
        close(jobs)
        log.Println("✅ All jobs sent to workers")
    }()

    // Горутина для сбора результатов
    go func() {
        wg.Wait()
        close(results)
        log.Println("✅ All workers completed")
    }()

    // Коллектор результатов
    collectorDone := make(chan bool)
    go func() {
        for result := range results {
            if result.Error != nil {
                errors.Store(result.Index, result.Error.Error())
            }
        }
        collectorDone <- true
    }()

    // Ожидаем завершения коллектора
    <-collectorDone

    // Собираем ошибки из sync.Map
    var importErrors []domain.ImportError
    errors.Range(func(key, value interface{}) bool {
        importErrors = append(importErrors, domain.ImportError{
            Index: key.(int),
            Error: value.(string),
        })
        return true
    })

    result := domain.ImportResult{
        Accepted: accepted.Load(),
        Rejected: rejected.Load(),
        Errors:   importErrors,
    }

    log.Printf("📊 Import completed: %d accepted, %d rejected, %d errors", 
        result.Accepted, result.Rejected, len(result.Errors))

    return result
}

// worker обрабатывает задания из канала jobs
func (bi *BulkImporter) worker(ctx context.Context, id int, wg *sync.WaitGroup, 
    jobs <-chan domain.Job, results chan<- domain.Result,
    accepted *atomic.Int64, rejected *atomic.Int64, errors *sync.Map) {
    
    defer wg.Done()
    
    log.Printf("👷 Worker %d started", id)
    defer log.Printf("👷 Worker %d finished", id)
    
    for job := range jobs {
        // Проверяем контекст перед обработкой
        select {
        case <-ctx.Done():
            log.Printf("👷 Worker %d: Context cancelled, stopping", id)
            // Отправляем результат как отмену для этого задания
            results <- domain.Result{Index: job.Index, Error: ctx.Err()}
            errors.Store(job.Index, fmt.Sprintf("cancelled: %v", ctx.Err()))
            rejected.Add(1)
            return
        default:
            // Продолжаем обработку
        }
        
        result := bi.processTransaction(ctx, job)
        results <- result
        
        if result.Error != nil {
            rejected.Add(1)
            errors.Store(job.Index, result.Error.Error())
        } else {
            accepted.Add(1)
        }
        
        // Имитируем небольшую задержку для наглядности
        time.Sleep(50 * time.Millisecond)
    }
}

// processTransaction обрабатывает одну транзакцию
func (bi *BulkImporter) processTransaction(ctx context.Context, job domain.Job) domain.Result {
    tx := job.Transaction
    
    // 1. Валидация
    if err := tx.Validate(); err != nil {
        return domain.Result{Index: job.Index, Error: fmt.Errorf("validation failed: %w", err)}
    }
    
    // 2. Проверка бюджета
    withinBudget, err := bi.repo.CheckBudget(ctx, tx.Category, tx.Amount)
    if err != nil {
        return domain.Result{Index: job.Index, Error: fmt.Errorf("budget check failed: %w", err)}
    }
    
    if !withinBudget {
        return domain.Result{Index: job.Index, Error: fmt.Errorf("budget exceeded for category %s", tx.Category)}
    }
    
    // 3. Сохранение в БД
    if err := bi.repo.Create(ctx, &tx); err != nil {
        return domain.Result{Index: job.Index, Error: fmt.Errorf("database error: %w", err)}
    }
    
    return domain.Result{Index: job.Index, Error: nil}
}
