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
