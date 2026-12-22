package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/erMohsin-Afroz/GoLang/internal/config"
	"github.com/erMohsin-Afroz/GoLang/internal/http/handlers/student"
	"github.com/erMohsin-Afroz/GoLang/internal/storage/sqllite"
)

func main() {
	cfg := config.MustLoad()
	//setup database

	storage, err := sqllite.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("database connected", slog.String("env", cfg.Env), slog.String("Version", "1.0.0"))

	//setup route
	router := http.NewServeMux()

	router.HandleFunc("POST /api/students", student.New(storage))
	router.HandleFunc("GET /api/students/{id}", student.GetByID(storage))
	router.HandleFunc("GET /api/students", student.GetList(storage))

	//setup server
	server := http.Server{
		Addr:    cfg.HTTPServer.Addr,
		Handler: router,
	}

	slog.Info("server started", slog.String("address", cfg.HTTPServer.Addr))

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("failed to start server")
		}
	}()

	<-done

	slog.Info("server is shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("failed to shutdown server", slog.String("error", err.Error()))
	}
	slog.Info("server stopped gracefully")
}
