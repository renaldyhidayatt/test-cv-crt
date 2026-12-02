package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"hello/internal/domain"
	"hello/internal/models"
	"hello/internal/repository"
	"hello/internal/utils"
)

type Service struct {
	repo repository.Repository
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, params domain.ListParams) (domain.Page, error) {
	filter, err := normalizeParams(params)
	if err != nil {
		return domain.Page{}, err
	}

	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return domain.Page{}, dbError(err)
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(filter.Limit) - 1) / int64(filter.Limit))
	}

	return domain.Page{
		Items:      items,
		Page:       (filter.Offset / filter.Limit) + 1,
		Limit:      filter.Limit,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) Get(ctx context.Context, id int64) (models.Product, error) {
	if id <= 0 {
		return models.Product{}, domain.BadRequest("product id must be a positive integer")
	}

	p, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return models.Product{}, domain.NotFound(fmt.Sprintf("product with id %d not found", id))
	}
	if err != nil {
		return models.Product{}, dbError(err)
	}
	return p, nil
}

func (s *Service) Create(ctx context.Context, in domain.Input) (models.Product, error) {
	in = utils.Sanitize(in)
	if fields := utils.Validate(in); len(fields) > 0 {
		return models.Product{}, domain.Validation(fields)
	}

	p := models.Product{
		Name:        in.Name,
		Picture:     in.Picture,
		Description: in.Description,
		Price:       in.Price,
		Stock:       in.Stock,
	}

	if err := s.repo.Create(ctx, &p); err != nil {
		return models.Product{}, dbError(err)
	}
	return p, nil
}

func (s *Service) Update(ctx context.Context, id int64, in domain.Input) (models.Product, error) {
	if id <= 0 {
		return models.Product{}, domain.BadRequest("product id must be a positive integer")
	}

	in = utils.Sanitize(in)
	if fields := utils.Validate(in); len(fields) > 0 {
		return models.Product{}, domain.Validation(fields)
	}

	p := models.Product{
		ID:          id,
		Name:        in.Name,
		Picture:     in.Picture,
		Description: in.Description,
		Price:       in.Price,
		Stock:       in.Stock,
	}

	err := s.repo.Update(ctx, &p)
	if errors.Is(err, repository.ErrNotFound) {
		return models.Product{}, domain.NotFound(fmt.Sprintf("product with id %d not found", id))
	}
	if err != nil {
		return models.Product{}, dbError(err)
	}
	return p, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return domain.BadRequest("product id must be a positive integer")
	}

	err := s.repo.Delete(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return domain.NotFound(fmt.Sprintf("product with id %d not found", id))
	}
	if err != nil {
		return dbError(err)
	}
	return nil
}

func dbError(err error) error {
	return &domain.Error{
		Status:  http.StatusInternalServerError,
		Message: utils.DatabaseErrMsg,
	}
}

func normalizeParams(p domain.ListParams) (domain.ListFilter, error) {
	if p.Page < 0 || p.Limit < 0 {
		return domain.ListFilter{}, domain.Validation(map[string]string{
			"page":  "must be greater than or equal to 1",
			"limit": "must be greater than or equal to 1",
		})
	}

	page := p.Page
	if page == 0 {
		page = utils.DefaultPage
	}

	limit := p.Limit
	if limit == 0 {
		limit = utils.DefaultLimit
	}
	if limit > utils.MaxLimit {
		limit = utils.MaxLimit
	}

	sortKey := strings.ToLower(strings.TrimSpace(p.Sort))
	if sortKey == "" {
		sortKey = utils.DefaultSort
	}
	sortColumn, ok := utils.AllowedSorts[sortKey]
	if !ok {
		return domain.ListFilter{}, domain.Validation(map[string]string{
			"sort": "must be one of: name, price, stock, created_at",
		})
	}

	order := strings.ToLower(strings.TrimSpace(p.Order))
	if order == "" {
		order = utils.DefaultOrder
	}
	orderSQL, ok := utils.AllowedOrders[order]
	if !ok {
		return domain.ListFilter{}, domain.Validation(map[string]string{
			"order": "must be one of: asc, desc",
		})
	}

	return domain.ListFilter{
		Search: strings.TrimSpace(p.Search),
		Sort:   sortColumn,
		Order:  orderSQL,
		Limit:  limit,
		Offset: (page - 1) * limit,
	}, nil
}
