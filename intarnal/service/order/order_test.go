package service_orders

import (
	"context"
	"errors"
	"math"
	"testing"

	orders "pet_shop/intarnal/models/order"
	users "pet_shop/intarnal/models/user"
	repository_orders "pet_shop/intarnal/repository/order"
	service_users "pet_shop/intarnal/service/user"

	"github.com/google/uuid"
)

var (
	errDB  = errors.New("db is down")
	userID = uuid.New()
)

type fakeRepo struct {
	order    orders.Order
	item     orders.OrderItem
	err      error
	itemsErr error
}

func (f *fakeRepo) CreateOrder(_ context.Context, o orders.Order) (uuid.UUID, error) {
	f.order = o
	return o.UUID, f.err
}

func (f *fakeRepo) AddOrderItem(_ context.Context, i orders.OrderItem) error {
	f.item = i
	return f.err
}

func (f *fakeRepo) GetOrderByID(_ context.Context, _ uuid.UUID) (orders.Order, error) {
	return f.order, f.err
}

func (f *fakeRepo) GetOrdersByUserEmail(_ context.Context, _ string) ([]orders.Order, error) {
	return nil, f.err
}

func (f *fakeRepo) GetOrderItemsByOrderID(_ context.Context, _ uuid.UUID) ([]orders.OrderItemInfo, error) {
	return nil, f.itemsErr
}

type fakeUsers struct{ err error }

func (f fakeUsers) GetUserByEmail(_ context.Context, email string) (users.User, error) {
	return users.User{UUID: userID, Email: email}, f.err
}

func TestCreateOrder(t *testing.T) {
	repo := &fakeRepo{}
	got, err := NewOrderService(repo, fakeUsers{}).CreateOrder(context.Background(), "ivan@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.UUID == uuid.Nil || got.UserID != userID || got.TotalPrice != 0 {
		t.Errorf("unexpected order: %+v", got)
	}
}

func TestAddOrderItem(t *testing.T) {
	orderID, productID := uuid.New(), uuid.New()
	repo := &fakeRepo{}
	got, err := NewOrderService(repo, fakeUsers{}).AddOrderItem(context.Background(), orderID, productID, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.UUID == uuid.Nil || got.OrderID != orderID || got.ProductID != productID || got.Quantity != 2 {
		t.Errorf("unexpected item: %+v", got)
	}
	if repo.item != got {
		t.Errorf("stored %+v, returned %+v", repo.item, got)
	}
}

func TestAddOrderItemValidation(t *testing.T) {
	tests := []struct {
		name      string
		productID uuid.UUID
		quantity  int
	}{
		{"no product", uuid.Nil, 1},
		{"zero quantity", uuid.New(), 0},
		{"negative quantity", uuid.New(), -1},
		{"too large quantity", uuid.New(), math.MaxInt32 + 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewOrderService(&fakeRepo{}, fakeUsers{})
			_, err := svc.AddOrderItem(context.Background(), uuid.New(), tt.productID, tt.quantity)
			if !errors.Is(err, ErrInvalidRequest) {
				t.Errorf("got %v, want %v", err, ErrInvalidRequest)
			}
		})
	}
}

func TestEmptyLists(t *testing.T) {
	ctx := context.Background()
	svc := NewOrderService(&fakeRepo{}, fakeUsers{})

	info, err := svc.GetOrderByID(ctx, uuid.New())
	if err != nil || info.Items == nil {
		t.Errorf("order items: got %v, %v; want empty list", info.Items, err)
	}
	list, err := svc.GetOrdersByUserEmail(ctx, "ivan@example.com")
	if err != nil || list == nil {
		t.Errorf("orders: got %v, %v; want empty list", list, err)
	}
}

func TestOrderErrors(t *testing.T) {
	ctx := context.Background()
	create := func(s OrderService) error {
		_, err := s.CreateOrder(ctx, "ivan@example.com")
		return err
	}
	add := func(s OrderService) error {
		_, err := s.AddOrderItem(ctx, uuid.New(), uuid.New(), 1)
		return err
	}
	get := func(s OrderService) error {
		_, err := s.GetOrderByID(ctx, uuid.New())
		return err
	}
	list := func(s OrderService) error {
		_, err := s.GetOrdersByUserEmail(ctx, "ivan@example.com")
		return err
	}

	tests := []struct {
		name    string
		op      func(OrderService) error
		repo    fakeRepo
		userErr error
		want    error
	}{
		{"create bad email", create, fakeRepo{}, service_users.ErrInvalidRequest, ErrInvalidRequest},
		{"create no user", create, fakeRepo{}, service_users.ErrNotFound, ErrUserNotFound},
		{"create user internal", create, fakeRepo{}, errDB, errDB},
		{"create internal", create, fakeRepo{err: errDB}, nil, errDB},
		{"add no order", add, fakeRepo{err: repository_orders.ErrOrderNotFound}, nil, ErrOrderNotFound},
		{"add no product", add, fakeRepo{err: repository_orders.ErrProductNotFound}, nil, ErrProductNotFound},
		{"add internal", add, fakeRepo{err: errDB}, nil, errDB},
		{"get no order", get, fakeRepo{err: repository_orders.ErrOrderNotFound}, nil, ErrOrderNotFound},
		{"get items internal", get, fakeRepo{itemsErr: errDB}, nil, errDB},
		{"list no user", list, fakeRepo{}, service_users.ErrNotFound, ErrUserNotFound},
		{"list internal", list, fakeRepo{err: errDB}, nil, errDB},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.op(NewOrderService(&tt.repo, fakeUsers{err: tt.userErr})); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
}
