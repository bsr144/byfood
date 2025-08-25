package postgres

import (
	"context"

	"byfood/internal/books/model"
)

func (r *bookRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Book{}).Error
}
