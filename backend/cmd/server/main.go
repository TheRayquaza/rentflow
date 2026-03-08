package main

import (
	"log"
	"net/http"
	"os"

	"rentflow/backend/internal/api"
	"rentflow/backend/internal/plugins/leboncoin"
	"rentflow/backend/internal/plugins/pap"
	"rentflow/backend/internal/plugins/registry"
	"rentflow/backend/internal/plugins/seloger"
	"rentflow/backend/internal/plugins/studapart"
	"rentflow/backend/internal/storage"
)

func main() {
	dbPath := env("DATABASE_PATH", "./rentflow.db")
	ollamaURL := env("OLLAMA_URL", "http://localhost:11434")
	port := env("PORT", "8080")

	db, err := storage.NewDB(dbPath)
	if err != nil {
		log.Fatalf("database init: %v", err)
	}

	// Register all scraper plugins.
	// To add a new source: implement plugins.Plugin and register it here.
	reg := registry.New()
	reg.Register(seloger.New())
	reg.Register(studapart.New())
	reg.Register(leboncoin.New())
	reg.Register(pap.New())

	router := api.NewRouter(db, reg, ollamaURL)

	log.Printf("RentFlow backend listening on :%s  (ollama: %s)", port, ollamaURL)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
