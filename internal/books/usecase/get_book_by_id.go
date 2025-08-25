package usecase

import (
	"context"

	"byfood/internal/books/dto"
)

func (uc *bookUseCase) GetByID(ctx context.Context, id string) (*dto.BookResponse, error) {
	book, err := uc.bookRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return uc.toBookResponse(book), nil
}
