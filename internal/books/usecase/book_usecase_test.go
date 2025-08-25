package usecase

import (
	"context"
	"testing"

	"byfood/internal/books/dto"
	"byfood/internal/books/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockBookRepository struct {
	mock.Mock
}

func (m *MockBookRepository) Create(ctx context.Context, book *model.Book) error {
	args := m.Called(ctx, book)
	return args.Error(0)
}

func (m *MockBookRepository) GetByID(ctx context.Context, id string) (*model.Book, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Book), args.Error(1)
}

func (m *MockBookRepository) GetAll(ctx context.Context, query string, page, pageSize int, sort string) ([]*model.Book, int64, error) {
	args := m.Called(ctx, query, page, pageSize, sort)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]*model.Book), args.Get(1).(int64), args.Error(2)
}

func (m *MockBookRepository) Update(ctx context.Context, book *model.Book) error {
	args := m.Called(ctx, book)
	return args.Error(0)
}

func (m *MockBookRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestBookUseCase_Create(t *testing.T) {
	mockRepo := new(MockBookRepository)
	useCase := NewBookUseCase(mockRepo)

	ctx := context.Background()
	req := &dto.CreateBookRequest{
		Title:  "Test Book",
		Author: "Test Author",
		Year:   2020,
	}

	mockRepo.On("Create", ctx, mock.AnythingOfType("*model.Book")).Return(nil).Once()

	result, err := useCase.Create(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, req.Title, result.Title)
	assert.Equal(t, req.Author, result.Author)
	assert.Equal(t, req.Year, result.Year)

	mockRepo.AssertExpectations(t)
}

func TestBookUseCase_GetByID(t *testing.T) {
	mockRepo := new(MockBookRepository)
	useCase := NewBookUseCase(mockRepo)

	ctx := context.Background()
	bookID := uuid.New().String()
	expectedBook := &model.Book{
		ID:     uuid.MustParse(bookID),
		Title:  "Test Book",
		Author: "Test Author",
		Year:   2020,
	}

	mockRepo.On("GetByID", ctx, bookID).Return(expectedBook, nil).Once()

	result, err := useCase.GetByID(ctx, bookID)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, expectedBook.ID, result.ID)
	assert.Equal(t, expectedBook.Title, result.Title)

	mockRepo.AssertExpectations(t)
}

func TestBookUseCase_GetAll(t *testing.T) {
	mockRepo := new(MockBookRepository)
	useCase := NewBookUseCase(mockRepo)

	ctx := context.Background()
	req := &dto.ListBooksRequest{
		Page:     1,
		PageSize: 10,
	}

	expectedBooks := []*model.Book{
		{
			ID:     uuid.New(),
			Title:  "Book 1",
			Author: "Author 1",
			Year:   2020,
		},
		{
			ID:     uuid.New(),
			Title:  "Book 2",
			Author: "Author 2",
			Year:   2021,
		},
	}

	mockRepo.On("GetAll", ctx, req.Query, req.Page, req.PageSize, req.Sort).Return(expectedBooks, int64(2), nil).Once()

	result, err := useCase.GetAll(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Len(t, result.Data, 2)
	assert.Equal(t, 1, result.Meta.Page)
	assert.Equal(t, 10, result.Meta.PageSize)
	assert.Equal(t, 2, result.Meta.Total)

	mockRepo.AssertExpectations(t)
}
