package postgres

import (
	"context"
	"testing"

	"byfood/internal/books/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	err = db.Exec(`
		CREATE TABLE books (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			author TEXT NOT NULL,
			year INTEGER NOT NULL,
			isbn TEXT,
			genre TEXT,
			description TEXT,
			cover_url TEXT,
			created_at DATETIME,
			updated_at DATETIME
		)
	`).Error
	require.NoError(t, err)

	return db
}

func TestBookRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	repo := NewBookRepository(db)

	ctx := context.Background()
	book := &model.Book{
		Title:  "Test Book",
		Author: "Test Author",
		Year:   2020,
	}

	book.ID = uuid.New()

	err := repo.Create(ctx, book)

	assert.NoError(t, err)
	assert.NotEmpty(t, book.ID)
}

func TestBookRepository_GetByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewBookRepository(db)

	ctx := context.Background()
	book := &model.Book{
		Title:  "Test Book",
		Author: "Test Author",
		Year:   2020,
	}

	book.ID = uuid.New()

	err := repo.Create(ctx, book)
	require.NoError(t, err)

	retrievedBook, err := repo.GetByID(ctx, book.ID.String())

	assert.NoError(t, err)
	assert.NotNil(t, retrievedBook)
	assert.Equal(t, book.ID, retrievedBook.ID)
	assert.Equal(t, book.Title, retrievedBook.Title)
}

func TestBookRepository_GetAll(t *testing.T) {
	db := setupTestDB(t)
	repo := NewBookRepository(db)

	ctx := context.Background()

	books := []*model.Book{
		{Title: "Book 1", Author: "Author 1", Year: 2020},
		{Title: "Book 2", Author: "Author 2", Year: 2021},
		{Title: "Book 3", Author: "Author 3", Year: 2022},
	}

	for _, book := range books {

		book.ID = uuid.New()
		err := repo.Create(ctx, book)
		require.NoError(t, err)
	}

	retrievedBooks, total, err := repo.GetAll(ctx, "", 1, 10, "")

	assert.NoError(t, err)
	assert.Equal(t, int64(3), total)
	assert.Len(t, retrievedBooks, 3)
}

func TestBookRepository_Update(t *testing.T) {
	db := setupTestDB(t)
	repo := NewBookRepository(db)

	ctx := context.Background()
	book := &model.Book{
		Title:  "Original Title",
		Author: "Original Author",
		Year:   2020,
	}

	book.ID = uuid.New()

	err := repo.Create(ctx, book)
	require.NoError(t, err)

	book.Title = "Updated Title"
	err = repo.Update(ctx, book)

	assert.NoError(t, err)

	updatedBook, err := repo.GetByID(ctx, book.ID.String())
	assert.NoError(t, err)
	assert.Equal(t, "Updated Title", updatedBook.Title)
}

func TestBookRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	repo := NewBookRepository(db)

	ctx := context.Background()
	book := &model.Book{
		Title:  "Test Book",
		Author: "Test Author",
		Year:   2020,
	}

	book.ID = uuid.New()

	err := repo.Create(ctx, book)
	require.NoError(t, err)

	err = repo.Delete(ctx, book.ID.String())
	assert.NoError(t, err)

	_, err = repo.GetByID(ctx, book.ID.String())
	assert.Error(t, err)
}
