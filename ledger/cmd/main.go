package main

import (
    "log"
    "net"
    
    "google.golang.org/grpc"
    pb "github.com/MariianUm/Go-progect/HW2/ledger/proto/ledger/v1
    "github.com/MariianUm/Go-progect/HW2/ledger/internal/service"
)

func main() {
    ledgerService := service.NewLedgerService() // Ваш существующий сервис
    
    
    s := grpc.NewServer()
    pb.RegisterLedgerServiceServer(s, &grpcServer{
        ledger: ledgerService, // Передаём существующий сервис
    })
    
   
    lis, _ := net.Listen("tcp", ":50051")
    s.Serve(lis)
}