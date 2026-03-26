package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	Logger log.Logger
	Serv   http.Server
}

func CreateRouter(errLog log.Logger) *Server {

	newServeMux := http.NewServeMux()

	newServeMux.HandleFunc("/", handlers.GetHtmlHandler)
	newServeMux.HandleFunc("/upload", handlers.UploadHandler)

	newServ := &Server{
		Serv: http.Server{
			Addr:         ":8080",
			Handler:      newServeMux,
			ErrorLog:     &errLog,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}
	return newServ
}
