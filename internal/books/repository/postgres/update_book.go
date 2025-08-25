package postgres

import (
	"context"

	"byfood/internal/books/model"
)

func (r *bookRepository) Update(ctx context.Context, book *model.Book) error {
	return r.db.WithContext(ctx).Save(book).Error
}
