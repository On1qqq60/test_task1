package handler_orders

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	orders "pet_shop/intarnal/models/order"
	service_orders "pet_shop/intarnal/service/order"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type fakeService struct {
	err   error
	email string
	item  orders.OrderItem
}

func (f *fakeService) CreateOrder(_ context.Context, email string) (orders.Order, error) {
	f.email = email
	return orders.Order{UUID: uuid.New()}, f.err
}

func (f *fakeService) AddOrderItem(_ context.Context, orderID, productID uuid.UUID, quantity int) (orders.OrderItem, error) {
	f.item = orders.OrderItem{UUID: uuid.New(), OrderID: orderID, ProductID: productID, Quantity: quantity}
	return f.item, f.err
}

func (f *fakeService) GetOrderByID(_ context.Context, id uuid.UUID) (orders.OrderInfo, error) {
	return orders.OrderInfo{Order: orders.Order{UUID: id}, Items: []orders.OrderItemInfo{{Quantity: 2}}}, f.err
}

func (f *fakeService) GetOrdersByUserEmail(_ context.Context, email string) ([]orders.Order, error) {
	f.email = email
	return []orders.Order{}, f.err
}

type testResponse struct {
	StatusCode int
	Body       []byte
}

func newTestApp(svc *fakeService) *fiber.App {
	app := fiber.New()
	RegisterOrderRoutes(app, NewOrderHandler(svc), "user", "pass")
	return app
}

func doRequest(t *testing.T, app *fiber.App, method, path, body string, auth bool) testResponse {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if auth {
		req.SetBasicAuth("user", "pass")
	}
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return testResponse{StatusCode: resp.StatusCode, Body: data}
}

func TestOrderStatuses(t *testing.T) {
	order := "/orders/" + uuid.NewString()
	items := order + "/items"
	list := "/users/ivan@example.com/orders"
	createBody := `{"email":"ivan@example.com"}`
	itemBody := fmt.Sprintf(`{"product_id":"%s","quantity":2}`, uuid.NewString())
	errDB := errors.New("db is down")

	tests := []struct {
		name, method, path, body string
		svcErr                   error
		want                     int
	}{
		{"create", "POST", "/orders", createBody, nil, 201},
		{"create broken json", "POST", "/orders", `{`, nil, 400},
		{"create invalid", "POST", "/orders", createBody, service_orders.ErrInvalidRequest, 400},
		{"create no user", "POST", "/orders", createBody, service_orders.ErrUserNotFound, 404},
		{"create internal", "POST", "/orders", createBody, errDB, 500},
		{"add", "POST", items, itemBody, nil, 201},
		{"add bad order id", "POST", "/orders/abc/items", itemBody, nil, 400},
		{"add bad product id", "POST", items, `{"product_id":"abc","quantity":1}`, nil, 400},
		{"add invalid", "POST", items, itemBody, service_orders.ErrInvalidRequest, 400},
		{"add no order", "POST", items, itemBody, service_orders.ErrOrderNotFound, 404},
		{"add no product", "POST", items, itemBody, service_orders.ErrProductNotFound, 404},
		{"get", "GET", order, "", nil, 200},
		{"get bad id", "GET", "/orders/abc", "", nil, 400},
		{"get missing", "GET", order, "", service_orders.ErrOrderNotFound, 404},
		{"get internal", "GET", order, "", errDB, 500},
		{"list", "GET", list, "", nil, 200},
		{"list bad email", "GET", list, "", service_orders.ErrInvalidRequest, 400},
		{"list no user", "GET", list, "", service_orders.ErrUserNotFound, 404},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := doRequest(t, newTestApp(&fakeService{err: tt.svcErr}), tt.method, tt.path, tt.body, true)
			if resp.StatusCode != tt.want {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.want)
			}
		})
	}
}

func TestOrderRequestMapping(t *testing.T) {
	svc := &fakeService{}
	app := newTestApp(svc)
	orderID, productID := uuid.New(), uuid.New()

	doRequest(t, app, "POST", "/orders", `{"email":"ivan@example.com"}`, true)
	if svc.email != "ivan@example.com" {
		t.Errorf("create email = %q", svc.email)
	}

	doRequest(t, app, "GET", "/users/petr%40example.com/orders", "", true)
	if svc.email != "petr@example.com" {
		t.Errorf("list email = %q", svc.email)
	}

	body := fmt.Sprintf(`{"product_id":"%s","quantity":3}`, productID)
	doRequest(t, app, "POST", "/orders/"+orderID.String()+"/items", body, true)
	if svc.item.OrderID != orderID || svc.item.ProductID != productID || svc.item.Quantity != 3 {
		t.Errorf("unexpected item: %+v", svc.item)
	}

	var info orders.OrderInfo
	resp := doRequest(t, app, "GET", "/orders/"+orderID.String(), "", true)
	if err := json.Unmarshal(resp.Body, &info); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if info.UUID != orderID || len(info.Items) != 1 {
		t.Errorf("unexpected order: %+v", info)
	}
}

func TestOrderUnauthorized(t *testing.T) {
	app := newTestApp(&fakeService{})
	for _, path := range []string{"/orders/" + uuid.NewString(), "/users/ivan@example.com/orders"} {
		if code := doRequest(t, app, "GET", path, "", false).StatusCode; code != 401 {
			t.Errorf("%s: status = %d, want 401", path, code)
		}
	}
}
