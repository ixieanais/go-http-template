// Package v1
package v1

import (
	"net/http"

	"changeme/internal/repositories"

	"gorm.io/gorm"
)

func RegisterV1Routes(mux *http.ServeMux, db *gorm.DB) {
	exampleRepo := repositories.NewExampleRepository(db)
	RegisterExampleRoutes(mux, exampleRepo)
}
