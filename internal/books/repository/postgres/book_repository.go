package postgres

import (
	"context"
	"fmt"

	"byfood/internal/books/model"

	"gorm.io/gorm"
)

type bookRepository struct {
	db *gorm.DB
}

func NewBookRepository(db *gorm.DB) *bookRepository {
	return &bookRepository{db: db}
}

func (r *bookRepository) Create(ctx context.Context, book *model.Book) error {
	return r.db.WithContext(ctx).Create(book).Error
}

func (r *bookRepository) GetByID(ctx context.Context, id string) (*model.Book, error) {
	var book model.Book
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&book).Error
	if err != nil {
		return nil, err
	}
	return &book, nil
}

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

func (r *bookRepository) Update(ctx context.Context, book *model.Book) error {
	return r.db.WithContext(ctx).Save(book).Error
}

func (r *bookRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Book{}).Error
}

func (r *bookRepository) buildOrderClause(sort string) string {
	validSortFields := map[string]string{
		"title":       "title ASC",
		"-title":      "title DESC",
		"author":      "author ASC",
		"-author":     "author DESC",
		"year":        "year ASC",
		"-year":       "year DESC",
		"created_at":  "created_at ASC",
		"-created_at": "created_at DESC",
	}

	if orderClause, exists := validSortFields[sort]; exists {
		return orderClause
	}

	return ""
}
