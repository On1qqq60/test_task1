package handler_products

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	products "pet_shop/intarnal/models/product"
	repository_products "pet_shop/intarnal/repository/product"
	service_products "pet_shop/intarnal/service/product"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type fakeRepo struct {
	items map[uuid.UUID]products.Products
	err   error
}

func (f *fakeRepo) CreateProduct(_ context.Context, p products.Products) error {
	if f.err != nil {
		return f.err
	}
	f.items[p.UUID] = p
	return nil
}

func (f *fakeRepo) GetProductByID(_ context.Context, id uuid.UUID) (products.Products, error) {
	if f.err != nil {
		return products.Products{}, f.err
	}
	p, ok := f.items[id]
	if !ok {
		return products.Products{}, repository_products.ErrNotFound
	}
	return p, nil
}

func (f *fakeRepo) GetAllProducts(_ context.Context) ([]products.Products, error) {
	list := []products.Products{}
	for _, p := range f.items {
		list = append(list, p)
	}
	return list, f.err
}

func (f *fakeRepo) UpdateProduct(ctx context.Context, p products.Products) error {
	if _, err := f.GetProductByID(ctx, p.UUID); err != nil {
		return err
	}
	f.items[p.UUID] = p
	return nil
}

func (f *fakeRepo) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	if _, err := f.GetProductByID(ctx, id); err != nil {
		return err
	}
	delete(f.items, id)
	return nil
}

func newTestApp(repo *fakeRepo) *fiber.App {
	app := fiber.New()
	RegisterProductRoutes(app, NewProductHandler(service_products.NewProductService(repo)), "user", "pass")
	return app
}

func doRequest(t *testing.T, app *fiber.App, method, path, body string) testResponse {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("user", "pass")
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

type testResponse struct {
	StatusCode int
	Body       []byte
}

func TestProductStatuses(t *testing.T) {
	id := uuid.New()
	existing := "/products/" + id.String()
	missing := "/products/" + uuid.NewString()
	valid := `{"name":"Корм","price":100,"stock":5}`
	invalid := `{"name":"Кот","price":100,"stock":5}`
	errDB := errors.New("db is down")

	tests := []struct {
		name, method, path, body string
		repoErr                  error
		want                     int
	}{
		{"create", "POST", "/products", valid, nil, 201},
		{"create broken json", "POST", "/products", `{`, nil, 400},
		{"create invalid", "POST", "/products", invalid, nil, 400},
		{"create internal", "POST", "/products", valid, errDB, 500},
		{"list", "GET", "/products", "", nil, 200},
		{"list internal", "GET", "/products", "", errDB, 500},
		{"get", "GET", existing, "", nil, 200},
		{"get bad id", "GET", "/products/abc", "", nil, 400},
		{"get missing", "GET", missing, "", nil, 404},
		{"get internal", "GET", existing, "", errDB, 500},
		{"update", "PUT", existing, valid, nil, 200},
		{"update bad id", "PUT", "/products/abc", valid, nil, 400},
		{"update broken json", "PUT", existing, `{`, nil, 400},
		{"update invalid", "PUT", existing, invalid, nil, 400},
		{"update missing", "PUT", missing, valid, nil, 404},
		{"delete", "DELETE", existing, "", nil, 204},
		{"delete bad id", "DELETE", "/products/abc", "", nil, 400},
		{"delete missing", "DELETE", missing, "", nil, 404},
		{"delete in use", "DELETE", existing, "", repository_products.ErrInUse, 409},
		{"delete internal", "DELETE", existing, "", errDB, 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{
				items: map[uuid.UUID]products.Products{id: {UUID: id, Name: "Корм", Price: 50, Stock: 1}},
				err:   tt.repoErr,
			}
			resp := doRequest(t, newTestApp(repo), tt.method, tt.path, tt.body)
			if resp.StatusCode != tt.want {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.want)
			}
		})
	}
}

func TestProductLifecycle(t *testing.T) {
	app := newTestApp(&fakeRepo{items: map[uuid.UUID]products.Products{}})

	var created products.Products
	resp := doRequest(t, app, "POST", "/products", `{"name":"Корм","price":100,"stock":5}`)
	if err := json.Unmarshal(resp.Body, &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	path := "/products/" + created.UUID.String()

	doRequest(t, app, "PUT", path, `{"name":"Корм","price":150,"stock":3}`)

	var got products.Products
	if err := json.Unmarshal(doRequest(t, app, "GET", path, "").Body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.UUID != created.UUID || got.Price != 150 || got.Stock != 3 {
		t.Errorf("unexpected product after update: %+v", got)
	}

	doRequest(t, app, "DELETE", path, "")
	if code := doRequest(t, app, "GET", path, "").StatusCode; code != 404 {
		t.Errorf("status after delete = %d, want 404", code)
	}
}

func TestProductUnauthorized(t *testing.T) {
	app := newTestApp(&fakeRepo{})
	resp, err := app.Test(httptest.NewRequest("GET", "/products", nil), -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 401 {
		t.Errorf("status = %d, want 401", resp.StatusCode)
	}
}
