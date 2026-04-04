package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	appProduct "github.com/tomygp97/invexa/internal/application/product"
	httpProduct "github.com/tomygp97/invexa/internal/http/product"
	"github.com/tomygp97/invexa/internal/infrastructure/mysql"
	"github.com/tomygp97/invexa/internal/server"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}
	db, err := mysql.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	productRepo := mysql.NewProductRepository(db)
	productService := appProduct.NewService(productRepo)
	productHandler := httpProduct.NewHandler(productService)

	handlers := &server.HTTPHandler{Product: productHandler}
	router := server.NewRouter(handlers)

	srv := server.New(":8080", logger, router)

	go func() {
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	if err := srv.Shutdown(context.Background()); err != nil {
		log.Fatal(err)
	}

	logger.Info("Server stopped")
}
