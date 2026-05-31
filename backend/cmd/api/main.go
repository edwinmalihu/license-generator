package main

import (
	"log"

	"github.com/edwinmalihu/license-generator/backend/internal/config"
	"github.com/edwinmalihu/license-generator/backend/internal/database"
	"github.com/edwinmalihu/license-generator/backend/internal/httpserver"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	log.Println("Database connected successfully")
	httpserver.Start(db, cfg)
}
