package handler_orders

import (
	"errors"
	"fmt"
	"net/url"
	dto_order "pet_shop/intarnal/models/dto/order"
	"pet_shop/intarnal/render"
	service_orders "pet_shop/intarnal/service/order"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/basicauth"
	"github.com/google/uuid"
)

type orderHandler struct {
	srv service_orders.OrderService
}

func NewOrderHandler(srv service_orders.OrderService) *orderHandler {
	return &orderHandler{
		srv: srv,
	}
}

func RegisterOrderRoutes(app *fiber.App, h *orderHandler, user, password string) {
	auth := basicauth.New(basicauth.Config{
		Users: map[string]string{
			user: password,
		},
		Unauthorized: func(c *fiber.Ctx) error {
			render.Status(c, fiber.StatusUnauthorized)
			return render.JSON(c, dto_order.ErrorResponse{Error: "unauthorized"})
		},
	})

	api := app.Group("/orders", auth)
	api.Post("/", h.CreateOrderHandler)
	api.Get("/:id", h.GetOrderByIDHandler)
	api.Post("/:id/items", h.AddOrderItemHandler)

	app.Get("/users/:email/orders", auth, h.GetOrdersByUserEmailHandler)
}

func (h *orderHandler) CreateOrderHandler(c *fiber.Ctx) error {
	var req dto_order.CreateDto
	if err := c.BodyParser(&req); err != nil {
		render.Status(c, fiber.StatusBadRequest)
		return render.JSON(c, dto_order.ErrorResponse{Error: "Невалидный запрос"})
	}

	order, err := h.srv.CreateOrder(c.UserContext(), req.Email)
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusCreated)
	return render.JSON(c, order)
}

func (h *orderHandler) AddOrderItemHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return writeServiceError(c, fmt.Errorf("%w: invalid id", service_orders.ErrInvalidRequest))
	}

	var req dto_order.AddItemDto
	if err := c.BodyParser(&req); err != nil {
		render.Status(c, fiber.StatusBadRequest)
		return render.JSON(c, dto_order.ErrorResponse{Error: "Невалидный запрос"})
	}

	item, err := h.srv.AddOrderItem(c.UserContext(), id, req.ProductID, req.Quantity)
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusCreated)
	return render.JSON(c, item)
}

func (h *orderHandler) GetOrderByIDHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return writeServiceError(c, fmt.Errorf("%w: invalid id", service_orders.ErrInvalidRequest))
	}

	order, err := h.srv.GetOrderByID(c.UserContext(), id)
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusOK)
	return render.JSON(c, order)
}

func (h *orderHandler) GetOrdersByUserEmailHandler(c *fiber.Ctx) error {
	email, err := url.PathUnescape(c.Params("email"))
	if err != nil {
		return writeServiceError(c, fmt.Errorf("%w: email is invalid", service_orders.ErrInvalidRequest))
	}

	list, err := h.srv.GetOrdersByUserEmail(c.UserContext(), email)
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusOK)
	return render.JSON(c, list)
}

func writeServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service_orders.ErrInvalidRequest):
		render.Status(c, fiber.StatusBadRequest)
	case errors.Is(err, service_orders.ErrOrderNotFound),
		errors.Is(err, service_orders.ErrProductNotFound),
		errors.Is(err, service_orders.ErrUserNotFound):
		render.Status(c, fiber.StatusNotFound)
	default:
		render.Status(c, fiber.StatusInternalServerError)
		return render.JSON(c, dto_order.ErrorResponse{Error: "internal error"})
	}
	return render.JSON(c, dto_order.ErrorResponse{Error: err.Error()})
}
