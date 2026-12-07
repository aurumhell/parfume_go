package main

import (
	"context"
	"database/sql"
	"flag"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aurumhell/parfume_go/internal/dbmigrate"
	_ "github.com/lib/pq"
)

func main() {
	root := flag.String("dir", ".", "project root (contains db/migrations)")
	flag.Parse()

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required; dbmigrate expects an already-created PostgreSQL database")
	}
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		log.Fatalf("open PostgreSQL connection: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("PostgreSQL is not available: %v", err)
	}
	migrationsDir := filepath.Join(*root, "db", "migrations")
	if err := dbmigrate.Up(ctx, db, migrationsDir); err != nil {
		log.Fatal(err)
	}
	log.Printf("PostgreSQL schema and initial site content are ready")
}
