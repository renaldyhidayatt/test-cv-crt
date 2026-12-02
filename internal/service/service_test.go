package service

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"hello/internal/domain"
	"hello/internal/models"
	"hello/internal/repository"
	"hello/internal/utils"
)

type fakeRepo struct {
	items  map[int64]models.Product
	nextID int64
	filter domain.ListFilter
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{items: map[int64]models.Product{}, nextID: 1}
}

func (f *fakeRepo) List(_ context.Context, filter domain.ListFilter) ([]models.Product, int64, error) {
	f.filter = filter
	out := make([]models.Product, 0, len(f.items))
	for _, p := range f.items {
		out = append(out, p)
	}
	return out, int64(len(out)), nil
}

func (f *fakeRepo) FindByID(_ context.Context, id int64) (models.Product, error) {
	p, ok := f.items[id]
	if !ok {
		return models.Product{}, repository.ErrNotFound
	}
	return p, nil
}

func (f *fakeRepo) Create(_ context.Context, p *models.Product) error {
	p.ID = f.nextID
	f.nextID++
	f.items[p.ID] = *p
	return nil
}

func (f *fakeRepo) Update(_ context.Context, p *models.Product) error {
	if _, ok := f.items[p.ID]; !ok {
		return repository.ErrNotFound
	}
	f.items[p.ID] = *p
	return nil
}

func (f *fakeRepo) Delete(_ context.Context, id int64) error {
	if _, ok := f.items[id]; !ok {
		return repository.ErrNotFound
	}
	delete(f.items, id)
	return nil
}

func TestCreateValidatesInput(t *testing.T) {
	svc := New(newFakeRepo())

	_, err := svc.Create(context.Background(), domain.Input{Name: "  ", Price: 0, Stock: -1})

	var domain *domain.Error
	if !errors.As(err, &domain) {
		t.Fatalf("expected app error, got %v", err)
	}
	if domain.Status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", domain.Status)
	}
	for _, field := range []string{"name", "price", "stock"} {
		if _, ok := domain.Fields[field]; !ok {
			t.Errorf("missing validation error for %q: %v", field, domain.Fields)
		}
	}
}

func TestCreateTrimsAndPersists(t *testing.T) {
	repo := newFakeRepo()
	svc := New(repo)

	p, err := svc.Create(context.Background(), domain.Input{
		Name:  "  Keyboard Mechanical ",
		Price: 350000,
		Stock: 10,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.ID != 1 {
		t.Errorf("id = %d, want 1", p.ID)
	}
	if p.Name != "Keyboard Mechanical" {
		t.Errorf("name = %q, want trimmed value", p.Name)
	}
	if repo.items[1].Price != 350000 {
		t.Errorf("price not persisted")
	}
}

func TestGetNotFound(t *testing.T) {
	svc := New(newFakeRepo())

	_, err := svc.Get(context.Background(), 99)

	var domain *domain.Error
	if !errors.As(err, &domain) || domain.Status != http.StatusNotFound {
		t.Fatalf("expected 404 app error, got %v", err)
	}
}

func TestListNormalizesQuery(t *testing.T) {
	repo := newFakeRepo()
	svc := New(repo)

	page, err := svc.List(context.Background(), domain.ListParams{Page: 2, Limit: 500, Sort: "price", Order: "asc"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.filter.Limit != utils.MaxLimit {
		t.Errorf("limit = %d, want %d", repo.filter.Limit, utils.MaxLimit)
	}
	if repo.filter.Offset != (2-1)*utils.MaxLimit {
		t.Errorf("offset = %d, want %d", repo.filter.Offset, (2-1)*utils.MaxLimit)
	}
	if repo.filter.Order != "ASC" || repo.filter.Sort != "price" {
		t.Errorf("sort/order = %s/%s", repo.filter.Sort, repo.filter.Order)
	}
	if page.Page != 2 {
		t.Errorf("page = %d, want 2", page.Page)
	}
}

func TestListRejectsUnknownSort(t *testing.T) {
	svc := New(newFakeRepo())

	_, err := svc.List(context.Background(), domain.ListParams{Sort: "price; DROP TABLE products"})

	var domain *domain.Error
	if !errors.As(err, &domain) || domain.Status != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for unknown sort, got %v", err)
	}
}

func TestDeleteNotFound(t *testing.T) {
	svc := New(newFakeRepo())

	var domain *domain.Error
	if err := svc.Delete(context.Background(), 7); !errors.As(err, &domain) || domain.Status != http.StatusNotFound {
		t.Fatalf("expected 404, got %v", err)
	}
}
