package main

import (
    "context"
    "encoding/json"
    "log"
    "net/http"
    "time"

    "google.golang.org/grpc"
    pb "./proto/ledger/v1"
)

func main() {
    conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()
    
    client := pb.NewLedgerServiceClient(conn)

    http.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("pong"))
    })

    http.HandleFunc("/api/transactions", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != "POST" {
            http.Error(w, "Method not allowed", 405)
            return
        }

        var req struct{ Amount float64; Category string }
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, err.Error(), 400)
            return
        }
        
        ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()
        
        resp, err := client.AddTransaction(ctx, &pb.CreateTransactionRequest{
            Amount:   req.Amount,
            Category: req.Category,
        })
        
        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(resp)
    })

    log.Println("Gateway starting on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
