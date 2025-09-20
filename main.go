package main

import (
	"log"
	"os"

	"repo-cloner/internal/api"
	"repo-cloner/internal/scheduler"
	"repo-cloner/internal/storage"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	backupDir := os.Getenv("BACKUP_DIR")
	if backupDir == "" {
		backupDir = "./backups"
	}

	storage := storage.NewFileStorage(backupDir)
	scheduler := scheduler.NewScheduler(storage)
	api := api.NewAPI(storage, scheduler)

	scheduler.Start()
	defer scheduler.Stop()

	log.Printf("Starting server on port %s", port)
	log.Fatal(api.Start(":" + port))
}