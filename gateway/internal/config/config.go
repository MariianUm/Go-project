package config

import "os"

type Config struct {
    HTTPPort string
}

func Load() *Config {
    return &Config{
        HTTPPort: getEnv("HTTP_PORT", "8080"),
    }
}

func getEnv(key, defaultValue string) string {
    if value, exists := os.LookupEnv(key); exists {
        return value
    }
    return defaultValue
}
