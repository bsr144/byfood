package handlers

import (
	"byfood/internal/books/dto"
	"byfood/internal/errors"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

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
