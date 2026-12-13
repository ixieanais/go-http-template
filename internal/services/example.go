// Package services
package services

import (
	"context"
	"uuid"

	"changeme/internal/models"
	"changeme/internal/repositories"
)

type ExampleService struct {
	repo repositories.ExampleRepository
}

func NewExampleService(repo repositories.ExampleRepository) *ExampleService {
	return &ExampleService{repo: repo}
}

type CreateExampleInput struct {
	Title string
}

type UpdateExampleInput struct {
	Title string
}

func (s *ExampleService) Create(ctx context.Context, input CreateExampleInput) (*models.Example, error) {
	example := &models.Example{
		ID:    uuid.NewV4(),
		Title: input.Title,
	}

	if err := s.repo.Create(ctx, example); err != nil {
		return nil, err
	}

	return example, nil
}

func (s *ExampleService) GetAll(ctx context.Context) ([]models.Example, error) {
	return s.repo.GetAll(ctx)
}

func (s *ExampleService) GetByID(ctx context.Context, id uuid.UUID) (*models.Example, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ExampleService) Update(ctx context.Context, input UpdateExampleInput) error {
	example := &models.Example{
		ID:    uuid.NewV4(),
		Title: input.Title,
	}

	return s.repo.Update(ctx, example)
}

func (s *ExampleService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
