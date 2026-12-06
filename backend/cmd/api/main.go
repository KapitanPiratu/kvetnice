package main

import (
	"log"
	"net/http"
	"os"

	"kvetnice/backend/internal/database"
	"kvetnice/backend/internal/handlers"
	"kvetnice/backend/internal/repository"
)

func main() {
	// Load enviromental variables
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("Enviromental variable DB_DSN not found in .env")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Connect to MySQL DB
	db, err := database.Connect(dsn)
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}
	defer db.Close()
	log.Println("Successfully connected to DB")

	// Dependency injection
	unitRepo := repository.NewUnitRepository(db)
	unitHandler := handlers.NewUnitHandler(unitRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/units", unitHandler.GetAllUnits)

	log.Printf("Backend alive on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Failed to listen and serve: %v", err)
	}
}
