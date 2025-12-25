#!/bin/bash

echo "Исправление всех файлов..."


echo "1. Проверка структуры..."
mkdir -p proto/pb_auth proto/pb_ledger ledger/internal/cache


echo "2. Исправление gateway/main.go..."
cat > gateway/main.go << 'GATEWAY_EOF'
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

	http.HandleFunc("/register", registerHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/logout", logoutHandler)
	http.HandleFunc("/transaction", transactionHandler)
	http.HandleFunc("/report", reportHandler)
	http.HandleFunc("/set_budget", setBudgetHandler)
	http.HandleFunc("/get_budgets", getBudgetsHandler)

	log.Println("Gateway running on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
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
	w.Write([]byte(`{"success": true, "message": "Logged out successfully"}`))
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
GATEWAY_EOF

echo "3. Исправление auth/main.go..."
cat > auth/main.go << 'AUTH_EOF'
package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"database/sql"

	"github.com/golang-jwt/jwt/v5"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	pb "github.com/MariianUm/Go-project/proto/pb_auth"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc"
)

var jwtKey = []byte(os.Getenv("JWT_SECRET"))

type server struct {
	pb.UnimplementedAuthServiceServer
	db    *sql.DB
	redis *redis.Client
}

func (s *server) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	hashedPass, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	var userID int64
	err := s.db.QueryRow("INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id",
		req.Email, string(hashedPass)).Scan(&userID)

	if err != nil {
		return nil, fmt.Errorf("could not register user: %v", err)
	}
	return &pb.RegisterResponse{UserId: userID}, nil
}

func (s *server) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	var id int64
	var hash string
	err := s.db.QueryRow("SELECT id, password_hash FROM users WHERE email = $1", req.Email).Scan(&id, &hash)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)); err != nil {
		return nil, fmt.Errorf("wrong password")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": id,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})
	tokenString, _ := token.SignedString(jwtKey)

	return &pb.LoginResponse{Token: tokenString}, nil
}

func (s *server) Validate(ctx context.Context, req *pb.ValidateRequest) (*pb.ValidateResponse, error) {
	exists, err := s.redis.Exists(ctx, "blacklist:"+req.Token).Result()
	if err != nil {
		log.Printf("Redis error checking blacklist for token %s: %v", req.Token[:10]+"...", err)
		return &pb.ValidateResponse{
			Valid: false,
			Error: "Redis unavailable - token rejected for safety",
		}, nil
		
		// Вариант Б: Возвращаем ошибку наружу
		// return nil, fmt.Errorf("redis unavailable: %w", err)
	}
	
	if exists > 0 {
		return &pb.ValidateResponse{Valid: false}, nil
	}

	token, err := jwt.Parse(req.Token, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})

	if err != nil || !token.Valid {
		return &pb.ValidateResponse{Valid: false}, nil
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return &pb.ValidateResponse{Valid: false}, nil
	}

	return &pb.ValidateResponse{
		Valid:  true,
		UserId: int64(claims["user_id"].(float64)),
	}, nil
}

func (s *server) Logout(ctx context.Context, req *pb.LogoutRequest) (*pb.LogoutResponse, error) {
	err := s.redis.Set(ctx, "blacklist:"+req.Token, "revoked", 24*time.Hour).Err()
	if err != nil {
		return &pb.LogoutResponse{Success: false}, err
	}
	return &pb.LogoutResponse{Success: true}, nil
}

func main() {
	db, err := sql.Open("postgres", "postgres://user:pass@postgres:5432/ledger?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	db.Exec(`CREATE TABLE IF NOT EXISTS users (id SERIAL PRIMARY KEY, email TEXT UNIQUE, password_hash TEXT)`)

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})

	lis, _ := net.Listen("tcp", ":50051")
	grpcServer := grpc.NewServer()
	pb.RegisterAuthServiceServer(grpcServer, &server{db: db, redis: rdb})

	log.Println("Auth Service running on :50051 with Redis Blacklist")
	grpcServer.Serve(lis)
}
AUTH_EOF

