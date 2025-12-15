# Stage 1: Builder
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

# Важно: собираем из main_docker.go, а не из main.go
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o gateway main_docker.go

# Stage 2: Runner
FROM alpine:latest AS runner

RUN apk --no-cache add tzdata ca-certificates

RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

WORKDIR /app

COPY --from=builder --chown=appuser:appgroup /app/gateway .

USER appuser

EXPOSE 8080

CMD ["./gateway"]
