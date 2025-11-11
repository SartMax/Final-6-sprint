package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Создаем логгер
	logger := log.New(os.Stdout, "MORSE-CONVERTER: ", log.Ldate|log.Ltime|log.Lshortfile)

	// Создаем сервер
	srv := server.New(logger)

	// Запускаем сервер
	logger.Printf("Starting server on :8080")
	if err := srv.Start(); err != nil {
		logger.Fatalf("Server failed to start: %v", err)
	}
}
