package platform

import (
    "log"
    "os"
    "strconv"
    "time"
)

type Config struct {
    Env             string
    HTTPAddr        string
    DatabaseURL     string
    AccessSecret    []byte
    RefreshSecret   []byte
    AccessTTL       time.Duration
    RefreshTTL      time.Duration
}

func LoadConfig() Config {
    cfg := Config{
        Env:         get("APP_ENV", "development"),
        HTTPAddr:    get("HTTP_ADDR", ":8080"),
        DatabaseURL: mustGet("DATABASE_URL"),
        AccessSecret: []byte(mustGet("JWT_ACCESS_SECRET")),
        RefreshSecret: []byte(mustGet("JWT_REFRESH_SECRET")),
    }
    accessMin := getInt("ACCESS_TTL_MIN", 15)
    refreshDays := getInt("REFRESH_TTL_DAYS", 14)
    cfg.AccessTTL = time.Duration(accessMin) * time.Minute
    cfg.RefreshTTL = time.Duration(refreshDays) * 24 * time.Hour
    return cfg
}

func get(k, def string) string {
    if v := os.Getenv(k); v != "" {
        return v
    }
    return def
}
func mustGet(k string) string {
    v := os.Getenv(k)
    if v == "" {
        log.Fatalf("missing required env var %s", k)
    }
    return v
}
func getInt(k string, def int) int {
    if v := os.Getenv(k); v != "" {
        if n, err := strconv.Atoi(v); err == nil {
            return n
        }
    }
    return def
}
