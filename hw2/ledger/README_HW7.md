# Homework #7 - Ledger with PostgreSQL and Redis

## Status: COMPLETED ✅

## Implemented Features:

- ✅ PostgreSQL integration for data storage
- ✅ Redis caching for reports and budgets
- ✅ Budget validation with 409 Conflict response
- ✅ All API endpoints implemented
- ✅ Database migrations with Goose
- ✅ Connection pooling and error handling

## API Endpoints:
- POST /api/budgets - Create/update budget
- GET /api/budgets - List budgets (cached)
- POST /api/transactions - Add transaction with budget check
- GET /api/transactions - List transactions
- GET /api/reports/summary - Get category report (cached)

## How to Run:
1. Start PostgreSQL and Redis
2. Apply migrations: `goose -dir migrations postgres "DATABASE_URL" up`
3. Run: `go run cmd/ledger/main.go`
