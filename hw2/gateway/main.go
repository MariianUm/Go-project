package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	
	"ledger"
	"gateway/internal/api"
)

func main() {
	// Инициализируем ledger
	l := ledger.NewLedger()

	// Создаем обработчики
	handler := api.NewHandler(l)

	// Настраиваем роутер
	r := chi.NewRouter()

	// Добавляем middleware
	r.Use(api.LoggerMiddleware)

	// Простой корневой маршрут - сначала проверим базовую функциональность
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Financial Gateway API is working!"))
	})

	// API routes
	r.Route("/api", func(r chi.Router) {
		r.Get("/transactions", handler.GetTransactions)
		r.Post("/transactions", handler.CreateTransaction)
		r.Get("/budgets", handler.GetBudgets)
		r.Post("/budgets", handler.CreateBudget)
	})

	// Запускаем сервер
	log.Println("Gateway server starting on :8080")
	log.Println("Available endpoints:")
	log.Println("  GET  / - API information")
	log.Println("  GET  /api/transactions - List transactions")
	log.Println("  POST /api/transactions - Create transaction") 
	log.Println("  GET  /api/budgets - List budgets")
	log.Println("  POST /api/budgets - Create budget")
	log.Fatal(http.ListenAndServe(":8080", r))
}
