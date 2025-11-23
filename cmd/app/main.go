package main

import (
	"context"
	"log"
	"os"

	"github.com/ivantsv/PullRequestService/internal/handler"
	"github.com/ivantsv/PullRequestService/internal/repository"
	"github.com/ivantsv/PullRequestService/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer pool.Close()
	
	migration, err := os.ReadFile("migrations/001_init.sql")
	if err != nil {
		log.Printf("Error reading migrations: %v", err)
	} else {
		if _, err := pool.Exec(ctx, string(migration)); err != nil {
			log.Printf("Migration failed: %v", err)
		} else {
			log.Println("Migrations applied")
		}
	}

	repo := repository.NewPostgresRepository(pool)
	svc := service.NewService(repo)
	h := handler.NewHandler(svc)

	r := gin.Default()
	h.RegisterRoutes(r)

	log.Println("Server starting on :8080")
	r.Run(":8080")
}
