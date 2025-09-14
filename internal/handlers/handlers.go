package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// RootHandler обрабатывает запросы к корневому эндпоинту
func RootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	http.ServeFile(w, r, "index.html")
}

// UploadHandler обрабатывает загрузку файлов
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не разрешен", http.StatusInternalServerError)
		return
	}

	// Парсим multipart форму с максимальным размером 10MB
	err := r.ParseMultipartForm(10 << 20) // 10 MB
	if err != nil {
		http.Error(w, "Ошибка парсинга формы: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Получаем файл из формы (поле "myFile" как указано в HTML)
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Файл не найден в форме: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Читаем данные из файла
	fileData, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка чтения файла: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Передаем данные в функцию автоопределения из пакета service
	convertedData := service.MorseOrText(string(fileData))

	// Создаем локальный файл для результата
	originalExt := filepath.Ext(header.Filename)
	timestamp := time.Now().UTC().Format("20060102-150405")
	outputFilename := fmt.Sprintf("result_%s%s", timestamp, originalExt)

	outputFile, err := os.Create(outputFilename)
	if err != nil {
		http.Error(w, "Ошибка создания файла: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer outputFile.Close()

	// Записываем результат конвертации в файл
	_, err = outputFile.WriteString(convertedData)
	if err != nil {
		http.Error(w, "Ошибка записи в файл: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Возвращаем результат конвертации
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(convertedData))
}
