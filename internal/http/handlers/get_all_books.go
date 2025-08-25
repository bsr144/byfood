package handlers

import (
	"strconv"

	"byfood/internal/books/dto"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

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
