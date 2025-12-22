FROM golang:1.24-alpine
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o auth-service ./auth/main.go
EXPOSE 50051
CMD ["./auth-service"]
