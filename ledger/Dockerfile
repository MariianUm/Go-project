FROM golang:1.24-alpine
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o ledger-service ./ledger/main.go ./ledger/validation.go
EXPOSE 50052
CMD ["./ledger-service"]
