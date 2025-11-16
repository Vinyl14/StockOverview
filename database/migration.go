package database

import (
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_"github.com/golang-migrate/migrate/v4/database/postgres"
	_"github.com/golang-migrate/migrate/v4/source/file"
)

func RunMigrations() {
	credential := os.Getenv("DATABASE_URL")
	if credential == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	log.Println("migration starts")

	migrationPath := "file://database/migration/db/migration"

	m, err := migrate.New(migrationPath, credential)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Migration failed: %v", err)
	}

	log.Println("migration completed successfully")
}
