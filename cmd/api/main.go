package main

import (
	"fmt"
	"log"
	"net/http"

	"multiple-db-versions/internal/database"
	"multiple-db-versions/internal/users/app"
	http2 "multiple-db-versions/internal/users/infra/http"
)

func main() {
	db, cfg, err := provideDB()
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()
	fmt.Printf("connected to %s %s\n", cfg.Type, cfg.Version)

	if err := database.Migrate(db, cfg); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	repo, err := provideUserRepository(db, cfg)
	if err != nil {
		log.Fatalf("repository: %v", err)
	}

	userService := app.NewUserService(repo)
	userHandler := http2.NewUserHandler(userService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/users", userHandler.Create)
	mux.HandleFunc("GET /api/v1/users", userHandler.GetAll)
	mux.HandleFunc("GET /api/v1/users/{id}", userHandler.GetById)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	fmt.Println("Local API starting on :8080")
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server: %v", err)
	}
}
