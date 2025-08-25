package handlers

import (
	"strconv"

	"byfood/internal/books/dto"
	"byfood/internal/books/usecase"
	"byfood/internal/errors"
	"byfood/internal/infrastructure"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type BookHandler struct {
	bookUseCase usecase.BookUseCase
	logger      *zap.Logger
}

func NewBookHandler(bookUseCase usecase.BookUseCase) *BookHandler {
	return &BookHandler{
		bookUseCase: bookUseCase,
		logger:      infrastructure.GetLogger(),
	}
}

func (h *BookHandler) Create(c *fiber.Ctx) error {
	ctx := c.Context()
	requestID := c.Get("X-Request-ID")

	var req dto.CreateBookRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Error("Failed to parse request body", zap.Error(err), zap.String("request_id", requestID))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fiber.Map{
				"code":       "VALIDATION_ERROR",
				"message":    "Invalid request body",
				"request_id": requestID,
			},
		})
	}

	if err := h.validateCreateRequest(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fiber.Map{
				"code":       "VALIDATION_ERROR",
				"message":    err.Error(),
				"request_id": requestID,
			},
		})
	}

	book, err := h.bookUseCase.Create(ctx, &req)
	if err != nil {
		h.logger.Error("Failed to create book", zap.Error(err), zap.String("request_id", requestID))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{
				"code":       "INTERNAL_ERROR",
				"message":    "Failed to create book",
				"request_id": requestID,
			},
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"data": book,
	})
}

func (h *BookHandler) GetByID(c *fiber.Ctx) error {
	ctx := c.Context()
	requestID := c.Get("X-Request-ID")
	id := c.Params("id")

	book, err := h.bookUseCase.GetByID(ctx, id)
	if err != nil {
		h.logger.Error("Failed to get book", zap.Error(err), zap.String("id", id), zap.String("request_id", requestID))
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": fiber.Map{
				"code":       "NOT_FOUND",
				"message":    "Book not found",
				"request_id": requestID,
			},
		})
	}

	return c.JSON(fiber.Map{
		"data": book,
	})
}

func (h *BookHandler) GetAll(c *fiber.Ctx) error {
	ctx := c.Context()
	requestID := c.Get("X-Request-ID")

	req := &dto.ListBooksRequest{
		Query: c.Query("q"),
		Sort:  c.Query("sort"),
	}

	if pageStr := c.Query("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil {
			req.Page = page
		}
	}

	if pageSizeStr := c.Query("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil {
			req.PageSize = pageSize
		}
	}

	books, err := h.bookUseCase.GetAll(ctx, req)
	if err != nil {
		h.logger.Error("Failed to get books", zap.Error(err), zap.String("request_id", requestID))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{
				"code":       "INTERNAL_ERROR",
				"message":    "Failed to get books",
				"request_id": requestID,
			},
		})
	}

	return c.JSON(fiber.Map{
		"data": books.Data,
		"meta": books.Meta,
	})
}

func (h *BookHandler) Update(c *fiber.Ctx) error {
	ctx := c.Context()
	requestID := c.Get("X-Request-ID")
	id := c.Params("id")

	var req dto.UpdateBookRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Error("Failed to parse request body", zap.Error(err), zap.String("request_id", requestID))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fiber.Map{
				"code":       "VALIDATION_ERROR",
				"message":    "Invalid request body",
				"request_id": requestID,
			},
		})
	}

	if err := h.validateUpdateRequest(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": fiber.Map{
				"code":       "VALIDATION_ERROR",
				"message":    err.Error(),
				"request_id": requestID,
			},
		})
	}

	book, err := h.bookUseCase.Update(ctx, id, &req)
	if err != nil {
		h.logger.Error("Failed to update book", zap.Error(err), zap.String("id", id), zap.String("request_id", requestID))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{
				"code":       "INTERNAL_ERROR",
				"message":    "Failed to update book",
				"request_id": requestID,
			},
		})
	}

	return c.JSON(fiber.Map{
		"data": book,
	})
}

func (h *BookHandler) Delete(c *fiber.Ctx) error {
	ctx := c.Context()
	requestID := c.Get("X-Request-ID")
	id := c.Params("id")

	err := h.bookUseCase.Delete(ctx, id)
	if err != nil {
		h.logger.Error("Failed to delete book", zap.Error(err), zap.String("id", id), zap.String("request_id", requestID))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fiber.Map{
				"code":       "INTERNAL_ERROR",
				"message":    "Failed to delete book",
				"request_id": requestID,
			},
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *BookHandler) validateCreateRequest(req *dto.CreateBookRequest) error {
	if req.Title == "" {
		return errors.NewValidationError("Title is required", nil)
	}
	if req.Author == "" {
		return errors.NewValidationError("Author is required", nil)
	}
	if req.Year <= 0 || req.Year > 2025 {
		return errors.NewValidationError("Year must be between 1 and 2025", nil)
	}
	return nil
}

func (h *BookHandler) validateUpdateRequest(req *dto.UpdateBookRequest) error {
	if req.Title == "" {
		return errors.NewValidationError("Title is required", nil)
	}
	if req.Author == "" {
		return errors.NewValidationError("Author is required", nil)
	}
	if req.Year <= 0 || req.Year > 2025 {
		return errors.NewValidationError("Year must be between 1 and 2025", nil)
	}
	return nil
}
