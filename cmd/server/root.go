package server

import (
	"net/http"

	"changeme/internal/config"
	"changeme/internal/database"
	"changeme/internal/handlers/router"

	"charm.land/log/v2"
)

func Run() error {
	if err := config.MustLoad(); err != nil {
		return err
	}

	db, err := database.Connect()
	if err != nil {
		return err
	}

	r := router.New(db)

	log.Info("Started server at :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
	return nil
}
