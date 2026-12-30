package service_users

import (
	"context"
	"errors"
	"strings"
	"testing"

	users "pet_shop/intarnal/models/user"
	repository_users "pet_shop/intarnal/repository/user"

	"github.com/google/uuid"
)

var errDB = errors.New("db is down")

type fakeRepo struct {
	user  users.User
	err   error
	calls int
}

func (f *fakeRepo) CreateUser(_ context.Context, u users.User) error {
	f.calls++
	f.user = u
	return f.err
}

func (f *fakeRepo) GetUserByEmail(_ context.Context, _ string) (users.User, error) {
	f.calls++
	return f.user, f.err
}

func (f *fakeRepo) GetAllUsers(_ context.Context) ([]users.User, error) {
	f.calls++
	return []users.User{f.user}, f.err
}

func TestCreateUser(t *testing.T) {
	repo := &fakeRepo{}
	got, err := NewUserService(repo).CreateUser(context.Background(), " Иван ", " ivan@example.com ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.UUID == uuid.Nil || got.Name != "Иван" || got.Email != "ivan@example.com" {
		t.Errorf("unexpected user: %+v", got)
	}
	if repo.user != got {
		t.Errorf("stored %+v, returned %+v", repo.user, got)
	}
}

func TestUserValidation(t *testing.T) {
	tests := []struct {
		name, userName, email string
	}{
		{"empty name", "", "ivan@example.com"},
		{"short name", "Ян", "ivan@example.com"},
		{"null byte", "Иван\x00", "ivan@example.com"},
		{"empty email", "Иван", ""},
		{"invalid email", "Иван", "not-an-email"},
		{"email with display name", "Иван", "Ivan <ivan@example.com>"},
		{"too long email", "Иван", strings.Repeat("a", 250) + "@example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			_, err := NewUserService(repo).CreateUser(context.Background(), tt.userName, tt.email)
			if !errors.Is(err, ErrInvalidRequest) {
				t.Errorf("got %v, want %v", err, ErrInvalidRequest)
			}
			if repo.calls != 0 {
				t.Errorf("repository called %d times", repo.calls)
			}
		})
	}

	_, err := NewUserService(&fakeRepo{}).GetUserByEmail(context.Background(), "not-an-email")
	if !errors.Is(err, ErrInvalidRequest) {
		t.Errorf("get: got %v, want %v", err, ErrInvalidRequest)
	}
}

func TestUserRepoErrors(t *testing.T) {
	ctx := context.Background()
	create := func(s UserService) error {
		_, err := s.CreateUser(ctx, "Иван", "ivan@example.com")
		return err
	}
	get := func(s UserService) error {
		_, err := s.GetUserByEmail(ctx, "ivan@example.com")
		return err
	}
	list := func(s UserService) error {
		_, err := s.GetAllUsers(ctx)
		return err
	}

	tests := []struct {
		name          string
		op            func(UserService) error
		repoErr, want error
	}{
		{"create taken", create, repository_users.ErrEmailTaken, ErrEmailTaken},
		{"create internal", create, errDB, errDB},
		{"get ok", get, nil, nil},
		{"get not found", get, repository_users.ErrNotFound, ErrNotFound},
		{"get internal", get, errDB, errDB},
		{"list ok", list, nil, nil},
		{"list internal", list, errDB, errDB},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.op(NewUserService(&fakeRepo{err: tt.repoErr})); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
}
