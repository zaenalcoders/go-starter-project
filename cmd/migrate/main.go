package main

import (
	"fmt"
	"log"
	"os"

	"go-crud-app/config"
	"go-crud-app/internal/database"
	"go-crud-app/internal/migration"
)

func main() {
	cfg := config.Load()
	db := database.SQL(cfg)
	defer db.Close()

	cmd := "up"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	runner := migration.NewRunner(db, "migrations")
	switch cmd {
	case "up", "migrate":
		log.Fatal(runner.Up())
	case "down", "rollback":
		log.Fatal(runner.Down())
	case "fresh":
		log.Fatal(runner.Fresh())
	case "status":
		log.Fatal(runner.Status(os.Stdout))
	default:
		fmt.Println("Usage: go run ./cmd/migrate [up|down|fresh|status]")
	}
}
