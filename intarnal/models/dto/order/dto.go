package dto_order

import "github.com/google/uuid"

type CreateDto struct {
	Email string `json:"email"`
}

type AddItemDto struct {
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int       `json:"quantity"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
