package main

import (
    "context"
    "log"
    "net/http"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/joho/godotenv"
)

func main() {
    _ = godotenv.Load()
    ctx := context.Background()

    repo, err := NewRepositoryFromEnv(ctx)
    if err != nil {
        log.Fatalf("failed to init repository: %v", err)
    }
    defer repo.Close(ctx)

    r := chi.NewRouter()
    svc := NewService(repo)

    r.Post("/shorten", svc.ShortenHandler)
    r.Get("/stats/{code}", svc.StatsHandler)
    r.Get("/{code}", svc.RedirectHandler)

    addr := ":8080"
    log.Printf("starting server on %s", addr)
    srv := &http.Server{
        Addr:         addr,
        Handler:      r,
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 15 * time.Second,
    }

    if err := srv.ListenAndServe(); err != nil {
        log.Fatalf("server error: %v", err)
    }
}
