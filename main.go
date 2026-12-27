package main

import (
	"changeme/cmd/server"

	"charm.land/log/v2"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
