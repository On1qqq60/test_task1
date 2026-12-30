package handler_products

import (
	"errors"
	"fmt"
	dto_product "pet_shop/intarnal/models/dto/product"
	products "pet_shop/intarnal/models/product"
	"pet_shop/intarnal/render"
	service_products "pet_shop/intarnal/service/product"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/basicauth"
	"github.com/google/uuid"
)

type productHandler struct {
	srv service_products.ProductService
}

func NewProductHandler(srv service_products.ProductService) *productHandler {
	return &productHandler{
		srv: srv,
	}
}

func RegisterProductRoutes(app *fiber.App, h *productHandler, user, password string) {
	auth := basicauth.New(basicauth.Config{
		Users: map[string]string{
			user: password,
		},
		Unauthorized: func(c *fiber.Ctx) error {
			render.Status(c, fiber.StatusUnauthorized)
			return render.JSON(c, dto_product.ErrorResponse{Error: "unauthorized"})
		},
	})

	api := app.Group("/products", auth)
	api.Post("/", h.CreateProductHandler)
	api.Get("/", h.GetAllProductsHandler)
	api.Get("/:id", h.GetProductByIDHandler)
	api.Put("/:id", h.UpdateProductHandler)
	api.Delete("/:id", h.DeleteProductHandler)
}

func (h *productHandler) CreateProductHandler(c *fiber.Ctx) error {
	var req dto_product.CreateDto
	if err := c.BodyParser(&req); err != nil {
		render.Status(c, fiber.StatusBadRequest)
		return render.JSON(c, dto_product.ErrorResponse{
			Error: "Невалидный запрос",
		})
	}

	prod, err := h.srv.CreateProduct(c.UserContext(), req.Name, req.Price, req.Stock)
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusCreated)
	return render.JSON(c, prod)
}

func (h *productHandler) GetProductByIDHandler(c *fiber.Ctx) error {
	id := c.Params("id")
	uuid, err := uuid.Parse(id)
	if err != nil {
		return writeServiceError(c, fmt.Errorf("%w: invalid id", service_products.ErrInvalidRequest))
	}

	prod, err := h.srv.GetProductByID(c.UserContext(), uuid)
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusOK)
	return render.JSON(c, prod)
}

func (h *productHandler) GetAllProductsHandler(c *fiber.Ctx) error {
	prods, err := h.srv.GetAllProducts(c.UserContext())
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusOK)
	return render.JSON(c, prods)
}

func (h *productHandler) UpdateProductHandler(c *fiber.Ctx) error {
	id := c.Params("id")
	uuid, err := uuid.Parse(id)
	if err != nil {
		return writeServiceError(c, fmt.Errorf("%w: invalid id", service_products.ErrInvalidRequest))
	}

	var req dto_product.UpdateDto
	if err := c.BodyParser(&req); err != nil {
		render.Status(c, fiber.StatusBadRequest)
		return render.JSON(c, dto_product.ErrorResponse{
			Error: "Невалидный запрос",
		})
	}

	prod := products.Products{
		UUID:  uuid,
		Name:  req.Name,
		Price: req.Price,
		Stock: req.Stock,
	}

	err = h.srv.UpdateProduct(c.UserContext(), prod)
	if err != nil {
		return writeServiceError(c, err)
	}

	render.Status(c, fiber.StatusOK)
	return render.JSON(c, req)
}

func (h *productHandler) DeleteProductHandler(c *fiber.Ctx) error {
	id := c.Params("id")
	uuid, err := uuid.Parse(id)
	if err != nil {
		return writeServiceError(c, fmt.Errorf("%w: invalid id", service_products.ErrInvalidRequest))
	}

	err = h.srv.DeleteProduct(c.UserContext(), uuid)
	if err != nil {
		return writeServiceError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func writeServiceError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service_products.ErrInvalidRequest):
		render.Status(c, fiber.StatusBadRequest)
		return render.JSON(c, dto_product.ErrorResponse{Error: err.Error()})
	case errors.Is(err, service_products.ErrProductInUse):
		render.Status(c, fiber.StatusConflict)
		return render.JSON(c, dto_product.ErrorResponse{Error: err.Error()})
	case errors.Is(err, service_products.ErrNotFound):
		render.Status(c, fiber.StatusNotFound)
		return render.JSON(c, dto_product.ErrorResponse{Error: err.Error()})
	default:
		render.Status(c, fiber.StatusInternalServerError)
		return render.JSON(c, dto_product.ErrorResponse{Error: "internal error"})
	}
}
