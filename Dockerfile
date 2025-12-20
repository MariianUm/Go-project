FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o ledger-grpc ./cmd/grpc_server

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/ledger-grpc .

EXPOSE 50051

CMD ["./ledger-grpc"]
