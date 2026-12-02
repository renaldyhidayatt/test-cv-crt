package repository

import (
	"context"
	"hello/internal/domain"
	"hello/internal/models"
)

type Repository interface {
	List(ctx context.Context, filter domain.ListFilter) ([]models.Product, int64, error)
	FindByID(ctx context.Context, id int64) (models.Product, error)
	Create(ctx context.Context, p *models.Product) error
	Update(ctx context.Context, p *models.Product) error
	Delete(ctx context.Context, id int64) error
}
