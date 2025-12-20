package main

import (
    "context"
    "fmt"
    "log"
    "net"
    "os"
    "os/signal"
    "syscall"
    "time"

    "google.golang.org/grpc"
    "google.golang.org/grpc/reflection"
    "google.golang.org/protobuf/types/known/emptypb"
    "google.golang.org/protobuf/types/known/timestamppb"

    pb "github.com/marybecks/hw2/ledger/proto/ledger/v1"
)

// grpcServer реализует LedgerServiceServer
type grpcServer struct {
    pb.UnimplementedLedgerServiceServer
}

func (s *grpcServer) AddTransaction(ctx context.Context, req *pb.CreateTransactionRequest) (*pb.Transaction, error) {
    log.Printf("✅ gRPC: AddTransaction: amount=%.2f, category=%s", req.GetAmount(), req.GetCategory())
    
    return &pb.Transaction{
        Id:       fmt.Sprintf("tx-%d", time.Now().Unix()),
        Amount:   req.GetAmount(),
        Category: req.GetCategory(),
        Date:     timestamppb.Now(),
    }, nil
}

func (s *grpcServer) ListTransactions(ctx context.Context, empty *emptypb.Empty) (*pb.ListTransactionsResponse, error) {
    log.Println("✅ gRPC: ListTransactions")
    return &pb.ListTransactionsResponse{
        Transactions: []*pb.Transaction{},
    }, nil
}

func (s *grpcServer) SetBudget(ctx context.Context, req *pb.CreateBudgetRequest) (*pb.Budget, error) {
    log.Printf("✅ gRPC: SetBudget: category=%s, limit=%.2f", req.GetCategory(), req.GetLimit())
    
    return &pb.Budget{
        Id:       fmt.Sprintf("budget-%d", time.Now().Unix()),
        Category: req.GetCategory(),
        Limit:    req.GetLimit(),
        Period:   req.GetPeriod(),
    }, nil
}

func (s *grpcServer) ListBudgets(ctx context.Context, empty *emptypb.Empty) (*pb.ListBudgetsResponse, error) {
    log.Println("✅ gRPC: ListBudgets")
    return &pb.ListBudgetsResponse{
        Budgets: []*pb.Budget{},
    }, nil
}

func (s *grpcServer) GetReportSummary(ctx context.Context, req *pb.ReportSummaryRequest) (*pb.ReportSummaryResponse, error) {
    log.Printf("✅ gRPC: GetReportSummary: from=%v, to=%v", req.GetFrom(), req.GetTo())
    
    return &pb.ReportSummaryResponse{
        Totals: make(map[string]float64),
    }, nil
}

func (s *grpcServer) HealthCheck(ctx context.Context, req *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
    log.Printf("✅ gRPC: HealthCheck: service=%s", req.GetService())
    
    return &pb.HealthCheckResponse{
        Healthy: true,
        Message: "Ledger gRPC server is healthy",
    }, nil
}

func main() {
    port := os.Getenv("LEDGER_PORT")
    if port == "" {
        port = "50051"
    }

    // Создаем gRPC сервер с включенной рефлексией
    server := grpc.NewServer()
    
    // Регистрируем наш сервис
    pb.RegisterLedgerServiceServer(server, &grpcServer{})
    
    // Включаем reflection для grpcurl
    reflection.Register(server)

    lis, err := net.Listen("tcp", ":"+port)
    if err != nil {
        log.Fatalf("❌ Failed to listen: %v", err)
    }

    log.Printf("🚀 Ledger gRPC server starting on :%s", port)
    log.Println("✅ Reflection enabled for grpcurl")

    go func() {
        if err := server.Serve(lis); err != nil {
            log.Fatalf("❌ Failed to serve: %v", err)
        }
    }()

    log.Println("✅ Server is running. Press Ctrl+C to stop.")

    stop := make(chan os.Signal, 1)
    signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
    <-stop

    log.Println("🛑 Shutting down gRPC server...")
    server.GracefulStop()
    log.Println("✅ Server stopped gracefully")
}
