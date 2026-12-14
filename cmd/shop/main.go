package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"shop/internal/catalog"
	"shop/internal/catalog/httpapi"
	"shop/internal/catalog/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	var ctx context.Context = context.Background()

	// open connection
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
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

	log.Fatal(http.ListenAndServe("localhost:8080", mux))
}
