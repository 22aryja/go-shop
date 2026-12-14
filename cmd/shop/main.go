package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"shop/internal/catalog"
	"shop/internal/catalog/postgres"

	"github.com/google/uuid"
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

	// temp
	repo := postgres.NewRepository(pool)
	service := catalog.NewService(repo)

	id := uuid.MustParse("01a26aa2-a10f-7ee1-92b8-a544919d436c")
	u, err := service.GetByID(ctx, id)
	if err != nil {
		log.Println("ошибка:", err)
	} else {
		log.Printf("%+v", u)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	log.Fatal(http.ListenAndServe("localhost:8080", mux))
}
