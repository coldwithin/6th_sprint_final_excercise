package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	Srv *http.Server
	Log *log.Logger
}

func NewServer(l *log.Logger) *Server {
	routes := http.NewServeMux()
	routes.HandleFunc("/", handlers.IndexHandler)
	routes.HandleFunc("/upload", handlers.UploadHandler)

	mySrv := &Server{
		Srv: &http.Server{
			Addr:         ":8080",
			Handler:      routes,
			ErrorLog:     l,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
		Log: l,
	}

	return mySrv
}
