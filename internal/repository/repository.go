package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"hello/internal/domain"
	"hello/internal/models"
)

var ErrNotFound = errors.New("product not found")

type PostgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) List(ctx context.Context, f domain.ListFilter) ([]models.Product, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.Product{})

	if f.Search != "" {
		query = query.Where("name ILIKE ?", "%"+f.Search+"%")
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	items := make([]models.Product, 0, f.Limit)
	err := query.
		Order(fmt.Sprintf("%s %s", f.Sort, f.Order)).
		Order("id " + f.Order).
		Limit(f.Limit).
		Offset(f.Offset).
		Find(&items).Error
	if err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}

	return items, total, nil
}

func (r *PostgresRepository) FindByID(ctx context.Context, id int64) (models.Product, error) {
	var p models.Product
	err := r.db.WithContext(ctx).First(&p, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Product{}, ErrNotFound
	}
	if err != nil {
		return models.Product{}, fmt.Errorf("find product %d: %w", id, err)
	}
	return p, nil
}

func (r *PostgresRepository) Create(ctx context.Context, p *models.Product) error {
	if err := r.db.WithContext(ctx).Create(p).Error; err != nil {
		return fmt.Errorf("insert product: %w", err)
	}
	return nil
}

func (r *PostgresRepository) Update(ctx context.Context, p *models.Product) error {
	updates := map[string]any{
		"name":        p.Name,
		"picture":     p.Picture,
		"description": p.Description,
		"price":       p.Price,
		"stock":       p.Stock,
	}

	res := r.db.WithContext(ctx).
		Model(&models.Product{}).
		Where("id = ?", p.ID).
		Updates(updates)
	if res.Error != nil {
		return fmt.Errorf("update product %d: %w", p.ID, res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}

	var updated models.Product
	if err := r.db.WithContext(ctx).First(&updated, "id = ?", p.ID).Error; err != nil {
		return fmt.Errorf("reload product %d: %w", p.ID, err)
	}
	*p = updated
	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id int64) error {
	res := r.db.WithContext(ctx).Delete(&models.Product{}, "id = ?", id)
	if res.Error != nil {
		return fmt.Errorf("delete product %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
