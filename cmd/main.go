package main

import (
	"log"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	errLogger := log.Logger{}

	newServ := server.CreateRouter(errLogger)
	err := newServ.Serv.ListenAndServe()
	if err != nil {
		errLogger.Fatal(err)
	}

}
