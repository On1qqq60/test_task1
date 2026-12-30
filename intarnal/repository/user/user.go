package repository_users

import (
	"context"
	"errors"
	users "pet_shop/intarnal/models/user"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const uniqueViolationCode = "23505"

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email already exists")
)

type UserRepository interface {
	CreateUser(ctx context.Context, user users.User) error
	GetUserByEmail(ctx context.Context, email string) (users.User, error)
	GetAllUsers(ctx context.Context) ([]users.User, error)
}

type userRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *userRepository {
	return &userRepository{
		db: pool,
	}
}

func (r *userRepository) CreateUser(ctx context.Context, user users.User) error {
	_, err := r.db.Exec(ctx, `INSERT INTO users (id, name, email) VALUES ($1, $2, $3)`,
		user.UUID,
		user.Name,
		user.Email,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
			return ErrEmailTaken
		}
		return err
	}

	return nil
}

func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (users.User, error) {
	row := r.db.QueryRow(ctx, `
    	SELECT id, name, email
    	FROM users
    	WHERE email = $1
	`, email)

	var user users.User
	err := row.Scan(&user.UUID, &user.Name, &user.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return users.User{}, ErrNotFound
		}
		return users.User{}, err
	}
	return user, nil
}

func (r *userRepository) GetAllUsers(ctx context.Context) ([]users.User, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, email FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[users.User])
	if err != nil {
		return nil, err
	}
	return users, nil
}
