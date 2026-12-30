package repository_products

import (
	"context"
	"errors"
	products "pet_shop/intarnal/models/product"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const foreignKeyViolationCode = "23503"

var (
	ErrNotFound = errors.New("not found")
	ErrInUse    = errors.New("product is used in orders")
)

type ProductRepository interface {
	CreateProduct(ctx context.Context, product products.Products) error
	GetProductByID(ctx context.Context, id uuid.UUID) (products.Products, error)
	GetAllProducts(ctx context.Context) ([]products.Products, error)
	UpdateProduct(ctx context.Context, product products.Products) error
	DeleteProduct(ctx context.Context, id uuid.UUID) error
}

type productRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *productRepository {
	return &productRepository{
		db: pool,
	}
}

func (r *productRepository) CreateProduct(ctx context.Context, product products.Products) error {
	_, err := r.db.Exec(ctx, `INSERT INTO products (id, name, price, stock) VALUES ($1, $2, $3, $4)`,
		product.UUID,
		product.Name,
		product.Price,
		product.Stock,
	)

	if err != nil {
		return err
	}

	return nil
}

func (r *productRepository) GetProductByID(ctx context.Context, id uuid.UUID) (products.Products, error) {
	row := r.db.QueryRow(ctx, `
    	SELECT id, name, price, stock
    	FROM products
    	WHERE id = $1
	`, id)

	var prod products.Products
	err := row.Scan(&prod.UUID, &prod.Name, &prod.Price, &prod.Stock)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return products.Products{}, ErrNotFound
		}
		return products.Products{}, err
	}
	return prod, nil
}

func (r *productRepository) GetAllProducts(ctx context.Context) ([]products.Products, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, price, stock FROM products`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products, err := pgx.CollectRows(rows, pgx.RowToStructByName[products.Products])
	if err != nil {
		return nil, err
	}
	return products, nil
}

func (r *productRepository) UpdateProduct(ctx context.Context, product products.Products) error {
	res, err := r.db.Exec(ctx, `
		UPDATE products
		SET name = $1, price = $2, stock = $3
		WHERE id = $4`,
		product.Name,
		product.Price,
		product.Stock,
		product.UUID,
	)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *productRepository) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolationCode {
			return ErrInUse
		}
		return err
	}
	if res.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
