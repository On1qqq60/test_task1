package users

import "github.com/google/uuid"

type User struct {
	UUID  uuid.UUID `json:"id" db:"id"`
	Name  string    `json:"name" db:"name"`
	Email string    `json:"email" db:"email"`
}
