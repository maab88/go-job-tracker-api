package main

import (
    "log"
    "github.com/joho/godotenv"
    "github.com/maab88/go-job-tracker-api/internal/platform"
    httpadapter "github.com/maab88/go-job-tracker-api/internal/adapter/http"
)

func main() {
    _ = godotenv.Load() // load .env if present

    cfg := platform.LoadConfig()
    logger := platform.NewLogger()
    pool := platform.MustOpenDB(cfg.DatabaseURL)
    defer pool.Close()

    r := httpadapter.NewRouter(cfg, logger, pool)
    logger.Infof("API listening on %s", cfg.HTTPAddr)
    if err := r.Run(cfg.HTTPAddr); err != nil {
        log.Fatal(err)
    }
}
