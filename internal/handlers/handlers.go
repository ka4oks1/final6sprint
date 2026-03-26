package handlers

import (
	"io"
	"net/http"
	"os"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func UploadHandler(res http.ResponseWriter, req *http.Request) {

	req.ParseMultipartForm(10 << 20)

	file, _, err := req.FormFile("myFile")
	if err != nil {
		http.Error(res, "error while get the file", http.StatusBadRequest)
		return
	}
	var fileData []byte

	fileData, err = io.ReadAll(file)

	convertedData := service.Converter(string(fileData))

	defer file.Close()
	os.Mkdir("downloadedFile", 0750)

	newDir, err := os.OpenRoot("downloadedFile")
	if err != nil {
		http.Error(res, "internal server error", http.StatusInternalServerError)
		return
	}
	defer newDir.Close()

	filename := time.Now().Format("15-01 02.01.06")
	createdFile, err := newDir.Create(filename)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	defer createdFile.Close()
	_, err = res.Write([]byte(convertedData))
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = createdFile.Write([]byte(convertedData))
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
		return
	}
}

func GetHtmlHandler(res http.ResponseWriter, req *http.Request) {
	file, err := os.OpenFile("index.html", os.O_RDWR, 0644)
	if err != nil {
		http.Error(res, "file opening failed", http.StatusInternalServerError)
	}
	var data []byte
	data, err = io.ReadAll(file)

	_, err = res.Write(data)
	if err != nil {
		http.Error(res, "response error", http.StatusInternalServerError)
	}

}
