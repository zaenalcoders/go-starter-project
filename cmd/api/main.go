package main

import (
	"log"

	"go-crud-app/config"
	"go-crud-app/internal/app"
	"go-crud-app/internal/database"
)

func main() {
	cfg := config.Load()
	db := database.Connect(cfg)

	server := app.NewServer(cfg, db)
	log.Printf("API running on :%s", cfg.AppPort)
	if err := server.Run(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
