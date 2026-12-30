package service_orders

import (
	"context"
	"errors"
	"fmt"
	"math"
	orders "pet_shop/intarnal/models/order"
	users "pet_shop/intarnal/models/user"
	repository_orders "pet_shop/intarnal/repository/order"
	service_users "pet_shop/intarnal/service/user"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidRequest  = errors.New("invalid request")
	ErrOrderNotFound   = errors.New("order not found")
	ErrProductNotFound = errors.New("product not found")
	ErrUserNotFound    = errors.New("user not found")
)

type OrderService interface {
	CreateOrder(ctx context.Context, email string) (orders.Order, error)
	AddOrderItem(ctx context.Context, orderID, productID uuid.UUID, quantity int) (orders.OrderItem, error)
	GetOrderByID(ctx context.Context, id uuid.UUID) (orders.OrderInfo, error)
	GetOrdersByUserEmail(ctx context.Context, email string) ([]orders.Order, error)
}

type UserFinder interface {
	GetUserByEmail(ctx context.Context, email string) (users.User, error)
}

type orderService struct {
	repo  repository_orders.OrderRepository
	users UserFinder
}

func NewOrderService(repo repository_orders.OrderRepository, users UserFinder) *orderService {
	return &orderService{
		repo:  repo,
		users: users,
	}
}

func (s *orderService) CreateOrder(ctx context.Context, email string) (orders.Order, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	user, err := s.findUser(ctx, email)
	if err != nil {
		return orders.Order{}, err
	}

	id, err := s.repo.CreateOrder(ctx, orders.Order{UUID: uuid.New(), UserID: user.UUID})
	if err != nil {
		return orders.Order{}, err
	}

	order, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return orders.Order{}, mapRepoError(err)
	}
	return order, nil
}

func (s *orderService) AddOrderItem(ctx context.Context, orderID, productID uuid.UUID, quantity int) (orders.OrderItem, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	if productID == uuid.Nil {
		return orders.OrderItem{}, fmt.Errorf("%w: product_id is required", ErrInvalidRequest)
	}
	if quantity <= 0 {
		return orders.OrderItem{}, fmt.Errorf("%w: quantity must be greater than 0", ErrInvalidRequest)
	}
	if quantity > math.MaxInt32 {
		return orders.OrderItem{}, fmt.Errorf("%w: quantity is too large", ErrInvalidRequest)
	}

	item := orders.OrderItem{
		UUID:      uuid.New(),
		OrderID:   orderID,
		ProductID: productID,
		Quantity:  quantity,
	}
	if err := s.repo.AddOrderItem(ctx, item); err != nil {
		return orders.OrderItem{}, mapRepoError(err)
	}
	return item, nil
}

func (s *orderService) GetOrderByID(ctx context.Context, id uuid.UUID) (orders.OrderInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	order, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return orders.OrderInfo{}, mapRepoError(err)
	}

	items, err := s.repo.GetOrderItemsByOrderID(ctx, id)
	if err != nil {
		return orders.OrderInfo{}, err
	}
	if items == nil {
		items = []orders.OrderItemInfo{}
	}

	return orders.OrderInfo{Order: order, Items: items}, nil
}

func (s *orderService) GetOrdersByUserEmail(ctx context.Context, email string) ([]orders.Order, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	user, err := s.findUser(ctx, email)
	if err != nil {
		return nil, err
	}

	list, err := s.repo.GetOrdersByUserEmail(ctx, user.Email)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []orders.Order{}
	}
	return list, nil
}

func (s *orderService) findUser(ctx context.Context, email string) (users.User, error) {
	user, err := s.users.GetUserByEmail(ctx, email)
	switch {
	case err == nil:
		return user, nil
	case errors.Is(err, service_users.ErrInvalidRequest):
		return users.User{}, fmt.Errorf("%w: email is missing or invalid", ErrInvalidRequest)
	case errors.Is(err, service_users.ErrNotFound):
		return users.User{}, ErrUserNotFound
	default:
		return users.User{}, err
	}
}

func mapRepoError(err error) error {
	switch {
	case errors.Is(err, repository_orders.ErrOrderNotFound):
		return ErrOrderNotFound
	case errors.Is(err, repository_orders.ErrProductNotFound):
		return ErrProductNotFound
	default:
		return err
	}
}
