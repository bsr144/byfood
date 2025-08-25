package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"byfood/internal/books/dto"
	"byfood/internal/infrastructure"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockBookUseCase struct {
	mock.Mock
}

func (m *MockBookUseCase) Create(ctx context.Context, req *dto.CreateBookRequest) (*dto.BookResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.BookResponse), args.Error(1)
}

func (m *MockBookUseCase) GetByID(ctx context.Context, id string) (*dto.BookResponse, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.BookResponse), args.Error(1)
}

func (m *MockBookUseCase) GetAll(ctx context.Context, req *dto.ListBooksRequest) (*dto.ListBooksResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.ListBooksResponse), args.Error(1)
}

func (m *MockBookUseCase) Update(ctx context.Context, id string, req *dto.UpdateBookRequest) (*dto.BookResponse, error) {
	args := m.Called(ctx, id, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.BookResponse), args.Error(1)
}

func (m *MockBookUseCase) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestBookHandler_Create(t *testing.T) {
	err := infrastructure.InitLogger("info")
	assert.NoError(t, err)

	mockUseCase := new(MockBookUseCase)
	handler := NewBookHandler(mockUseCase)

	app := fiber.New()
	app.Post("/books", handler.Create)

	reqBody := dto.CreateBookRequest{
		Title:  "Test Book",
		Author: "Test Author",
		Year:   2020,
	}

	testID := uuid.New()
	expectedResponse := &dto.BookResponse{
		ID:        testID,
		Title:     "Test Book",
		Author:    "Test Author",
		Year:      2020,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockUseCase.On("Create", mock.Anything, &reqBody).Return(expectedResponse, nil)

	jsonBody, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/books", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "test-request-id")

	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	mockUseCase.AssertExpectations(t)
}

func TestBookHandler_GetByID(t *testing.T) {
	err := infrastructure.InitLogger("info")
	assert.NoError(t, err)

	mockUseCase := new(MockBookUseCase)
	handler := NewBookHandler(mockUseCase)

	app := fiber.New()
	app.Get("/books/:id", handler.GetByID)

	mockUseCase.On("GetByID", mock.Anything, "test-id").Return(nil, assert.AnError)

	req := httptest.NewRequest("GET", "/books/test-id", nil)
	req.Header.Set("X-Request-ID", "test-request-id")

	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	mockUseCase.AssertExpectations(t)
}
