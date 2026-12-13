// Package repositories
package repositories

import (
	"context"
	"uuid"

	"changeme/internal/models"

	"gorm.io/gorm"
)

type ExampleRepository interface {
	Create(ctx context.Context, example *models.Example) error
	GetAll(ctx context.Context) ([]models.Example, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Example, error)
	Update(ctx context.Context, example *models.Example) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type exampleRepository struct {
	db *gorm.DB
}

func NewExampleRepository(db *gorm.DB) ExampleRepository {
	return &exampleRepository{db: db}
}

func (r *exampleRepository) Create(ctx context.Context, example *models.Example) error {
	return r.db.WithContext(ctx).Create(example).Error
}

func (r *exampleRepository) GetAll(ctx context.Context) ([]models.Example, error) {
	var examples []models.Example
	err := r.db.WithContext(ctx).Find(&examples).Error
	return examples, err
}

func (r *exampleRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Example, error) {
	var example models.Example
	if err := r.db.WithContext(ctx).First(&example, "id = ?", id).Error; err != nil {
		return nil, err
	}

	return &example, nil
}

func (r *exampleRepository) Update(ctx context.Context, example *models.Example) error {
	result := r.db.WithContext(ctx).Model(&models.Example{}).Where("id = ?", example.ID).Select("Title").Updates(example)

	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (r *exampleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Where("id = ?").Delete(&models.Example{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
