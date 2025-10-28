package main

import (
    "fmt"
    "log"
    "net/http"
    "ledger" // замените на актуальный путь к модулю ledger
    "gateway/internal/api"
    
    "github.com/go-chi/chi/v5"
)

func main() {
    // Инициализируем ledger
    l := ledger.NewLedger()
    
    // Инициализируем обработчики
    handler := api.NewHandler(l)
    
    // Настраиваем роутер
    r := chi.NewRouter()
    
    // Middleware
    r.Use(api.LoggerMiddleware)
    
    // Маршруты API
    r.Route("/api", func(r chi.Router) {
        // Транзакции
        r.Route("/transactions", func(r chi.Router) {
            r.Post("/", handler.CreateTransaction)
            r.Get("/", handler.ListTransactions)
        })
        
        // Бюджеты
        r.Route("/budgets", func(r chi.Router) {
            r.Post("/", handler.CreateBudget)
            r.Get("/", handler.ListBudgets)
        })
    })
    
    // Запускаем сервер
    fmt.Println("Server starting on :8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}