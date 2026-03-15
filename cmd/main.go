package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"

	"practice5/internal/handler"
	"practice5/internal/repository"
	"practice5/internal/server"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	repo := repository.New(db)
	userHandler := handler.New(repo)
	h := server.New(userHandler)

	if err := http.ListenAndServe(":8080", h); err != nil {
		log.Fatalf("start server: %v", err)
	}
}
