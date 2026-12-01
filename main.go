package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/pabloxt14/go-movie/api"
)

func main() {
	if err := run(); err != nil {
		slog.Error("failed to execute code", "error", err)
		return
	}

	slog.Info("all system offline")
}

func run() error {
	apiKey := os.Getenv("OMDB_KEY")
	handler := api.NewHandler(apiKey)

	server := http.Server{
		ReadTimeout:  10 * time.Second,
		IdleTimeout:  time.Minute,
		WriteTimeout: 10 * time.Second,
		Addr:         ":8080",
		Handler:      handler,
	}

	log.Printf("🚀 Server is running on http://localhost%s", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		return err
	}

	return nil
}
