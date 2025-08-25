package usecase

import (
	"context"

	"byfood/internal/books/dto"
	"byfood/internal/books/model"
)

type BookRepository interface {
	Create(ctx context.Context, book *model.Book) error
	GetByID(ctx context.Context, id string) (*model.Book, error)
	GetAll(ctx context.Context, query string, page, pageSize int, sort string) ([]*model.Book, int64, error)
	Update(ctx context.Context, book *model.Book) error
	Delete(ctx context.Context, id string) error
}

type BookUseCase interface {
	Create(ctx context.Context, req *dto.CreateBookRequest) (*dto.BookResponse, error)
	GetByID(ctx context.Context, id string) (*dto.BookResponse, error)
	GetAll(ctx context.Context, req *dto.ListBooksRequest) (*dto.ListBooksResponse, error)
	Update(ctx context.Context, id string, req *dto.UpdateBookRequest) (*dto.BookResponse, error)
	Delete(ctx context.Context, id string) error
}

type bookUseCase struct {
	bookRepo BookRepository
}

func NewBookUseCase(bookRepo BookRepository) BookUseCase {
	return &bookUseCase{
		bookRepo: bookRepo,
	}
}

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

func (uc *bookUseCase) GetByID(ctx context.Context, id string) (*dto.BookResponse, error) {
	book, err := uc.bookRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return uc.toBookResponse(book), nil
}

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

func (uc *bookUseCase) Delete(ctx context.Context, id string) error {
	return uc.bookRepo.Delete(ctx, id)
}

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
