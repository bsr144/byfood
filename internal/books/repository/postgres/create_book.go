package postgres

import (
	"context"

	"byfood/internal/books/model"
)

func (r *bookRepository) Create(ctx context.Context, book *model.Book) error {
	return r.db.WithContext(ctx).Create(book).Error
}
