package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"uuid"

	"changeme/internal/dto"
	"changeme/internal/httputil"
	"changeme/internal/repositories"
	"changeme/internal/services"

	"gorm.io/gorm"
)

type ExampleHandler struct {
	service *services.ExampleService
}

func NewExampleHandler(service *services.ExampleService) *ExampleHandler {
	return &ExampleHandler{service: service}
}

func (h *ExampleHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req dto.ExampleRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		httputil.WriteError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	input := services.CreateExampleInput{
		Title: req.Title,
	}

	example, err := h.service.Create(r.Context(), input)
	if err != nil {
		httputil.WriteError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	response := dto.ExampleResponse{
		ID:        example.ID,
		Title:     example.Title,
		CreatedAt: example.CreatedAt,
		UpdatedAt: example.UpdatedAt,
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *ExampleHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	examples, err := h.service.GetAll(r.Context())
	if err != nil {
		httputil.WriteError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	response := make([]dto.ExampleResponse, 0, len(examples))
	for _, example := range examples {
		response = append(response, dto.ExampleResponse{
			ID:        example.ID,
			Title:     example.Title,
			CreatedAt: example.CreatedAt,
			UpdatedAt: example.UpdatedAt,
		})
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *ExampleHandler) Get(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rawID := r.PathValue("id")
	id, err := uuid.Parse(rawID)
	if err != nil {
		httputil.WriteError(w, "invalid id type", http.StatusBadRequest)
		return
	}

	example, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	response := dto.ExampleResponse{
		ID:        example.ID,
		Title:     example.Title,
		CreatedAt: example.CreatedAt,
		UpdatedAt: example.UpdatedAt,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *ExampleHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req dto.ExampleRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		httputil.WriteError(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	input := services.UpdateExampleInput{
		Title: req.Title,
	}

	if err := h.service.Update(r.Context(), input); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httputil.WriteError(w, "example not found", http.StatusNotFound)
			return
		}

		httputil.WriteError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ExampleHandler) Delete(w http.ResponseWriter, r *http.Request) {
	rawID := r.PathValue("id")
	id, err := uuid.Parse(rawID)
	if err != nil {
		httputil.WriteError(w, "invalid id type", http.StatusBadRequest)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			httputil.WriteError(w, "example not found", http.StatusNotFound)
			return
		}

		httputil.WriteError(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func RegisterExampleRoutes(mux *http.ServeMux, r repositories.ExampleRepository) {
	s := services.NewExampleService(r)
	h := NewExampleHandler(s)

	mux.HandleFunc("POST /api/v1/examples", h.Create)
	mux.HandleFunc("GET /api/v1/examples", h.GetAll)
	mux.HandleFunc("GET /api/v1/examples/{id}", h.Get)
	mux.HandleFunc("PUT /api/v1/examples/{id}", h.Update)
	mux.HandleFunc("DELETE /api/v1/examples/{id}", h.Delete)
}
