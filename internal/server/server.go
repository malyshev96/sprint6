package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server структура сервера
type Server struct {
	logger   *log.Logger
	instance *http.Server
}

// New создает и настраивает новый HTTP-сервер
func New(logger *log.Logger) *Server {
	// Создаем роутер
	router := createRouter()

	// Создаем и настраиваем HTTP-сервер
	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		logger:   logger,
		instance: httpServer,
	}
}

// createRouter создает и настраивает HTTP-роутер
func createRouter() *http.ServeMux {
	router := http.NewServeMux()

	// Регистрируем хендлеры
	router.HandleFunc("/", handlers.RootHandler)
	router.HandleFunc("/upload", handlers.UploadHandler)

	return router
}

// Start запускает сервер
func (s *Server) Start() error {
	s.logger.Printf("Запуск сервера на %s", s.instance.Addr)
	return s.instance.ListenAndServe()
}

// GetInstance возвращает внутренний http.Server (для тестирования)
func (s *Server) GetInstance() *http.Server {
	return s.instance
}