echo "4. Исправление ledger/main.go..."
cat > ledger/main.go << 'LEDGER_EOF'
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/MariianUm/Go-project/ledger/internal/cache"
	pb "github.com/MariianUm/Go-project/proto/pb_ledger"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedLedgerServiceServer
	db    *sql.DB
	cache *cache.RedisClient
}

func (s *server) CreateTransaction(ctx context.Context, req *pb.TransactionRequest) (*pb.TransactionResponse, error) {
	if err := ValidateTransaction(req.Amount, req.Category); err != nil {
		return &pb.TransactionResponse{Success: false, Message: "Validation Error: " + err.Error()}, nil
	}

	var limit float64
	err := s.db.QueryRow("SELECT limit_amount FROM budgets WHERE user_id = $1 AND category = $2", req.UserId, req.Category).Scan(&limit)

	if err == nil {
		var currentSpent float64
		s.db.QueryRow("SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE user_id = $1 AND category = $2", req.UserId, req.Category).Scan(&currentSpent)

		if currentSpent+req.Amount > limit {
			msg := fmt.Sprintf("Бюджет превышен! Лимит: %.0f, Уже потрачено: %.0f. Нельзя добавить %.0f", limit, currentSpent, req.Amount)
			log.Println(msg)
			return &pb.TransactionResponse{
				Success: false,
				Message: msg,
			}, nil
		}
	}

	_, err = s.db.Exec("INSERT INTO transactions (user_id, amount, category, description) VALUES ($1, $2, $3, $4)",
		req.UserId, req.Amount, req.Category, req.Description)

	if err != nil {
		log.Printf("Error inserting transaction: %v", err)
		return &pb.TransactionResponse{Success: false, Message: "Database error"}, nil
	}

	go s.cache.SetReport(context.Background(), req.UserId, nil)

	return &pb.TransactionResponse{Success: true, Message: "Saved"}, nil
}

