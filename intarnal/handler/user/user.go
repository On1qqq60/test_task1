package handler_users

import (
	"errors"
	"fmt"
	"net/url"
	dto_user "pet_shop/intarnal/models/dto/user"
	"pet_shop/intarnal/render"
	service_users "pet_shop/intarnal/service/user"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/basicauth"
)

type userHandler struct {
	srv service_users.UserService
}

func NewUserHandler(srv service_users.UserService) *userHandler {
	return &userHandler{
		srv: srv,
	}
}

func RegisterUserRoutes(app *fiber.App, h *userHandler, user, password string) {
	auth := basicauth.New(basicauth.Config{
		Users: map[string]string{
			user: password,
		},
		Unauthorized: func(c *fiber.Ctx) error {
			render.Status(c, fiber.StatusUnauthorized)
			return render.JSON(c, dto_user.ErrorResponse{Error: "unauthorized"})
		},
	})

	api := app.Group("/users", auth)
	api.Post("/", h.CreateUserHandler)
	api.Get("/", h.GetAllUsersHandler)
	api.Get("/:email", h.GetUserByEmailHandler)
}

func (h *userHandler) CreateUserHandler(c *fiber.Ctx) error {
	var req dto_user.CreateDto
	if err := c.BodyParser(&req); err != nil {
		render.Status(c, fiber.StatusBadRequest)
		return render.JSON(c, dto_user.ErrorResponse{
			Error: "Невалидный запрос",
		})
	}

	user, err := h.srv.CreateUser(c.UserContext(), req.Name, req.Email)
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusCreated)
	return render.JSON(c, user)
}

func (h *userHandler) GetUserByEmailHandler(c *fiber.Ctx) error {
	email, err := url.PathUnescape(c.Params("email"))
	if err != nil {
		return writeServiceError(c, fmt.Errorf("%w: email is invalid", service_users.ErrInvalidRequest))
	}

	user, err := h.srv.GetUserByEmail(c.UserContext(), email)
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusOK)
	return render.JSON(c, user)
}

func (h *userHandler) GetAllUsersHandler(c *fiber.Ctx) error {
	users, err := h.srv.GetAllUsers(c.UserContext())
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusOK)
	return render.JSON(c, users)
}

func writeServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service_users.ErrInvalidRequest):
		render.Status(c, fiber.StatusBadRequest)
		return render.JSON(c, dto_user.ErrorResponse{Error: err.Error()})
	case errors.Is(err, service_users.ErrEmailTaken):
		render.Status(c, fiber.StatusConflict)
		return render.JSON(c, dto_user.ErrorResponse{Error: err.Error()})
	case errors.Is(err, service_users.ErrNotFound):
		render.Status(c, fiber.StatusNotFound)
		return render.JSON(c, dto_user.ErrorResponse{Error: err.Error()})
	default:
		render.Status(c, fiber.StatusInternalServerError)
		return render.JSON(c, dto_user.ErrorResponse{Error: "internal error"})
	}
}
