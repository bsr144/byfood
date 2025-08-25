package model

import (
	"time"

	"github.com/google/uuid"
)

// Book represents the book entity
type Book struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Title       string    `json:"title" gorm:"size:255;not null"`
	Author      string    `json:"author" gorm:"size:255;not null"`
	Year        int       `json:"year" gorm:"not null"`
	ISBN        *string   `json:"isbn,omitempty" gorm:"size:20"`
	Genre       *string   `json:"genre,omitempty" gorm:"size:60"`
	Description *string   `json:"description,omitempty" gorm:"type:text"`
	CoverURL    *string   `json:"cover_url,omitempty" gorm:"type:text"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName specifies the table name for Book
func (Book) TableName() string {
	return "books"
}
