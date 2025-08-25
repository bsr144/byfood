package postgres

import (
	"context"
	"fmt"

	"byfood/internal/books/model"
)

func (r *bookRepository) GetAll(ctx context.Context, query string, page, pageSize int, sort string) ([]*model.Book, int64, error) {
	var books []*model.Book
	var total int64

	db := r.db.WithContext(ctx)

	if query != "" {
		searchQuery := fmt.Sprintf("%%%s%%", query)
		db = db.Where("title ILIKE ? OR author ILIKE ?", searchQuery, searchQuery)
	}

	if err := db.Model(&model.Book{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if sort != "" {
		orderClause := r.buildOrderClause(sort)
		if orderClause != "" {
			db = db.Order(orderClause)
		}
	}

	offset := (page - 1) * pageSize
	err := db.Offset(offset).Limit(pageSize).Find(&books).Error

	return books, total, err
}
