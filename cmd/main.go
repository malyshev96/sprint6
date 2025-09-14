package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Создаем логгер с префиксом и настройками форматирования
	logger := log.New(os.Stdout, "APP: ", log.LstdFlags|log.Lshortfile)

	// Создаем сервер с помощью функции из пакета server
	logger.Println("Создание сервера...")
	srv := server.New(logger)

	// Запускаем сервер
	logger.Println("Запуск сервера...")
	if err := srv.Start(); err != nil {
		logger.Fatalf("Ошибка запуска сервера: %v", err)
	}
}
