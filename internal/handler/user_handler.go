package handler

import (
	"database/sql"
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/bhaskarchand/user-api/internal/models"
	"github.com/bhaskarchand/user-api/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

var validate = validator.New()

type UserHandler struct {
	service service.UserService
	logger  *zap.Logger
}

func NewUserHandler(svc service.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{service: svc, logger: logger}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest

	if err := c.BodyParser(&req); err != nil {
		h.logger.Warn("CreateUser: failed to parse request body", zap.Error(err))
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := validate.Struct(req); err != nil {
		h.logger.Warn("CreateUser: validation failed", zap.Error(err))
		return c.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"error":  "validation failed",
			"detail": err.Error(),
		})
	}

	user, err := h.service.CreateUser(c.Context(), req)
	if err != nil {
		h.logger.Error("CreateUser: service error", zap.Error(err))
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "could not create user",
		})
	}

	return c.Status(http.StatusCreated).JSON(user)
}

func (h *UserHandler) GetUserById(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		h.logger.Warn("GetUserById: invalid user ID format", zap.String("id", idParam), zap.Error(err))
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}

	user, err := h.service.GetUserById(c.Context(), int32(id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			h.logger.Warn("GetUserById: user not found", zap.Int32("id", int32(id)))
			return c.Status(http.StatusNotFound).JSON(fiber.Map{
				"error": "user not found",
			})
		}
		h.logger.Error("GetUserById: service error", zap.Int32("id", int32(id)), zap.Error(err))
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "could not get user",
		})
	}

	return c.Status(http.StatusOK).JSON(user)
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		h.logger.Warn("UpdateUser: invalid user ID format", zap.String("id", idParam), zap.Error(err))
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Warn("UpdateUser: failed to parse request body", zap.Error(err))
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := validate.Struct(req); err != nil {
		h.logger.Warn("UpdateUser: validation failed", zap.Error(err))
		return c.Status(http.StatusUnprocessableEntity).JSON(fiber.Map{
			"error":  "validation failed",
			"detail": err.Error(),
		})
	}

	user, err := h.service.UpdateUser(c.Context(), int32(id), req)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			h.logger.Warn("UpdateUser: user not found", zap.Int32("id", int32(id)))
			return c.Status(http.StatusNotFound).JSON(fiber.Map{
				"error": "user not found",
			})
		}
		h.logger.Error("UpdateUser: service error", zap.Int32("id", int32(id)), zap.Error(err))
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "could not update user",
		})
	}

	return c.Status(http.StatusOK).JSON(user)
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		h.logger.Warn("DeleteUser: invalid user ID format", zap.String("id", idParam), zap.Error(err))
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user ID",
		})
	}

	err = h.service.DeleteUser(c.Context(), int32(id))
	if err != nil {
		h.logger.Error("DeleteUser: service error", zap.Int32("id", int32(id)), zap.Error(err))
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "could not delete user",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "user deleted successfully",
	})
}

func (h *UserHandler) GetUsers(c *fiber.Ctx) error {
	var req models.PaginationRequest
	if err := c.QueryParser(&req); err != nil {
		h.logger.Warn("GetUsers: invalid query params", zap.Error(err))
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid query parameters",
		})
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	p := models.PaginationParams{
		Limit:  int32(req.PageSize),
		Offset: int32((req.Page - 1) * req.PageSize),
	}
	users, total, err := h.service.GetUsersPaginated(c.Context(), p)
	if err != nil {
		h.logger.Error("GetUsers: service error", zap.Error(err))
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "could not get users",
		})
	}

	totalPages := int(math.Ceil(float64(total) / float64(req.PageSize)))

	return c.Status(http.StatusOK).JSON(models.Pagination{
		CurrentPage: req.Page,
		TotalPages:  totalPages,
		TotalItems:  total,
		Data:        users,
	})
}
