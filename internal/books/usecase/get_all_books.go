package usecase

import (
	"context"

	"byfood/internal/books/dto"
)

func (uc *bookUseCase) GetAll(ctx context.Context, req *dto.ListBooksRequest) (*dto.ListBooksResponse, error) {

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	books, total, err := uc.bookRepo.GetAll(ctx, req.Query, req.Page, req.PageSize, req.Sort)
	if err != nil {
		return nil, err
	}

	totalPages := int((total + int64(req.PageSize) - 1) / int64(req.PageSize))

	bookResponses := make([]dto.BookResponse, len(books))
	for i, book := range books {
		bookResponses[i] = *uc.toBookResponse(book)
	}

	return &dto.ListBooksResponse{
		Data: bookResponses,
		Meta: dto.MetaResponse{
			Page:       req.Page,
			PageSize:   req.PageSize,
			Total:      int(total),
			TotalPages: totalPages,
		},
	}, nil
}
