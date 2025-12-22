package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	pb_auth "github.com/MariianUm/Go-project/proto/pb_auth"
	pb_ledger "github.com/MariianUm/Go-project/proto/pb_ledger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var authClient pb_auth.AuthServiceClient
var ledgerClient pb_ledger.LedgerServiceClient

// CORS middleware
func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, ngrok-skip-browser-warning")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next(w, r)
	}
}

func main() {
	connAuth, err := grpc.Dial("auth-service:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Did not connect to Auth Service: %v", err)
	}
	authClient = pb_auth.NewAuthServiceClient(connAuth)

	connLedger, err := grpc.Dial("ledger-service:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Did not connect to Ledger Service: %v", err)
	}
	ledgerClient = pb_ledger.NewLedgerServiceClient(connLedger)

	http.HandleFunc("/", enableCORS(homeHandler))
	http.HandleFunc("/register", enableCORS(registerHandler))
	http.HandleFunc("/login", enableCORS(loginHandler))
	http.HandleFunc("/logout", enableCORS(logoutHandler))
	http.HandleFunc("/transaction", enableCORS(transactionHandler))
	http.HandleFunc("/report", enableCORS(reportHandler))
	http.HandleFunc("/set_budget", enableCORS(setBudgetHandler))
	http.HandleFunc("/get_budgets", enableCORS(getBudgetsHandler))

	log.Println("Gateway running on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Finance Tracker API Gateway",
		"version": "1.0",
		"endpoints": map[string]string{
			"POST /register":     "Register new user",
			"POST /login":        "Login user and get token",
			"POST /logout":       "Logout user (requires Authorization header)",
			"POST /transaction":  "Create transaction (requires Authorization header)",
			"GET /report":        "Get financial report (requires Authorization header)",
			"POST /set_budget":   "Set budget limit (requires Authorization header)",
			"GET /get_budgets":   "Get all budgets (requires Authorization header)",
		},
		"status": "running",
	})
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	var req pb_auth.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp, err := authClient.Register(context.Background(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req pb_auth.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp, err := authClient.Login(context.Background(), &req)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	_, err := authClient.Logout(context.Background(), &pb_auth.LogoutRequest{Token: token})

	if err != nil {
		http.Error(w, "Logout failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Logged out successfully",
	})
}

func transactionHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	valResp, err := authClient.Validate(context.Background(), &pb_auth.ValidateRequest{Token: token})
	if err != nil || !valResp.Valid {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req pb_ledger.TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	req.UserId = valResp.UserId

	resp, err := ledgerClient.CreateTransaction(context.Background(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func reportHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	valResp, err := authClient.Validate(context.Background(), &pb_auth.ValidateRequest{Token: token})
	if err != nil || !valResp.Valid {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	resp, err := ledgerClient.GetReport(context.Background(), &pb_ledger.ReportRequest{UserId: valResp.UserId})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func setBudgetHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	valResp, err := authClient.Validate(context.Background(), &pb_auth.ValidateRequest{Token: token})
	if err != nil || !valResp.Valid {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req pb_ledger.BudgetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	req.UserId = valResp.UserId

	resp, err := ledgerClient.SetBudget(context.Background(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func getBudgetsHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	valResp, err := authClient.Validate(context.Background(), &pb_auth.ValidateRequest{Token: token})
	if err != nil || !valResp.Valid {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	resp, err := ledgerClient.GetBudgets(context.Background(), &pb_ledger.GetBudgetsRequest{UserId: valResp.UserId})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}