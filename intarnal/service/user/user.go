package service_users

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	users "pet_shop/intarnal/models/user"
	repository_users "pet_shop/intarnal/repository/user"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// maxEmailLength keeps the value within the PostgreSQL unique index limit.
const maxEmailLength = 254

var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrEmailTaken     = errors.New("email already exists")
	ErrNotFound       = errors.New("not found")
)

type UserService interface {
	CreateUser(ctx context.Context, name, email string) (users.User, error)
	GetUserByEmail(ctx context.Context, email string) (users.User, error)
	GetAllUsers(ctx context.Context) ([]users.User, error)
}

type userService struct {
	repo repository_users.UserRepository
}

func NewUserService(repo repository_users.UserRepository) *userService {
	return &userService{
		repo: repo,
	}
}

func (s *userService) CreateUser(ctx context.Context, name, email string) (users.User, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)
	if err := validateUser(name, email); err != nil {
		return users.User{}, err
	}

	new := users.User{
		UUID:  uuid.New(),
		Name:  name,
		Email: email,
	}

	if err := s.repo.CreateUser(ctx, new); err != nil {
		return users.User{}, mapRepoError(err)
	}

	return new, nil
}

func (s *userService) GetUserByEmail(ctx context.Context, email string) (users.User, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	email = strings.TrimSpace(email)
	if err := validateEmail(email); err != nil {
		return users.User{}, err
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return users.User{}, mapRepoError(err)
	}

	return user, nil
}

func (s *userService) GetAllUsers(ctx context.Context) ([]users.User, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()

	allUsers, err := s.repo.GetAllUsers(ctx)
	if err != nil {
		return []users.User{}, err
	}

	return allUsers, nil
}

func mapRepoError(err error) error {
	switch {
	case errors.Is(err, repository_users.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, repository_users.ErrEmailTaken):
		return ErrEmailTaken
	default:
		return err
	}
}

func validateUser(name, email string) error {
	if utf8.RuneCountInString(name) <= 3 {
		return fmt.Errorf("%w: name must be longer than 3 characters", ErrInvalidRequest)
	}
	if !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
		return fmt.Errorf("%w: name contains invalid characters", ErrInvalidRequest)
	}
	return validateEmail(email)
}

func validateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("%w: email is required", ErrInvalidRequest)
	}
	if len(email) > maxEmailLength || !utf8.ValidString(email) {
		return fmt.Errorf("%w: email is invalid", ErrInvalidRequest)
	}

	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return fmt.Errorf("%w: email is invalid", ErrInvalidRequest)
	}
	return nil
}
