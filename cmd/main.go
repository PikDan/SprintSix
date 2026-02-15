package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "INFO: ", log.LstdFlags)
	serv := server.CreateServer(logger)
	logger.Println("server starting...")
	err := serv.Server.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}
