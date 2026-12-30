package handler_users

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	users "pet_shop/intarnal/models/user"
	repository_users "pet_shop/intarnal/repository/user"
	service_users "pet_shop/intarnal/service/user"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type fakeRepo struct {
	items map[string]users.User
	err   error
}

func (f *fakeRepo) CreateUser(_ context.Context, u users.User) error {
	if f.err != nil {
		return f.err
	}
	if _, ok := f.items[u.Email]; ok {
		return repository_users.ErrEmailTaken
	}
	f.items[u.Email] = u
	return nil
}

func (f *fakeRepo) GetUserByEmail(_ context.Context, email string) (users.User, error) {
	if f.err != nil {
		return users.User{}, f.err
	}
	u, ok := f.items[email]
	if !ok {
		return users.User{}, repository_users.ErrNotFound
	}
	return u, nil
}

func (f *fakeRepo) GetAllUsers(_ context.Context) ([]users.User, error) {
	list := []users.User{}
	for _, u := range f.items {
		list = append(list, u)
	}
	return list, f.err
}

func newTestApp(repo *fakeRepo) *fiber.App {
	app := fiber.New()
	RegisterUserRoutes(app, NewUserHandler(service_users.NewUserService(repo)), "user", "pass")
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

func TestUserStatuses(t *testing.T) {
	existing := users.User{UUID: uuid.New(), Name: "Иван", Email: "ivan@example.com"}
	valid := `{"name":"Пётр","email":"petr@example.com"}`
	errDB := errors.New("db is down")

	tests := []struct {
		name, method, path, body string
		repoErr                  error
		want                     int
	}{
		{"create", "POST", "/users", valid, nil, 201},
		{"create broken json", "POST", "/users", `{`, nil, 400},
		{"create invalid", "POST", "/users", `{"name":"Пётр"}`, nil, 400},
		{"create duplicate", "POST", "/users", `{"name":"Иван","email":"ivan@example.com"}`, nil, 409},
		{"create internal", "POST", "/users", valid, errDB, 500},
		{"list", "GET", "/users", "", nil, 200},
		{"list internal", "GET", "/users", "", errDB, 500},
		{"get", "GET", "/users/ivan@example.com", "", nil, 200},
		{"get encoded", "GET", "/users/ivan%40example.com", "", nil, 200},
		{"get bad email", "GET", "/users/abc", "", nil, 400},
		{"get missing", "GET", "/users/nobody@example.com", "", nil, 404},
		{"get internal", "GET", "/users/ivan@example.com", "", errDB, 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{items: map[string]users.User{existing.Email: existing}, err: tt.repoErr}
			resp := doRequest(t, newTestApp(repo), tt.method, tt.path, tt.body)
			if resp.StatusCode != tt.want {
				t.Errorf("status = %d, want %d", resp.StatusCode, tt.want)
			}
		})
	}
}

func TestUserResponse(t *testing.T) {
	app := newTestApp(&fakeRepo{items: map[string]users.User{}})

	var created, got users.User
	resp := doRequest(t, app, "POST", "/users", `{"name":"Иван","email":"ivan@example.com"}`)
	if err := json.Unmarshal(resp.Body, &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if err := json.Unmarshal(doRequest(t, app, "GET", "/users/ivan@example.com", "").Body, &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.UUID == uuid.Nil || got != created {
		t.Errorf("created %+v, got %+v", created, got)
	}
}

func TestUserUnauthorized(t *testing.T) {
	app := newTestApp(&fakeRepo{})
	resp, err := app.Test(httptest.NewRequest("GET", "/users", nil), -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 401 {
		t.Errorf("status = %d, want 401", resp.StatusCode)
	}
}
