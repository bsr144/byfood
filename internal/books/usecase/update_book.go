package usecase

import (
	"context"

	"byfood/internal/books/dto"
)

func (uc *bookUseCase) Update(ctx context.Context, id string, req *dto.UpdateBookRequest) (*dto.BookResponse, error) {

	existingBook, err := uc.bookRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	existingBook.Title = req.Title
	existingBook.Author = req.Author
	existingBook.Year = req.Year
	existingBook.ISBN = req.ISBN
	existingBook.Genre = req.Genre
	existingBook.Description = req.Description
	existingBook.CoverURL = req.CoverURL

	if err := uc.bookRepo.Update(ctx, existingBook); err != nil {
		return nil, err
	}

	return uc.toBookResponse(existingBook), nil
}
