package usecase

import (
	"byfood/internal/books/dto"
	"byfood/internal/books/model"
)

func (uc *bookUseCase) toBookResponse(book *model.Book) *dto.BookResponse {
	return &dto.BookResponse{
		ID:          book.ID,
		Title:       book.Title,
		Author:      book.Author,
		Year:        book.Year,
		ISBN:        book.ISBN,
		Genre:       book.Genre,
		Description: book.Description,
		CoverURL:    book.CoverURL,
		CreatedAt:   book.CreatedAt,
		UpdatedAt:   book.UpdatedAt,
	}
}
