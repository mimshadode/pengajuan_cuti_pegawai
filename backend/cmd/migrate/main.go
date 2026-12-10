package main

import (
	"context"
	"log"

	"pengajuan-cuti/backend/internal/config"
	"pengajuan-cuti/backend/internal/database"
	"pengajuan-cuti/backend/migrations"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := migrations.Up(context.Background(), db); err != nil {
		log.Fatal(err)
	}
	log.Print("database migrations applied")
}
