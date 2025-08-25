package handlers

import (
	"byfood/internal/books/usecase"
	"byfood/internal/infrastructure"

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
