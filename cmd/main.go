package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func main() {
	log := log.New(os.Stdout, "SERVER: ", log.Ldate|log.Ltime|log.Lshortfile)

	converter := morse.NewConverter(morse.DefaultMorse)

	mainService := service.NewService(converter)

	mainHandler := handlers.New(log, mainService)

	srv := server.New(log, "localhost", "8080", 10, 5, 15, mainHandler)

	srv.Start()
}