func (s *server) GetReport(ctx context.Context, req *pb.ReportRequest) (*pb.ReportResponse, error) {
	if data, _ := s.cache.GetReport(ctx, req.UserId); data != nil {
		log.Println("Report Cache HIT")
		return &pb.ReportResponse{ByCategory: data}, nil
	}

	log.Println("Report Cache MISS")
	rows, err := s.db.Query("SELECT category, SUM(amount) FROM transactions WHERE user_id = $1 GROUP BY category", req.UserId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	report := make(map[string]float64)
	for rows.Next() {
		var cat string
		var sum float64
		rows.Scan(&cat, &sum)
		report[cat] = sum
	}

	go s.cache.SetReport(context.Background(), req.UserId, report)

	return &pb.ReportResponse{ByCategory: report}, nil
}

func (s *server) SetBudget(ctx context.Context, req *pb.BudgetRequest) (*pb.BudgetResponse, error) {
	_, err := s.db.Exec(`
		INSERT INTO budgets (user_id, category, limit_amount) 
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, category) DO UPDATE SET limit_amount = $3`,
		req.UserId, req.Category, req.LimitAmount)

	if err != nil {
		return &pb.BudgetResponse{Success: false, Message: "DB Error"}, nil
	}

	go s.cache.InvalidateBudgets(context.Background(), req.UserId)

	return &pb.BudgetResponse{Success: true, Message: "Budget Set"}, nil
}

func (s *server) GetBudgets(ctx context.Context, req *pb.GetBudgetsRequest) (*pb.BudgetList, error) {
	if cached, _ := s.cache.GetBudgets(ctx, req.UserId); cached != nil {
		log.Println("Budgets Cache HIT")
		return &pb.BudgetList{Budgets: cached}, nil
	}

	log.Println("Budgets Cache MISS")
	rows, err := s.db.Query("SELECT category, limit_amount FROM budgets WHERE user_id = $1", req.UserId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*pb.Budget
	for rows.Next() {
		b := &pb.Budget{}
		rows.Scan(&b.Category, &b.LimitAmount)
		list = append(list, b)
	}

	go s.cache.SetBudgets(context.Background(), req.UserId, list)

	return &pb.BudgetList{Budgets: list}, nil
}

func main() {
	db, err := sql.Open("postgres", "postgres://user:pass@postgres:5432/ledger?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	for i := 0; i < 10; i++ {
		if err := db.Ping(); err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}

	db.Exec(`CREATE TABLE IF NOT EXISTS transactions (
		id SERIAL PRIMARY KEY, user_id INT, amount FLOAT, category TEXT, description TEXT, created_at TIMESTAMP DEFAULT NOW())`)

	db.Exec(`CREATE TABLE IF NOT EXISTS budgets (
		id SERIAL PRIMARY KEY, user_id INT, category TEXT, limit_amount FLOAT, UNIQUE(user_id, category))`)

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	redisClient, _ := cache.NewRedisClient(redisAddr)

	lis, _ := net.Listen("tcp", ":50052")
	s := grpc.NewServer()
	pb.RegisterLedgerServiceServer(s, &server{db: db, cache: redisClient})

	log.Println("Ledger Service running on :50052")
	s.Serve(lis)
}
LEDGER_EOF

echo "5. Исправление ledger/internal/cache/redis.go..."
cat > ledger/internal/cache/redis.go << 'CACHE_EOF'
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	pb "github.com/MariianUm/Go-project/proto/pb_ledger"
)

type RedisClient struct {
	Client *redis.Client
}

func NewRedisClient(addr string) (*RedisClient, error) {
	rdb := redis.NewClient(&redis.Options{Addr: addr, DB: 0})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := rdb.Ping(ctx).Result(); err != nil {
		return nil, err
	}
	fmt.Println("Redis Connected!")
	return &RedisClient{Client: rdb}, nil
}

func (r *RedisClient) GetReport(ctx context.Context, userID int64) (map[string]float64, error) {
	key := fmt.Sprintf("report:%d", userID)
	val, err := r.Client.Get(ctx, key).Result()
	
	if err == redis.Nil {
		return nil, nil // Ключа нет - это нормально
	}
	if err != nil {
		return nil, fmt.Errorf("redis get failed for key %s: %w", key, err)
	}
	
	var data map[string]float64
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		// Критично: данные повреждены, удаляем ключ чтобы не использовать мусор
		if delErr := r.Client.Del(ctx, key).Err(); delErr != nil {
			log.Printf("WARN: failed to delete corrupted cache key %s: %v", key, delErr)
		}
		return nil, fmt.Errorf("json unmarshal failed for key %s: %w", key, err)
	}
	
	return data, nil
}

// SetReport - теперь возвращает ошибку
func (r *RedisClient) SetReport(ctx context.Context, userID int64, data map[string]float64) error {
	key := fmt.Sprintf("report:%d", userID)
	
	bytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("json marshal failed for user %d: %w", userID, err)
	}
	
	if err := r.Client.Set(ctx, key, bytes, 30*time.Second).Err(); err != nil {
		return fmt.Errorf("redis set failed for key %s: %w", key, err)
	}
	
	return nil
}

func (r *RedisClient) GetBudgets(ctx context.Context, userID int64) ([]*pb.Budget, error) {
	key := fmt.Sprintf("budgets:%d", userID)
	val, err := r.Client.Get(ctx, key).Result()
	
	if err == redis.Nil {
		return nil, nil // Ключа нет
	}
	if err != nil {
		return nil, fmt.Errorf("redis get failed for key %s: %w", key, err)
	}
	
	var budgets []*pb.Budget
	if err := json.Unmarshal([]byte(val), &budgets); err != nil {
		// Удаляем поврежденные данные
		if delErr := r.Client.Del(ctx, key).Err(); delErr != nil {
			log.Printf("WARN: failed to delete corrupted cache key %s: %v", key, delErr)
		}
		return nil, fmt.Errorf("json unmarshal failed for key %s: %w", key, err)
	}
	
	return budgets, nil
}

// SetBudgets - исправлена обработка ошибок
func (r *RedisClient) SetBudgets(ctx context.Context, userID int64, budgets []*pb.Budget) error {
	key := fmt.Sprintf("budgets:%d", userID)
	
	bytes, err := json.Marshal(budgets)
	if err != nil {
		return fmt.Errorf("json marshal failed for user %d: %w", userID, err)
	}
	
	if err := r.Client.Set(ctx, key, bytes, 30*time.Second).Err(); err != nil {
		return fmt.Errorf("redis set failed for key %s: %w", key, err)
	}
	
	return nil
}

