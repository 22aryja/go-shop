package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"shop/internal/catalog"
	"shop/internal/catalog/httpapi"
	"shop/internal/catalog/postgres"
	"shop/internal/platform/config"
	"shop/internal/platform/middleware"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("load config: ", err)
	}

	var ctx context.Context = context.Background()

	// open connection
	pool, err := pgxpool.New(ctx, cfg.DatabaseUrl)
	if err != nil {
		log.Fatal("create pool: ", err)
	}
	defer pool.Close()

	// checking
	if err := pool.Ping(ctx); err != nil {
		log.Fatal("ping db: ", err)
	}

	repo := postgres.NewRepository(pool)
	service := catalog.NewService(repo)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	handler := httpapi.NewHandler(service)
	mux.HandleFunc("GET /products/{id}", handler.GetByID)

	log.Fatal(http.ListenAndServe(cfg.APIUrl, middleware.Logging(mux)))
}
