package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(resp http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(resp, "not supported method", http.StatusInternalServerError)
		return
	}

	dir, err := os.OpenRoot(".")

	if err != nil {
		http.Error(resp, fmt.Sprintf("error while opening root folder: %s", err.Error()), http.StatusInternalServerError)
		return
	}

	defer dir.Close()

	file, err := dir.Open("index.html")

	if err != nil {
		http.Error(resp, fmt.Sprintf("error while opening index.html: %s", err.Error()), http.StatusInternalServerError)
		return
	}

	defer file.Close()

	resp.Header().Set("Content-Type", "text/html")
	resp.WriteHeader(http.StatusOK)

	_, err = io.Copy(resp, file)

	if err != nil {
		http.Error(resp, fmt.Sprintf("error while writing into response: %s", err.Error()), http.StatusInternalServerError)
		return
	}
}

func UploadHandler(resp http.ResponseWriter, req *http.Request) {
	req.ParseMultipartForm(10 << 20)

	if req.Method != http.MethodPost {
		http.Error(resp, "not supported method", http.StatusInternalServerError)
		return
	}

	srcFile, _, err := req.FormFile("myFile")

	if err != nil {
		http.Error(resp, fmt.Sprintf("error while reading form: %s", err.Error()), http.StatusBadRequest)
		return
	}

	defer srcFile.Close()

	root, err := os.OpenRoot(".")

	if err != nil {
		http.Error(resp, fmt.Sprintf("error while opening convert folder: %s", err.Error()), http.StatusInternalServerError)
		return
	}

	defer root.Close()

	dstFile, err := root.Create(time.Now().UTC().Format("20060102_150405"))

	if err != nil {
		http.Error(resp, fmt.Sprintf("error while creating destination file: %s", err.Error()), http.StatusInternalServerError)
		return
	}

	defer dstFile.Close()

	converted, err := service.Convert(srcFile)

	if err != nil {
		http.Error(resp, fmt.Sprintf("error while converting source file: %s", err.Error()), http.StatusInternalServerError)
		return
	}

	_, err = dstFile.Write(converted)

	if err != nil {
		http.Error(resp, fmt.Sprintf("error while writing destination file: %s", err.Error()), http.StatusInternalServerError)
		return
	}

	resp.Header().Set("Content-Type", "text/plain; charset=utf-8")
	resp.WriteHeader(http.StatusOK)
	_, err = resp.Write(converted)

	if err != nil {
		http.Error(resp, fmt.Sprintf("error while writing response: %s", err.Error()), http.StatusInternalServerError)
		return
	}
}