// InvalidateBudgets - теперь возвращает ошибку
func (r *RedisClient) InvalidateBudgets(ctx context.Context, userID int64) error {
	key := fmt.Sprintf("budgets:%d", userID)
	
	if err := r.Client.Del(ctx, key).Err(); err != nil {
		log.Printf("ERROR: failed to invalidate cache for key %s: %v", key, err)
		return fmt.Errorf("redis del failed for key %s: %w", key, err)
	}
	
	log.Printf("INFO: Cache invalidated for budgets user %d", userID)
	return nil
}
CACHE_EOF

echo "6. Исправление ledger/validation.go..."
cat > ledger/validation.go << 'VALIDATION_EOF'
package main

import "errors"

func ValidateTransaction(amount float64, category string) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	if category == "" {
		return errors.New("category cannot be empty")
	}
	if len(category) > 50 {
		return errors.New("category name too long")
	}
	return nil
}
VALIDATION_EOF

echo "7. Исправление ledger/validation_test.go..."
cat > ledger/validation_test.go << 'TEST_EOF'
package main

import "testing"

func TestValidateTransaction(t *testing.T) {
	tests := []struct {
		name     string
		amount   float64
		category string
		wantErr  bool
	}{
		{
			name:     "Valid transaction",
			amount:   100.0,
			category: "Food",
			wantErr:  false,
		},
		{
			name:     "Zero amount",
			amount:   0,
			category: "Food",
			wantErr:  true,
		},
		{
			name:     "Negative amount",
			amount:   -10.0,
			category: "Taxi",
			wantErr:  true,
		},
		{
			name:     "Empty category",
			amount:   100.0,
			category: "",
			wantErr:  true,
		},
		{
			name:     "Long category",
			amount:   100.0,
			category: "This is a very very very very very very long category name",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTransaction(tt.amount, tt.category)

			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTransaction() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
TEST_EOF

echo "8. Обновление go.mod..."
cat > go.mod << 'MOD_EOF'
module github.com/MariianUm/Go-project

go 1.24.0

require (
    github.com/golang-jwt/jwt/v5 v5.3.0
    github.com/lib/pq v1.10.9
    golang.org/x/crypto v0.46.0
    google.golang.org/grpc v1.77.0
    google.golang.org/protobuf v1.36.11
    github.com/redis/go-redis/v9 v9.17.2
)

require (
    github.com/cespare/xxhash/v2 v2.3.0 // indirect
    github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
    golang.org/x/net v0.47.0 // indirect
    golang.org/x/sys v0.39.0 // indirect
    golang.org/x/text v0.32.0 // indirect
    google.golang.org/genproto/googleapis/rpc v0.0.0-20251022142026-3a174f9686a8 // indirect
)
MOD_EOF

# 9. Обновим docker-compose.yaml
echo "9. Обновление docker-compose.yaml..."
cat > docker-compose.yaml << 'COMPOSE_EOF'
services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_USER: user
      POSTGRES_PASSWORD: pass
      POSTGRES_DB: ledger
    ports:
      - "5432:5432"

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    container_name: mariian-redis

  gateway:
    build:
      context: .
      dockerfile: gateway/Dockerfile
    ports:
      - "8080:8080"
    depends_on:
      - auth-service
      - ledger-service

  auth-service:
    build:
      context: .
      dockerfile: auth/Dockerfile
    environment:
      JWT_SECRET: "supersecret"
      REDIS_ADDR: "redis:6379"
    depends_on:
      - redis
    ports:
      - "50051:50051"

  ledger-service:
    build:
      context: .
      dockerfile: ledger/Dockerfile
    environment:
      REDIS_ADDR: "redis:6379"
    depends_on:
      - postgres
      - redis
    ports:
      - "50052:50052"
COMPOSE_EOF

echo "Все файлы исправлены!"
