package platform

import (
    "context"
    "time"
    "github.com/jackc/pgx/v5/pgxpool"
    "log"
)

func MustOpenDB(url string) *pgxpool.Pool {
    cfg, err := pgxpool.ParseConfig(url)
    if err != nil {
        log.Fatalf("parse db url: %v", err)
    }
    pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
    if err != nil {
        log.Fatalf("open db: %v", err)
    }
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := pool.Ping(ctx); err != nil {
        log.Fatalf("ping db: %v", err)
    }
    return pool
}
