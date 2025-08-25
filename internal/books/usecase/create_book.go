package usecase

import (
	"context"

	"byfood/internal/books/dto"
	"byfood/internal/books/model"
)

func (uc *bookUseCase) Create(ctx context.Context, req *dto.CreateBookRequest) (*dto.BookResponse, error) {
	book := &model.Book{
		Title:       req.Title,
		Author:      req.Author,
		Year:        req.Year,
		ISBN:        req.ISBN,
		Genre:       req.Genre,
		Description: req.Description,
		CoverURL:    req.CoverURL,
	}

	if err := uc.bookRepo.Create(ctx, book); err != nil {
		return nil, err
	}

	return uc.toBookResponse(book), nil
}
