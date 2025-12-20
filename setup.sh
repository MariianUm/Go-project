#!/bin/bash

# ============================================
# 🚀 Автоматическая настройка Go проекта в hw2
# ============================================

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}========================================${NC}"
echo -e "${GREEN}🚀 Начинаем настройку проекта hw2${NC}"
echo -e "${BLUE}========================================${NC}"

echo -e "${YELLOW}Текущая папка:${NC} $(pwd)"

# ============================================
# 1. Создаем правильную структуру
# ============================================

echo -e "\n${YELLOW}📁 Создание структуры микросервисов...${NC}"

mkdir -p auth/{cmd/auth-server,internal/{handlers,models,services,config}}
mkdir -p gateway/{cmd/gateway,internal/{handlers,middleware,config}}
mkdir -p ledger/{cmd/ledger-server,internal/{handlers,models,services,config},migrations}
mkdir -p proto/{auth/v1,ledger/v1}
mkdir -p scripts

echo -e "${GREEN}✓ Структура создана${NC}"

# ============================================
# 2. Создаем Dockerfile для каждого сервиса
# ============================================

echo -e "\n${YELLOW}🐳 Создание Dockerfile...${NC}"

# Auth Dockerfile
cat > auth/Dockerfile << 'DOCKER_AUTH'
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/auth-server ./cmd/auth-server
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/auth-server .
EXPOSE 50051
CMD ["./auth-server"]
DOCKER_AUTH
echo -e "${GREEN}✓ auth/Dockerfile создан${NC}"

# Ledger Dockerfile
cat > ledger/Dockerfile << 'DOCKER_LEDGER'
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/ledger-server ./cmd/ledger-server
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/ledger-server .
EXPOSE 50052
CMD ["./ledger-server"]
DOCKER_LEDGER
echo -e "${GREEN}✓ ledger/Dockerfile создан${NC}"

# Gateway Dockerfile
cat > gateway/Dockerfile << 'DOCKER_GATEWAY'
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/gateway ./cmd/gateway
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/gateway .
EXPOSE 8080
CMD ["./gateway"]
DOCKER_GATEWAY
echo -e "${GREEN}✓ gateway/Dockerfile создан${NC}"

# ============================================
# 3. Создаем основные go файлы
# ============================================

echo -e "\n${YELLOW}📝 Создание основных go файлов...${NC}"

# Auth main.go
cat > auth/cmd/auth-server/main.go << 'GO_AUTH'
package main

import (
    "log"
    "net"
    "github.com/MariianUm/hw2/auth/internal/config"
    "google.golang.org/grpc"
)

func main() {
    cfg := config.Load()
    
    lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
    if err != nil {
        log.Fatalf("failed to listen: %v", err)
    }
    
    grpcServer := grpc.NewServer()
    log.Printf("Auth gRPC server starting on :%s", cfg.GRPCPort)
    
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatalf("failed to serve: %v", err)
    }
}
GO_AUTH
echo -e "${GREEN}✓ auth/cmd/auth-server/main.go создан${NC}"

# Ledger main.go
cat > ledger/cmd/ledger-server/main.go << 'GO_LEDGER'
package main

import (
    "log"
    "net"
    "github.com/MariianUm/hw2/ledger/internal/config"
    "google.golang.org/grpc"
)

func main() {
    cfg := config.Load()
    
    lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
    if err != nil {
        log.Fatalf("failed to listen: %v", err)
    }
    
    grpcServer := grpc.NewServer()
    log.Printf("Ledger gRPC server starting on :%s", cfg.GRPCPort)
    
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatalf("failed to serve: %v", err)
    }
}
GO_LEDGER
echo -e "${GREEN}✓ ledger/cmd/ledger-server/main.go создан${NC}"

# Gateway main.go
cat > gateway/cmd/gateway/main.go << 'GO_GATEWAY'
package main

import (
    "log"
    "github.com/MariianUm/hw2/gateway/internal/config"
    "github.com/MariianUm/hw2/gateway/internal/server"
)

func main() {
    cfg := config.Load()
    httpServer := server.NewHTTPServer(cfg)
    
    log.Printf("Gateway HTTP server starting on :%s", cfg.HTTPPort)
    if err := httpServer.Start(); err != nil {
        log.Fatalf("Failed to start HTTP server: %v", err)
    }
}
GO_GATEWAY
echo -e "${GREEN}✓ gateway/cmd/gateway/main.go создан${NC}"

# ============================================
# 4. Создаем go.mod файлы
# ============================================

echo -e "\n${YELLOW}📦 Создание go.mod файлов...${NC}"

# Auth go.mod
cat > auth/go.mod << 'MOD_AUTH'
module github.com/MariianUm/hw2/auth

go 1.21

require (
    github.com/golang-jwt/jwt/v5 v5.2.0
    github.com/lib/pq v1.10.9
    github.com/redis/go-redis/v9 v9.3.0
    google.golang.org/grpc v1.60.0
    google.golang.org/protobuf v1.31.0
)
MOD_AUTH
echo -e "${GREEN}✓ auth/go.mod создан${NC}"

