package handlers

import (
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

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
