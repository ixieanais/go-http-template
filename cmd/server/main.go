package main

import (
	"log"
	"net/http"

	"changeme/internal/config"
	"changeme/internal/database"
	"changeme/internal/handlers/router"
)

func main() {
	if err := config.LoadConfig(); err != nil {
		log.Println(err)
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatalln(err)
	}

	r := router.New(db)

	log.Println("Started server at :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}
