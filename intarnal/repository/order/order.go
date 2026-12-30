package repository_orders

import (
	"context"
	"errors"
	orders "pet_shop/intarnal/models/order"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const foreignKeyViolationCode = "23503"

var (
	ErrOrderNotFound   = errors.New("order not found")
	ErrProductNotFound = errors.New("product not found")
)

type OrderRepository interface {
	CreateOrder(ctx context.Context, order orders.Order) (uuid.UUID, error)
	AddOrderItem(ctx context.Context, item orders.OrderItem) error
	GetOrderByID(ctx context.Context, id uuid.UUID) (orders.Order, error)
	GetOrdersByUserEmail(ctx context.Context, email string) ([]orders.Order, error)
	GetOrderItemsByOrderID(ctx context.Context, orderID uuid.UUID) ([]orders.OrderItemInfo, error)
}

type orderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *orderRepository {
	return &orderRepository{
		db: pool,
	}
}

func (r *orderRepository) CreateOrder(ctx context.Context, order orders.Order) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO orders (id, user_id, total_price)
		VALUES ($1, $2, $3)
		RETURNING id
	`, order.UUID, order.UserID, order.TotalPrice).Scan(&id)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func (r *orderRepository) AddOrderItem(ctx context.Context, item orders.OrderItem) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var id uuid.UUID
	err = tx.QueryRow(ctx, `SELECT id FROM orders WHERE id = $1 FOR UPDATE`, item.OrderID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrOrderNotFound
	}
	if err != nil {
		return err
	}

	res, err := tx.Exec(ctx, `
		UPDATE orders o
		SET total_price = o.total_price + p.price * $3::int
		FROM products p
		WHERE o.id = $1 AND p.id = $2
	`, item.OrderID, item.ProductID, item.Quantity)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return ErrProductNotFound
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO order_items (id, order_id, product_id, quantity)
		VALUES ($1, $2, $3, $4)
	`, item.UUID, item.OrderID, item.ProductID, item.Quantity)
	if err != nil {
		return mapInsertItemError(err)
	}

	return tx.Commit(ctx)
}

func mapInsertItemError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolationCode {
		return ErrProductNotFound
	}
	return err
}

func (r *orderRepository) GetOrderByID(ctx context.Context, id uuid.UUID) (orders.Order, error) {
	var order orders.Order
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, total_price, created_at
		FROM orders
		WHERE id = $1
	`, id).Scan(&order.UUID, &order.UserID, &order.TotalPrice, &order.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return orders.Order{}, ErrOrderNotFound
	}
	if err != nil {
		return orders.Order{}, err
	}
	return order, nil
}

func (r *orderRepository) GetOrdersByUserEmail(ctx context.Context, email string) ([]orders.Order, error) {
	rows, err := r.db.Query(ctx, `
		SELECT o.id, o.user_id, o.total_price, o.created_at
		FROM orders o
		JOIN users u ON u.id = o.user_id
		WHERE u.email = $1
		ORDER BY o.created_at DESC
	`, email)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToStructByName[orders.Order])
}

func (r *orderRepository) GetOrderItemsByOrderID(ctx context.Context, orderID uuid.UUID) ([]orders.OrderItemInfo, error) {
	rows, err := r.db.Query(ctx, `
		SELECT oi.id, oi.order_id, oi.product_id, p.name AS product_name, p.price, oi.quantity
		FROM order_items oi
		JOIN products p ON p.id = oi.product_id
		WHERE oi.order_id = $1
		ORDER BY p.name, oi.id
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToStructByName[orders.OrderItemInfo])
}
