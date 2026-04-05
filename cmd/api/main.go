package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"project-flow/internal/app"
	"project-flow/internal/config"
	"project-flow/internal/db"
	"project-flow/internal/events"
	"project-flow/internal/project"
)

func main() {
	cfg := config.Load()

	database, err := db.Open(cfg.DatabaseURL())
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer database.Close()

	projectRepository := project.NewRepository(database)
	projectService := project.NewService(projectRepository, events.NewNoopPublisher())
	projectHandler := project.NewHandler(projectService)
	appHandler := app.NewHandler()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", appHandler.Health)
	mux.HandleFunc("POST /projects", projectHandler.Create)

	server := &http.Server{
		Addr:              cfg.Address(),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("api listening on %s", cfg.Address())
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen and serve: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown: %v", err)
	}
}
