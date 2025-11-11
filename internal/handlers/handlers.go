package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// IndexHandler обрабатывает корневой эндпоинт и возвращает HTML форму
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	http.ServeFile(w, r, "index.html")
}

// UploadHandler обрабатывает загрузку файла и конвертацию
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Парсим форму
	err := r.ParseMultipartForm(10 << 20) // 10 MB
	if err != nil {
		log.Printf("Error parsing form: %v", err)
		http.Error(w, "Unable to parse form", http.StatusInternalServerError)
		return
	}

	// Получаем файл из формы
	file, header, err := r.FormFile("myFile")
	if err != nil {
		log.Printf("Error getting file from form: %v", err)
		http.Error(w, "Unable to get file from form", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Читаем данные из файла
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		log.Printf("Error reading file: %v", err)
		http.Error(w, "Unable to read file", http.StatusInternalServerError)
		return
	}

	fileContent := string(fileBytes)

	// Конвертируем содержимое
	convertedContent, err := service.AutoDetectAndConvert(fileContent)
	if err != nil {
		log.Printf("Error converting content: %v", err)
		http.Error(w, "Unable to convert content", http.StatusInternalServerError)
		return
	}

	// Создаем локальный файл для результата
	originalExt := filepath.Ext(header.Filename)
	timestamp := time.Now().UTC().Format("20060102150405")
	outputFilename := fmt.Sprintf("converted_%s%s", timestamp, originalExt)

	outputFile, err := os.Create(outputFilename)
	if err != nil {
		log.Printf("Error creating output file: %v", err)
		http.Error(w, "Unable to create output file", http.StatusInternalServerError)
		return
	}
	defer outputFile.Close()

	// Записываем результат в файл
	_, err = outputFile.WriteString(convertedContent)
	if err != nil {
		log.Printf("Error writing to output file: %v", err)
		http.Error(w, "Unable to write to output file", http.StatusInternalServerError)
		return
	}

	// Возвращаем результат конвертации строки
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write([]byte(convertedContent))
	if err != nil {
		log.Printf("Error writing response: %v", err)
	}
}
