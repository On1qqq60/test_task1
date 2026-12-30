package products

import "github.com/google/uuid"

type Products struct {
	UUID  uuid.UUID `json:"id" db:"id"`
	Name  string    `json:"name" db:"name"`
	Price float64   `json:"price" db:"price"`
	Stock int       `json:"stock" db:"stock"` // количество на складе
}
