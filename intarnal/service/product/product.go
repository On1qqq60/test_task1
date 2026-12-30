package service_products

import (
	"context"
	"errors"
	"fmt"
	"math"
	products "pet_shop/intarnal/models/product"
	repository_products "pet_shop/intarnal/repository/product"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrNotFound       = errors.New("not found")
	ErrProductInUse   = errors.New("product is used in orders")
)

type ProductService interface {
	CreateProduct(ctx context.Context, name string, prise float64, stock int) (products.Products, error)
	GetProductByID(ctx context.Context, id uuid.UUID) (products.Products, error)
	GetAllProducts(ctx context.Context) ([]products.Products, error)
	UpdateProduct(ctx context.Context, product products.Products) error
	DeleteProduct(ctx context.Context, id uuid.UUID) error
}

type productService struct {
	repo repository_products.ProductRepository
}

func NewProductService(repo repository_products.ProductRepository) *productService {
	return &productService{
		repo: repo,
	}
}

func (s *productService) CreateProduct(ctx context.Context, name string, prise float64, stock int) (products.Products, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	name = strings.TrimSpace(name)
	if err := validateProduct(name, prise, stock); err != nil {
		return products.Products{}, err
	}

	prod := products.Products{
		UUID:  uuid.New(),
		Name:  name,
		Price: prise,
		Stock: stock,
	}

	err := s.repo.CreateProduct(ctx, prod)
	if err != nil {
		return products.Products{}, err
	}

	return prod, nil
}

func (s *productService) GetProductByID(ctx context.Context, id uuid.UUID) (products.Products, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	prod, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return products.Products{}, mapRepoError(err)
	}

	return prod, nil
}

func (s *productService) GetAllProducts(ctx context.Context) ([]products.Products, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	prods, err := s.repo.GetAllProducts(ctx)
	if err != nil {
		return []products.Products{}, err
	}

	return prods, nil
}

func (s *productService) UpdateProduct(ctx context.Context, product products.Products) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	product.Name = strings.TrimSpace(product.Name)
	if err := validateProduct(product.Name, product.Price, product.Stock); err != nil {
		return err
	}

	err := s.repo.UpdateProduct(ctx, product)
	if err != nil {
		return mapRepoError(err)
	}

	return nil
}

func (s *productService) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	err := s.repo.DeleteProduct(ctx, id)
	if err != nil {
		return mapRepoError(err)
	}

	return nil
}

func mapRepoError(err error) error {
	if errors.Is(err, repository_products.ErrNotFound) {
		return ErrNotFound
	}
	if errors.Is(err, repository_products.ErrInUse) {
		return ErrProductInUse
	}
	return err
}

func validateProduct(name string, price float64, stock int) error {
	if utf8.RuneCountInString(name) <= 3 {
		return fmt.Errorf("%w: name must be longer than 3 characters", ErrInvalidRequest)
	}
	if !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
		return fmt.Errorf("%w: name contains invalid characters", ErrInvalidRequest)
	}
	if price <= 0 || math.IsNaN(price) || math.IsInf(price, 0) {
		return fmt.Errorf("%w: price must be greater than 0", ErrInvalidRequest)
	}
	if stock < 0 {
		return fmt.Errorf("%w: stock must be greater than or equal to 0", ErrInvalidRequest)
	}
	if stock > math.MaxInt32 {
		return fmt.Errorf("%w: stock is too large", ErrInvalidRequest)
	}
	return nil
}
