package usecase

import (
	"context"

	"byfood/internal/books/dto"
	"byfood/internal/books/model"
)

// Usecase always use interface to avoid dependency on concrete implementation
// Usecase act as the center of the application, it is the only one that knows about the business logic
// It always define what it needs from the external things that happens outside of the business logic, it does not know about the implementation of the repository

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
