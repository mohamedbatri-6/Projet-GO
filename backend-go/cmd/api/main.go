package main

import (
	"context"
	"log"
	"net/http"

	"support-ticket-api-go/internal/config"
	"support-ticket-api-go/internal/handlers"
)

func main() {
	cfg := config.Load()

	db, disconnect, err := config.Connect(context.Background(), cfg.MongoURI)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer func() {
		if err := disconnect(context.Background()); err != nil {
			log.Printf("Database disconnect failed: %v", err)
		}
	}()

	app := handlers.NewApp(cfg, db)
	addr := ":" + cfg.Port
	log.Printf("Secure Go API running on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, app.Routes()); err != nil {
		log.Fatal(err)
	}
}
