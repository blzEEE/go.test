package main

import (
	"log"
	"net/http"
	"os"

	"test.project/internal/config"
	"test.project/internal/handlers"
	"test.project/internal/middleware"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	// Загрузка переменных окружения
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Инициализация конфигурации
	cfg := config.Load()

	// Создание роутера
	r := mux.NewRouter()

	// Middleware
	r.Use(middleware.Logging)
	r.Use(middleware.CORS)

	// API routes
	api := r.PathPrefix("/api/v1").Subrouter()
	handlers.RegisterRoutes(api)

	// Health check
	r.HandleFunc("/health", handlers.HealthCheck).Methods("GET")

	// Запуск сервера
	addr := cfg.ServerHost + ":" + cfg.ServerPort
	log.Printf("Server starting on %s", addr)
	
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal("Server failed to start:", err)
		os.Exit(1)
	}
}
