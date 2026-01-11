package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	userhttp "crud-user/internal/adapter/http"
	"crud-user/internal/adapter/persistence"
	"crud-user/internal/service"
	"crud-user/pkg/db"

	"github.com/go-chi/chi/v5"
)

func main() {
	// Init Postgres connection
	pool, err := db.NewPostgresDB()
	if err != nil {
		log.Fatalf("failed to connect postgres: %v", err)
	}
	defer pool.Close()

	// Dependency Injection
	repo := persistence.NewPostgresUserRepository(pool)
	svc := service.NewUserService(repo)
	handler := userhttp.NewUserHandler(svc)

	// Router Setup
	r := chi.NewRouter()
	r.Get("/health", userhttp.HealthCheckHandler)

	r.Route("/users", func(rt chi.Router) {
		handler.Routes(rt)
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	// Graceful Shutdown
	go func() {
		log.Println("server started on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen error: %v", err)
		}
	}()

	// OS signal listener
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	<-stop
	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown error: %v", err)
	}

	log.Println("server gracefully stopped")
}
