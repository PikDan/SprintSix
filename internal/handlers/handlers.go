package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("IndexHandler")
	pathDir, _ := os.Getwd()
	fmt.Println("Current working directory:", pathDir)

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	http.ServeFile(w, r, "index.html")

}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("UplloadHandler")

	err := r.ParseMultipartForm(32 << 20) // 32 MB
	if err != nil {
		http.Error(w, "Ошибка загрузки файла", http.StatusInternalServerError)
		return
	}

	file, _, err := r.FormFile("myFile")
	if err != nil {
		log.Println("Ошибка при получении файла:", err)
		http.Error(w, "Ошибка загрузки файла", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		log.Println("Ошибка чтения файла:", err)
		http.Error(w, "Ошибка чтения файла", http.StatusInternalServerError)
		return
	}
	log.Println(string(data))

	result, err := service.InputConverter(string(data))
	if err != nil {
		log.Println("Ошибка конвертации-перевода файла:", err)
		http.Error(w, "Ошибка конвертации-перевода файла", http.StatusInternalServerError)
		return
	}
	filename := time.Now().UTC().Format("20060102_150405")
	outFile, err := os.Create(filename)
	if err != nil {
		log.Println("Ошибка создания файла:", err)
		http.Error(w, "Ошибка создания файла", http.StatusInternalServerError)
		return
	}
	defer outFile.Close()

	_, err = outFile.WriteString(result)
	if err != nil {
		log.Println("Ошибка записи файла:", err)
		http.Error(w, "Ошибка записи файла", http.StatusInternalServerError)
		return
	}

	w.Write([]byte(result))
}
