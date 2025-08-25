package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"byfood/internal/books/dto"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockBookUseCase is a mock implementation of BookUseCase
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
	mockUseCase := new(MockBookUseCase)
	handler := NewBookHandler(mockUseCase)

	app := fiber.New()
	app.Post("/books", handler.Create)

	reqBody := dto.CreateBookRequest{
		Title:  "Test Book",
		Author: "Test Author",
		Year:   2020,
	}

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
	mockUseCase := new(MockBookUseCase)
	handler := NewBookHandler(mockUseCase)

	app := fiber.New()
	app.Get("/books/:id", handler.GetByID)

	req := httptest.NewRequest("GET", "/books/test-id", nil)
	req.Header.Set("X-Request-ID", "test-request-id")

	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	mockUseCase.AssertExpectations(t)
}
