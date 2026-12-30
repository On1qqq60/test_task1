package service_products

import (
	"context"
	"errors"
	"math"
	"testing"

	products "pet_shop/intarnal/models/product"
	repository_products "pet_shop/intarnal/repository/product"

	"github.com/google/uuid"
)

var errDB = errors.New("db is down")

type fakeRepo struct {
	product products.Products
	err     error
	calls   int
}

func (f *fakeRepo) CreateProduct(_ context.Context, p products.Products) error {
	f.calls++
	f.product = p
	return f.err
}

func (f *fakeRepo) GetProductByID(_ context.Context, _ uuid.UUID) (products.Products, error) {
	f.calls++
	return f.product, f.err
}

func (f *fakeRepo) GetAllProducts(_ context.Context) ([]products.Products, error) {
	f.calls++
	return []products.Products{f.product}, f.err
}

func (f *fakeRepo) UpdateProduct(_ context.Context, p products.Products) error {
	f.calls++
	f.product = p
	return f.err
}

func (f *fakeRepo) DeleteProduct(_ context.Context, _ uuid.UUID) error {
	f.calls++
	return f.err
}

func TestCreateProduct(t *testing.T) {
	repo := &fakeRepo{}
	got, err := NewProductService(repo).CreateProduct(context.Background(), "  Корм  ", 100, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.UUID == uuid.Nil || got.Name != "Корм" || got.Price != 100 || got.Stock != 0 {
		t.Errorf("unexpected product: %+v", got)
	}
	if repo.product != got {
		t.Errorf("stored %+v, returned %+v", repo.product, got)
	}
}

func TestProductValidation(t *testing.T) {
	tests := []struct {
		name  string
		title string
		price float64
		stock int
	}{
		{"empty name", "", 10, 1},
		{"short name", "Кот", 10, 1},
		{"spaces only", "      ", 10, 1},
		{"null byte", "Корм\x00", 10, 1},
		{"invalid utf8", "Корм\xff", 10, 1},
		{"zero price", "Корм", 0, 1},
		{"negative price", "Корм", -1, 1},
		{"nan price", "Корм", math.NaN(), 1},
		{"inf price", "Корм", math.Inf(1), 1},
		{"negative stock", "Корм", 10, -1},
		{"too large stock", "Корм", 10, math.MaxInt32 + 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			svc := NewProductService(repo)
			ctx := context.Background()

			if _, err := svc.CreateProduct(ctx, tt.title, tt.price, tt.stock); !errors.Is(err, ErrInvalidRequest) {
				t.Errorf("create: got %v, want %v", err, ErrInvalidRequest)
			}
			p := products.Products{UUID: uuid.New(), Name: tt.title, Price: tt.price, Stock: tt.stock}
			if err := svc.UpdateProduct(ctx, p); !errors.Is(err, ErrInvalidRequest) {
				t.Errorf("update: got %v, want %v", err, ErrInvalidRequest)
			}
			if repo.calls != 0 {
				t.Errorf("repository called %d times", repo.calls)
			}
		})
	}
}

func TestProductRepoErrors(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

	ops := map[string]func(ProductService) error{
		"get": func(s ProductService) error {
			_, err := s.GetProductByID(ctx, id)
			return err
		},
		"update": func(s ProductService) error {
			return s.UpdateProduct(ctx, products.Products{UUID: id, Name: "Корм", Price: 10, Stock: 1})
		},
		"delete": func(s ProductService) error { return s.DeleteProduct(ctx, id) },
	}
	cases := []struct {
		name          string
		repoErr, want error
	}{
		{"ok", nil, nil},
		{"not found", repository_products.ErrNotFound, ErrNotFound},
		{"internal", errDB, errDB},
	}

	for name, op := range ops {
		for _, tc := range cases {
			t.Run(name+"/"+tc.name, func(t *testing.T) {
				if err := op(NewProductService(&fakeRepo{err: tc.repoErr})); !errors.Is(err, tc.want) {
					t.Errorf("got %v, want %v", err, tc.want)
				}
			})
		}
	}
}

func TestProductInternalErrors(t *testing.T) {
	ctx := context.Background()
	svc := NewProductService(&fakeRepo{err: errDB})

	if _, err := svc.CreateProduct(ctx, "Корм", 10, 1); !errors.Is(err, errDB) {
		t.Errorf("create: got %v, want %v", err, errDB)
	}
	if _, err := svc.GetAllProducts(ctx); !errors.Is(err, errDB) {
		t.Errorf("list: got %v, want %v", err, errDB)
	}
}

func TestGetAllProducts(t *testing.T) {
	got, err := NewProductService(&fakeRepo{}).GetAllProducts(context.Background())
	if err != nil || len(got) != 1 {
		t.Errorf("got %v, %v; want one product", got, err)
	}
}
