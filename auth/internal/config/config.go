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
