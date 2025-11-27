package ledger

import (
    "context"
    "encoding/json"
    "log"
    "net/http"

    "github.com/marybecks/hw2/ledger/internal/app"
    "github.com/marybecks/hw2/ledger/internal/domain"
    "github.com/marybecks/hw2/ledger/internal/service"

    "github.com/gorilla/mux"
)

// LedgerServer represents the HTTP server for Ledger API
type LedgerServer struct {
    service service.LedgerService
}

// NewLedgerServer creates a new Ledger server
func NewLedgerServer(service service.LedgerService) *LedgerServer {
    return &LedgerServer{service: service}
}

// Run starts the Ledger HTTP server
func Run() {
    ctx := context.Background()
    
    // Initialize application with dependencies
    application, cleanup, err := app.Initialize(ctx)
    if err != nil {
        log.Fatal("Failed to initialize application:", err)
    }
    defer cleanup()

    // Create server and start
    server := NewLedgerServer(application.Service)
    router := server.createRouter()

    log.Println("🚀 Ledger service started on :8080")
    log.Fatal(http.ListenAndServe(":8080", router))
}

func (s *LedgerServer) createRouter() *mux.Router {
    r := mux.NewRouter()
    
    r.HandleFunc("/api/budgets", s.setBudgetHandler).Methods("POST")
    r.HandleFunc("/api/budgets", s.listBudgetsHandler).Methods("GET")
    r.HandleFunc("/api/transactions", s.addTransactionHandler).Methods("POST")
    r.HandleFunc("/api/transactions", s.listTransactionsHandler).Methods("GET")

    return r
}

func (s *LedgerServer) setBudgetHandler(w http.ResponseWriter, r *http.Request) {
    var budget domain.Budget
    if err := json.NewDecoder(r.Body).Decode(&budget); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    if err := s.service.SetBudget(r.Context(), budget); err != nil {
        switch err {
        case domain.ErrValidation:
            http.Error(w, err.Error(), http.StatusBadRequest)
        default:
            http.Error(w, err.Error(), http.StatusInternalServerError)
        }
        return
    }

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(budget)
}

func (s *LedgerServer) listBudgetsHandler(w http.ResponseWriter, r *http.Request) {
    budgets, err := s.service.ListBudgets(r.Context())
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(budgets)
}

func (s *LedgerServer) addTransactionHandler(w http.ResponseWriter, r *http.Request) {
    var transaction domain.Transaction
    if err := json.NewDecoder(r.Body).Decode(&transaction); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    if err := s.service.AddTransaction(r.Context(), transaction); err != nil {
        switch err {
        case domain.ErrValidation:
            http.Error(w, err.Error(), http.StatusBadRequest)
        case domain.ErrBudgetExceeded:
            http.Error(w, err.Error(), http.StatusConflict)
        default:
            http.Error(w, err.Error(), http.StatusInternalServerError)
        }
        return
    }

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(transaction)
}

func (s *LedgerServer) listTransactionsHandler(w http.ResponseWriter, r *http.Request) {
    transactions, err := s.service.ListTransactions(r.Context())
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(transactions)
}