# Ledger go.mod
cat > ledger/go.mod << 'MOD_LEDGER'
module github.com/MariianUm/hw2/ledger

go 1.21

require (
    github.com/lib/pq v1.10.9
    github.com/redis/go-redis/v9 v9.3.0
    google.golang.org/grpc v1.60.0
    google.golang.org/protobuf v1.31.0
)
MOD_LEDGER
echo -e "${GREEN}✓ ledger/go.mod создан${NC}"

# Gateway go.mod
cat > gateway/go.mod << 'MOD_GATEWAY'
module github.com/MariianUm/hw2/gateway

go 1.21

require (
    github.com/gin-gonic/gin v1.9.1
    github.com/golang-jwt/jwt/v5 v5.2.0
    google.golang.org/grpc v1.60.0
    google.golang.org/protobuf v1.31.0
)
MOD_GATEWAY
echo -e "${GREEN}✓ gateway/go.mod создан${NC}"

# ============================================
# 5. Создаем конфигурационные файлы
# ============================================

echo -e "\n${YELLOW}⚙️  Создание конфигурационных файлов...${NC}"

# Auth config
cat > auth/internal/config/config.go << 'CONFIG_AUTH'
package config

import "os"

type Config struct {
    GRPCPort string
}

func Load() *Config {
    return &Config{
        GRPCPort: getEnv("GRPC_PORT", "50051"),
    }
}

func getEnv(key, defaultValue string) string {
    if value, exists := os.LookupEnv(key); exists {
        return value
    }
    return defaultValue
}
CONFIG_AUTH

# Ledger config
cat > ledger/internal/config/config.go << 'CONFIG_LEDGER'
package config

import "os"

type Config struct {
    GRPCPort string
}

func Load() *Config {
    return &Config{
        GRPCPort: getEnv("GRPC_PORT", "50052"),
    }
}

func getEnv(key, defaultValue string) string {
    if value, exists := os.LookupEnv(key); exists {
        return value
    }
    return defaultValue
}
CONFIG_LEDGER

# Gateway config
cat > gateway/internal/config/config.go << 'CONFIG_GATEWAY'
package config

import "os"

type Config struct {
    HTTPPort string
}

func Load() *Config {
    return &Config{
        HTTPPort: getEnv("HTTP_PORT", "8080"),
    }
}

func getEnv(key, defaultValue string) string {
    if value, exists := os.LookupEnv(key); exists {
        return value
    }
    return defaultValue
}
CONFIG_GATEWAY

echo -e "${GREEN}✓ Конфигурационные файлы созданы${NC}"

# ============================================
# 6. Создаем Makefile
# ============================================

echo -e "\n${YELLOW}🔧 Создание Makefile...${NC}"

cat > Makefile << 'MAKEFILE'
.PHONY: build up down logs

build:
	docker-compose build

up:
	docker-compose up -d

down:
	docker-compose down

logs:
	docker-compose logs -f

test:
	go test ./...

clean:
	docker-compose down -v
MAKEFILE

echo -e "${GREEN}✓ Makefile создан${NC}"

# ============================================
# 7. Создаем простой README
# ============================================

echo -e "\n${YELLOW}📖 Создание README.md...${NC}"

cat > README.md << 'README'
# Система аналитики личных трат

Микросервисное приложение для учёта финансов.

## Запуск

\`\`\`bash
# Собрать и запустить
make build
make up

# Остановить
make down

# Просмотр логов
make logs
\`\`\`

## Структура

- \`auth/\` - сервис аутентификации
- \`gateway/\` - HTTP gateway
- \`ledger/\` - основной бизнес-сервис
- \`proto/\` - protobuf определения
README

echo -e "${GREEN}✓ README.md создан${NC}"

# ============================================
# 8. Даем права и завершаем
# ============================================

chmod +x setup.sh

echo -e "\n${GREEN}========================================${NC}"
echo -e "${GREEN}✅ Настройка завершена!${NC}"
echo -e "${GREEN}========================================${NC}"

echo -e "\n${YELLOW}🎯 Что было создано:${NC}"
echo -e "📁 ${BLUE}auth/           ${NC}- Сервис аутентификации"
echo -e "📁 ${BLUE}gateway/        ${NC}- HTTP Gateway"
echo -e "📁 ${BLUE}ledger/         ${NC}- Бизнес-логика"
echo -e "📁 ${BLUE}proto/          ${NC}- Protobuf файлы"
echo -e "📄 ${BLUE}Dockerfile      ${NC}- Для всех сервисов"
echo -e "📄 ${BLUE}Makefile        ${NC}- Команды управления"
echo -e "📄 ${BLUE}README.md       ${NC}- Документация"

echo -e "\n${YELLOW}🚀 Запустите проект:${NC}"
echo -e "1. ${BLUE}make build${NC}   - Собрать Docker образы"
echo -e "2. ${BLUE}make up${NC}     - Запустить все сервисы"
echo -e "3. ${BLUE}make logs${NC}   - Посмотреть логи"

echo -e "\n${GREEN}✅ Проект готов!${NC}"
