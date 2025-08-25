package handlers

import (
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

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
