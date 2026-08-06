package main

import (
	"context"
	"log"
	"os"

	dbmigrations "swarm/database/migrations"
	"swarm/internal/platform/migrate"
)

func main() {
	if err := migrate.Run(context.Background(), os.Getenv("DATABASE_URL"), dbmigrations.Files); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}
	log.Print("database migrations applied")
}
