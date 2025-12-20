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
