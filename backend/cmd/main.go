package main

import (
	"log"
	"net/http"
	"os"

	"github.com/dastan-s01/devops-final/backend/api"
	"github.com/dastan-s01/devops-final/backend/config"
)

func main() {
	cfg := config.LoadConfig()

	store, err := api.NewStore(cfg.DBUrl)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}

	// if RUN_WORKER env is true, start worker and exit main? We'll support both:
	if os.Getenv("RUN_WORKER") == "true" {
		// run worker loop
		api.RunWorker(store)
		return
	}

	srv := api.NewServer(store, cfg)
	srv.Routes()
	log.Printf("starting server :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, nil); err != nil {
		log.Fatal(err)
	}
}
