package handlers

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"net/http"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func ReturnHTMLHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func UploadHTMLHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Ожидается POST метод.", http.StatusMethodNotAllowed)
	}
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Ошибка парсинга формы", http.StatusInternalServerError)
		return
	}
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Оибка при получении файла", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка чтения файла", http.StatusInternalServerError)
		return
	}
	text := string(data)
	convertedText, err := service.Convert(text)
	if err != nil {
		http.Error(w, "Ошибка конвертации", http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(header.Filename)
	newFile := time.Now().UTC().Format("02-01-2006T15-04-05") + ext

	err = os.WriteFile(newFile, []byte(convertedText), 0755)
	if err != nil {
		log.Println(err)
		http.Error(w, "Ошибка записи в файл", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(convertedText))
}
